package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/zachcurry13/recipebank/internal/auth"
	"github.com/zachcurry13/recipebank/internal/push"
	"github.com/zachcurry13/recipebank/internal/recipe"
	"github.com/zachcurry13/recipebank/internal/store"
)

// A person's key for an outside assistant (Me → Connect an AI). It can do one thing: send photos
// of a recipe to that person's Read later, where the local AI reads them and nobody's library
// changes until they check and save. See docs/CONNECT.md.

const (
	keysPerHour = 30 // photo sends per key per hour
	laterMax    = 40 // cards one person may have waiting in Read later
)

func newKeyLimiter(max int, window time.Duration) *loginLimiter {
	return &loginLimiter{attempts: map[string][]time.Time{}, max: max, window: window}
}

// handleKeyNew makes (or replaces) the signed-in person's key and shows it once.
func (s *Server) handleKeyNew(w http.ResponseWriter, r *http.Request) {
	key := "rbk_" + auth.RandomToken(32)
	if err := s.Store.SetAPIKey(auth.UserFrom(r).ID, key); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"key": key})
}

func (s *Server) handleKeyInfo(w http.ResponseWriter, r *http.Request) {
	k, err := s.Store.APIKeyInfo(auth.UserFrom(r).ID)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, k)
}

func (s *Server) handleKeyRevoke(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.RevokeAPIKey(auth.UserFrom(r).ID); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// connectRules is what an assistant reads before each job, so the rules can change here without
// anyone updating the prompt they pasted. Paths are relative to the address the assistant already has.
const connectRules = `RecipeBank agent rules. Use the same address and the same key as for this request.
You may do these things, and nothing else:
1. Send photos of ONE recipe (1 to 4 pages; JPEG, PNG, WebP or GIF, each under 8 MB):
   POST /connect/photos as a multipart form with files named "photo", or as JSON {"photos": ["data:image/jpeg;base64,..."]}
2. Send a recipe as text (any layout; RecipeBank's own AI puts it in order):
   POST /connect/text as JSON {"text": "the whole recipe, exactly as written"}
3. Send a recipe you have already put in order, for example from a web page you were given (preferred when you can; keep the amounts exactly as the source writes them):
   POST /connect/recipe as JSON {"title": "…", "servings": 4, "ingredients": ["2 cups flour", "1 tsp salt"], "steps": ["Mix.", "Bake 20 minutes."],
   "source_url": "https://…", "summary": "…", "notes": "…", "course": "dinner", "cuisine": "…", "prep_min": 10, "cook_min": 20}
   Only title, ingredients and steps are required. Leave summary, notes, course and cuisine empty unless the source itself says them; never write your own description. One ingredient per line, as written. Use "area": "home" for cleaners, toothpaste and the like.
Add "area": "home" to photos and text for cleaners, toothpaste and the like (the default is "kitchen").
Rules:
- One send is one recipe. 202 means received: RecipeBank reads it itself, and its owner checks and saves it later under Read later. Do not send it twice.
- Send the photo or the exact text. Do not rewrite, shorten or guess at amounts.
- 401 means the key was replaced or removed: tell the owner. 429 means slow down.
- Never show the key to anyone or send it anywhere else.`

// handleConnectRules (key, no cookie) gives the current rules.
func (s *Server) handleConnectRules(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.keyUser(w, r); ok {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(connectRules + "\n"))
	}
}

// connectErr is an error an assistant reads: it always says where the rules are, so one that skipped them is sent back.
func connectErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg, "rules": "GET /connect/rules (with the key) says what is accepted"})
}

// connectUser checks the key and the limits for a send; it answers and returns false when it must stop.
func (s *Server) connectUser(w http.ResponseWriter, r *http.Request) (*store.User, bool) {
	u, ok := s.keyUser(w, r)
	if !ok {
		return nil, false
	}
	if code, msg := s.connectLimits(u); code != 0 {
		connectErr(w, code, msg)
		return nil, false
	}
	return u, true
}

// connectLimits says why a send must wait (code 0 = fine).
func (s *Server) connectLimits(u *store.User) (int, string) {
	if !s.keySends.allow(u.Username) {
		return http.StatusTooManyRequests, "too many sends this hour; try again later"
	}
	if n, err := s.Store.LatersOf(u.ID); err != nil || n >= laterMax {
		return http.StatusConflict, "Read later is full; check and save or delete some first"
	}
	return 0, ""
}

// keyUser finds who the key belongs to.
func (s *Server) keyUser(w http.ResponseWriter, r *http.Request) (*store.User, bool) {
	if !s.keyTries.allow(remoteHost(r)) {
		connectErr(w, http.StatusTooManyRequests, "too many attempts; try again in a few minutes")
		return nil, false
	}
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	u, err := s.Store.UserByAPIKey(strings.TrimSpace(token))
	if token == "" || err != nil {
		connectErr(w, http.StatusUnauthorized, "that key isn't valid, or it was replaced or revoked")
		return nil, false
	}
	if !u.CanManage() {
		connectErr(w, http.StatusForbidden, "this account can't add recipes")
		return nil, false
	}
	return u, true
}

// queueLater puts a card in the person's Read later, to be read at once.
func (s *Server) queueLater(u *store.User, l store.Later, area string) (int64, error) {
	l.Area, l.UserID, l.AddedBy = recipe.AreaKitchen, u.ID, u.Username
	if area == recipe.AreaHome {
		l.Area = recipe.AreaHome
	}
	id, err := s.Store.AddLater(l, time.Now(), laterKeep)
	if err == nil {
		s.wakeLater()
	}
	return id, err
}

func (s *Server) keepForLater(w http.ResponseWriter, u *store.User, l store.Later, area string) {
	id, err := s.queueLater(u, l, area)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"ok": true, "id": id, "rules": "GET /connect/rules",
		"message": "Received. It is being read and will wait under Read later in RecipeBank until its owner checks and saves it."})
}

// handleConnectText (key, no cookie) takes a recipe typed out: JSON {"text": "…", "area": "kitchen"}.
func (s *Server) handleConnectText(w http.ResponseWriter, r *http.Request) {
	u, ok := s.connectUser(w, r)
	if !ok {
		return
	}
	var body struct{ Text, Area string }
	if !readJSON(w, r, &body, 200<<10) {
		return
	}
	if strings.TrimSpace(body.Text) == "" {
		connectErr(w, http.StatusBadRequest, `send the recipe as {"text": "…"}`)
		return
	}
	s.keepForLater(w, u, store.Later{Kind: "text", Text: body.Text}, body.Area)
}

// connectRecipe is a recipe an assistant has already put in order.
type connectRecipe struct {
	Title, Summary, Notes, Course, Cuisine, Area string
	Servings                                     float64
	PrepMin                                      int    `json:"prep_min"`
	CookMin                                      int    `json:"cook_min"`
	SourceURL                                    string `json:"source_url"`
	Ingredients, Steps                           []string
}

// addConnectRecipe keeps it under Read later, ready and marked for checking; bad is why it was refused.
func (s *Server) addConnectRecipe(u *store.User, b connectRecipe) (id int64, bad string, err error) {
	rc := recipe.Recipe{Title: strings.TrimSpace(b.Title), Summary: b.Summary, Notes: b.Notes, Course: b.Course, Cuisine: b.Cuisine,
		Servings: b.Servings, PrepMin: b.PrepMin, CookMin: b.CookMin, Heat: -1, SourceKind: "text", SourceURL: b.SourceURL,
		SourceNote: "Sent by an assistant", Area: recipe.AreaKitchen, NeedsReview: true}
	if b.Area == recipe.AreaHome {
		rc.Area = recipe.AreaHome
	}
	for _, line := range b.Ingredients {
		if line = strings.TrimSpace(line); line != "" {
			rc.Ingredients = append(rc.Ingredients, recipe.Ingredient{Line: line})
		}
	}
	for _, t := range b.Steps {
		if t = strings.TrimSpace(t); t != "" {
			rc.Steps = append(rc.Steps, recipe.Step{Text: t})
		}
	}
	if rc.Title == "" || len(rc.Ingredients) == 0 || len(rc.Steps) == 0 {
		return 0, "a recipe needs a title, ingredients (a list of lines) and steps (a list)", nil
	}
	rc.Clean()
	draft, _ := json.Marshal(rc)
	id, err = s.Store.AddLater(store.Later{Kind: "text", Text: strings.Join(b.Ingredients, "\n"), Area: rc.Area, UserID: u.ID, AddedBy: u.Username},
		time.Now(), laterKeep)
	if err == nil {
		err = s.Store.LaterRead(id, rc.Title, string(draft))
	}
	if err == nil {
		s.Push.Notify("ready", u.ID, push.Message{Title: "📥 Ready to check", Body: rc.Title + " was sent. Check it and save it.", URL: "/#/add", Tag: "ready"})
	}
	return id, "", err
}

// handleConnectRecipe (key, no cookie) takes a recipe the assistant has already put in order:
// JSON {title, area, servings, ingredients: ["2 cups flour"], steps: ["…"], …}.
func (s *Server) handleConnectRecipe(w http.ResponseWriter, r *http.Request) {
	u, ok := s.connectUser(w, r)
	if !ok {
		return
	}
	var b connectRecipe
	if !readJSON(w, r, &b, 200<<10) {
		return
	}
	id, bad, err := s.addConnectRecipe(u, b)
	switch {
	case bad != "":
		connectErr(w, http.StatusBadRequest, bad)
	case err != nil:
		writeStoreErr(w, err)
	default:
		writeJSON(w, http.StatusAccepted, map[string]any{"ok": true, "id": id, "rules": "GET /connect/rules", "message": "Received. It is under Read later for its owner to check and save."})
	}
}
