package safety

import "strings"

// Ready-made and brand-name foods, and dishes used as ingredients, with the
// allergens in them. The lists in allergens.go name plain foods; for someone
// marked Allergic a food nobody names counts as fine, so what a packet of it
// holds has to be written down here.
//
// One food per line: its names | what it has (on the usual US label, or in
// the usual recipe) | what it may have, depending on the brand ("check the
// label"). Wheat counts for gluten too. TestReadyMade checks every line.
const readyMade = `
reese's, reeses, butterfinger, baby ruth, payday | peanut milk soy | treenut wheat egg
snickers | peanut milk egg soy | treenut
milky way | milk egg soy | peanut
m&m's, m&ms, m&m | milk soy | peanut treenut
kit kat, twix | milk wheat soy | peanut treenut
rolo, hershey's kiss, hersheys kiss, hershey kiss, hershey's bar, hershey bar | milk soy | peanut treenut
heath bar, heath bit, almond joy | milk treenut soy | peanut
toffee | milk | treenut soy
ferrero rocher | milk treenut wheat soy | peanut
nutella, hazelnut spread | milk treenut soy |
peanut butter cup | peanut | milk soy treenut
nutter butter | peanut wheat soy | milk
pb2 | peanut |
rocky road | milk | treenut egg soy
fudge | | milk soy treenut
marshmallow fluff, marshmallow creme, marshmallow cream | egg |

oreo | wheat soy | milk
nilla wafer, vanilla wafer | wheat milk egg | soy
ritz | wheat soy | milk
saltine, triscuit | wheat | soy milk
cheez it, cheez its | milk wheat soy |
brownie, blondie, cupcake, doughnut, donut, scone, crepe, eclair, strudel, piecrust, pie shell | wheat | milk egg soy
cake, muffin, waffle, pancake, cookie, pastry, pie crust, graham cracker | | milk soy
cheesecake | milk egg | wheat
shortbread | wheat milk | egg
gingerbread, biscotti | wheat | milk egg treenut
ladyfinger, lady finger, sponge cake, angel food cake, pound cake | wheat egg | milk
macaron, amaretti | egg treenut | milk wheat
macaroon | egg | treenut milk wheat
pavlova, zabaglione, sabayon, souffle, omelet, omelette | egg | milk

brioche, croissant | wheat milk | egg soy
bread, breadcrumb, bread crumb, panko, crouton, english muffin, stuffing | | milk soy sesame
bun, bagel, naan, biscuit | | milk egg soy sesame
dinner roll, crescent roll, crescent dough, hamburger roll, kaiser roll, sub roll, hoagie, sandwich roll, ciabatta, focaccia, texas toast, breadstick, flatbread | wheat | milk egg soy sesame
cornbread, corn muffin | | wheat milk egg soy
pizza dough, pizza crust | wheat | milk soy
bisquick | wheat | milk egg soy
vermicelli, angel hair, capellini, bucatini, ditalini, cavatappi, orecchiette, campanelle, gemelli, mostaccioli, jumbo shell, pasta shell, medium shell, small shell, elbow | wheat |
tagliatelle, pappardelle, manicotti, cannelloni, pastina, tortelloni | wheat | egg
soba, muesli | | wheat
rice krispies | gluten |
egg roll, gyoza, potsticker, pot sticker, pierogi, perogi, samosa, empanada, spaetzle, knish | wheat | egg milk soy shellfish sesame
spring roll | | wheat egg soy shellfish peanut sesame
breaded, battered, tempura, corn dog, fish stick | wheat | egg milk soy
nugget, meatball, meatloaf | | wheat egg milk soy

half half, half n half | milk |
romano, manchego, havarti, muenster, munster, fontina, emmental, emmentaler, jarlsberg, roquefort, stilton, chevre, boursin, burrata, cotija, taleggio, neufchatel, reggiano, pepper jack, parm, swiss, velveeta, cheez whiz | milk |
buttercream, cool whip, dream whip, reddi wip, sherbet, milkshake, raita, lassi, cajeta, eggnog, tres leches, mornay, hollandaise, beurre blanc | milk |
bearnaise, flan, creme brulee, creme caramel | milk egg |
creamer, whipped topping, pudding, philadelphia, mashed potato, horchata | | milk soy
ovaltine, malted milk | milk | wheat soy egg
ice cream, gelato, gnocchi | | egg milk
eggbeater, kewpie, miracle whip | egg | soy

monkfish, kipper, arctic char, whitefish, rockfish, orange roughy, walleye, barramundi, turbot, eel, unagi, basa, swai, smelt, hake, whiting, gravlax, tobiko, masago, ikura, sole, mahi, wahoo, cobia | fish |
bouillabaisse, cioppino | fish shellfish |
seafood, tapenade, puttanesca | | fish
imitation crab, krab, surimi | fish | shellfish egg wheat soy
ponzu | wheat soy | fish
crabmeat, langostino, crawdad | shellfish |
clam, mussel, oyster, scallop, squid, calamari, octopus, clamato, gumbo, jambalaya, paella | | shellfish

pinenut, pine kernel, pignolia, romesco, orgeat | treenut |
dukkah, dukka | treenut sesame |
korma, mortadella | | treenut milk
liquid amino, kecap manis, doenjang, gochujang, ssamjang | soy | wheat
mukimame, soynut, impossible burger, impossible meat, impossible beef | soy |
canned tuna | | soy
baba ganoush, baba ghanoush, baba ganouj | sesame |
falafel, chili crisp, teriyaki, hoisin | | sesame
`

// freeWords say a food is made without the allergen, so the words right after
// them ("gluten-free all-purpose flour") don't count as containing it. The
// label still has to be checked: such a line is never simply OK.
var freeWords = map[string][]string{
	"milk": {"dairy free", "non dairy", "nondairy", "milk free", "vegan", "plant based"}, "egg": {"egg free", "eggless", "vegan"},
	"wheat": {"gluten free", "wheat free"}, "gluten": {"gluten free"}, "peanut": {"peanut free", "nut free"},
	"treenut": {"nut free", "tree nut free"}, "soy": {"soy free"}, "sesame": {"sesame free"}, "fish": {"fish free", "vegan"},
	"shellfish": {"vegan"},
}

// joiners start another food: "gluten-free or plain flour".
var joiners = map[string]bool{"and": true, "or": true, "plus": true, "with": true}

// kinds are words, besides the describing ones, that can stand between "free" and the food.
var kinds = map[string]bool{"baking": true, "blend": true, "rolled": true, "quick": true, "old": true, "fashioned": true,
	"instant": true, "certified": true, "style": true}

// lookAlikes only share a word with something that may have an allergen: an oyster mushroom is a mushroom, and
// bread flour is flour (still wheat, but no maybe for milk).
var lookAlikes = compile("oyster mushroom", "oyster cracker", "bread flour", "cake flour", "pastry flour", "bread machine",
	"pancake syrup", "coconut liquid amino", "rice cake", "paella rice", "gumbo file")

// notFood are things a recipe lists that nobody eats.
var notFood = compile("cupcake liner", "muffin liner", "cupcake paper", "muffin paper", "cupcake wrapper", "cake board", "cookie bag")

func init() {
	has, may := map[string][]string{}, map[string][]string{}
	for _, row := range strings.Split(readyMade, "\n") {
		cols := strings.Split(row, "|")
		if len(cols) != 3 {
			continue
		}
		names := strings.Split(cols[0], ",")
		for i, to := range []map[string][]string{has, may} {
			for _, key := range strings.Fields(cols[i+1]) {
				to[key] = append(to[key], names...)
				if key == "wheat" {
					to["gluten"] = append(to["gluten"], names...)
				}
			}
		}
	}
	for i := range Allergens {
		a := &Allergens[i]
		a.terms, a.free = a.terms.with(has[a.Key]), compile(freeWords[a.Key]...)
		a.maybe = a.maybe.with(append(may[a.Key], freeWords[a.Key]...))
		a.own = map[string]bool{}
		for _, list := range a.terms.byFirst {
			for _, p := range list {
				for _, w := range p {
					a.own[w] = true
				}
			}
		}
	}
}

// with is ps plus more phrases.
func (ps phrases) with(list []string) phrases {
	out := compile(list...)
	for first, more := range ps.byFirst {
		out.byFirst[first] = append(out.byFirst[first], more...)
	}
	return out
}

// strip is t without the look-alikes of a and without what a "free" word describes.
func (a Allergen) strip(t text) text {
	m := t.clone()
	m.mask(notFood)
	belongs := func(w string) bool { return !joiners[w] && (a.own[w] || descriptors[w] || kinds[w] || isNumber(w)) }
	for i, w := range t {
		for _, p := range a.free.byFirst[w] {
			if !t.at(i, p) {
				continue
			}
			for j := i + len(p); j < len(t) && belongs(t[j]); j++ { // "gluten-free all-purpose flour"
				m[j] = ""
			}
			for j := i - 1; j >= 0 && belongs(t[j]); j-- { // "flour (gluten-free)"
				m[j] = ""
			}
		}
	}
	m.mask(a.not)
	return m
}
