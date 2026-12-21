package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/zachcurry13/recipebank/internal/auth"
	"github.com/zachcurry13/recipebank/internal/push"
	"github.com/zachcurry13/recipebank/internal/recipe"
	"github.com/zachcurry13/recipebank/internal/store"
)

// A person's key for an outside assistant (Me → Agent connection). It can add recipes to that person's
// Read later (photos, text, or already put in order) and look whether a title is there already. Nobody's
// library changes until they check and save. mcp.go offers the same as a connector. See docs/CONNECT.md.

const (
	keysPerHour = 30 // sends per person per hour
	laterMax    = 40 // cards one person may have waiting in Read later

	assistant       = "an assistant"       // read_by of what an outside assistant read
	assistantSource = `{"assistant":true}` // source of its cards, for the Read later list
)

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
	writeJSON(w, http.StatusOK, map[string]any{"has": k.Has, "created": k.Created, "last_used": k.LastUsed,
		"old_connector": k.Connector > 0 && k.Connector < connectorVersion})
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
- Send the photo or the exact text. Do not rewrite, shorten or guess at amounts; write [?] right after anything you can't read.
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

// connectLimits says why a send must wait ("" = fine).
func (s *Server) connectLimits(u *store.User) (int, string) {
	if !s.keySends.allow(u.Username) {
		return http.StatusTooManyRequests, "too many sends this hour; try again later"
	}
	if n, err := s.Store.LatersOf(u.ID); err != nil || n >= laterMax {
		return http.StatusConflict, "Read later is full; check and save or delete some first"
	}
	return 0, ""
}

// keyOwner finds who a key belongs to, or says why not. Only wrong keys count against an address: a stranger
// trying keys mustn't shut out the family's assistants, who can all come from one address (a tunnel's).
func (s *Server) keyOwner(r *http.Request, key string) (*store.User, int, string) {
	u, err := s.Store.UserByAPIKey(key)
	switch {
	case err == nil && !u.CanManage():
		return nil, http.StatusForbidden, "this account can't add recipes"
	case err == nil && !s.keyUses.allow(u.Username):
		return nil, http.StatusTooManyRequests, "too many requests; try again in a few minutes"
	case err == nil:
		return u, 0, ""
	case !errors.Is(err, store.ErrNotFound):
		return nil, http.StatusInternalServerError, "RecipeBank ran into a problem; try again later"
	case !s.keyTries.allow(remoteHost(r)):
		return nil, http.StatusTooManyRequests, "too many attempts; try again in a few minutes"
	}
	return nil, http.StatusUnauthorized, "that key isn't valid, or it was replaced or removed"
}

// keyUser is keyOwner for the /connect routes, where the key is in a header; it answers when there's no owner.
func (s *Server) keyUser(w http.ResponseWriter, r *http.Request) (*store.User, bool) {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	u, code, msg := s.keyOwner(r, strings.TrimSpace(token))
	if u == nil {
		connectErr(w, code, msg)
	}
	return u, u != nil
}

// queueLater puts a card in the person's Read later. One with a draft is ready to check; the others are read at once.
// The same text again (an assistant that didn't see the answer, or was asked twice) is the card that's there already.
func (s *Server) queueLater(u *store.User, l store.Later, area string) (int64, error) {
	l.Area, l.UserID, l.AddedBy, l.Source = recipe.AreaKitchen, u.ID, u.Username, assistantSource
	if area == recipe.AreaHome {
		l.Area = recipe.AreaHome
	}
	if id := s.Store.SameLater(u.ID, l.Text); id > 0 {
		return id, nil
	}
	id, err := s.Store.AddLater(l, time.Now(), laterKeep)
	switch {
	case err != nil:
	case l.Draft == "":
		s.wakeLater()
	default:
		s.Push.Notify("ready", u.ID, push.Message{Title: "📥 Ready to check", Body: l.Title + " was sent. Check it and save it.", URL: "/#/add", Tag: "ready"})
	}
	return id, err
}

// connectBody reads what an assistant sent; it answers and returns nil when it can't.
func (s *Server) connectBody(w http.ResponseWriter, r *http.Request) json.RawMessage {
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 200<<10))
	if err != nil {
		connectErr(w, http.StatusRequestEntityTooLarge, "that's too long (up to 200 KB)")
		return nil
	}
	return b
}

// connectAnswer answers a send that was read.
func connectAnswer(w http.ResponseWriter, id int64, bad string, err error) {
	switch {
	case bad != "":
		connectErr(w, http.StatusBadRequest, bad)
	case err != nil:
		writeStoreErr(w, err)
	default:
		writeJSON(w, http.StatusAccepted, map[string]any{"ok": true, "id": id, "rules": "GET /connect/rules",
			"message": "Received. It waits under Read later in RecipeBank until its owner checks and saves it."})
	}
}

// badArgs says what's wrong with what an assistant sent, so it can fix it and try again.
func badArgs(err error) string {
	why := err.Error()
	if te := (*json.UnmarshalTypeError)(nil); errors.As(err, &te) {
		why = strings.ToLower(te.Field) + " can't be a " + te.Value
	}
	return "that couldn't be read: " + why + ". Ingredients and steps are lists of lines; servings, prep_min and cook_min are numbers; the rest is text"
}

// addConnectText queues a recipe typed out; bad is why it was refused.
func (s *Server) addConnectText(u *store.User, body json.RawMessage) (id int64, bad string, err error) {
	var b struct{ Text, Area string }
	if json.Unmarshal(body, &b) != nil || strings.TrimSpace(b.Text) == "" {
		return 0, `send the recipe as {"text": "…"}`, nil
	}
	id, err = s.queueLater(u, store.Later{Kind: "text", Text: b.Text}, b.Area)
	return id, "", err
}

// handleConnectText (key, no cookie) takes a recipe typed out: JSON {"text": "…", "area": "kitchen"}.
func (s *Server) handleConnectText(w http.ResponseWriter, r *http.Request) {
	if u, ok := s.connectUser(w, r); ok {
		if b := s.connectBody(w, r); b != nil {
			id, bad, err := s.addConnectText(u, b)
			connectAnswer(w, id, bad, err)
		}
	}
}

// connectRecipe is a recipe an assistant has already put in order.
type connectRecipe struct {
	Title, Summary, Notes, Course, Cuisine, Area string
	Servings                                     recipe.Num
	PrepMin                                      recipe.Num `json:"prep_min"`
	CookMin                                      recipe.Num `json:"cook_min"`
	SourceURL                                    string     `json:"source_url"`
	Ingredients, Steps                           []string
}

// addConnectRecipe keeps it under Read later, ready and marked for checking; bad is why it was refused.
func (s *Server) addConnectRecipe(u *store.User, body json.RawMessage) (id int64, bad string, err error) {
	var b connectRecipe
	if err := json.Unmarshal(body, &b); err != nil {
		return 0, badArgs(err), nil
	}
	rc := recipe.Recipe{Title: strings.TrimSpace(b.Title), Summary: b.Summary, Notes: b.Notes, Course: strings.ToLower(strings.TrimSpace(b.Course)),
		Cuisine: b.Cuisine, Servings: float64(b.Servings), PrepMin: b.PrepMin.Int(), CookMin: b.CookMin.Int(), Heat: -1, SourceKind: "text",
		SourceURL: recipe.WebAddress(b.SourceURL), ReadBy: assistant, Area: b.Area, NeedsReview: true}
	for _, line := range b.Ingredients {
		rc.Ingredients = append(rc.Ingredients, recipe.Ingredient{Line: line})
	}
	for _, t := range b.Steps {
		rc.Steps = append(rc.Steps, recipe.Step{Text: t})
	}
	// As text too, in case it's ever read again.
	text := rc.Title + "\nIngredients:\n" + strings.Join(b.Ingredients, "\n") + "\nSteps:\n" + strings.Join(b.Steps, "\n")
	titled := rc.Title != ""
	rc.Clean()
	if !titled || len(rc.Ingredients) == 0 || len(rc.Steps) == 0 {
		return 0, "a recipe needs a title, ingredients (a list of lines) and steps (a list)", nil
	}
	draft, _ := json.Marshal(rc)
	id, err = s.queueLater(u, store.Later{Kind: "text", Text: text, Title: rc.Title, Draft: string(draft)}, rc.Area)
	return id, "", err
}

// handleConnectRecipe (key, no cookie) takes a recipe the assistant has already put in order:
// JSON {title, area, servings, ingredients: ["2 cups flour"], steps: ["…"], …}.
func (s *Server) handleConnectRecipe(w http.ResponseWriter, r *http.Request) {
	if u, ok := s.connectUser(w, r); ok {
		if b := s.connectBody(w, r); b != nil {
			id, bad, err := s.addConnectRecipe(u, b)
			connectAnswer(w, id, bad, err)
		}
	}
}
