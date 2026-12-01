package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Gemini's thinking models are asked to think little and get room to answer,
// so a photo doesn't run past the time limit; other servers get neither.
func TestGeminiThinksLittle(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = map[string]any{}
		json.NewDecoder(r.Body).Decode(&got)
		w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"ok\":true}"}}]}`))
	}))
	defer srv.Close()

	gemini := &Client{BaseURL: srv.URL + "/generativelanguage.googleapis.com/v1beta/openai"}
	if _, _, err := gemini.ReadImages(context.Background(), "gemini-3.8-flash", "read it", []Image{{Data: []byte("x"), MediaType: "image/jpeg"}}); err != nil {
		t.Fatal(err)
	}
	if got["reasoning_effort"] != "low" || got["max_tokens"].(float64) < geminiMinTokens {
		t.Fatalf("gemini: %v %v", got["reasoning_effort"], got["max_tokens"])
	}
	other := &Client{BaseURL: srv.URL + "/v1"}
	if _, _, err := other.Complete(context.Background(), "qwen2.5:3b", "sys", "hi"); err != nil {
		t.Fatal(err)
	}
	if _, ok := got["reasoning_effort"]; ok || got["max_tokens"].(float64) >= geminiMinTokens {
		t.Fatalf("others: %v", got)
	}
}

// A thinking model on a home server is asked to skip its hidden reasoning; a server that
// refuses the setting is asked again without it; hosted APIs are left alone.
func TestThinkingOff(t *testing.T) {
	var seen []string
	reject := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var got map[string]any
		json.NewDecoder(r.Body).Decode(&got)
		e, _ := got["reasoning_effort"].(string)
		seen = append(seen, e)
		if reject && e != "" {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":{"message":"unknown field reasoning_effort"}}`))
			return
		}
		w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`))
	}))
	defer srv.Close()
	ask := func(c *Client, model string) {
		seen = nil
		if _, _, err := c.Complete(context.Background(), model, "s", "u"); err != nil {
			t.Fatal(err)
		}
	}
	ask(&Client{BaseURL: srv.URL + "/v1"}, "qwen3.5:4b")
	if len(seen) != 1 || seen[0] != "none" {
		t.Fatalf("thinking model: %v", seen)
	}
	ask(&Client{BaseURL: srv.URL + "/v1"}, "qwen2.5:7b")
	if len(seen) != 1 || seen[0] != "" {
		t.Fatalf("plain model: %v", seen)
	}
	ask(&Client{BaseURL: srv.URL + "/v1", KeepThinking: true}, "qwen3.5:4b")
	if seen[0] != "" {
		t.Fatalf("keep thinking: %v", seen)
	}
	reject = true
	ask(&Client{BaseURL: srv.URL + "/v1"}, "qwen3.5:4b")
	if len(seen) != 2 || seen[0] != "none" || seen[1] != "" {
		t.Fatalf("refused setting: %v", seen)
	}
}
