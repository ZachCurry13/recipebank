package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/zachcurry13/recipebank/internal/recipe"
)

func mcpCall(t *testing.T, base, key, body string) (int, map[string]any) {
	t.Helper()
	res, err := http.Post(base+"/mcp/"+key, "application/json", bytes.NewReader([]byte(body)))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

// mcpTool runs a tool and returns its text and whether it was refused.
func mcpTool(t *testing.T, base, key, name, args string) (string, bool) {
	t.Helper()
	_, out := mcpCall(t, base, key, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"`+name+`","arguments":`+args+`}}`)
	res, ok := out["result"].(map[string]any)
	if !ok {
		t.Fatalf("%s: %+v", name, out)
	}
	return res["content"].([]any)[0].(map[string]any)["text"].(string), res["isError"].(bool)
}

func connectorKey(t *testing.T) (*client, *Server, string) {
	t.Helper()
	c, srv := setup(t)
	var k struct{ Key string }
	c.do("POST", "/api/apikey", nil, &k)
	return c, srv, k.Key
}

// The connector speaks MCP with the key in the address, offers three tools, and only adds to Read later.
func TestMCPConnector(t *testing.T) {
	c, srv, key := connectorKey(t)
	code, init := mcpCall(t, c.base, key, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`)
	res, _ := init["result"].(map[string]any)
	if code != 200 || res["instructions"] == nil || res["protocolVersion"] != "2025-03-26" {
		t.Fatalf("initialize: %d %+v", code, init)
	}
	if code, _ := mcpCall(t, c.base, key, `{"jsonrpc":"2.0","method":"notifications/initialized"}`); code != 202 {
		t.Fatalf("a notification: %d", code)
	}
	if code, out := mcpCall(t, c.base, key, `{nonsense`); code != 400 || out["error"].(map[string]any)["code"] != float64(-32700) {
		t.Fatalf("not JSON: %d %+v", code, out)
	}
	_, list := mcpCall(t, c.base, key, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	if tools, _ := list["result"].(map[string]any)["tools"].([]any); len(tools) != 3 {
		t.Fatalf("tools: %+v", list)
	}
	if text, refused := mcpTool(t, c.base, key, "add_recipe", `{"title":"Dip"}`); !refused {
		t.Fatalf("a recipe without steps was accepted: %s", text)
	}
	if text, refused := mcpTool(t, c.base, key, "add_recipe", `{"title":"Onion dip","ingredients":["3/4 cup sour cream"],"steps":["Mix."]}`); refused {
		t.Fatalf("add_recipe: %s", text)
	}
	if text, refused := mcpTool(t, c.base, key, "add_recipe_text", `{"text":"Toast\n2 slices bread"}`); refused {
		t.Fatalf("add_recipe_text: %s", text)
	}
	if text, refused := mcpTool(t, c.base, key, "delete_everything", `{}`); !refused {
		t.Fatalf("an unknown tool ran: %s", text)
	}
	// Ready means ready: the background reader must never take it for one still to read.
	if l, due, _ := srv.Store.LaterDue(parseTime("2999-01-01T00:00:00Z")); !due || l.Title != "" {
		t.Fatalf("next to read: %v %+v", due, l)
	}
	var later struct {
		Items []struct{ Kind, Status, Source string }
	}
	c.do("GET", "/api/later", nil, &later)
	if len(later.Items) != 2 || later.Items[0].Status != "ready" || later.Items[0].Source != assistantSource {
		t.Fatalf("Read later: %+v", later.Items)
	}
}

// A wrong or removed address says what to do, in words the AI app can pass on, and does nothing.
func TestMCPWrongKey(t *testing.T) {
	c, _, key := connectorKey(t)
	c.do("DELETE", "/api/apikey", nil, nil)
	for _, k := range []string{key, "rbk_wrong", "x"} {
		_, init := mcpCall(t, c.base, k, `{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
		if init["result"] != nil || init["error"] == nil {
			t.Fatalf("%q got in: %+v", k, init)
		}
		text, refused := mcpTool(t, c.base, k, "add_recipe", `{"title":"Dip","ingredients":["1 egg"],"steps":["Mix."]}`)
		if !refused || !strings.Contains(text, "make a new one in RecipeBank") {
			t.Fatalf("%q: %v %s", k, refused, text)
		}
	}
	var later struct{ Items []struct{ ID int64 } }
	if c.do("GET", "/api/later", nil, &later); len(later.Items) != 0 {
		t.Fatalf("a wrong key added a card: %+v", later.Items)
	}
}

// Someone trying keys can't shut the family's assistants out, and an assistant's own chatter isn't cut off.
func TestMCPLimits(t *testing.T) {
	c, _, key := connectorKey(t)
	ping := `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	for i := 0; i < 100; i++ {
		mcpCall(t, c.base, "rbk_guess", ping)
	}
	if text, _ := mcpTool(t, c.base, "rbk_guess", "add_recipe", `{}`); !strings.Contains(text, "too many attempts") {
		t.Errorf("a wrong key was never slowed down: %s", text)
	}
	for i := 0; i < 100; i++ {
		if _, out := mcpCall(t, c.base, key, ping); out["result"] == nil {
			t.Fatalf("stopped after %d requests: %+v", i, out)
		}
	}
}

// What AI apps really send: decimals, numbers as text, unreadable words, the same recipe twice.
func TestMCPForgivingArguments(t *testing.T) {
	c, _, key := connectorKey(t)
	args := `{"title":"Peppers","ingredients":["1 1/2 c. diced onion","[unclear] tsp. salt"],"steps":["Bake."],"servings":4.0,"prep_min":15.0,"cook_min":"25","source_url":"javascript:alert(1)","area":"garage"}`
	first, refused := mcpTool(t, c.base, key, "add_recipe", args)
	if refused {
		t.Fatal(first)
	}
	if again, _ := mcpTool(t, c.base, key, "add_recipe", args); again != first {
		t.Errorf("the same recipe again: %q, then %q", first, again)
	}
	if text, refused := mcpTool(t, c.base, key, "add_recipe", `{"title":"B","ingredients":"1 egg","steps":["Mix."]}`); !refused || !strings.Contains(text, "ingredients can't be a string") {
		t.Errorf("a wrong shape isn't explained: %s", text)
	}
	var later struct{ Items []struct{ ID int64 } }
	if c.do("GET", "/api/later", nil, &later); len(later.Items) != 1 {
		t.Fatalf("cards: %+v", later.Items)
	}
	var draft struct{ Recipe recipe.Recipe }
	c.do("GET", "/api/later/"+itoa(later.Items[0].ID), nil, &draft)
	r := draft.Recipe
	if r.Servings != 4 || r.PrepMin != 15 || r.CookMin != 25 || r.TotalMin != 40 || r.SourceURL != "" || r.Area != "kitchen" {
		t.Errorf("draft: %+v", r)
	}
	if !r.NeedsReview || r.ReadBy == "" || r.Ingredients[0].Unsure || !r.Ingredients[1].Unsure {
		t.Errorf("an amount nobody could read looks sure: %+v", r.Ingredients)
	}
}

func TestMCPCheckRecipe(t *testing.T) {
	c, _, key := connectorKey(t)
	c.do("POST", "/api/recipes", map[string]any{"title": "Cake", "ingredients": []map[string]string{{"line": "1 egg"}}}, nil)
	mcpTool(t, c.base, key, "add_recipe", `{"title":"Dip","ingredients":["1 egg"],"steps":["Mix."]}`)
	for title, want := range map[string]string{
		"  DIP ":         `{"already_saved":[],"waiting_under_read_later":["Dip"]}`,
		"The best cakes": `{"already_saved":["Cake"],"waiting_under_read_later":[]}`,
		"Chocolate cake": `{"already_saved":[],"waiting_under_read_later":[]}`,
	} {
		if got, refused := mcpTool(t, c.base, key, "check_recipe", `{"title":"`+title+`"}`); refused || got != want {
			t.Errorf("%q: %s", title, got)
		}
	}
	for _, p := range []struct {
		a, b string
		same bool
	}{{"Unstuffed Peppers", "Unstuffed Bell Peppers", true}, {"Mac & Cheese", "Mac and Cheese", true}, {"Crème Brûlée", "Creme brulee", true},
		{"Our Unstuffed Peppers", "unstuffed pepper", true}, {"Chili", "Chili con carne", false}, {"Rice", "Licorice", false}, {"Tomato soup", "Onion soup", false}} {
		if got := sameDish(titleWords(p.a), titleWords(p.b)); got != p.same {
			t.Errorf("%q and %q: %v", p.a, p.b, got)
		}
	}
}

// People whose assistant copied an older connector are told, in the app and in the assistant's answer, until it fetches the new one.
func TestOldConnectorNote(t *testing.T) {
	c, srv, key := connectorKey(t)
	old := func() bool {
		var k struct {
			Old bool `json:"old_connector"`
		}
		c.do("GET", "/api/apikey", nil, &k)
		return k.Old
	}
	if old() {
		t.Error("a key nobody used yet is called old")
	}
	text, _ := mcpTool(t, c.base, key, "add_recipe", `{"title":"A","ingredients":["1 egg"],"steps":["Mix."]}`)
	if !old() || !strings.Contains(text, "older version") {
		t.Errorf("used without fetching the tools: old %v, %s", old(), text)
	}
	mcpCall(t, c.base, key, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	text, _ = mcpTool(t, c.base, key, "add_recipe", `{"title":"B","ingredients":["1 egg"],"steps":["Mix."]}`)
	if old() || strings.Contains(text, "older version") {
		t.Errorf("after fetching them: old %v, %s", old(), text)
	}
	c.do("POST", "/api/apikey", nil, nil)
	if k, _ := srv.Store.APIKeyInfo(1); k.Connector != 0 {
		t.Errorf("a new key kept the old one's version: %+v", k)
	}
}

// Assistants keep a copy of the connector's tools and rules. When either changes, connectorVersion must go up, or
// nobody is told their copy is old. Add a line here for the new version; never change an old line.
func TestConnectorVersion(t *testing.T) {
	known := map[int]string{
		2: "5e9ddd5130489370",
	}
	tools, _ := json.Marshal(mcpTools)
	got := fmt.Sprintf("%x", sha256.Sum256(append(tools, mcpInstructions...)))[:16]
	if known[connectorVersion] != got {
		t.Errorf("the connector changed: raise connectorVersion (now %d) in mcp_tools.go and add %q for it here", connectorVersion, got)
	}
}
