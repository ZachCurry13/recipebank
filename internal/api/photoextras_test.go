package api

import "testing"

func TestSplitExtras(t *testing.T) {
	in := "Chicken\nIngredients:\n1/2 c honey\nWeb address: https://a.example/chicken/.\nPage: 1 of 2"
	out, x := splitExtras(in)
	if x.URL != "https://a.example/chicken/" || x.Page != 1 || x.Of != 2 {
		t.Fatalf("got %+v", x)
	}
	if out != "Chicken\nIngredients:\n1/2 c honey" {
		t.Fatalf("text left: %q", out)
	}
	if _, x := splitExtras("Cake\n1 egg"); x.URL != "" || x.Of != 0 {
		t.Fatalf("nothing printed, got %+v", x)
	}
}

func TestSameTitle(t *testing.T) {
	for a, b := range map[string]string{
		"Chinese Chicken with Garlic Sauce": "Chinese Chicken with Garlic Sauce",
		"Chinese Chicken Garlic Sauce":      "Easy Chinese Chicken with Garlic Sauce (30 min)",
	} {
		if !sameTitle(a, b) {
			t.Errorf("%q should match %q", a, b)
		}
	}
	if sameTitle("Pound Cake", "Chinese Chicken") || sameTitle("", "x") {
		t.Error("different titles matched")
	}
}
