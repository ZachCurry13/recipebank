package llm

import "testing"

// Models write numbers as 4, 4.0 or "4": none of those may lose the whole reading.
func TestParseRecipeNumbers(t *testing.T) {
	r, err := ParseRecipe(`{"title":"Soup","servings":"4","prep_min":15.0,"cook_min":"25 min","total_min":null,"heat":"2",
		"ingredients":[{"line":"1 [?] cup rice"},{"line":"2 cups water"}],"steps":[{"text":"Boil."}]}`)
	if err != nil {
		t.Fatal(err)
	}
	if r.Servings != 4 || r.PrepMin != 15 || r.CookMin != 25 || r.TotalMin != 40 || r.Heat != 2 {
		t.Errorf("numbers: %+v", r)
	}
	if !r.NeedsReview || !r.Ingredients[0].Unsure || r.Ingredients[0].Line != "1 cup rice" || r.Ingredients[1].Unsure {
		t.Errorf("a mark the model left in a line wasn't flagged: %+v", r.Ingredients)
	}
}

func TestParseReceiptNumbers(t *testing.T) {
	items, err := ParseReceipt(`{"items":[{"name":"whole milk","qty":"2","price":"$3.99"}]}`)
	if err != nil || len(items) != 1 || items[0].Qty != 2 || items[0].Price != 3.99 {
		t.Fatalf("%+v %v", items, err)
	}
}
