# Agent connection

An AI assistant (Gemini, Claude, ChatGPT…) can add recipes for you. Send it a photo of a recipe card, a cookbook page
or a link; it reads the recipe and sends it to RecipeBank, where it waits under **Read later**. Nothing is in your
recipes until you check the amounts and save.

Anyone who can add recipes (an admin or a parent) sets this up for themselves under **Me → Agent connection**. The
screen shows the steps for each assistant. RecipeBank must be reachable from the internet
([REMOTE_ACCESS.md](REMOTE_ACCESS.md)): the assistant connects from its own company's computers, not from your phone.

## What an assistant can and can't do

- It can add a recipe to **your** Read later, as text or already put in order, and it can look up whether a title is
  already saved or waiting. It gets matching titles only, never a recipe.
- It can't read recipes, people or allergies, change or delete anything, or sign in.
- A recipe an assistant read is marked **check it**: it shows as "not sure" for anyone with an allergy until someone
  ticks that they compared it with the original. An assistant can misread an amount without saying so.
- Your photos go to whichever assistant you send them to, usually a company's computers. You choose which ones.

## The connector address

**Make my address** gives an address such as `https://recipes.example.com/mcp/rbk_…`. The key is inside it, so keep it
private: whoever has it can add cards to your Read later and look up titles. It is shown once; the server keeps only a
hash of the key, and its request log shows `/mcp/[link]`. **Make a new address** stops the old one, and **Remove it**
stops it for good.

When a new RecipeBank changes the connector, an assistant may keep the copy it made when you connected it. RecipeBank
then says so on the screen and in the assistant's next answer: remove RecipeBank in the assistant, make a new address,
and add it again. If the assistant updates by itself, the note goes away.

## What has been tried

Gemini, connected this way, turned a photo of a handwritten card into a recipe with every amount right (one card).
Claude and ChatGPT haven't been tried; their steps come from their own help pages.

## Limits

- 30 sends an hour per person, and 40 cards waiting in Read later per person. The same recipe sent twice is one card.
- 300 requests per 5 minutes per person. Wrong addresses are slowed down separately, so someone guessing can't stop
  your assistant.
- Up to 4 photos of one recipe at a time (over the web requests below), each under 8 MB.

## Assistants that can't add a connector

- **It can't contact websites at all:** pick **Another one** on the screen. That prompt makes the assistant write the
  recipe in a plain layout (title, serves, ingredients, steps, notes). Share its answer to RecipeBank from the phone's
  share menu, or copy it into **Add → Paste text**. RecipeBank reads that layout even without an AI.
- **It can send web requests with a header:** the prompt under **Extra** holds the address and the key.

## For developers

The connector is a small MCP server: `POST /mcp/<key>`, JSON-RPC over HTTP (`initialize`, `ping`, `tools/list`,
`tools/call`), with the tools `check_recipe`, `add_recipe` and `add_recipe_text` (`internal/api/mcp_tools.go`). The key
is in the address because the AI apps offer only "no sign-in" or OAuth. Raise `connectorVersion` with every change to
the tools or their rules; a test fails until you do.

The same sends as plain web requests, with the header `Authorization: Bearer <key>`:

    GET  /connect/rules    the current rules, for the assistant to read before each job
    POST /connect/photos   multipart files named "photo", or JSON {"photos": ["data:image/jpeg;base64,…"]}
    POST /connect/text     JSON {"text": "the recipe as written"}
    POST /connect/recipe   JSON {"title", "ingredients": [lines], "steps": [lines], "servings", "source_url", …}

All three sends accept `"area": "home"` for cleaners and the like. `202` means received, `401` that the key was replaced
or removed, `409` that Read later is full, `429` to slow down. An assistant writes `[?]` right after anything it can't
read; RecipeBank flags that line as "not sure".
