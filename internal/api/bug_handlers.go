package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zachcurry13/recipebank/internal/applog"
	"github.com/zachcurry13/recipebank/internal/auth"
	"github.com/zachcurry13/recipebank/internal/store"
	"github.com/zachcurry13/recipebank/internal/version"
)

const bugDays = 30

// handleBugReport saves what the person typed, what their screen did lately
// and the server's recent activity behind a link that works for 30 days.
func (s *Server) handleBugReport(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Note   string `json:"note"`
		Client any    `json:"client"`
	}
	if !readJSON(w, r, &in, 2<<20) {
		return
	}
	u := auth.UserFrom(r)
	report, _ := json.MarshalIndent(map[string]any{
		"note":        applog.Clip(in.Note, 4000),
		"reported_at": time.Now().UTC(),
		"version":     version.Version,
		"user":        map[string]string{"name": u.Username, "role": u.Role},
		"screen":      applog.Redact(in.Client), // the browser's own recent clicks, pages and requests
		"server":      applog.Snapshot(),        // the server's recent requests and messages
	}, "", " ")
	token := auth.RandomToken(24)
	if err := s.Store.SaveBug(token, u.Username, applog.Clip(in.Note, 200), string(report), bugDays); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "path": "/bug/" + token, "days": bugDays})
}

// handleBugDelete stops a report's link and deletes it.
func (s *Server) handleBugDelete(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.DeleteBug(chi.URLParam(r, "token")); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handleBugPage shows a report to whoever has the link (no sign-in): plain JSON for reading.
func (s *Server) handleBugPage(w http.ResponseWriter, r *http.Request) {
	if !s.guestWrites.allow(clientIP(r)) {
		http.Error(w, "too many tries", http.StatusTooManyRequests)
		return
	}
	data, err := s.Store.BugByToken(chi.URLParam(r, "token"))
	if err == store.ErrNotFound {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Robots-Tag", "noindex")
	w.Write([]byte(data))
}
