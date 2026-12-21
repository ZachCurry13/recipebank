// Grams in a US cup of foods that metric recipes weigh rather than measure
// (flour, sugar, butter…). Names match whole words ("butter" isn't in
// "butternut"), and the first one a food contains wins: so liquids, and foods
// that only share a word with one below, come first with 0 (they stay in ml).
const CUP_GRAMS = [
  ["milk", 0], ["juice", 0], ["syrup", 0], ["oil", 0], ["extract", 0], ["rice vinegar", 0], ["rice wine", 0], ["cream of", 0],
  ["sugar snap", 0], ["sugar free", 0], ["butter bean", 0], ["butter lettuce", 0], ["cocoa butter", 0], ["honey mustard", 0],
  ["lettuce", 0], ["cabbage", 0], ["cauliflower", 0], ["krispies", 0], ["cheerios", 0], ["cereal", 0], ["shredded wheat", 0],
  ["cracker", 0], ["cookie", 0], ["ice cream", 0], ["rice noodle", 0], ["rice paper", 0], ["rice cake", 0], ["puffed rice", 0],
  ["almond flour", 96], ["coconut flour", 112], ["oat flour", 92], ["rice flour", 142], ["whole wheat flour", 120], ["bread flour", 127],
  ["cake flour", 114], ["flour", 125],
  ["powdered sugar", 120], ["icing sugar", 120], ["confectioners", 120], ["brown sugar", 213], ["sugar", 200],
  ["sour cream", 230], ["mayonnaise", 220], ["mayo", 220], ["yogurt", 245], ["ricotta", 250], ["cottage cheese", 225],
  ["cream cheese", 232], ["jam", 320], ["molasses", 340], ["peanut butter", 258], ["butter", 227], ["shortening", 205],
  ["steel cut oats", 176], ["oats", 90], ["cocoa", 85], ["cornstarch", 128], ["corn starch", 128], ["cornmeal", 138],
  ["chocolate chips", 170], ["raisins", 150], ["shredded coconut", 85], ["panko", 50], ["breadcrumbs", 108], ["bread crumbs", 108],
  ["walnuts", 120], ["pecans", 110], ["sliced almonds", 90], ["slivered almonds", 110], ["almonds", 140], ["rice", 185], ["quinoa", 170],
  ["shredded", 113], ["parmesan", 100], ["honey", 340],
];

export function gramsPerCup(food) {
  const f = ` ${String(food || "").toLowerCase().replace(/[^a-z]+/g, " ").trim()} `;
  for (const [name, g] of CUP_GRAMS) if (f.includes(` ${name} `) || f.includes(` ${name}s `)) return g;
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
