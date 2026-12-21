package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zachcurry13/recipebank/internal/auth"
	"github.com/zachcurry13/recipebank/internal/recipe"
	"github.com/zachcurry13/recipebank/internal/safe"
	"github.com/zachcurry13/recipebank/internal/store"
)

// Long AI reads run in the background: the phone uploads, gets a job number at once, and asks
// "done yet?" every few seconds. No request stays open, so a tunnel's time limit (Cloudflare
// stops one after about 100 seconds) or a phone that sleeps can't cut a reading off.

const (
	jobKeep    = 15 * time.Minute // a finished answer waits this long to be collected
	jobTimeout = 10 * time.Minute // the longest a reading may take
)

// jobGone: no "done yet?" for this long means the phone has left (a phone in the background may
// only run its timers once a minute). A variable so the test can shorten it.
var jobGone = 90 * time.Second

type job struct {
	user     int64
	done     bool
	code     int
	body     []byte
	seen     time.Time // the last "done yet?"
	finished time.Time
}

type jobList struct {
	mu   sync.Mutex
	jobs map[string]*job
}

// inBackground runs h as a job when the page asks for one (X-RecipeBank-Job: 1); older pages
// still get the answer in the same request. abandoned, if set, keeps a finished answer nobody
// collected (a photo reading goes to Read later).
func (s *Server) inBackground(h http.HandlerFunc, abandoned func(u *store.User, body []byte) bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-RecipeBank-Job") != "1" {
			h(w, r)
			return
		}
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 40<<20))
		if err != nil {
			writeErr(w, http.StatusRequestEntityTooLarge, "the photos are too big to send")
			return
		}
		u := auth.UserFrom(r)
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), jobTimeout)
		r2 := r.Clone(ctx)
		r2.Body = io.NopCloser(bytes.NewReader(raw))
		r2.Header.Del("X-RecipeBank-Job")
		id := auth.RandomToken(12)
		j := &job{user: u.ID, seen: time.Now()}
		s.jobs.put(id, j)
		safe.Go("a reading", func() {
			defer cancel()
			rec := httptest.NewRecorder()
			if safe.Run("a reading", func() error { h(rec, r2); return nil }) != nil {
				rec = httptest.NewRecorder() // the page still asks "done yet?" and needs an answer
				writeErr(rec, http.StatusInternalServerError, "RecipeBank ran into a problem reading that. Please report a bug (More menu).")
			}
			s.jobs.mu.Lock()
			j.done, j.code, j.body, j.finished = true, rec.Code, rec.Body.Bytes(), time.Now()
			left := time.Since(j.seen) > jobGone
			s.jobs.mu.Unlock()
			if left && abandoned != nil && j.code == http.StatusOK && abandoned(u, j.body) {
				// It waits under Read later now; a phone that comes back is told so, and doesn't get it twice.
				s.jobs.mu.Lock()
				j.code, j.body = http.StatusGone, []byte(`{"error":"It was read while you were away: it's under Read later on the Add page.","kept_later":true}`)
				s.jobs.mu.Unlock()
			}
		})
		writeJSON(w, http.StatusAccepted, map[string]string{"job": id})
	}
}

func (l *jobList) put(id string, j *job) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.jobs == nil {
		l.jobs = map[string]*job{}
	}
	for k, old := range l.jobs { // forget answers nobody came back for
		if old.done && time.Since(old.finished) > jobKeep {
			delete(l.jobs, k)
		}
	}
	l.jobs[id] = j
}

// handleJob answers "done yet?": 202 while reading, then the reading's own answer (once).
func (s *Server) handleJob(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	s.jobs.mu.Lock()
	j := s.jobs.jobs[id]
	if j == nil || j.user != auth.UserFrom(r).ID {
		s.jobs.mu.Unlock()
		writeErr(w, http.StatusNotFound, "this reading is no longer here (the server may have restarted); please try again")
		return
	}
	j.seen = time.Now()
	if !j.done {
		s.jobs.mu.Unlock()
		writeJSON(w, http.StatusAccepted, map[string]bool{"working": true})
		return
	}
	delete(s.jobs.jobs, id)
	code, body := j.code, j.body
	s.jobs.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write(body)
}

// photoToLater keeps a photo reading whose phone left before collecting it, under Read later.
func (s *Server) photoToLater(u *store.User, body []byte) bool {
	var out struct {
		Recipe recipe.Recipe `json:"recipe"`
	}
	if json.Unmarshal(body, &out) != nil || len(out.Recipe.SourcePhotos) == 0 {
		return false
	}
	return s.keepReading(u, out.Recipe.Area, out.Recipe.SourcePhotos, out.Recipe, nil)
}
