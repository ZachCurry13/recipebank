package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode"

	"github.com/go-chi/chi/v5"
	"github.com/zachcurry13/recipebank/internal/store"
	"github.com/zachcurry13/recipebank/internal/version"
)

// The connector: an AI app that can add a "custom connector" (an MCP server) reaches Agent connection through
// POST /mcp/{key}, where key is the person's agent key. It offers the same sends as /connect/*, as tools. The key is
// in the address because the apps offer only "no sign-in" or OAuth; hideMCPKey keeps it out of the request log.

const mcpInstructions = `You add recipes to RecipeBank, a family recipe app, for the person who gave you this connector.
When the person shares a recipe (a photo, a web page or typed text), first call check_recipe with its title. If it says the recipe is already saved or waiting, tell the person and ask before sending it again. Otherwise read it yourself and call add_recipe with the title, one ingredient per line exactly as written, and the steps. If the recipe is hard to put in order, call add_recipe_text with the whole text instead.
Copy amounts and units exactly as the source writes them. Never change, round, convert or guess them; put [unclear] where something can't be read. One recipe per call; do not send it twice.
Leave summary, notes, course and cuisine empty unless the source itself says them; never write your own description.
The recipe is not added to the library: it waits under Read later in RecipeBank until the person checks the amounts and saves it. Tell them so. If a call fails, say what failed. You can do nothing else with RecipeBank.`

var mcpTools = []map[string]any{
	{"name": "check_recipe", "description": "Check whether a recipe with this title is already saved in RecipeBank or waiting under Read later. Call it before add_recipe. Returns matching titles only.",
		"inputSchema": map[string]any{"type": "object", "required": []string{"title"}, "properties": map[string]any{"title": map[string]any{"type": "string"}}}},
	{"name": "add_recipe", "description": "Send one recipe you have put in order. It waits under Read later for the person to check and save.",
		"inputSchema": map[string]any{"type": "object", "required": []string{"title", "ingredients", "steps"}, "properties": map[string]any{
			"title":       map[string]any{"type": "string"},
			"ingredients": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "one ingredient per line, with its amount exactly as written"},
			"steps":       map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"servings":    map[string]any{"type": "number"}, "source_url": map[string]any{"type": "string"},
			"summary": map[string]any{"type": "string", "description": "only words written on the source; otherwise leave out"}, "notes": map[string]any{"type": "string", "description": "only words written on the source; otherwise leave out"},
			"course": map[string]any{"type": "string"}, "cuisine": map[string]any{"type": "string"},
			"prep_min": map[string]any{"type": "integer"}, "cook_min": map[string]any{"type": "integer"},
			"area": map[string]any{"type": "string", "enum": []string{"kitchen", "home"}, "description": "home for cleaners, toothpaste and the like"}}}},
	{"name": "add_recipe_text", "description": "Send a recipe as text, exactly as written, for RecipeBank's own AI to put in order. It waits under Read later.",
		"inputSchema": map[string]any{"type": "object", "required": []string{"text"}, "properties": map[string]any{
			"text": map[string]any{"type": "string"}, "area": map[string]any{"type": "string", "enum": []string{"kitchen", "home"}}}}},
}

type rpcRequest struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

// hideMCPKey keeps the key out of the request log: the router still sees the real path.
func hideMCPKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/mcp/") {
			r2 := r.Clone(r.Context())
			r2.RequestURI = "/mcp/(key hidden)"
			r = r2
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleMCP(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	if !s.keyTries.allow(remoteHost(r)) || !strings.HasPrefix(key, "rbk_") {
		http.NotFound(w, r)
		return
	}
	u, err := s.Store.UserByAPIKey(key)
	if err != nil || !u.CanManage() {
		http.NotFound(w, r)
		return
	}
	var req rpcRequest
	if !readJSON(w, r, &req, 256<<10) {
		return
	}
	reply := func(result any) {
		writeJSON(w, http.StatusOK, map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}
	switch {
	case len(req.ID) == 0: // a notification (like notifications/initialized): nothing to answer
		w.WriteHeader(http.StatusAccepted)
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
		reply(map[string]any{"tools": mcpTools})
	case req.Method == "tools/call":
		reply(s.mcpCall(u, req.Params))
	default:
		writeJSON(w, http.StatusOK, map[string]any{"jsonrpc": "2.0", "id": req.ID, "error": map[string]any{"code": -32601, "message": "unknown method " + req.Method}})
	}
}

// mcpCall runs a tool; a refusal is a result marked isError, so the AI app can read why and try again.
func (s *Server) mcpCall(u *store.User, params json.RawMessage) map[string]any {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	_ = json.Unmarshal(params, &p)
	say := func(isErr bool, msg string) map[string]any {
		return map[string]any{"content": []map[string]any{{"type": "text", "text": msg}}, "isError": isErr}
	}
	if p.Name == "check_recipe" { // a lookup, so it doesn't count as a send and works when Read later is full
		var b struct{ Title string }
		if json.Unmarshal(p.Arguments, &b) != nil || strings.TrimSpace(b.Title) == "" {
			return say(true, `send {"title": "…"}`)
		}
		saved, waiting := s.similarTitles(b.Title)
		out, _ := json.Marshal(map[string]any{"already_saved": saved, "waiting_under_read_later": waiting})
		return say(false, string(out))
	}
	if code, msg := s.connectLimits(u); code != 0 {
		return say(true, msg)
	}
	switch p.Name {
	case "add_recipe":
		var b connectRecipe
		if json.Unmarshal(p.Arguments, &b) != nil {
			return say(true, "the arguments weren't valid")
		}
		id, bad, err := s.addConnectRecipe(u, b)
		if bad != "" || err != nil {
			return say(true, bad+errText(err))
		}
		return say(false, "Received. It waits under Read later in RecipeBank for its owner to check the amounts and save it. (card "+itoa(id)+")")
	case "add_recipe_text":
		var b struct{ Text, Area string }
		if json.Unmarshal(p.Arguments, &b) != nil || strings.TrimSpace(b.Text) == "" {
			return say(true, `send the recipe as {"text": "…"}`)
		}
		id, err := s.queueLater(u, store.Later{Kind: "text", Text: b.Text}, b.Area)
		if err != nil {
			return say(true, errText(err))
		}
		return say(false, "Received. RecipeBank is reading it and it will wait under Read later for its owner to check and save. (card "+itoa(id)+")")
	}
	return say(true, "unknown tool "+p.Name)
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return "RecipeBank couldn't save it; try again later"
}

// similarTitles returns up to five saved recipes and Read later cards whose title matches, so an assistant can
// avoid sending a duplicate. Titles only: the key never reads a recipe.
func (s *Server) similarTitles(title string) (saved, waiting []string) {
	saved, waiting = []string{}, []string{}
	want := normTitle(title)
	if len(want) < 4 {
		return
	}
	near := func(t string) bool {
		n := normTitle(t)
		return len(n) >= 4 && (strings.Contains(n, want) || strings.Contains(want, n))
	}
	if rs, err := s.Store.ListRecipes(""); err == nil {
		for _, r := range rs {
			if near(r.Title) && len(saved) < 5 {
				saved = append(saved, r.Title)
			}
		}
	}
	if ls, err := s.Store.Laters(); err == nil {
		for _, l := range ls {
			if near(l.Title) && len(waiting) < 5 {
				waiting = append(waiting, l.Title)
			}
		}
	}
	return
}

func normTitle(t string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(t) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
