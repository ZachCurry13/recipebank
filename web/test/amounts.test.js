// The amounts math the recipe pages use: scaling, US and metric, and foods weighed in grams. Run by
// `go test ./web` (or `node --test web/test/`). A wrong amount here is a wrong amount in someone's kitchen.
import test from "node:test";
import assert from "node:assert/strict";
import { parts } from "../static/js/ingredients.js";
import { gramsPerCup } from "../static/js/cupweights.js";

test("foods that only share a word with a weighed one are left alone", () => {
  for (const food of ["cubed butternut squash", "Rice Krispies", "rice noodles", "honeydew melon", "Jamaican jerk seasoning", "butter beans",
    "shredded lettuce", "shredded cabbage", "cauliflower rice", "riced cauliflower", "buttermilk", "oat milk", "rice vinegar", "Honey Nut Cheerios",
    "crushed butter crackers", "sugar-free pudding mix", "almond extract", "boiling water"]) {
    assert.equal(gramsPerCup(food), 0, food);
  }
});

test("weighed foods, however they are written", () => {
  for (const [food, g] of [["all-purpose flour", 125], ["Butter, softened", 227], ["sour cream", 230], ["strawberry jam", 320], ["white rice", 185],
    ["shredded cheddar cheese", 113], ["panko breadcrumbs", 50], ["steel-cut oats", 176], ["rolled oats", 90], ["confectioners' sugar", 120],
    ["packed brown sugar", 213], ["creamy peanut butter", 258], ["Greek yogurts", 245]]) {
    assert.equal(gramsPerCup(food), g, food);
  }
});

const line = (qty, unit, food, factor, system) => {
  const p = parts({ qty, unit, food, line: "" }, factor, system);
  return `${p.amount} ${p.name}`.trim();
};

test("scaling and units", () => {
  assert.equal(line(1, "tbsp", "fresh or 1 tsp. dried parsley", 2, "us"), "2 tbsp fresh or 2 tsp. dried parsley");
  assert.equal(line(0.75, "cup", "sour cream", 1, "metric"), "175 g sour cream");
  assert.equal(line(2, "cup", "cubed butternut squash", 1, "metric"), "475 ml cubed butternut squash");
  assert.equal(line(1.5, "cup", "diced onion", 2, "us"), "3 cups diced onion");
  assert.equal(line(500, "g", "ground beef", 1, "us"), "1 ⅛ lb ground beef");
  assert.equal(line(2, "", "large eggs", 0.5, "us"), "1 large egg");
});
