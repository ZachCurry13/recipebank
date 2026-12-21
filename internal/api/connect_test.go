package api

import (
	"bytes"
	"encoding/base64"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// png is the smallest valid PNG, enough for the photo check.
var png, _ = base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==")

func sendKey(t *testing.T, base, key, ctype string, body []byte) int {
	t.Helper()
	return sendTo(t, base, "/connect/photos", key, ctype, body)
}

func sendTo(t *testing.T, base, path, key, ctype string, body []byte) int {
	t.Helper()
	req, _ := http.NewRequest("POST", base+path, bytes.NewReader(body))
	req.Header.Set("Content-Type", ctype)
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	res, err := http.DefaultClient.Do(req) // no cookie, and no X-RecipeBank header: the key is the sign-in
	if err != nil {
		t.Fatal(err)
	}
	out, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode >= 400 {
		t.Logf("%d: %s", res.StatusCode, out)
	}
	return res.StatusCode
}

// A key can only add recipes to Read later; a replaced or revoked key stops working.
func TestConnectKey(t *testing.T) {
	c, _ := setup(t)
	var k struct{ Key string }
	if code := c.do("POST", "/api/apikey", nil, &k); code != 201 || !strings.HasPrefix(k.Key, "rbk_") {
		t.Fatalf("make key: %d %q", code, k.Key)
	}
	var info struct{ Has bool }
	if c.do("GET", "/api/apikey", nil, &info); !info.Has {
		t.Fatal("the key isn't listed")
	}
	js := []byte(`{"photos":["data:image/png;base64,` + base64.StdEncoding.EncodeToString(png) + `"]}`)
	if code := sendKey(t, c.base, "", "application/json", js); code != 401 {
		t.Fatalf("no key: %d", code)
	}
	if code := sendKey(t, c.base, "rbk_wrong", "application/json", js); code != 401 {
		t.Fatalf("wrong key: %d", code)
	}
	if code := sendKey(t, c.base, k.Key, "application/json", []byte(`{"photos":["data:text/plain;base64,aGk="]}`)); code != 400 {
		t.Fatalf("not a photo: %d", code)
	}
	if code := sendKey(t, c.base, k.Key, "application/json", js); code != 202 {
		t.Fatalf("send: %d", code)
	}
	if code := sendTo(t, c.base, "/connect/text", k.Key, "application/json", []byte(`{"text":"  "}`)); code != 400 {
		t.Fatalf("empty text: %d", code)
	}
	req0, _ := http.NewRequest("POST", c.base+"/connect/text", strings.NewReader(`{"text":"Toast\n2 slices bread\nToast it."}`))
	req0.Header.Set("Authorization", "Bearer "+k.Key)
	if res, _ := http.DefaultClient.Do(req0); res.StatusCode != 202 {
		t.Fatalf("text send: %d", res.StatusCode)
	}
	if code := sendTo(t, c.base, "/connect/recipe", k.Key, "application/json", []byte(`{"title":"Dip","ingredients":["1 cup sour cream"]}`)); code != 400 {
		t.Fatalf("a recipe without steps: %d", code)
	}
	good := `{"title":"Onion dip","servings":6,"ingredients":["3/4 cup sour cream","1 tbsp fresh or 1 tsp. dried parsley"],"steps":["Mix well."]}`
	if code := sendTo(t, c.base, "/connect/recipe", k.Key, "application/json", []byte(good)); code != 202 {
		t.Fatalf("a recipe in order: %d", code)
	}
	var form bytes.Buffer
	mw := newMultipart(&form, png)
	if code := sendKey(t, c.base, k.Key, mw, form.Bytes()); code != 202 {
		t.Fatalf("multipart send: %d", code)
	}
	var later struct {
		Items []struct {
			ID           int64
			Kind, Status string
		}
	}
	c.do("GET", "/api/later", nil, &later)
	if len(later.Items) != 4 || later.Items[1].Kind != "text" {
		t.Fatalf("Read later: %+v", later.Items)
	}
	for key, want := range map[string]int{k.Key: 200, "": 401} {
		rq, _ := http.NewRequest("GET", c.base+"/connect/rules", nil)
		if key != "" {
			rq.Header.Set("Authorization", "Bearer "+key)
		}
		if res, _ := http.DefaultClient.Do(rq); res.StatusCode != want {
			t.Fatalf("rules with key %q: %d", key, res.StatusCode)
		}
	}
	var ready struct{ ID int64 }
	c.do("GET", "/api/later", nil, &later)
	for _, it := range later.Items {
		if it.Status == "ready" {
			ready.ID = it.ID
		}
	}
	var draft struct {
		Recipe struct {
			Title       string
			NeedsReview bool `json:"needs_review"`
			Ingredients []struct{ Unit, Food string }
		}
	}
	if code := c.do("GET", "/api/later/"+strconv.FormatInt(ready.ID, 10), nil, &draft); code != 200 || draft.Recipe.Title != "Onion dip" ||
		!draft.Recipe.NeedsReview || draft.Recipe.Ingredients[0].Unit != "cup" {
		t.Fatalf("the draft: %d %+v", code, draft)
	}
	// A key opens nothing else.
	req, _ := http.NewRequest("GET", c.base+"/api/recipes", nil)
	req.Header.Set("Authorization", "Bearer "+k.Key)
	if res, _ := http.DefaultClient.Do(req); res.StatusCode != 401 {
		t.Fatalf("a key read the library: %d", res.StatusCode)
	}
	var k2 struct{ Key string }
	c.do("POST", "/api/apikey", nil, &k2)
	if code := sendKey(t, c.base, k.Key, "application/json", js); code != 401 {
		t.Fatalf("the replaced key still works: %d", code)
	}
	c.do("DELETE", "/api/apikey", nil, nil)
	if code := sendKey(t, c.base, k2.Key, "application/json", js); code != 401 {
		t.Fatalf("the revoked key still works: %d", code)
	}
}

// Big uploads are parked in temporary files; none may stay behind.
func TestConnectPhotosLeaveNothingBehind(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	c, _ := setup(t)
	var k struct{ Key string }
	c.do("POST", "/api/apikey", nil, &k)
	var form bytes.Buffer
	w := multipart.NewWriter(&form)
	for i := 0; i < 3; i++ {
		fw, _ := w.CreateFormFile("photo", "card.png")
		fw.Write(append(append([]byte{}, png...), make([]byte, 5<<20)...))
	}
	w.Close()
	if code := sendKey(t, c.base, k.Key, w.FormDataContentType(), form.Bytes()); code != 202 {
		t.Fatalf("send: %d", code)
	}
	if left, _ := filepath.Glob(filepath.Join(tmp, "multipart-*")); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}

// newMultipart writes one "photo" file into buf and returns the Content-Type.
func newMultipart(buf *bytes.Buffer, data []byte) string {
	w := multipart.NewWriter(buf)
	fw, _ := w.CreateFormFile("photo", "card.png")
	fw.Write(data)
	w.Close()
	return w.FormDataContentType()
}
