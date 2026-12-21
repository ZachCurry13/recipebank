package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// The request log never shows a key or a private link; the router still gets the real address.
func TestHideLinks(t *testing.T) {
	for in, want := range map[string]string{
		"/mcp/rbk_abcdefghijklmnop":        "/mcp/[link]",
		"/cal/abcdefghijklmnopqrstuv.ics":  "/cal/[link]",
		"/bugs/abcdefghijklmnopqrstuv/b12": "/bugs/[link]/b12",
		"/share?text=Grandma%27s+soup":     "/share?…",
		"/api/recipes/12":                  "/api/recipes/12",
	} {
		var logged, routed string
		hideLinks(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { logged, routed = r.RequestURI, r.URL.String() })).
			ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", in, nil))
		if logged != want || routed != in {
			t.Errorf("%s: logged %q, routed %q", in, logged, routed)
		}
	}
}
