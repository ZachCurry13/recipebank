package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// A bug report keeps the note and recent activity, hides secrets, opens
// without signing in, and stops working once deleted.
func TestBugReport(t *testing.T) {
	c, _ := setup(t)
	c.do("POST", "/api/recipes", map[string]any{"title": "Soup", "ingredients": []map[string]string{{"line": "1 cup rice"}}}, nil)
	var got struct {
		Token, Path string
		Days        int
	}
	if code := c.do("POST", "/api/bug", map[string]any{"note": "the save button did nothing",
		"client": map[string]any{"events": []string{"click Save"}, "api_key": "sk-secret"}}, &got); code != 200 || got.Token == "" || got.Days != 30 {
		t.Fatalf("report: %d %+v", code, got)
	}
	read := func() (int, string) {
		resp, err := http.Get(c.base + got.Path) // a plain request: no sign-in cookie
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	code, body := read()
	if code != 200 || !strings.Contains(body, "the save button did nothing") || !strings.Contains(body, "click Save") ||
		!strings.Contains(body, "POST /api/recipes") || !strings.Contains(body, "Soup") {
		t.Fatalf("report page: %d %s", code, body)
	}
	if strings.Contains(body, "sk-secret") {
		t.Fatal("a secret reached the report")
	}
	c.do("DELETE", "/api/bug/"+got.Token, nil, nil)
	if code, _ := read(); code != 404 {
		t.Fatalf("after delete: %d", code)
	}
}

// One list link shows every report, ends on request, and is replaced by a new one.
func TestBugList(t *testing.T) {
	c, _ := setup(t)
	for _, n := range []string{"first problem", "second problem"} {
		c.do("POST", "/api/bug", map[string]any{"note": n}, nil)
	}
	var link struct{ Path string }
	if code := c.do("POST", "/api/admin/bugs/link", nil, &link); code != 200 || link.Path == "" {
		t.Fatalf("link: %d", code)
	}
	get := func(path string) (int, string) {
		resp, err := http.Get(c.base + path) // no sign-in cookie
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	code, list := get(link.Path)
	if code != 200 || !strings.Contains(list, "first problem") || !strings.Contains(list, "second problem") {
		t.Fatalf("list: %d %s", code, list)
	}
	var parsed struct{ Reports []struct{ Path, Note string } }
	json.Unmarshal([]byte(list), &parsed)
	if code, one := get(parsed.Reports[0].Path); code != 200 || !strings.Contains(one, parsed.Reports[0].Note) {
		t.Fatalf("one: %d %s", code, one)
	}
	req, _ := http.NewRequest("DELETE", c.base+parsed.Reports[0].Path, nil)
	if resp, err := http.DefaultClient.Do(req); err != nil || resp.StatusCode != 200 {
		t.Fatalf("delete: %v %v", err, resp)
	}
	if code, _ := get(parsed.Reports[0].Path); code != 404 {
		t.Fatalf("deleted report still opens: %d", code)
	}
	if _, after := get(link.Path); strings.Contains(after, parsed.Reports[0].Note) {
		t.Fatalf("deleted report still listed: %s", after)
	}
	if code, _ := get("/bugs/not-the-link"); code != 404 {
		t.Fatalf("wrong link: %d", code)
	}
	var again struct{ Path string }
	c.do("POST", "/api/admin/bugs/link", nil, &again)
	if code, _ := get(link.Path); code != 404 {
		t.Fatalf("old link still works: %d", code)
	}
	c.do("DELETE", "/api/admin/bugs/link", nil, nil)
	if code, _ := get(again.Path); code != 404 {
		t.Fatalf("ended link still works: %d", code)
	}
}
