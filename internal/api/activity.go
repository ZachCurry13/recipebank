package api

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/zachcurry13/recipebank/internal/applog"
)

// tapWriter remembers the first bytes of an answer for the activity log.
type tapWriter struct {
	http.ResponseWriter
	status int
	buf    bytes.Buffer
}

func (t *tapWriter) WriteHeader(code int) { t.status = code; t.ResponseWriter.WriteHeader(code) }
func (t *tapWriter) Write(p []byte) (int, error) {
	if t.status == 0 {
		t.status = http.StatusOK
	}
	if t.buf.Len() < 4096 {
		t.buf.Write(p[:min(len(p), 4096-t.buf.Len())])
	}
	return t.ResponseWriter.Write(p)
}
func (t *tapWriter) Unwrap() http.ResponseWriter { return t.ResponseWriter }

// scrubPath hides link tokens and codes in a path.
func scrubPath(p string) string {
	parts := strings.Split(p, "/")
	for i, s := range parts {
		if len(s) >= 16 {
			parts[i] = "[link]"
		}
	}
	return strings.Join(parts, "/")
}

// hideLinks keeps keys and private links (/mcp/…, /cal/…, /bugs/…) and what was searched or shared (?…) out of the
// server's request log: whoever reads a log could use them. The router still sees the real address.
func hideLinks(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r2 := *r
		if r2.RequestURI = scrubPath(r.URL.Path); r.URL.RawQuery != "" {
			r2.RequestURI += "?…"
		}
		next.ServeHTTP(w, &r2)
	})
}

// activity records each API request (and, for changes, what was sent and
// answered) in the activity log that bug reports show. Sign-in bodies and
// photo uploads are not recorded; secrets are hidden (see applog.Redact).
func activity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api/tv/screen" {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		data := map[string]any{"method": r.Method, "path": scrubPath(r.URL.Path)}
		writes := r.Method != http.MethodGet && !strings.HasPrefix(r.URL.Path, "/api/auth/") && r.URL.Path != "/api/setup"
		if writes && strings.Contains(r.Header.Get("Content-Type"), "json") {
			b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			r.Body = io.NopCloser(io.MultiReader(bytes.NewReader(b), r.Body))
			data["sent"] = applog.Body(b, "json")
		}
		tap := &tapWriter{ResponseWriter: w}
		next.ServeHTTP(tap, r)
		status := tap.status
		data["status"], data["ms"] = status, time.Since(start).Milliseconds()
		job := strings.HasPrefix(r.URL.Path, "/api/jobs/")
		if job && status == http.StatusAccepted {
			return // "done yet?": only the finished answer is worth keeping
		}
		if (writes || job) && tap.buf.Len() > 0 && (status >= 400 || job || strings.Contains(r.URL.Path, "/import") || strings.Contains(r.URL.Path, "/make")) {
			data["answer"] = applog.Body(tap.buf.Bytes(), tap.Header().Get("Content-Type"))
		}
		applog.Add("request", r.Method+" "+scrubPath(r.URL.Path), data)
	})
}
