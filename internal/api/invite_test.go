package api

import (
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
)

// An invite link makes one account, linked to the person with the chosen role, and then stops working.
func TestInvite(t *testing.T) {
	c, _ := setup(t)
	var p struct{ ID int64 }
	c.do("POST", "/api/people", map[string]any{"name": "Grandma"}, &p)
	if code := c.do("POST", "/api/admin/invites", map[string]any{"person_id": p.ID, "role": "admin"}, nil); code != 400 {
		t.Fatalf("an admin invite was allowed: %d", code)
	}
	var inv struct{ Path string }
	if code := c.do("POST", "/api/admin/invites", map[string]any{"person_id": p.ID, "role": "editor"}, &inv); code != 201 {
		t.Fatalf("invite: %d", code)
	}
	token := strings.TrimPrefix(inv.Path, "/#/join/")
	jar, _ := cookiejar.New(nil)
	guest := &client{t: t, base: c.base, http: &http.Client{Jar: jar}} // not signed in
	var who struct{ Name, Role string }
	if code := guest.do("GET", "/api/join/"+token, nil, &who); code != 200 || who.Name != "Grandma" || who.Role != "editor" {
		t.Fatalf("show: %d %+v", code, who)
	}
	if code := guest.do("POST", "/api/join/"+token, map[string]string{"username": "admin", "password": "password123"}, nil); code != 409 {
		t.Fatalf("a taken username: %d", code)
	}
	var me struct {
		Username, Role string
	}
	if code := guest.do("POST", "/api/join/"+token, map[string]string{"username": "grandma", "password": "password123"}, &me); code != 201 || me.Role != "editor" {
		t.Fatalf("join: %d %+v", code, me)
	}
	if code := guest.do("GET", "/api/recipes", nil, nil); code != 200 {
		t.Fatalf("not signed in after joining: %d", code)
	}
	var users []struct {
		Username string
		PersonID *int64 `json:"person_id"`
	}
	c.do("GET", "/api/admin/users", nil, &users)
	linked := false
	for _, u := range users {
		linked = linked || (u.Username == "grandma" && u.PersonID != nil && *u.PersonID == p.ID)
	}
	if !linked {
		t.Fatalf("account not linked to the person: %+v", users)
	}
	if code := guest.do("GET", "/api/join/"+token, nil, nil); code != 404 {
		t.Fatalf("used link still works: %d", code)
	}
}
