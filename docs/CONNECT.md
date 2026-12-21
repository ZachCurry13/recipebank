# Agent connection

A person who can add recipes (admin or parent) can give an AI assistant a key (Me → Agent connection). The assistant
can then send **photos**, the **typed text**, or a recipe **already put in order** (title, ingredient lines, steps) one recipe at a time. RecipeBank reads it with its own AI and keeps it
under **Read later**; nothing reaches the library until a person checks and saves it.

## In plain words
An AI assistant (Claude, ChatGPT, Gemini…) can add recipes for you. Make a key in the app, copy the prompt, paste it as the
first message of a new chat, then send a recipe photo or link. The result waits under Read later for you to check. Not
every assistant can contact outside websites (free versions often can't); if it can't, use the Add page.

## Assistants that can't connect
Gemini skills and many free chats can't make web requests, so a key is useless to them. The screen has a second prompt
with no key or address: it makes the assistant write the recipe in a fixed plain layout (title, serves, ingredients,
steps, notes) with amounts copied exactly. The person shares that text to RecipeBank (the installed app is a share
target) or pastes it into Add → Paste text, then checks the amounts as for any reading.

## The connector (AI apps that add custom connectors)
`POST /mcp/<key>` speaks MCP (JSON-RPC over HTTP: initialize, ping, tools/list, tools/call) with three tools,
`check_recipe` (titles of saved recipes and Read later cards that match a title, so a duplicate isn't sent), `add_recipe` and `add_recipe_text`, which do what `/connect/recipe` and `/connect/text` do, with the same limits. The
key is in the address because the AI apps offer only "no sign-in" or OAuth; the request log shows `/mcp/(key hidden)`.
Anyone with the address can add cards as that person, so it is as private as the key. Not tried in a real app yet.

## What a key can and can't do
- It can: send 1 to 4 photos of one recipe, or one recipe as text or in order, to its owner's Read later. A recipe sent in
  order skips RecipeBank's AI; its ingredient lines are still understood by RecipeBank and it is marked "check the amounts".
- It can't: read recipes, people or allergies, change or delete anything, or sign in. Other addresses answer 401.
- One key per person. Making a new key stops the old one; "Remove key" stops it for good. The server keeps only a hash.
- Limits: 30 sends per hour per person, 40 cards waiting in Read later, 8 MB per photo, 60 requests per 5 minutes
  per address.

## For the assistant
Everything below is also served by `GET /connect/rules` (with the key), which the pasted prompt tells the assistant to
read before each job, so the rules can change without anyone re-pasting.

    POST /connect/photos   multipart files named "photo", or JSON {"photos": ["data:image/jpeg;base64,…"]}
    POST /connect/text     JSON {"text": "the recipe as written"}
    POST /connect/recipe   JSON {"title", "ingredients": [lines], "steps": [lines], "servings", "source_url", …}
    both accept "area": "home" (default "kitchen"), and the header  Authorization: Bearer <key>

A `202` means received. `401` means the key was replaced or removed; `429` means slow down.

## Things to know
- Photos sent this way go to whichever assistant the person gave the key to (a cloud AI, usually), then to RecipeBank.
  Only the person decides which photos to send.
- Anyone with the key can add cards as that person, so it should be kept private and removed when no longer used.
- The address must be reachable by the assistant (remote access); a home-only address can't be.
