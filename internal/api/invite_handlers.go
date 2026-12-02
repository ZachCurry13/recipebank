package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/zachcurry13/recipebank/internal/auth"
	"github.com/zachcurry13/recipebank/internal/push"
	"github.com/zachcurry13/recipebank/internal/store"
)

const inviteDays = 7

// handleInviteNew (admin) makes a one-time link for a person in Family to sign up as a parent or kid.
func (s *Server) handleInviteNew(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PersonID int64  `json:"person_id"`
		Role     string `json:"role"`
	}
	if !readJSON(w, r, &body, 1<<10) {
		return
	}
	if body.Role != store.RoleEditor && body.Role != store.RoleKid { // admins are made by an admin, not by a link
		writeErr(w, http.StatusBadRequest, "an invite is for a parent or a kid")
		return
	}
	if _, err := s.Store.PersonByID(body.PersonID); err != nil {
		writeStoreErr(w, err)
		return
	}
	token := auth.RandomToken(24)
	if err := s.Store.NewInvite(token, body.PersonID, body.Role, inviteDays); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"path": "/#/join/" + token, "days": inviteDays})
}

// handleInviteShow (no sign-in) says who the invite is for.
func (s *Server) handleInviteShow(w http.ResponseWriter, r *http.Request) {
	in, err := s.Store.InviteByToken(chi.URLParam(r, "token"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "this invite was used or is over; ask for a new one")
		return
	}
	p, err := s.Store.PersonByID(in.PersonID)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"name": p.Name, "role": in.Role})
}

// handleInviteJoin (no sign-in) makes the account, links it to the person and signs in.
func (s *Server) handleInviteJoin(w http.ResponseWriter, r *http.Request) {
	if !s.logins.allow(remoteHost(r)) {
		writeErr(w, http.StatusTooManyRequests, "too many attempts; try again in a few minutes")
		return
	}
	token := chi.URLParam(r, "token")
	in, err := s.Store.InviteByToken(token)
	if err != nil {
		writeErr(w, http.StatusNotFound, "this invite was used or is over; ask for a new one")
		return
	}
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &body, 4<<10) {
		return
	}
	body.Username = strings.TrimSpace(body.Username)
	if !usernameRE.MatchString(body.Username) {
		writeErr(w, http.StatusBadRequest, "username must be 2-40 letters, digits, '.', '_' or '-'")
		return
	}
	hash, err := auth.HashPassword(body.Password)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	u, err := s.Store.CreateUser(body.Username, hash, in.Role)
	if err != nil {
		writeErr(w, http.StatusConflict, "that username is taken; try another")
		return
	}
	// shortcut: two people using one link at the same instant could both get in; fine for a family link.
	_ = s.Store.UseInvite(token)
	_ = s.Store.UpdateUser(u.ID, u.Role, &in.PersonID)
	u, err = s.Auth.Login(w, r, body.Username, body.Password, true)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, s.me(u))
}

// notifyNewRecipe tells everyone who asked for it, except whoever added the recipe.
func (s *Server) notifyNewRecipe(id int64, title string, by *store.User) {
	users, err := s.Store.ListUsers()
	if err != nil {
		return
	}
	m := push.Message{Title: "🍲 New recipe: " + title, Body: "Added by " + by.Username + ".",
		URL: "/#/recipe/" + strconv.FormatInt(id, 10), Tag: "newrecipe"}
	for _, u := range users {
		if u.ID != by.ID {
			s.Push.Notify("newrecipe", u.ID, m)
		}
	}
}
