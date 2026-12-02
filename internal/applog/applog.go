// Package applog keeps the app's recent activity in memory (what was asked, what
// came back, errors, server messages) so a bug report can show what was happening.
// Secrets are hidden before anything is stored; photos are never kept.
package applog

import (
	"encoding/json"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Size is how many events are kept. shortcut: lost on restart; write to disk if
// a bug that crashes the app needs its last minutes.
const Size = 4000

type Event struct {
	T    time.Time `json:"t"`
	Kind string    `json:"kind"` // "request", "log"
	Msg  string    `json:"msg"`
	Data any       `json:"data,omitempty"`
}

var (
	mu   sync.Mutex
	ring = make([]Event, 0, Size)
	next int
)

// Add records an event.
func Add(kind, msg string, data any) {
	e := Event{T: time.Now().UTC(), Kind: kind, Msg: Clip(msg, 600), Data: data}
	mu.Lock()
	defer mu.Unlock()
	if len(ring) < Size {
		ring = append(ring, e)
		return
	}
	ring[next] = e
	next = (next + 1) % Size
}

// Snapshot returns the kept events, oldest first.
func Snapshot() []Event {
	mu.Lock()
	defer mu.Unlock()
	out := make([]Event, 0, len(ring))
	out = append(out, ring[next:]...)
	return append(out, ring[:next]...)
}

// Writer lets the standard logger feed the ring (log.SetOutput).
type Writer struct{}

func (Writer) Write(p []byte) (int, error) {
	Add("log", strings.TrimSpace(string(p)), nil)
	return len(p), nil
}

var secret = regexp.MustCompile(`(?i)pass|token|secret|key|auth|cookie|session|credential`)

// Clip shortens s to n bytes (on a character boundary).
func Clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && s[n]&0xC0 == 0x80 {
		n--
	}
	return s[:n] + "…"
}

// Redact copies decoded JSON, hiding values under secret-looking names and
// shortening long text and photo data.
func Redact(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, val := range x {
			if secret.MatchString(k) {
				out[k] = "[hidden]"
			} else {
				out[k] = Redact(val)
			}
		}
		return out
	case []any:
		out := make([]any, 0, len(x))
		for _, val := range x {
			out = append(out, Redact(val))
		}
		return out
	case string:
		if strings.HasPrefix(x, "data:") {
			return "[photo data]"
		}
		return Clip(x, 4000)
	}
	return v
}

// Body describes a JSON request or response body for the log, secrets hidden.
func Body(raw []byte, contentType string) any {
	if len(raw) == 0 {
		return nil
	}
	if !strings.Contains(contentType, "json") {
		return "[" + contentType + ", not recorded]"
	}
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return Clip(string(raw), 500)
	}
	b, _ := json.Marshal(Redact(v))
	return Clip(string(b), 2000)
}
