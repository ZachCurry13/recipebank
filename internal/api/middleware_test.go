package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// A visitor's address comes from a header only when the built-in tunnel (this machine) or a trusted proxy sent it.
func TestRealIP(t *testing.T) {
	for _, c := range []struct {
		from, header, value string
		trust               bool
		want                string
	}{
		{"192.0.2.7:5000", "CF-Connecting-IP", "203.0.113.9", false, "192.0.2.7"}, // someone at home making one up
		{"127.0.0.1:5000", "CF-Connecting-IP", "203.0.113.9", false, "203.0.113.9"},
		{"[::1]:5000", "CF-Connecting-IP", "203.0.113.9", false, "203.0.113.9"},
		{"192.0.2.7:5000", "CF-Connecting-IP", "203.0.113.9", true, "203.0.113.9"},
		{"192.0.2.7:5000", "X-Forwarded-For", "198.51.100.1, 203.0.113.9", true, "203.0.113.9"}, // the first is the visitor's own claim
		{"127.0.0.1:5000", "CF-Connecting-IP", "nonsense", false, "127.0.0.1"},
	} {
		var got string
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.from
		r.Header.Set(c.header, c.value)
		realIP(c.trust)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = remoteHost(r) })).ServeHTTP(httptest.NewRecorder(), r)
		if got != c.want {
			t.Errorf("%s with %s: %s (trust %v): %s, want %s", c.from, c.header, c.value, c.trust, got, c.want)
		}
	}
}
