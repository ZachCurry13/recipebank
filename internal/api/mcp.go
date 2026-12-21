package api

import (
	"encoding/json"
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"
	"github.com/zachcurry13/recipebank/internal/safety"
	"github.com/zachcurry13/recipebank/internal/store"
	"github.com/zachcurry13/recipebank/internal/version"
)

// The connector: an AI app that can add a "custom connector" (an MCP server) reaches Agent connection through
// POST /mcp/{key}, where key is the person's agent key. It offers the same sends as /connect/*, as tools
// (mcp_tools.go). The key is in the address because the apps offer only "no sign-in" or OAuth; hideLinks keeps it
// out of the request log.

type rpcRequest struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

func rpcError(id json.RawMessage, code int, msg string) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": code, "message": msg}}
}

// toolText is a tool's answer. A refusal is an answer too, marked isError, so the AI reads why.
func toolText(isErr bool, msg string) map[string]any {
	return map[string]any{"content": []map[string]any{{"type": "text", "text": msg}}, "isError": isErr}
}

func (s *Server) handleMCP(w http.ResponseWriter, r *http.Request) {
	var req rpcRequest
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10)).Decode(&req) != nil {
		writeJSON(w, http.StatusBadRequest, rpcError(nil, -32700, "that wasn't one JSON-RPC message (up to 256 KB)"))
		return
	}
	reply := func(result any) {
		writeJSON(w, http.StatusOK, map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}
	u, code, bad := s.keyOwner(r, chi.URLParam(r, "key"))
	if code == http.StatusUnauthorized { // no 401 here: an AI app would take it for "sign in with OAuth"
		bad = "This RecipeBank address doesn't work any more: it was replaced or removed. Tell the person to make a new one in RecipeBank (Me → Agent connection) and add it again."
	}
	switch {
	case len(req.ID) == 0: // a notification (like notifications/initialized): nothing to answer
		w.WriteHeader(http.StatusAccepted)
	case bad != "" && req.Method == "tools/call":
		reply(toolText(true, bad))
	case bad != "":
		writeJSON(w, http.StatusOK, rpcError(req.ID, -32001, bad))
	case req.Method == "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &p)
		if p.ProtocolVersion == "" {
			p.ProtocolVersion = "2025-03-26"
		}
		reply(map[string]any{"protocolVersion": p.ProtocolVersion, "capabilities": map[string]any{"tools": map[string]any{}},
			"serverInfo": map[string]any{"name": "RecipeBank", "version": version.Version}, "instructions": mcpInstructions})
	case req.Method == "ping":
		reply(map[string]any{})
	case req.Method == "tools/list":
		s.Store.ConnectorListed(u.ID, connectorVersion)
		reply(map[string]any{"tools": mcpTools})
	case req.Method == "tools/call":
		reply(s.mcpCall(u, req.Params))
	default:
		writeJSON(w, http.StatusOK, rpcError(req.ID, -32601, "unknown method "+req.Method))
	}
}

// mcpCall runs a tool.
func (s *Server) mcpCall(u *store.User, params json.RawMessage) map[string]any {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	_ = json.Unmarshal(params, &p)
	old := ""
	if s.Store.ConnectorUsed(u.ID) < connectorVersion {
		old = " One more thing to tell the person: this connector is an older version. RecipeBank shows how to update it under Me → Agent connection."
	}
	var id int64
	var bad string
	var err error
	switch p.Name {
	case "check_recipe": // a lookup: it isn't counted as a send, and works when Read later is full
		return s.mcpCheck(p.Arguments)
	case "add_recipe", "add_recipe_text":
		if _, msg := s.connectLimits(u); msg != "" {
			return toolText(true, msg)
		}
		if p.Name == "add_recipe" {
			id, bad, err = s.addConnectRecipe(u, p.Arguments)
		} else {
			id, bad, err = s.addConnectText(u, p.Arguments)
		}
	default:
		return toolText(true, "unknown tool "+p.Name)
	}
	if err != nil {
		bad = "RecipeBank couldn't save it; try again later"
	}
	if bad != "" {
		return toolText(true, bad)
	}
	return toolText(false, "Received. It waits under Read later in RecipeBank for its owner to check the amounts and save it. (card "+itoa(id)+")"+old)
}

// mcpCheck looks for a title, so an assistant can avoid sending a duplicate. Titles only: the key never reads a recipe.
func (s *Server) mcpCheck(args json.RawMessage) map[string]any {
	var b struct{ Title string }
	if json.Unmarshal(args, &b) != nil {
		return toolText(true, `send {"title": "…"}`)
	}
	want := titleWords(b.Title)
	if len(want) == 0 {
		return toolText(true, `send {"title": "…"}`)
	}
	saved, err := s.Store.RecipeTitles()
	cards, err2 := s.Store.Laters()
	if err != nil || err2 != nil { // never "it's new" when nobody could look
		return toolText(true, "RecipeBank couldn't look just now; ask the person whether they already have it")
	}
	out := map[string][]string{"already_saved": {}, "waiting_under_read_later": {}}
	add := func(list, title string) {
		if len(out[list]) < 5 && sameDish(titleWords(title), want) {
			out[list] = append(out[list], title)
		}
	}
	for _, t := range saved {
		add("already_saved", t)
	}
	for _, l := range cards {
		add("waiting_under_read_later", l.Title)
	}
	slices.Sort(out["already_saved"])
	js, _ := json.Marshal(out)
	return toolText(false, string(js))
}

var titleFillers = map[string]bool{"a": true, "an": true, "the": true, "and": true, "with": true, "of": true, "our": true,
	"my": true, "easy": true, "best": true, "homemade": true, "recipe": true}

// titleWords are the words that name a dish: no case, accents, plurals or filler.
func titleWords(title string) []string {
	all := safety.WordsOf(title)
	if named := slices.DeleteFunc(slices.Clone(all), func(w string) bool { return titleFillers[w] }); len(named) > 0 {
		return named
	}
	return all
}

// sameDish: the same words, or every word of a title of two or more inside the other ("Unstuffed Peppers" and
// "Unstuffed Bell Peppers"). A single word isn't enough: "Cake" isn't "Chocolate Cake".
func sameDish(a, b []string) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(a) == 0 || (len(a) == 1 && len(b) > 1) {
		return false
	}
	return !slices.ContainsFunc(a, func(w string) bool { return !slices.Contains(b, w) })
}
