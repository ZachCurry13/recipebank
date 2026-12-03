package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A phone that goes away while a photo is read (screen off, lost signal) doesn't lose the reading:
// the server finishes it and keeps it under Read later, ready to check.
func TestPhotoReadingSurvivesPhoneLeaving(t *testing.T) {
	c, srv := setup(t)
	var sides []int
	fast := fakeVisionAI(t, 4000, &sides)
	defer fast.Close()
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		fast.Config.Handler.ServeHTTP(w, r)
	}))
	defer slow.Close()
	useAI(srv.Store, slow.URL)

	req := photoBody(800, 600)
	req["area"] = "home"
	buf, _ := json.Marshal(req)
	r, _ := http.NewRequest("POST", c.base+"/api/import/photo", bytes.NewReader(buf))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-RecipeBank", "1")
	phone := &http.Client{Jar: c.http.Jar, Timeout: 150 * time.Millisecond} // gives up before the AI answers
	if resp, err := phone.Do(r); err == nil {
		resp.Body.Close()
		t.Fatal("the phone should have given up first")
	}

	for i := 0; i < 50; i++ {
		var got struct {
			Items []struct{ Status, Title, Area string }
		}
		c.do("GET", "/api/later", nil, &got)
		items := got.Items
		if len(items) == 1 && items[0].Status == "ready" {
			if items[0].Title != "Grandma's Biscuits" || items[0].Area != "home" {
				t.Fatalf("kept: %+v", items[0])
			}
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	var raw any
	c.do("GET", "/api/later", nil, &raw)
	t.Fatalf("the reading was lost when the phone went away: %v", raw)
}
