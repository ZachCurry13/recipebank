// Grams in a US cup of foods that metric recipes weigh rather than measure
// (flour, sugar, butter…). The first name a food contains wins, so liquids
// and look-alikes that must stay in ml come first with 0.
const CUP_GRAMS = [
  ["buttermilk", 0], ["oat milk", 0], ["almond milk", 0], ["rice milk", 0], ["rice vinegar", 0], ["rice wine", 0],
  ["sugar snap", 0], ["cream of", 0], ["milk", 0], ["juice", 0], ["syrup", 0], ["oil", 0],
  ["almond flour", 96], ["coconut flour", 112], ["whole wheat flour", 120], ["bread flour", 127], ["cake flour", 114], ["flour", 125],
  ["powdered sugar", 120], ["icing sugar", 120], ["confectioners", 120], ["brown sugar", 213], ["sugar", 200],
  ["sour cream", 230], ["mayonnaise", 220], ["mayo", 220], ["greek yogurt", 245], ["yogurt", 245], ["ricotta", 250],
  ["cottage cheese", 225], ["jam", 320], ["molasses", 340], ["peanut butter", 258], ["butter", 227], ["shortening", 205], ["cream cheese", 232],
  ["rolled oats", 90], ["oats", 90], ["cocoa", 85], ["cornstarch", 128], ["corn starch", 128], ["cornmeal", 138],
  ["chocolate chips", 170], ["raisins", 150], ["shredded coconut", 85], ["breadcrumbs", 108], ["bread crumbs", 108],
  ["panko", 50], ["walnuts", 120], ["pecans", 110], ["almonds", 140], ["rice", 185], ["quinoa", 170],
  ["shredded", 113], ["grated parmesan", 100], ["parmesan", 100], ["honey", 340],
];

export function gramsPerCup(food) {
  const f = String(food || "").toLowerCase();
  for (const [name, g] of CUP_GRAMS) if (f.includes(name)) return g;
  return 0;
}

// A cup, in the unit asked for: sticks of butter are half a cup, a tablespoon is 1/16, a teaspoon 1/48.
const CUPS = { cup: 1, stick: 0.5, tbsp: 1 / 16, tsp: 1 / 48 };

// weigh turns cups, spoons (or sticks of butter) into grams in metric; null when the
// food isn't one that's weighed.
export function weigh(q, unit, food, system) {
  if (system !== "metric" || !CUPS[unit]) return null;
  const g = gramsPerCup(food);
  if (!g || (unit === "stick" && g !== 227)) return null; // a stick is butter
  const grams = q * CUPS[unit] * g;
  return grams >= 1000 ? [grams / 1000, "kg"] : [grams, "g"];
}
