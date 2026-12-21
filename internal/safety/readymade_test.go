package safety

import (
	"strings"
	"testing"

	"github.com/zachcurry13/recipebank/internal/recipe"
)

// uncounted are words nobody writes in the plural.
var uncounted = map[string]bool{"kewpie": true, "ponzu": true, "bouillabaisse": true, "roe": true, "fraiche": true, "leche": true}

func verdict(line, allergen, sev string) string {
	return Check(dish(line), allergic(allergen, sev)).Status
}

// Every line of the ready-made table does what it says, for one and for several.
func TestReadyMade(t *testing.T) {
	foods := 0
	for _, row := range strings.Split(readyMade, "\n") {
		cols := strings.Split(row, "|")
		if strings.TrimSpace(row) == "" {
			continue
		}
		if len(cols) != 3 {
			t.Errorf("not three columns: %q", row)
			continue
		}
		for _, name := range strings.Split(cols[0], ",") {
			name = strings.TrimSpace(name)
			foods++
			for _, line := range []string{"1 cup " + name, "2 " + name + "s"} {
				if uncounted[name] || strings.HasSuffix(name, "ch") || strings.HasSuffix(name, "sh") || strings.HasSuffix(name, "s") {
					line = "1 cup " + name // its plural isn't just an s
				}
				for _, key := range strings.Fields(cols[1]) {
					if _, ok := AllergenByKey(key); !ok {
						t.Fatalf("unknown allergen %q in %q", key, row)
					}
					if got := verdict(line, key, Allergic); got != No {
						t.Errorf("%q has %s, but the answer is %s", line, key, got)
					}
				}
				for _, key := range strings.Fields(cols[2]) {
					if _, ok := AllergenByKey(key); !ok {
						t.Fatalf("unknown allergen %q in %q", key, row)
					}
					if got := verdict(line, key, Allergic); got == OK {
						t.Errorf("%q may have %s, but the answer is ok", line, key)
					}
				}
			}
		}
	}
	if foods < 200 {
		t.Errorf("only %d foods were read from the table", foods)
	}
}

// Real lines that used to come out as OK.
func TestFoodsThatWereMissed(t *testing.T) {
	for _, c := range [][2]string{{"2 cups crushed cookies", "wheat"}, {"12 brownies", "wheat"}, {"3 quiches", "egg"}, {"2 pkgs. frozen raviolis", "wheat"},
		{"1 cup half & half", "milk"}, {"1/2 c. half-n-half", "milk"}, {"1 lb lump crabmeat", "shellfish"}, {"8 oz angel hair", "wheat"},
		{"4 slices Swiss", "milk"}, {"8 Reese's cups, chopped", "peanut"}, {"2 tbsp Bragg liquid aminos", "soy"}, {"1 tube crescent rolls", "wheat"}} {
		if got := verdict(c[0], c[1], Allergic); got != No {
			t.Errorf("%q for a %s allergy: %s", c[0], c[1], got)
		}
	}
	for _, c := range [][2]string{{"1 cup canned clams", "shellfish"}, {"4 slices bread", "milk"}, {"4 slices bread", "sesame"}, {"1 lb frozen meatballs", "milk"}} {
		if got := verdict(c[0], c[1], Allergic); got != Unsure {
			t.Errorf("%q for a %s allergy: %s, want a label check", c[0], c[1], got)
		}
	}
}

// "Gluten-free all-purpose flour" isn't wheat, but its label still has to be checked; what stands beside it counts as usual.
func TestMadeWithout(t *testing.T) {
	for _, c := range []struct{ line, allergen, want string }{
		{"1 cup gluten-free all-purpose flour", "wheat", Unsure}, {"1 cup gluten free 1-to-1 baking flour", "gluten", Unsure},
		{"8 gluten-free cookies", "wheat", Unsure}, {"1 gluten-free pizza crust", "wheat", Unsure}, {"4 vegan brownies", "egg", Unsure},
		{"2 cups flour (gluten-free)", "wheat", Unsure}, {"2 tbsp soy sauce, gluten free", "wheat", Unsure}, {"1 cup yogurt (dairy-free)", "milk", Unsure},
		{"1 cup dairy-free chocolate chips", "milk", Unsure}, {"1 cup egg-free mayo", "egg", Unsure},
		{"1 cup gluten-free or plain flour", "wheat", No}, {"gluten-free pasta with soy sauce", "wheat", No}, {"1 cup vegan broth and butter", "milk", No},
	} {
		for _, sev := range []string{Allergic, Severe} {
			if got := verdict(c.line, c.allergen, sev); got != c.want {
				t.Errorf("%q, %s %s: %s, want %s", c.line, c.allergen, sev, got, c.want)
			}
		}
	}
}

// Foods that only share a word with one that has the allergen stay OK.
func TestPlainFoodsStayOK(t *testing.T) {
	for _, c := range [][2]string{{"1 bunch Swiss chard", "milk"}, {"3 cups bread flour", "milk"}, {"2 cups cake flour", "egg"}, {"8 oz oyster mushrooms", "shellfish"},
		{"1 cup buckwheat flour", "wheat"}, {"8 oz rice vermicelli", "wheat"}, {"12 cupcake liners", "wheat"}, {"2 zucchinis", "wheat"}, {"3 kiwis", "milk"},
		{"1 butternut squash", "treenut"}, {"1 lb ground beef", "egg"}, {"2 lbs potatoes", "milk"},
		{"1 lb medium shell-on chicken feet", "wheat"}, {"1 lb romano beans", "milk"}, {"1 bag angel hair slaw", "wheat"}, {"2 rice cakes", "milk"},
		{"1 cup paella rice", "shellfish"}, {"1 lb scalloped potatoes", "shellfish"}} {
		if got := verdict(c[0], c[1], Allergic); got != OK {
			t.Errorf("%q for a %s allergy: %s, want ok", c[0], c[1], got)
		}
	}
	for _, line := range []string{"2 zucchinis", "3 kiwis", "2 red chilis"} { // plurals strict mode didn't know
		if got := verdict(line, "milk", Severe); got != OK {
			t.Errorf("%q, strict: %s", line, got)
		}
	}
}

// Every word on the lists is recognized in the plural too.
func TestPluralsAreRead(t *testing.T) {
	for _, a := range Allergens {
		for _, list := range a.terms.byFirst {
			for _, p := range list {
				last := p[len(p)-1]
				if len(last) < 3 || strings.HasSuffix(last, "s") || strings.HasSuffix(last, "u") || uncounted[last] {
					continue
				}
				many := last + "s"
				if n := len(last); n > 2 && last[n-1] == 'y' && !strings.ContainsRune("aeiou", rune(last[n-2])) {
					many = last[:n-1] + "ies"
				} else if strings.HasSuffix(last, "ch") || strings.HasSuffix(last, "sh") || strings.HasSuffix(last, "x") {
					many = last + "es"
				}
				if w := words(many); len(w) != 1 || w[0] != last {
					t.Errorf("%s: %q is read as %q, not %q", a.Key, many, w, last)
				}
			}
		}
	}
}

// What an outside assistant read is "not sure" for a real allergy until someone checked it, and says why.
func TestAssistantReadIsNotSure(t *testing.T) {
	r := dish("1 lb chicken breast", "1 tsp salt")
	r.SourceKind, r.ReadBy, r.NeedsReview = "text", "an assistant", true
	v := Check(r, allergic("milk", Allergic))
	if v.Status != Unsure || !strings.Contains(v.Reasons[0].Text, "read by an assistant") {
		t.Errorf("unchecked: %+v", v)
	}
	if r.NeedsReview = false; Check(r, allergic("milk", Allergic)).Status != OK {
		t.Error("still not sure after the check")
	}
	if got := Check(&recipe.Recipe{NeedsReview: true}, allergic("milk", Avoid)).Status; got != OK {
		t.Errorf("a preference isn't an allergy: %s", got)
	}
}

// The dish's own name in the steps isn't a missing ingredient.
func TestDishNamesInSteps(t *testing.T) {
	r := dish("1 cup almond flour", "2 large eggs", "1/2 cup cocoa powder")
	r.Steps = []recipe.Step{{Text: "Bake the brownies 20 minutes."}, {Text: "Cool the scones, doughnuts and pizza crust."},
		{Text: "Scrub the crepe pan with elbow grease."}}
	if v := Check(r, allergic("wheat", Allergic)); v.Status != OK {
		t.Errorf("gluten-free brownies: %+v", v.Reasons)
	}
	r.Steps = []recipe.Step{{Text: "Stir in the crushed Oreos."}}
	if v := Check(r, allergic("wheat", Allergic)); v.Status != Unsure {
		t.Errorf("Oreos only in the steps: %s", v.Status)
	}
}
