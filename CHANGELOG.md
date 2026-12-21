# Changelog

## [0.14.0] - 2026-12-21

A check of the whole app: more foods on the allergy lists, right weights in metric, and a sturdier Agent connection.

### ⚠️ Allergies
- **Foods that wrongly said OK.** For someone marked **Allergic**, some foods that contain the allergen came out as OK because their names weren't on the lists: Reese's and Snickers (peanut), brioche, croissants, Nutella and "half & half" (milk), macarons (egg), "crabmeat" (shellfish), angel hair and other pasta names (wheat), liquid aminos (soy). "Cookies", "brownies" and "quiches" weren't recognized as cookie, brownie and quiche. Now more than 200 ready-made foods are listed with what each has or may have. **Severe (strict)** already said "not sure" for these.
- **Some of your recipes will change** from OK to "check the label" or "not for". Nothing has to be redone: every recipe is checked fresh each time it's opened.
- **"Gluten-free all-purpose flour"** and "flour (gluten-free)" no longer count as wheat; they ask you to check the label. Buckwheat flour isn't wheat either. Zucchinis, kiwis and chilis no longer trip strict mode.
- **A recipe an assistant sent stays "not sure"** for allergies until someone ticks that they compared it with the original, like a photo RecipeBank reads itself. Recipes saved before this version don't have that mark, so give those a second look.
- The Family page now says what **Allergic** does with a food RecipeBank has never heard of: it counts as OK. Choose **Severe (strict)** when it must never guess.

### 🔌 Agent connection
- **No computer needed for Gemini and Claude.** They can be connected in the web browser on a phone, so the "email it to yourself" step is gone. The steps for Gemini, Claude and ChatGPT are corrected from their own help pages.
- **RecipeBank tells you when to connect again.** An assistant may keep the copy of the connector it made when you connected it, and this version changes the connector. After the next recipe it sends, RecipeBank says so if the copy is old (under Me → Agent connection, and in the assistant's own answer) and shows how to replace it. If nothing is said, your assistant is up to date.
- **Fewer refusals.** A recipe with times or servings written as "15.0" or "4" was turned away without a reason. Now those are understood, and a refusal says what's wrong.
- **Unreadable words are flagged.** Assistants now write [?] after what they can't read, and that line shows as "not sure". Before, they wrote [unclear], which RecipeBank didn't notice.
- **Better duplicate check.** It compares whole words ("Cake" isn't "Chocolate Cake"), knows short titles, and the same recipe sent twice is one card.
- **The badge on Add keeps up:** it updates when you come back to the app, once a minute while it's open, and as soon as you save or remove a card.
- Someone guessing addresses can no longer stop your assistant, and a removed address says that it was removed.

### ⚖️ Amounts
- **Wrong weights in metric.** Foods were matched by part of a word: butternut squash was weighed as butter, Rice Krispies as rice, panko as breadcrumbs. Whole words count now.

### 🛠 Fixes
- A crash while reading a photo or text in the background no longer takes the whole server down.
- Opening the app offline could show a shared recipe, or the error page of a tunnel that was down. Only the app itself is kept now.
- Sharing a written-out recipe from the phone's share menu keeps the recipe even when it mentions a web page, and says so when it had to be cut.
- Paste text without an AI understands "Title:", "Serves:" and "Notes:" lines.
- A reading no longer fails because the AI wrote a number as text.
- The dinner notification no longer names whose allergy a meal breaks: it shows on a locked phone. It says to open the app instead.

### 🔒 Security
- **Sign-in tries are counted properly.** Someone on the home network could dodge the limit by faking a header. `RECIPEBANK_TRUST_PROXY` is now off unless you turn it on. The built-in remote access needs nothing. If you use your own proxy or tunnel, see the README.
- The server's request log hides keys and private links, and big uploads leave no temporary files behind.

## [0.13.0] - 2026-12-20

### 🔌 Agent connection
- **A badge on the Add tab** shows how many cards from Read later are ready to check, so a recipe an assistant sent is noticed without a notification. It refreshes when you open a page and at most every 20 seconds.
- **The connector can check for duplicates.** A new tool, `check_recipe`, takes a title and returns the titles of saved recipes and Read later cards that match. Assistants are told to call it first and to ask you before sending a recipe that is already there. It returns titles only, never a recipe. Assistants that already added the connector may need it removed and added again to see the new tool.

## [0.12.5] - 2026-12-20

### 🔌 Agent connection
- The Gemini steps no longer ask you to create a skill. The connector alone sends recipes to Read later; the skill only added a shortcut and a fallback. (The one real test had both, so whether the connector works without the skill wasn't tested.) A skill you already made keeps working, and you can delete it in Gemini.

## [0.12.4] - 2026-12-20

### 🔌 Agent connection
- Assistants are now told to leave the summary, notes, course and cuisine empty unless the recipe itself says them, to keep them from adding a description of their own. An assistant may keep its older copy of the connector until you connect it again. A Gemini skill you already made keeps its old text until you make it again from the new message.

## [0.12.3] - 2026-12-20

### 🔌 Agent connection
- The "Send it to myself" button did nothing on a phone it was tried on, so it is gone. The step now says it plainly: copy the address, email it to yourself, open that email on the computer.

## [0.12.2] - 2026-12-20

### 🔌 A guided Agent connection
- **Me → Agent connection is now three steps.** Step 1 makes your connector address (shown once, with a Copy button and a "Send it to myself" button for pasting on a computer). Step 2 asks which assistant you use (Gemini, Claude, ChatGPT or another) and shows only those steps. Step 3 says how to send a recipe and where to check it.
- The first prompt (with the key) is folded away under "Extra", since only assistants that can send web requests need it.
- The steps were not tried yet; the screen says so and points to More → Report a bug.

## [0.12.1] - 2026-12-20

### 🔌 A connector for AI apps
- **"Copy as a skill request (Gemini)".** One message you paste into a Gemini chat: Gemini creates a "RecipeBank helper" skill from it. It has no key or address in it, so there is nothing secret to save. It tells Gemini to add recipes through the RecipeBank connector, to copy amounts exactly, and, if the connector isn't available, to write the recipe out as plain text for you to share to RecipeBank. Whether a skill can use a connected app is not confirmed.

## [0.12.0] - 2026-12-20

### 🔌 A connector for AI apps
- **Connector address.** Some AI apps (Gemini, ChatGPT, Claude's chat) can't send a web request with a key, but can add a custom connector or custom app by address. Me → Agent connection now also shows a connector address when you make a key. It has two tools: send a recipe already put in order, or send the text. Both wait under **Read later** for you to check, as before, and the key can do nothing else.
- **Private address.** The key is inside the connector address, so keep it private; the address is kept out of the server's request log. Making a new key stops the old address.
- **Not tried in a real app yet.** Gemini wants its custom apps added in its web version (US, 18+, English, personal account).

## [0.11.3] - 2026-12-20

### 🤖 Agent connection
- **For assistants that can't connect.** Gemini and many free chat apps can't contact outside websites, so the key can't work with them. The Agent connection screen now has a second prompt for them, with no key and no address in it. It makes the assistant write the recipe in a plain layout, which you then share to RecipeBank (or paste into Add → Paste text) and check before saving.

## [0.11.2] - 2026-12-20

### 🤖 Agent connection
- **A plain-words guide on the screen.** "New to this? How it works" explains what an AI assistant is and the four steps (make a key, copy the prompt, paste it into a new chat, check the result under Read later), and says that some assistants can't contact outside websites.

## [0.11.1] - 2026-12-20

Agent connection: the rules always come from RecipeBank.

### 🤖 Agent connection
- **Every reply points back to the rules.** Answers to an assistant, errors included, now say where `GET /connect/rules` is, and the pasted prompt tells the assistant to read them before every job. The rules live only in RecipeBank, so changing them never means pasting a new prompt.

## [0.11.0] - 2026-12-20

An AI assistant can add recipes for you.

### 🤖 Agent connection
- **Me → Agent connection** makes a private key and a prompt to paste into any AI assistant. The assistant sends a photo, the typed text, or a recipe it has already put in order (from a web page, say); RecipeBank keeps it under **Read later** for you to check and save, and reads photos and text with its own AI.
- **The key does only that.** It can't read, change or delete anything, and nothing reaches the library until you check it. Each person has one key; a new key stops the old one, and "Remove key" ends it.
- The assistant reads the current rules from RecipeBank before each job, so they can change without you pasting a new prompt. Details are in `docs/CONNECT.md`.

## [0.10.2] - 2026-12-20

Metric view weighs more foods, and spoons too.

### ⚖️ Amounts
- **Sour cream, mayonnaise, yogurt, ricotta, cottage cheese, jam and molasses now show in grams** in the Metric view (¾ cup sour cream is 175 g). These use standard averages, so they are close, not exact; amounts you typed in grams stay as typed.
- **Spoons are weighed too** for foods on that list (1 tbsp butter is 14 g). Spices and other foods not on the list stay in spoons.

## [0.10.1] - 2026-12-19

Two fixes for ingredient lines that give a choice, like "1 tbsp fresh or 1 tsp. dried parsley".

### 🛠 Fixes
- **The second amount now scales.** Doubling the recipe used to double only the first amount ("2 tbsp fresh or 1 tsp. dried parsley"); now it reads "2 tsp." too, in US and metric, in the cooking view and the cookbook.
- **No false strict-mode warning on such lines.** A line like the one above was flagged "check sesame / check soy" because the unit word hid that it was plain parsley. Real unknowns (a "mystery blend") are still flagged.

## [0.10.0] - 2026-12-03

A calmer app, and a new Warm theme.

### 🎨 Look
- **Admin and Me are a short list.** Each topic (AI, House settings, Accounts, Backup, Notifications…) is one line you tap to open; one opens at a time, and the page remembers the last one you used.
- **The meal plan is shorter.** One "Plan my week" button, arrows for the week, and one row of small "+ Breakfast / + Lunch / + Dinner" buttons per day in place of an empty row for every meal.
- **Add a recipe** shows its choices as compact tiles on phones, so the form is on the first screen.
- **Editing a recipe** folds the optional details (makes, course, cuisine, heat) under "More details".
- **What's new** shows the newest three versions; older notes are folded.
- **One main button per screen** on the library, Tonight, the pantry and collections; the rest are plainer or under ⋯ More.
- **The recipe page is calmer.** Who can eat it comes first, then one big **Start cooking** button, with **Add to list** and **⋯ More** beside it. Print, share, email, edit, collections and delete are under More. Choosing who's eating folds away (tap "Who's eating … change"), and the star rating moved to the bottom.
- **New Warm theme** (Me → Theme): light cream paper, a terracotta main button and a serif heading.
- **Themes live in one folder** (`web/static/themes/`, one file per theme, with a README saying what each color does). Changing a color no longer needs a rebuild of the CSS.
- A short design guide (`docs/DESIGN.md`) sets the rules the other pages will follow.

## [0.9.11] - 2026-12-03

Slow AI readings no longer fail through remote access.

### 📷 Photos
- **The phone uploads, the server reads.** Reading a photo, reading a card again, or pasting text or a link the AI has to read now works in the background: the phone sends it, gets an answer at once, and asks "done yet?" every few seconds. No single request stays open, so remote access's limit of about 100 seconds (error 524) can't cut a slow reading off any more.
- **Leave the app while it reads.** If the phone doesn't check back for about a minute and a half (screen off, another app), a photo reading goes to **Read later** with a "Ready to check" notification. Coming back to the page says where it went.
- The AI itself is no faster: this only stops slow readings from failing.

## [0.9.10] - 2026-12-02

Reading a photo no longer depends on the phone staying connected.

### 📷 Photos
- **The server finishes reading on its own.** If the phone's screen turns off, you switch apps, or the signal drops while a photo is being read, the server keeps going. The recipe then waits under **Read later** on the Add page as "Ready to check", with a "Ready to check" notification if you turned those on. Before, the reading was thrown away and the phone said "Can't reach RecipeBank". This also covers reads that take longer than the remote-access connection allows (about 100 seconds, shown as error 524).
- **Home & Care photos stay in Home & Care.** Since 0.9.8, a photo read under Home & Care could open as a Kitchen draft.

## [0.9.9] - 2026-12-02

Invite family members with a link, and get told when someone adds a recipe.

### 👪 Family
- **Invite to sign in.** On the Family page, an admin taps **✉️ Invite to sign in** under a person, picks Parent or Kid, and sends the link by text or email. They open it, pick their own username and password, and are signed in, already linked to their allergies and diets. The link works once, for 7 days; making a new one stops the old one. People who already sign in show their username instead.
- Accounts are still listed under Admin, with roles, password resets and removal.

### 🔔 Notifications
- **"Someone added a new recipe"** is a new choice under Me → Phone notifications. It is off until you turn it on, and you're never told about recipes you add yourself.

## [0.9.8] - 2026-12-02

Printed recipe pages can lead back to their website.

### 📷 Photos
- **A printed web address is found and checked.** If the page shows the address it was printed from, RecipeBank opens it. When that site has the recipe in a standard format with the same title, you can choose **Use the website's recipe**, with its exact amounts. Your photos are kept either way. A misread or dead address is simply ignored.
- **A missing page is noticed.** If the page number reads "1/2" and you added one photo, RecipeBank asks if you want to add the other page.
- **Read the card again** (on a saved recipe) already existed and is unchanged.

## [0.9.7] - 2026-12-02

You can pick which camera RecipeBank uses.

### 📷 Photos
- **"Switch camera" button in the camera window.** If your phone's default camera (such as an ultra-wide) is broken or not the one you want, tap it until you see the right one. RecipeBank remembers your pick on that phone. The button only shows when the phone offers more than one camera.

## [0.9.6] - 2026-12-02

The "RecipeBank was updated" banner now shows up on its own.

### 🔧 Fixes
- **The update banner appears within a minute,** even if the app stays open on the screen. Before, it showed only when you switched back to the app.
- **Its Reload button clears the app's saved copies first,** so an installed phone app really loads the new version.

## [0.9.5] - 2026-12-02

The AI page now knows how much graphics memory your computer has.

### 🤖 AI
- **Graphics memory is remembered on the server.** Tell RecipeBank once how much your Ollama computer has (or let it measure), and every phone and computer sees the same answer. The Ollama card and the new AI card use it.
- **The AI card shows it,** and asks when it doesn't know. **Test the models** now measures the card first (up to a minute), or asks you if it can't.
- **Tested models that are too big for the card are marked.** Their time says little because they ran slowly, so judge them by whether they read the card right.
- After updating, open Admin → AI and check the graphics memory line. A measured "at least X GB" is only a minimum and never triggers a warning.

## [0.9.4] - 2026-12-02

A simpler **AI** page in Admin that sets itself up.

### 🤖 AI
- **Admin now opens with one AI card.** It says in plain words what reads words and what reads photos, and whether each is answering.
- **Set up on my computer:** RecipeBank finds Ollama, checks what its graphics card can hold, picks the best text and photo models that fit, tells you how much it will download and asks first. Then it downloads them, switches to them and tests them on a made-up recipe card. If the photo model misses parts of the card, it offers to try a bigger one that fits. If it can only measure a minimum for the card, a menu lets you say how much memory it really has.
- **Use an online service:** pick Google, OpenAI or Claude and paste the key. RecipeBank finds a model the service still has, saves it and tests it. Photos you add are sent to that company to be read.
- **Tested models, best first:** each test is remembered. Models that read the card right and fastest are listed first, with **Use this** to switch.
- **Everything from before is still there** under **Advanced AI settings**: the full form, the Ollama card, the check-up and search by meaning.
- After updating, open Admin and try **Set up on my computer** or **Test the models** once. A real download, the switch and the test afterward have not been run on a server yet.

## [0.9.3] - 2026-12-02

One link for every bug report, and resolved reports can be cleared away without you.

### 🐞 Bug reports
- **Admin → Bug reports link** makes one link that lists every saved report (each lasts 30 days) and opens any of them. It works for 30 days, **Make a link** replaces the old one, and **End the link** stops it. Anyone with it can read the reports, which include recipes, names and allergies, so share it only with whoever is fixing problems.
- **Resolved reports can be deleted through that same link**, so whoever fixes a problem can clear its report and you don't have to. The report form's own **Delete report** button still works too.
- After updating, make the link once in Admin and send it.

## [0.9.2] - 2026-12-01

**Report a bug**, with a link that shows what was happening.

### 🐞 Bug reports
- **More → Report a bug.** Say what went wrong and RecipeBank saves your note with what you did on that screen just before (taps, pages, requests, errors) and the server's recent activity, behind a link that works for 30 days. No sign-in is needed to open it, so it can be sent to whoever is fixing the problem. **Delete report** ends the link at once.
- **The report includes content:** what was typed, and the recipes and AI answers sent and returned, so anyone with the link can read recipes, names and allergies until it expires or is deleted. Passwords, keys and tokens are always hidden, and photos are never kept.
- The activity is kept in memory only: it is cleared when RecipeBank restarts.
- After updating, make a test report from a phone once and open the link from outside your home (Remote access must be on for that).

## [0.9.1] - 2026-12-01

A security update, a safer **From a link**, and handwritten cards that read on a home AI.

### 🔒 Security
- **Reading a recipe page can no longer tie the server up.** A web page built for the purpose could keep RecipeBank busy for a very long time while it read the page. The part that reads pages is updated, and that no longer works.
- **From a link only opens internet addresses.** A link, and the photo a recipe page points to, can no longer lead to this server or to something on your home network, so a recipe link can't be used to look at your router or another app at home. If you keep a recipe page on your own network, open it, copy the recipe and use **Paste text**.
- **Remote access** uses a newer Cloudflare connector (2026.10.7). After updating, look at **Admin → Remote access** once to see it still says connected.

### 🖋️ Handwritten cards on your own AI
- A thinking model on your own server (Qwen 3.5 on Ollama, for example) could spend its whole answer thinking and hand back nothing for a handwritten card. In a test on seven cards, six came back empty and the rest took up to 46 seconds; with the thinking step skipped, all seven read in a few seconds. RecipeBank now asks thinking models on your own server to skip it, and asks again the old way if the server refuses. Hosted services are left as they were.
- Still check the amounts. In the same test the small model misread some fractions and a unit (⅔ cup as ⅓, ¼ lb as ¼ c) without marking them, so look at every amount before saving a handwritten card.

### 🧰 Under the hood
- A newer database library, and two leftover pieces of code removed. Nothing changes on screen.

## [0.9.0] - 2026-11-12

Cards that wait for an AI, a kitchen screen, your meals in your calendar, and search by meaning.

### 📥 Read it later
- When no AI can read a card photo or pasted recipe right now (busy, switched off, a model that won't load, out of allowance), the Add page offers **Read it later**. RecipeBank keeps it, tries again by itself (minutes at first, then every two hours, for two days), and shows it under **📥 Read later** ready to check, with an optional phone notification. Nothing is saved until you check it.

### 📺 Kitchen screen
- Open **your RecipeBank address + /tv** on a TV or tablet: it shows a short code. In cook mode, tap **📺**, type the code, and the screen follows your steps in big text with the step's ingredients and timers. It only shows what your phone sends, and ends after 12 hours.

### 📅 Meal plan in your calendar
- **Me → 📅 Meal plan in your calendar** gives a private link for Google or Apple Calendar: planned meals at the times you choose (dinner 18:00 by default), with a link to the recipe, plus events. **New link** stops the old one. Google needs your outside (remote access) address.

### 🧭 Search by meaning
- **Admin → AI → Search by meaning:** pick an embedding model (Ollama's `nomic-embed-text` downloads in one tap; Gemini and OpenAI have their own). Recipes are indexed in the background; the Recipes search, 🔍 search everything and "What should we eat?" then also find recipes close in meaning. Word matches still come first, and allergy checks never use it.

### Security and upkeep
- Updated `golang.org/x/net` (HTTP/2 fixes). Added a weekly audit (GitHub Actions) and `docs/MAINTENANCE.md`.

## [0.8.0] - 2026-10-07

Photo models on Ollama in a couple of taps, and plainer answers when an AI can't help.

### 📷 Photo models on Ollama, made easy
- The **🦙 Ollama** card has two pickers: **📝 For text** and **📷 For photos**. Each lists the models already on that Ollama first, then ones to download (marked for your graphics card), then **Other model…** to type any name from ollama.com. **Download and use** downloads the model and sets it up in one go.
- The photo picker only offers models that can read photos (Ollama says which), and RecipeBank won't set a text-only model to read photos. **🧹 Installed models** marks them 📷.
- **List models** on Ollama says which models read photos, and the photo model box offers only those.

### Fixes
- When an online AI is busy for a moment (Gemini's "high demand", Claude's "overloaded"), RecipeBank waits a few seconds and asks once more.
- When neither AI can read a photo, it says what went wrong with **each** one: for example, the AI for photos was busy and the main AI's model wouldn't load.
- Ollama's "Failed to load CLIP model" (a photo model's picture reader that wouldn't load) and an online AI's usage limit are explained in plain words, with what to do. The speed test explains them the same way.

Updating: nothing to change in TrueNAS.

## [0.7.1] - 2026-10-07

### Fixes
- When the main AI can't answer (its computer is off, or Ollama can't load its model on the graphics card), the **AI for photos** now organizes the recipe instead, so reading a card finishes as long as one AI works.
- When Ollama can't load a model ("error loading model", "vk::…ErrorInitializationFailed", out of memory), RecipeBank says what that means and what to do: restart the Ollama app, and check its graphics card setting. **Test the AI** says it the same way.

Updating: nothing to change in TrueNAS.

## [0.7.0] - 2026-10-07

A tidier menu in your own order, search everything, and events your guests can join.

### 🧭 A tidier menu, in your order
- **Recipes** has **Kitchen** and **Home & Care** tabs, and the **Pantry** has **Food** and **Supplies** tabs, so there are fewer pages to look through.
- **Add a recipe** is near the front, and **Family** moved under **Me**.
- **Me → Keep it simple → My menu, in order:** move your pages up or down with ↑ ↓ and untick the ones you don't use. The first five are on a phone's bottom bar; on a computer the first four to seven are in the top bar. Everyone has their own order.

### 🔍 Search everything
- The 🔍 in the top bar (or **/** on a computer) searches recipes, what's in the house, the shopping list, your cookbooks' recipes, events, collections, people and the settings pages as you type.

### 🛒 Recipe → shopping list
- **Add to list** now sits in the Ingredients card and opens a list to tick. What the pantry or supplies seem to have starts unticked (with what it matched), and you can tick it anyway.

### 🎉 Events your guests can join
- **🔗 Guest link** on an event: guests open it without an account, say they're coming with their allergies and diets, see the menu marked for them (fine for you, not for you, or ask the cook), and add what they're bringing with the allergens it has.
- You see the guests and their allergies on the event, and every dish is checked for them too. A dish without a recipe is "not sure" for a real allergy unless its cook says it has that allergen.
- Guests never see the family's or each other's allergies, only how many are coming. The link runs out the day after the event, and you can stop it any time.

Updating: nothing to change in TrueNAS. Guests outside your home need the link from RecipeBank's internet address (Admin → Remote access).

## [0.6.1] - 2026-10-07

Fixes for Google Gemini and for recipes the AI organizes.

### Fixes
- **Gemini timed out** ("context deadline exceeded") reading photos: its newer models think before answering, and on a photo that could take more than two minutes. RecipeBank now asks Gemini to think briefly and leaves room for the answer.
- **📋 List models** in Admin → AI (for the main AI and the AI for photos) asks the service which models it has, so you pick a current name instead of guessing (Google retires old Gemini names). Quick setup now suggests a current Gemini model.
- **Ingredient lines are kept as you wrote them.** The AI sometimes shortened lines while organizing a pasted recipe, a web page or a card: "1 1/2 Cup chocolate chips (… half milk chocolate) 340g" came back without its note, and "340g" as a line of its own. Each line is now matched back to what you wrote, so notes, weights and allergy words like "milk chocolate" stay.
- A weight after a food ("chocolate chips 340g") is read as a note, not part of its name.

Updating: nothing to change in TrueNAS. Recipes already saved keep their lines; edit one to put a note back.

## [0.6.0] - 2026-10-07

Show only what your family uses, allergies with exceptions, and better tools for your own AI.

### 🌿 Show only what you use
- **Admin → Features:** turn off what the family doesn't use (the meal plan, shopping list, Home & Care, pantry, collections, bookshelf, events, prices, nutrition, email, share links, kids can help). It's hidden for everyone; nothing is deleted, and turning it back on brings it all back.
- **Me → Keep it simple:** each person can choose which meals their plan shows (for example, only dinner) and leave pages out of their own menu, without changing anything for anyone else.

### 🥜 Allergies with exceptions
- Each allergy on the Family page has **Can have anyway**, for foods made from the allergen that the person's doctor says are fine: highly refined soybean oil or soy lecithin for a soy allergy, highly refined peanut oil for a peanut allergy, or one you type ("almond" for someone allergic only to some tree nuts).
- Only that exact food is let through. Everything else made from the allergen on the line still counts ("soybean oil and soy sauce" is still soy), and cold-pressed, roasted or gourmet oils keep counting.

### 🤖 Your AI, your way
- **A second AI just for photos:** handwritten cards, receipts, the fridge and cookbook indexes go to it first, for example a bigger model on a computer with a stronger graphics card, or an online service. When it can't be reached, the main AI reads the photos. Text stays with the main AI.
- **🦙 Ollama, without a terminal:** find Ollama on your network, see which text and photo models fit your graphics card, download with a progress bar, use a model for text or photos, and delete models you don't use. Brought over from NovelCheck.
- **🩺 AI check-up:** whether each AI is answering (it asks for its models, which costs nothing), what online AI cost this month, newer versions of your Ollama models with an **Update** button, and a **speed test** that times each model on a made-up recipe card and says whether it read it right.
- **Quick setup** fills in the settings for Ollama, LM Studio, Google Gemini, OpenAI or Claude, with prices for the monthly cost.

### Fixes
- On a computer, the top menu no longer scrolls sideways: the main pages are in the bar (more of them on wider screens) and the rest are under **☰ More**.

Updating: nothing to change in TrueNAS. RecipeBank adds what it needs to its database by itself.

## [0.5.1] - 2026-10-06

A fix for taking photos on Android phones.

### Fixes
- Taking a photo of the fridge (or a recipe card, a receipt, a dish or a barcode) could fail with "Unable to complete previous operation due to low memory": the phone closed the browser to make room for its camera app, and the photo was lost. **Take a photo** now uses the camera inside RecipeBank where the browser allows it (over a secure https:// address), so the app never leaves the page.
- Every photo button now has **Choose a photo** next to it, so a picture taken earlier with the phone's camera app always works, even on a plain http:// address.

Updating: nothing to change in TrueNAS.

## [0.5.0] - 2026-10-06

Plan the week in one tap, scan receipts and cookbooks, bring recipes over from other apps, and let the kids help.

### ✨ Plan my week
- On the Plan page, **Plan my week** fills the empty dinners with recipes everyone home that day can eat: ones people liked first, food near its date used up, quicker ones on weeknights, nothing from the last week, and within the weekly budget when prices are known.
- A recipe that makes plenty covers the next night as leftovers. It's a draft: drop any day, **Try again**, or **Add to the plan**.

### 🧾 Scan a receipt
- **Pantry → Scan a receipt:** photograph a store receipt (up to 3 photos for a long one). The AI reads each line; each is matched to a pantry or supply item, or added as new.
- You tick what's right and fix names, amounts and prices before anything is saved. Prices are kept for the budget.

### 🧒 Kids can help
- Every step is marked by what it needs a grown-up for: a knife, a sharp tool, the stove, the oven or hot things, from word lists (never the AI). They lean careful.
- In cook mode, **Kid helper** shows on each step whether a kid can do it. Recipes with steps for kids say **Kids can help**, and the Kitchen can be filtered by it.

### 📖 Bookshelf
- **More → Bookshelf:** add your cookbooks by scanning the barcode on the back (title, author and cover from Open Library) or by hand.
- List each book's recipes with their pages, typed or read by the AI from a photo of the index. Kitchen search shows matches in your cookbooks too ("Lasagna, page 112").
- **Add it** next to a listed recipe photographs the page and links the saved recipe to the book. Recipes show which cookbook and page they came from, and you can set it on any recipe.
- **Still to photograph:** a list of the recipe cards and clippings waiting to be scanned, ticked off when a recipe is saved from one.

### 📦 From another app
- **Add → From another app:** bring all your recipes over from Paprika (.paprikarecipes), Mealie (a backup .zip or recipe .json files) or Tandoor (its export .zip), with their photos. Each recipe is checked for everyone like any other; ones already here are skipped.

### 🔗 Share a recipe with a link
- **Share link** on a recipe makes a read-only page for someone without an account. It shows no names or allergies, runs out after 7 days, and parents can stop sharing at any time.

### 💾 Back up and move recipes
- **Admin → Back up:** download every recipe (Kitchen and Home & Care) with its photos, the collections and the bookshelf as one file. Load it into any RecipeBank, yours after a reinstall or a relative's, to add what it doesn't have yet.

### ✉️ Who may send email
- **Admin → Email → Who can send email:** parents only (the new default) or everyone.

### Fixes
- Saving a recipe drafted from a photo of a dish (Add → From a dish) failed with an error. It saves now.
- Email works right after it's set up, without reloading the page.
- A recipe's cost says how many ingredients had a price in words (phones show no tooltips), and says "No prices yet" instead of "about $0.00".
- The Events list ignores people taken off the Family page, and an event with nobody listed as coming makes the recipe "as written".
- Package sizes like "500g", "1.5 L" and "1 dozen" are understood.

Updating: nothing to change in TrueNAS. The first start of 0.5.0 updates the database by itself (it takes a moment with many recipes).

## [0.4.0] - 2026-10-06

Events, a budget, planned leftovers, email, and how hard a recipe is, plus fixes from going over 0.3.

### 🎉 Events
- **More → Events** for holiday dinners and potlucks: who's coming (family and guests, plus a number of others), the menu, and who brings each dish.
- Every recipe on the menu is checked for everyone coming, and each person sees how many dishes they can eat, with a warning when it's none.
- **Our dishes to the list** buys your own dishes for everyone coming. Print the menu; Tonight mentions an event happening today.

### 💲 Budget
- Give pantry and supply items a price and package size ("$4.50 for 1 lb"); a scanned product's size is filled in from its label.
- The shopping list shows what each priced line costs and how much of your weekly budget is left (**Admin → House settings**: currency and weekly budget).
- Recipes show "about $X to make" from the share of each package they use, and the meal plan shows the week. Both say how many ingredients had a price.

### 🍱 Planned leftovers
- When planning a meal, **Leftovers from…** picks a recipe planned in the last few days. The earlier meal is cooked and bought for both, and the leftovers meal buys nothing. Tonight says "make extra" and "just reheat".

### ✉️ Email
- Email a recipe (with a message) or the shopping list to one address, through your own email account (**Admin → Email**, with a test button and Gmail help).

### 🟢 How hard it is
- Recipes are easy, medium or hard, worked out from active time, steps, ingredients and techniques like kneading or tempering, or set in the editor. Filter the Kitchen by it, or ask smart search for something "easy".

### Fixes
- Metric shows grams for flour, sugar, butter and other things metric cooks weigh (liquids stay in ml, spoons stay spoons).
- Ingredient lines read better: "2 x 400g tins tomatoes", "1 tablespoon + 1 teaspoon sugar", "pinch of salt", "a dash of hot sauce", "can of beans"; "to taste" and "for serving" are notes, not part of the food.

Updating: nothing to change in TrueNAS. RecipeBank adds what it needs to its database by itself.

## [0.3.0] - 2026-10-06

Cooking from what you have, better reading of recipe cards, and a guide for new people.

### 🥕 What can I make?
- Tick what's in the kitchen (the pantry is ticked already), type more, or photograph the fridge and untick anything the AI got wrong.
- Recipes that need least come first, then ones that use up food near its date. Each shows what's missing, swaps already in the kitchen, and **Add what's missing to the list**.

### ↔ Substitute
- On a recipe, tap **Substitute**, then the ingredient you don't have (cumin, buttermilk…): stand-ins with how much to use. Only ideas that suit everyone eating are shown, and what's in the pantry comes first.
- The AI can suggest more ideas; they're checked by the same allergy and diet rules.

### 📷 Reading recipe cards
- Photos stay the right way up, and ⟳ turns any that aren't.
- The AI copies the card word for word first and then organizes it, so amounts aren't lost. Two-column cards are read left column first.
- After every scan RecipeBank checks the recipe against itself: foods the steps use that no line has, lines without an amount, "11/2" that probably means 1 1/2. Until someone taps **Checked against the card**, the recipe is "not sure" for anyone with an allergy.
- **Read the card again** (turned, or with another AI) and keep the new reading only if it's better.
- Lines you fix while checking teach the reader for the next cards (**Admin → AI** lists what it learned).
- Steps that name an allergen no ingredient line has ("stir in the butter") also make a recipe "not sure".

### 🍽️ From a dish
- **Add → From a dish:** photograph a meal to find your recipes like it, or let the AI draft its best guess, checked like any other draft.

### 🍳 We cooked it
- Log a cook with each person's 👍 or 👎 and a note. The recipe shows its history, and Tonight's ideas put what people liked first.

### 🥗 Nutrition estimates
- Calories, protein, carbohydrates, fat, fiber and sodium per serving, from USDA FoodData Central (a free key in **Admin → House settings**). It lists what it couldn't count. Only food names are sent.

### 🖨 Share, print and the family cookbook
- On Android, share a recipe link to RecipeBank from any app.
- Print a recipe, or the whole **family cookbook** (or one collection) with a cover and contents. Save it as a PDF from the print menu.

### 🥫 Pantry
- A scanned barcode shows the package photo: "Is this what you scanned?" Scanning something already in the house asks before counting one more.

### 👋 Getting started and updates
- A short welcome the first time someone opens RecipeBank, and a **Getting started** checklist for whoever set it up.
- When a new version is out, parents see a note and admins can get a phone notification. After an update, everyone sees what's new once; all the notes are under **Me → What's new**.

### Also
- Ingredients in a cleaner layout, with the amounts in their own column.
- Typing "cheddar" counts as cheddar cheese, and bell peppers and garlic salt are no longer counted as always in the kitchen.
- Card abbreviations like "1 T." and "1 t." are read as tablespoon and teaspoon.

Updating: nothing to change in TrueNAS. RecipeBank adds what it needs to its database by itself.

## [0.2.0] - 2026-10-06

A big one: the pantry, shopping, planning the week, and using RecipeBank away from home.

### 🌙 Tonight and the meal plan
- **Tonight** is the new first page: what's planned today, who's eating and anything that doesn't suit them, Start cooking at the planned servings, food in the pantry to use soon, and ideas everyone can eat when dinner isn't planned.
- **Meal plan:** a week of breakfasts, lunches and dinners (a recipe, or a note like "Leftovers"). Pick who's home each day and add guests; every meal is checked for the people actually eating.
- One tap puts the whole week on the shopping list, scaled to the servings you planned.

### 🥫 Pantry and 🧽 Supplies
- What's in the house: food in the **Pantry**, cleaning and bathroom things in **Supplies**. Amounts with quick +/−, where things are kept, use-by dates and a "running low" level.
- **Scan a barcode** (a photo of it works on any address; the live camera on the secure https address) and the open Open Food Facts databases fill in the name and what the label lists. Only the barcode is sent.
- When a recipe line is "not sure" for an allergy and the same product is in your pantry, the recipe shows what its label says; a parent can use that label in one tap.

### 🛒 Shopping list
- One list for the whole family, grouped by store section, ticked as you shop.
- Add a recipe at the servings you picked: amounts for the same food are combined (2 cups + 4 tablespoons of flour = 2 ¼ cups), and what's already in the house is listed under "you probably have".
- Use up the toothpaste and it goes on the list by itself; tick it and clear the list, and it's back in Supplies.
- **Works in the store without signal:** the app opens with the list saved on your phone, and ticks are sent once you're back online.

### 📚 Collections, seasons and feasts
- Collections you fill by hand, or by describing them ("quick dairy-free weeknight dinners"): the AI suggests recipes, RecipeBank's own rules drop anything that breaks a diet, a time limit or "everyone can eat" (and says why), and you tick what to add.
- Seasonal shelves that come round each year: Advent and Christmas baking, St. Nicholas, St. Lucy, Epiphany, Candlemas crêpes, Valentine's, Mardi Gras, **Lent Fridays (meatless)**, St. Patrick, St. Joseph, Easter, summer grilling, back-to-school lunches, fall harvest, Halloween, Thanksgiving, winter comfort food, and **spring cleaning** for Home & Care. Easter, Advent and Thanksgiving dates are worked out each year.

### ✨ Smart search
- Ask the Kitchen a question in plain words: "something quick with chicken everyone can eat". Diets, time limits and "everyone" are checked by RecipeBank itself; the AI picks matching recipes by meaning (without an AI, shared words and the rules decide).

### 🔊 Cook mode voice
- **Read aloud:** each step is read as you go, and finished timers are announced.
- **Listen** (on the secure address): say "next", "back", "repeat" or "timer".

### 🌍 Away from home, and 📱 notifications
- **Remote access** through a free Cloudflare Tunnel, built in: Admin → Remote access, with a step-by-step guide (docs/REMOTE_ACCESS.md). The secure https address also enables live barcode scanning, keeping the screen on while cooking, voice, and notifications.
- **Phone notifications**, chosen per device under Me: cook-mode timers (even with the screen off), food to use soon each morning, something running low, and tonight's dinner each afternoon (times set in Admin).

### ✓ Fixes
- Chicken broth gets broth swaps (not chickpeas); "Broth with Herbs" and "Tuna in Water" are recognized as broth and tuna.
- "1 large egg" instead of "1 large eggs" when amounts are scaled.

## [0.1.2] - 2026-10-05

### 📷 Reading photos with a home AI
- Photos of recipe cards now fit AI models with little working memory (a home AI server often has room for about 4,000 tokens): RecipeBank sends the AI a smaller copy of each photo, and an even smaller one if the AI says it doesn't fit. The full photo is still kept with the recipe.
- If a photo still doesn't fit, the message says what to do (one photo at a time, or more room for the model on the AI server).

### 🗂️ A config folder, like your other apps
- The database can now live in a `/config` folder, the way many TrueNAS apps keep their settings, with `/cache` and `/photos` beside it. The install guide shows the layout (form and YAML).
- Installs from 0.1.0 or 0.1.1 that use `/data` keep working as they are.

## [0.1.1] - 2026-10-05

### 🗂️ Separate folders for data, photos and cache
- RecipeBank can now keep its database, its photos and a cache in three separate folders, so on TrueNAS each can be its own dataset: the database on a fast pool with snapshots, the photos next to your other photos, and the cache somewhere that needs no backup. The install guide shows how (form and YAML).
- The photos and cache folders are optional. Without them everything stays in the data folder as before; add a photos folder later and RecipeBank moves the photos into it by itself (each one is copied and checked first).
- Library cards and recipe pages load smaller copies of photos from the cache, so pages open faster on phones.
- **Admin → House settings → Where files are kept** shows which folder holds what.

## [0.1.0] - 2026-09-29

The first version, for testing.

### 🍲 Recipes
- Add recipes from a link, from photos of a card or cookbook page (the AI reads it), from pasted text, or by typing them in. Every recipe is checked for everyone before it's saved.
- Recipe pages with a servings scaler, US or metric units, steps with timers, your own notes, star ratings and "Make our version" (a copy to change that keeps the original).
- Cook mode: one big step at a time, the ingredients for that step, and timers that ring.
- Library with search and filters: who's eating, only what they can all eat, time, diet, heat, course, cuisine and protein.

### 👪 Family and allergies
- Add everyone who eats with you, with or without an account: allergies (Avoid, Allergic or Severe), diets, dislikes, skin sensitivities and how much heat they like.
- Each recipe shows who it's OK for, who it's not for and why, and who it's not sure for (check the label). Parents can mark a label as checked.
- Swaps are offered only when they work for everyone eating.

### 🧴 Home & Care
- A separate area for home-made cleaners, laundry, toothpaste, mouthwash and more.
- Warnings before you make it: dangerous mixes, what kids mustn't swallow, what's toxic to your pets, surfaces to avoid, and how to store it.

### ⚙️ Setup
- Install on TrueNAS with the Custom App form or with YAML (see docs/TRUENAS.md).
- Admin page for the AI (Ollama on your network or a cloud AI), the allergen list (US or EU), units and accounts.
