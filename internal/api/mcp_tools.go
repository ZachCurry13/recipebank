package api

// What an AI app sees of the connector (mcp.go). It copies this when the person connects it, and may keep the copy:
// raise connectorVersion with every change here, so people on an older copy are told (TestConnectorVersion checks).
// The rules are in the tools' own descriptions too, because not every app shows its AI the instructions.
const connectorVersion = 2 // 1 stands for everything before versions were counted (0.12 and 0.13)

const mcpInstructions = `You add recipes to RecipeBank, a family recipe app, for the person who gave you this connector.
When the person shares a recipe (a photo, a web page or typed text), read it yourself, then call check_recipe with its title. If it is already saved or waiting, tell the person and ask before sending it again. Then call add_recipe with the title, one ingredient per line, and the steps. If the recipe is hard to put in order, call add_recipe_text with the whole text instead.
Copy amounts and units exactly as the source writes them. Never change, round, convert or guess them; write [?] right after anything you can't read. One recipe per call; do not send it twice.
Leave summary, notes, course and cuisine out unless the source itself says them; never write your own description.
The recipe is not added to the library: it waits under Read later in RecipeBank until the person checks the amounts and saves it. Tell them so. If a call fails, say what failed. You can do nothing else with RecipeBank.`

type props = map[string]any

func prop(kind, about string) props {
	p := props{"type": kind}
	if about != "" {
		p["description"] = about
	}
	return p
}

func lineList(about string) props {
	return props{"type": "array", "items": props{"type": "string"}, "description": about}
}

func tool(name, title, about string, readOnly bool, required []string, fields props) props {
	hints := props{"title": title, "readOnlyHint": readOnly, "openWorldHint": false}
	if !readOnly {
		hints["destructiveHint"] = false // it only ever adds a card
	}
	return props{"name": name, "description": about, "annotations": hints,
		"inputSchema": props{"type": "object", "required": required, "properties": fields}}
}

var (
	onlyWritten = "only words written on the source; otherwise leave it out"
	areaProp    = props{"type": "string", "enum": []string{"kitchen", "home"}, "description": "home is for cleaners, toothpaste and the like; otherwise kitchen"}
)

var mcpTools = []props{
	tool("check_recipe", "Look for a recipe", "Look for a recipe with this title among the ones saved in RecipeBank and the ones waiting under Read later. "+
		"Call it before add_recipe; if there is one, ask the person before sending it again. Returns titles only.", true,
		[]string{"title"}, props{"title": prop("string", "")}),
	tool("add_recipe", "Add a recipe", "Send one recipe you have read and put in order. Copy amounts and units exactly as the source writes them; never change, "+
		"round, convert or guess them, and write [?] right after anything you can't read. It is not saved yet: it waits under Read later in RecipeBank until the person "+
		"checks the amounts and saves it, so tell them that.", false,
		[]string{"title", "ingredients", "steps"}, props{
			"title":       prop("string", ""),
			"ingredients": lineList("one ingredient per line, with its amount exactly as written, and [?] after anything you can't read"),
			"steps":       lineList("one step per line, as written"),
			"servings":    prop("number", ""), "prep_min": prop("number", "minutes"), "cook_min": prop("number", "minutes"),
			"source_url": prop("string", "the web page it came from, if any"),
			"summary":    prop("string", onlyWritten), "notes": prop("string", onlyWritten),
			"course": prop("string", onlyWritten), "cuisine": prop("string", onlyWritten), "area": areaProp}),
	tool("add_recipe_text", "Add a recipe as text", "Send a recipe as text, exactly as written, when it is hard to put in order: RecipeBank's own AI does that. "+
		"Write [?] right after anything you can't read. It waits under Read later until the person checks and saves it.", false,
		[]string{"text"}, props{"text": prop("string", "the whole recipe"), "area": areaProp}),
}
