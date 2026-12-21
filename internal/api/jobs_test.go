package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// slowAI answers like the fake vision AI, but takes a while, like a home AI server.
func slowAI(t *testing.T, delay time.Duration) *httptest.Server {
	var sides []int
	fast := fakeVisionAI(t, 4000, &sides)
	t.Cleanup(fast.Close)
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(delay)
		fast.Config.Handler.ServeHTTP(w, r)
	}))
	t.Cleanup(slow.Close)
	return slow
}

// startJob sends a photo as a background job and returns its number.
func startJob(t *testing.T, c *client, path string) string {
	buf, _ := json.Marshal(photoBody(800, 600))
	req, _ := http.NewRequest("POST", c.base+path, bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-RecipeBank", "1")
	req.Header.Set("X-RecipeBank-Job", "1")
	resp, err := c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct{ Job string }
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if resp.StatusCode != http.StatusAccepted || out.Job == "" {
		t.Fatalf("start: %d %+v", resp.StatusCode, out)
	}
	return out.Job
}

// The phone gets a job number at once and the reading later, by asking.
func TestPhotoReadAsJob(t *testing.T) {
	c, srv := setup(t)
	useAI(srv.Store, slowAI(t, 200*time.Millisecond).URL)
	start := time.Now()
	id := startJob(t, c, "/api/import/photo")
	if time.Since(start) > 150*time.Millisecond {
		t.Fatal("the upload waited for the AI")
	}
	for i := 0; i < 50; i++ {
		var got struct {
			Recipe  struct{ Title string }
			Working bool
		}
		code := c.do("GET", "/api/jobs/"+id, nil, &got)
		if code == http.StatusOK {
			if got.Recipe.Title != "Grandma's Biscuits" {
				t.Fatalf("answer: %+v", got)
			}
			if code := c.do("GET", "/api/jobs/"+id, nil, nil); code != http.StatusNotFound {
				t.Fatalf("an answer is handed out once: %d", code)
			}
			return
		}
		if code != http.StatusAccepted || !got.Working {
			t.Fatalf("while reading: %d", code)
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("the job never finished")
}

// A reading nobody comes back for waits under Read later, and a phone that returns is told so.
func TestAbandonedJobGoesToReadLater(t *testing.T) {
	c, srv := setup(t)
	useAI(srv.Store, slowAI(t, 200*time.Millisecond).URL)
	old := jobGone
	jobGone = 50 * time.Millisecond
	t.Cleanup(func() { jobGone = old })
	id := startJob(t, c, "/api/import/photo")
	for i := 0; i < 50; i++ {
		var got struct {
			Items []struct{ Status, Title string }
		}
		c.do("GET", "/api/later", nil, &got)
		if len(got.Items) == 1 && got.Items[0].Status == "ready" {
			var back struct {
				KeptLater bool `json:"kept_later"`
			}
			if code := c.do("GET", "/api/jobs/"+id, nil, &back); code != http.StatusGone || !back.KeptLater {
				t.Fatalf("returning phone: %d %+v", code, back)
			}
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("the reading was lost")
}

// Read the card again works as a job too, and keeps nothing.
func TestReadAgainAsJob(t *testing.T) {
	c, srv := setup(t)
	useAI(srv.Store, slowAI(t, 50*time.Millisecond).URL)
	id := startJob(t, c, "/api/import/photo/again")
	for i := 0; i < 50; i++ {
		if code := c.do("GET", "/api/jobs/"+id, nil, nil); code == http.StatusOK {
			return
		} else if code != http.StatusAccepted {
			t.Fatalf("read again: %d", code)
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("never finished")
}

// A crash while reading answers the page that is waiting; it never takes the server down.
func TestBackgroundCrashIsAnswered(t *testing.T) {
	c, srv := setup(t)
	ts := httptest.NewServer(srv.Auth.RequireUser(srv.inBackground(func(http.ResponseWriter, *http.Request) { panic("boom") }, nil)))
	defer ts.Close()
	req, _ := http.NewRequest("POST", ts.URL, strings.NewReader("{}"))
	req.Header.Set("X-RecipeBank-Job", "1")
	res, err := c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var job struct{ Job string }
	_ = json.NewDecoder(res.Body).Decode(&job)
	res.Body.Close()
	for i := 0; i < 100; i++ {
		if code := c.do("GET", "/api/jobs/"+job.Job, nil, nil); code != http.StatusAccepted {
			if code != http.StatusInternalServerError {
				t.Fatalf("answer: %d", code)
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("still \"reading\" after a crash")
}
