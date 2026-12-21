# Handoff

Shared between the owner's two computers through git. **Read it at the start of every session and again after a
few hours' gap, and `git fetch` first.** The plans for 0.2 to 0.9, as they were agreed and built, are in
`docs/HANDOFF-ARCHIVE.md`; what each version does is in `CHANGELOG.md`.

## 1. Where things stand (2026-12-21)

- **Latest release: 0.13.0** (2026-12-20). `main` is at its release commit.
- **Not released, not pushed: branch `fix/review-2026-12-21`, planned as 0.14.0.** A bug and consistency review of the
  whole app that the owner asked for. What changed is in `CHANGELOG.md`; the parts worth knowing:
  - Allergies: `internal/safety/readymade.go` is a table of ready-made foods (what each has, what it may have), checked
    line by line in a test. Before it, the middle level said OK for most of them. It was written from general knowledge
    of US labels, not looked up label by label.
  - Agent connection: `internal/api/mcp_tools.go` holds what assistants copy, with `connectorVersion`; `api_keys.connector`
    remembers which version each assistant fetched. This release changes the connector;
    an assistant that keeps its old copy still works, and RecipeBank tells the person to connect it again.
  - `RECIPEBANK_TRUST_PROXY` is off by default now; the built-in tunnel is trusted without it (`realIP`).
  - `web/test/` holds the first JavaScript tests, run by `go test ./web`.
  - **Checked:** all tests, the race detector, govulncheck (nothing the code uses), the changed screens on a throwaway
    server at 360 px, and a 0.13.0 database upgraded and then opened by 0.13.0 again. **Not checked:** a real Gemini with the new connector, Claude and ChatGPT at all, a
    real phone, and the service worker in a real browser (only with a stand-in).
- **Waiting for the owner to decide:** (1) the middle allergy level counts a food nobody named as OK, while the hard rule
  in `CLAUDE.md` says unknown is never OK for a real allergy; only Severe follows it. (2) Vegetable oil and mayonnaise are
  usually soybean oil in the US and say OK for a soy allergy. (3) On a new install the first visitor makes the admin
  account, which the owner's rules for container apps rule out. (4) An assistant's key never expires.
- **Agent connection (0.11.0 to 0.13.0, 2026-12-20):** Me → Agent connection gives each person a key (hash in `api_keys`)
  and a connector address for Gemini, Claude or ChatGPT; what they send waits under Read later. Tried once for real: Gemini
  turned a photo of a handwritten card into a recipe with every amount right (with a Gemini skill also set up, so the
  connector alone isn't proven). `docs/CONNECT.md`.
- **0.10.2** (2026-12-20): Metric view weighs sour cream, mayonnaise, yogurt and more, and
  tablespoons/teaspoons of foods on that list (`web/static/js/cupweights.js`, standard averages). Not seen on a phone.
- **0.10.1** (2026-12-19): a second amount inside an ingredient name ("fresh or 1 tsp. dried parsley")
  now scales with the recipe, and such lines no longer get a false strict-mode warning. Found by the owner on a phone;
  not re-checked on a phone yet.
- **0.10.0** (2026-12-03), the redesign, merged from `feature/themes` and pushed to `main`: themes in
  `web/static/themes/` (dark, light, new Warm), `docs/DESIGN.md` rules, and the busiest pages reworked (recipe, Admin,
  Me, Plan, Add, Edit, What's new, one main button per screen). Checked in a local browser at 360 px in all three
  themes; not on a phone. Not redesigned yet: events, cookbook printer, guest/TV pages, sign-in pages.
- **0.9.10 and 0.9.11:** photo reading keeps going on the server when the connection is cut (0.9.10), then long AI
  reads became background jobs the phone polls (0.9.11), so the tunnel's ~100 s limit no longer matters. Not tried
  through the real tunnel. Photo reads on the owner's setup take over 90 s: cause unknown, the owner was asked to run
  Admin → AI → Test the models and send a bug report.
- **0.9.6 to 0.9.9:** update banner checks every minute; "Switch camera"; printed web address and "1/2" pages on a
  photographed page; Family invite links and a "new recipe" notification. Not tried on a real phone: switch camera,
  the printed-address offer, the new notification.
- **Open:** the owner's scan-failure bug reports get deleted once a remote scan works on 0.9.11 or later.
- **Earlier:** 0.9.1 (2026-12-01), built and published by the Docker workflow (run succeeded; GitHub Release
  `v0.9.1` exists). `main` is at the release commit. It holds the November sweep (x/net 0.62.0 fixing GO-2026-6860,
  x/crypto 0.59.0, the page reader only connects to internet addresses, cloudflared 2026.10.7, sqlite 1.62.0, routes
  moved to `routes.go`, newer CI actions) and the photo fix below. 0.9.0 had the x/net hole.
- **Bug reports (released in 0.9.2):** More menu -> "Report a bug" saves the note,
  the screen's last 400 actions (`web/static/js/activity.js`) and the server's last 4000 events (`internal/applog`,
  in memory, lost on restart) behind `/bug/<token>`, plain JSON, no sign-in, 30 days, deletable from the form.
  By the owner's choice it records content (what was typed, what recipe changes and AI answers were sent and
  returned), so anyone with the link can read recipes, names and allergies. Passwords, keys and tokens are hidden by
  name (`applog.Redact`); photos are never kept. Tested by `TestBugReport` and in the browser at desktop and 360 px.
  **Not checked:** a real crash, a link through Remote access, how big a busy report gets.
- **One link for every bug report (released in 0.9.3):** Admin -> "Bug reports link"
  makes `/bugs/<token>`, a JSON list of every unexpired report with a path to each; 30 days; a new link replaces
  the old one; "End the link" removes it. `DELETE /bugs/<token>/<id>` removes a resolved report (the owner OK'd Claude deleting resolved ones with the list link they share). Tested by `TestBugList` and in the browser. Needs a CHANGELOG section at release.
- **New AI page (released in 0.9.4):** Admin now opens with a guided "AI" card
  (`aiguide.js`): what words and photos use and whether they answer, "Set up on my computer" (`aisetup.js`: finds
  Ollama, measures the card or asks, picks the best fitting text and photo model, asks before the download, then
  downloads, switches, runs the speed test and suggests a bigger photo model if the test card was missed),
  "Use an online service" (`aionline.js`: pick Google/OpenAI/Claude, paste the key, it finds a current model and tests),
  and the tested models ranked with "Use this". The old form, Ollama card, check-up and search-by-meaning card sit
  under "Advanced". **Checked:** the page, the Ollama find, the card measuring and the plan step in a browser at
  desktop and 360 px; the pick logic by a Node script. **Not run:** an actual download, the switch and test after it,
  the online path with a real key, a real handwriting accuracy gain. No Go changed.
- **Graphics memory is now remembered (released in 0.9.5):** from a bug report on
  0.9.4 ("you're testing models but have no idea how much GPU memory it has"). Setting `ollama_vram_gb` holds what the
  admin said; the GPU call uses it when none is sent; the AI card shows it, asks when unknown (and measures before
  "Test the models"), and marks tested models too big for the card. `TestOllamaGPUUsesSavedMemory`; checked the card
  and the saved value in a browser. **Not run:** the measure-then-test path, a too-big warning on a real model.
- **Photo reading with a thinking model (found 2026-12-01):** Qwen 3.5 4B on Ollama (a thinking model) spent its whole
  answer thinking and returned nothing for 6 of 7 handwritten cards (12 to 46 s each). With thinking off all 7 read
  in 1 to 3 s. `internal/llm/client.go` now sends `reasoning_effort: "none"` to thinking models on non-hosted servers
  (not Gemini, OpenAI, Anthropic) and asks again without it if the server refuses (`TestThinkingOff`).
  **Accuracy is not solved:** on the 4 truly handwritten cards about 24 of 30 ingredient lines came out fully right;
  it misread ⅔ cup as ⅓, ¼ lb as ¼ c, ¼ c milk as ¾ c, "sour milk" as "sem miel", and never wrote `[?]`, so wrong
  amounts look sure. The test was small (7 cards, one run each, the answer keys are one person's reading) and used
  clean scans, not phone photos.
- **`cmd/photoeval`:** `go run ./cmd/photoeval -dir <folder> -model <model> [-think] [-v]`. Each `name.jpg` has a
  `name.txt` key (`title:`, `count:`, then `amount | word` lines). The test photos and keys are not in the repo
  (public scans from the National Park Service Truman site and Wikimedia Commons; three of the seven are printed or
  typed, not handwritten). Its line count is crude (subtitles and short steps count as ingredients).
- **Not checked:** Remote access with the new cloudflared on the server (look at Admin -> Remote access once after
  updating); nothing run against real phone photos, handwriting from the family's own cards, a bigger model, or
  Ollama's default 4096-token window (the printed chili card was refused at full size in the eval; the app shrinks
  photos on retry).
- **Held back on purpose:** `chi` 5.5, `anthropic-sdk-go` 1.84, `x/image` 0.48: no reason to move yet.
- Repo: https://github.com/ZachCurry13/recipebank (public, MIT). Image: `ghcr.io/zachcurry13/recipebank`.
- Decisions made with the user are in Claude's project memory (`recipebank-decisions`): name, public repo,
  Home & Care area, strict allergy mode in 0.1, links and photos only for imports, US + metric, separate
  accounts on the same TrueNAS and AI machines, no kitchen-tablet PINs for now.

## 2. Rules

See `CLAUDE.md` (hard rules) and the local-only `concepts/working-rules.md` (how we work: plan first,
releases only with the user's OK, phone checks, privacy, docs with every change).

## 3. Checking changes

`go test ./...`, `GOOS=linux go vet ./...`, `gofmt -l .`, the JS syntax check and a CSS rebuild
(commands in `CLAUDE.md`). Then run `recipebank-local` from `.claude/launch.json` and check touched pages
at 360×760. Test logins for the local app live in the session scratchpad, never in the repo or chat.

## 4. Working on Windows

Git Bash with `export PATH="/c/Program Files/nodejs:$PATH"`. A Go build once crashed with
"unsafe.Slice: len out of range"; running it again worked (a toolchain hiccup, not the code). Scripted edits: node scripts in the scratchpad,
replacement text passed as a function. Backslashes get lost in scripted edits (`\s` became `s` in a regex and a Go string lost one `\`): write code with backslashes using the Edit tool, then grep the result. `.claude/launch.json` paths use forward slashes (backslashes were
lost once and test data landed in the repo folder).

## 5. Conventions

- Recipes store ingredients and steps as JSON columns; `recipe.Clean()` parses unparsed lines.
- Safety checks are word lists in `internal/safety` (allergens with hidden names and look-alikes,
  packaged foods, known plain foods for strict mode, diets, heat, Home & Care hazards).
- Imports return an unsaved draft plus verdicts; saving is a separate POST.
- Folders (`internal/files`): database in `/data` if it already holds `recipebank.db`, else `/config` when
  mounted, else `/data`. `/photos` and `/cache` are used when they exist (mounted datasets), else
  `<db folder>/photos` and `/cache`; env vars override. Photos left in `<data>/photos` are moved at
  startup (copy, check size, then remove) and still served from there until moved. Previews: `?w=480|1200`.
- Fetches use the honest RecipeBank user agent. Publishers that block apps (403/402) get a "Paste text" hint.

## 6. Not built yet

From the original notes (checked again 2026-10-06), not built or planned yet: budget (prices per item, a
weekly estimate, cost per recipe), difficulty, planned leftovers ("Monday's roast into Tuesday's tacos"; only
free-text plan entries now), emailing a recipe or the list, events (holiday menus, potlucks, guests per meal),
kid skills (declined for now). Also: "What can I make?" (photo of the fridge or ticked items), dish photo →
recipe ideas, cookbooks and the to-digitize pile, share from phone and printing / family cookbook PDF, kitchen tablet with PINs (only if
wanted), Mealie/Tandoor/Paprika imports (to review with the user), Google Cast, (update banner and embedding-model search ranking are built).

## 7. Next immediate steps

0. Ideas from the photo test, not built: have the reader mark an amount it is unsure of (it never used `[?]`);
   a second reading pass on fractions and units; try a bigger or different model; test real phone photos of the
   family's own cards with `cmd/photoeval`.
1. The owner decides on releasing 0.14.0 and on the open questions in section 1, then updates, connects Gemini again and
   sends one recipe with a cooking time on it. Fixes go out from a `fix/...` branch off `main`.
2. Not tried for real yet (need a real AI or an https address on a phone): the fridge photo, the dish photo, AI
   substitutes, two-step card reading with a big model, nutrition beyond flour (DEMO_KEY's hourly limit), live camera
   scanning, notifications, voice, the Android share target, and the import formats (need real export files).
3. Maintenance: the November 2026 sweep took sqlite and cloudflared; `anthropic-sdk-go`, `chi` and `x/image` are
   still held. Follow `docs/MAINTENANCE.md`; the weekly audit keeps one issue on GitHub.
4. The user's AI was Ollama with qwen2.5:3b / qwen2.5vl:3b (too small for handwriting); Gemini's free tier
   (OpenAI-compatible, a Flash model) or a bigger Ollama model reads cards better.
