package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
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

// The connector speaks MCP with the key in the address, offers two tools, and only adds to Read later.
func TestMCPConnector(t *testing.T) {
	c, _ := setup(t)
	var k struct{ Key string }
	c.do("POST", "/api/apikey", nil, &k)
	if code, _ := mcpCall(t, c.base, "rbk_wrong", `{"jsonrpc":"2.0","id":1,"method":"initialize"}`); code != 404 {
		t.Fatalf("a wrong key: %d", code)
	}
	code, init := mcpCall(t, c.base, k.Key, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`)
	res, _ := init["result"].(map[string]any)
	if code != 200 || res["instructions"] == nil || res["protocolVersion"] != "2025-03-26" {
		t.Fatalf("initialize: %d %+v", code, init)
	}
	if code, _ := mcpCall(t, c.base, k.Key, `{"jsonrpc":"2.0","method":"notifications/initialized"}`); code != 202 {
		t.Fatalf("a notification: %d", code)
	}
	_, list := mcpCall(t, c.base, k.Key, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	if tools, _ := list["result"].(map[string]any)["tools"].([]any); len(tools) != 3 {
		t.Fatalf("tools: %+v", list)
	}
	_, bad := mcpCall(t, c.base, k.Key, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"add_recipe","arguments":{"title":"Dip"}}}`)
	if bad["result"].(map[string]any)["isError"] != true {
		t.Fatalf("a recipe without steps was accepted: %+v", bad)
	}
	good := `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"add_recipe","arguments":{"title":"Onion dip","ingredients":["3/4 cup sour cream"],"steps":["Mix."]}}}`
	_, ok := mcpCall(t, c.base, k.Key, good)
	if ok["result"].(map[string]any)["isError"] != false {
		t.Fatalf("add_recipe: %+v", ok)
	}
	_, ok = mcpCall(t, c.base, k.Key, `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"add_recipe_text","arguments":{"text":"Toast\n2 slices bread"}}}`)
	if ok["result"].(map[string]any)["isError"] != false {
		t.Fatalf("add_recipe_text: %+v", ok)
	}
	// the duplicate check sees the card just sent (and the case and spacing don't matter), and nothing else
	_, dup := mcpCall(t, c.base, k.Key, `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"check_recipe","arguments":{"title":"  onion  DIP "}}}`)
	text := dup["result"].(map[string]any)["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, `"waiting_under_read_later":["Onion dip"]`) || !strings.Contains(text, `"already_saved":[]`) {
		t.Fatalf("check_recipe: %s", text)
	}
	_, none := mcpCall(t, c.base, k.Key, `{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"check_recipe","arguments":{"title":"Lemon cake"}}}`)
	if text := none["result"].(map[string]any)["content"].([]any)[0].(map[string]any)["text"].(string); strings.Contains(text, "Onion") {
		t.Fatalf("check_recipe matched an unrelated title: %s", text)
	}
	_, nope := mcpCall(t, c.base, k.Key, `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"delete_everything"}}`)
	if nope["result"].(map[string]any)["isError"] != true {
		t.Fatalf("an unknown tool ran: %+v", nope)
	}
	var later struct {
		Items []struct{ Kind, Status string }
	}
	c.do("GET", "/api/later", nil, &later)
	if len(later.Items) != 2 || later.Items[0].Status != "ready" {
		t.Fatalf("Read later: %+v", later.Items)
	}
	c.do("DELETE", "/api/apikey", nil, nil)
	if code, _ := mcpCall(t, c.base, k.Key, `{"jsonrpc":"2.0","id":1,"method":"ping"}`); code != 404 {
		t.Fatalf("a removed key: %d", code)
	}
}
