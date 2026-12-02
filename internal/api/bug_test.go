package api

import (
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
