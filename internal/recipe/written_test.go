package recipe

import (
	"encoding/json"
	"testing"
)

// The layout RecipeBank asks an assistant for, plain and as Markdown, is read without the AI.
func TestFromTextAssistantLayout(t *testing.T) {
	for name, text := range map[string]string{
		"plain":    "Title: Onion dip\nServes: 6\nIngredients:\n- 3/4 c. sour cream\n- [unclear] c. mayonnaise\n- 1 #10 can beans\nSteps:\n1. Mix well.\n2. Note: keep it cold.\n3. Chill 1 hour.\nNotes: Better the next day.\nKeeps 3 days.",
		"markdown": "# **Title:** Onion dip\n**Serves:** 6 people\n\n## Ingredients\n* 3/4 c. sour cream\n* [?] c. mayonnaise\n* 1 #10 can beans\n\n**Steps:**\n1. Mix well.\n2. Note: keep it cold.\n3. Chill 1 hour.\n\n**Notes:** Better the next day.\nKeeps 3 days.",
	} {
		r, ok := FromText(text)
		if !ok || r.Title != "Onion dip" || r.Servings != 6 || r.Summary != "" {
			t.Errorf("%s: ok %v title %q servings %v summary %q", name, ok, r.Title, r.Servings, r.Summary)
		}
		if len(r.Ingredients) != 3 || r.Ingredients[0].Unsure || !r.Ingredients[1].Unsure || r.Ingredients[1].Line != "c. mayonnaise" || !r.NeedsReview {
			t.Errorf("%s: ingredients %+v", name, r.Ingredients)
		}
		if len(r.Steps) != 3 || r.Notes != "Better the next day.\nKeeps 3 days." {
			t.Errorf("%s: steps %+v notes %q", name, r.Steps, r.Notes)
		}
	}
	if r, _ := FromText("Shared from an app\nTitle: Soup\nIngredients\n1 leek\nSteps\nBoil."); r.Title != "Soup" {
		t.Errorf("the labeled title lost: %q", r.Title)
	}
	if r, _ := FromText("Soup\nServes 4 to 6\nIngredients\n#10 can beans\nMethod\nHeat."); r.Servings != 4 || r.Ingredients[0].Line != "#10 can beans" {
		t.Errorf("a can size was read as an amount: %+v", r)
	}
}

// An amount nobody could read is flagged, however the line reached the recipe.
func TestCleanFlagsUnclearLines(t *testing.T) {
	for _, mark := range []string{"[?]", "[unclear]", "[Illegible]"} {
		r := Recipe{Title: "Dip", Ingredients: []Ingredient{{Line: "1/2 " + mark + " tsp salt"}, {Line: "1 egg"}}, Steps: []Step{{Text: "Bake " + mark + " minutes."}}}
		r.Clean()
		in := r.Ingredients[0]
		if !in.Unsure || in.Line != "1/2 tsp salt" || in.Food != "salt" || in.Unit != "tsp" || !r.NeedsReview || !r.Steps[0].Unsure || r.Ingredients[1].Unsure {
			t.Errorf("%s: %+v %+v review %v", mark, r.Ingredients, r.Steps, r.NeedsReview)
		}
	}
	// A line nobody could read at all stays, or an ingredient would be missing unnoticed.
	whole := Recipe{Title: "Dip", Ingredients: []Ingredient{{Line: "[?]"}}, Steps: []Step{{Text: " [unclear] "}}}
	whole.Clean()
	whole.Clean() // saved again
	if len(whole.Ingredients) != 1 || whole.Ingredients[0].Line != "[?]" || !whole.Ingredients[0].Unsure || len(whole.Steps) != 1 || !whole.Steps[0].Unsure {
		t.Errorf("an unreadable line was dropped: %+v %+v", whole.Ingredients, whole.Steps)
	}
	if card, _ := FromText("Dip\nIngredients\n- 1 cup sour cream\n- [?]\nSteps\n1. Mix.\n2. [?]"); len(card.Ingredients) != 2 || !card.Ingredients[1].Unsure || len(card.Steps) != 2 {
		t.Errorf("an unreadable line on a card was dropped: %+v %+v", card.Ingredients, card.Steps)
	}
	r := Recipe{Servings: -3, PrepMin: -10, CookMin: 20}
	if r.Clean(); r.Servings != 0 || r.PrepMin != 0 || r.TotalMin != 20 {
		t.Errorf("below zero: %v %v %v", r.Servings, r.PrepMin, r.TotalMin)
	}
}

func TestNum(t *testing.T) {
	for in, want := range map[string]float64{`15`: 15, `15.0`: 15, `"15"`: 15, `"4-6 servings"`: 4, `"about an hour"`: 0, `"1 hour"`: 0, `null`: 0, `""`: 0, `"25 min"`: 25, `"$3.99"`: 3.99} {
		var v struct{ N Num }
		if err := json.Unmarshal([]byte(`{"N":`+in+`}`), &v); err != nil || float64(v.N) != want {
			t.Errorf("%s: %v %v, want %v", in, v.N, err, want)
		}
	}
	var v struct{ N Num }
	if json.Unmarshal([]byte(`{"N":[4]}`), &v) == nil {
		t.Error("a list was taken for a number")
	}
}

func TestWebAddress(t *testing.T) {
	for in, want := range map[string]string{" https://example.com/a ": "https://example.com/a", "HTTP://example.com": "HTTP://example.com",
		"javascript:alert(1)": "", "data:text/html,x": "", "Grandma": ""} {
		if got := WebAddress(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}
