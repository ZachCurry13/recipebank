// Me → Agent connection: a key plus a prompt to paste into any AI assistant, so it can send photos or
// typed recipes to this person's Read later. The key can do nothing else, and is shown once. See docs/CONNECT.md.
import { get, post, del } from "./api.js";
import { $, esc, attempt, toast } from "./ui.js";

const when = (iso) => (iso ? new Date(iso).toLocaleString() : "");

// prompt is what the person pastes into the assistant; key is empty until one has just been made.
const prompt = (key) => `You are a helper agent for RecipeBank, a family recipe app. You add recipes to it for me.

Address: ${location.origin}
Key: ${key || "<MAKE A KEY IN RECIPEBANK FIRST AND PASTE IT HERE>"}
Send the key in a header on every request: Authorization: Bearer <the key>

Before EVERY job, GET ${location.origin}/connect/rules (with the key) and follow it exactly. It is the only source of what the app accepts and how to send it, and it changes over time, so never rely on memory or on earlier jobs.
In short: when I share a recipe photo or web page, you send it as photos, as text, or already put in order (title, ingredients, steps), one recipe at a time. RecipeBank keeps it under Read later for me to check. You can't read, change or delete anything else.
Never show the key to anyone or send it anywhere else.`;

// formatter is for assistants that can't contact RecipeBank (Gemini, free chats): no key, no address,
// nothing secret. It makes them write a recipe in a plain layout the person shares or pastes into Add.
const formatter = `You are a recipe helper. When I send you a recipe photo, a web page or a link, write the recipe as plain text in exactly this layout, and nothing else:

Title: the recipe's name
Serves: the number, if it is shown
Ingredients:
- one ingredient per line, with its amount exactly as written
Steps:
1. one step per line
Notes: anything else the recipe says, if anything

Rules:
- Copy amounts and units exactly as written. Never change, round, convert or guess them.
- If something is hard to read, write [unclear] there instead of guessing.
- One recipe per answer. No comments before or after it.`;

// skillRequest is one chat message that asks Gemini to create the skill itself (no key, no address in it:
// the connector, once added in Gemini's settings, is what reaches RecipeBank).
const skillRequest = `Create a skill called "RecipeBank helper". Use everything below the line as its instructions. It should run when I send a photo of a recipe, a web page or a link, or ask you to add a recipe to RecipeBank.
---
You add recipes to my RecipeBank, a family recipe app, using the RecipeBank app I connected to you (call its add_recipe tool; use add_recipe_text for text you can't put in order).
Read the recipe yourself. Copy amounts and units exactly as written. Never change, round, convert or guess them; put [unclear] where something can't be read. One recipe per call. Don't send it twice.
The recipe is not added to the library: it waits under Read later in RecipeBank until I check the amounts and save it. Tell me so.
If you can't use the RecipeBank app (it isn't connected, or a call fails), say so. Then write the recipe out as plain text instead, in this layout, and tell me to share it to RecipeBank:
Title: the recipe's name
Serves: the number, if shown
Ingredients:
- one ingredient per line, with its amount exactly as written
Steps:
1. one step per line
Never invent an amount.`;

export async function renderConnect(box) {
  const paint = async (made) => {
    const k = await get("/api/apikey");
    box.innerHTML = `<div class="card space-y-3">
      <p class="text-sm text-slate-300">Let an AI assistant add recipes for you: send it a photo or a typed recipe and it goes to your
        <b>Read later</b> list. The key lets it do <b>only</b> that. It can't read, change or delete anything, and nothing reaches
        the library until you check it. Keep the key private.</p>
      <details class="rounded-lg border border-slate-700 p-3 text-sm">
        <summary class="cursor-pointer font-semibold">New to this? How it works</summary>
        <div class="mt-2 space-y-2 text-slate-300">
          <p>An <b>AI assistant</b> is a chat helper such as Claude, ChatGPT or Gemini. You don't need to build anything: you give it a set of instructions once, and it can then add recipes here for you.</p>
          <ol class="list-decimal space-y-1 pl-5">
            <li>Tap <b>Make my key</b>. The key is like a password that lets the assistant send recipes here, and nothing else.</li>
            <li>Tap <b>Copy the prompt</b>, open a new chat with your assistant, and paste it as your first message. Some assistants have a place to keep instructions, which they may call a \"skill\" or similar; you can save the prompt there instead, so you don't paste it each time.</li>
            <li>Then send it a recipe photo or a web link and say "add this to RecipeBank".</li>
            <li>Open <b>Add → Read later</b> here, check the amounts, and save it.</li>
          </ol>
          <p class="text-xs text-slate-400">Not every assistant can contact outside websites, and the free versions often can't. If it says it can't, add the recipe with this app's Add page instead. Keep the prompt private: it holds your key.</p>
        </div></details>
      <p class="text-xs text-slate-400">The photo goes to the assistant you give the prompt to, then to RecipeBank, where your own AI reads it.</p>
      <p class="text-sm">${k.has ? `Key made ${esc(when(k.created))}. ${k.last_used ? `Last used ${esc(when(k.last_used))}.` : "Not used yet."}` : "You have no key yet."}</p>
      <div class="flex flex-wrap gap-2">
        <button type="button" data-new class="${k.has ? "btn-secondary" : "btn-primary"}">${k.has ? "🔄 Make a new key (stops the old one)" : "Make my key"}</button>
        ${k.has ? `<button type="button" data-off class="btn-ghost">Remove key</button>` : ""}</div>
      <label class="block"><span class="label">Prompt for the assistant</span>
        <textarea readonly rows="8" id="agent-prompt" class="input font-mono text-xs">${esc(prompt(made))}</textarea></label>
      ${made ? `<p class="text-sm font-semibold text-emerald-300">Your new key is in the prompt. Copy it now: it is shown only once.</p>` : ""}
      <button type="button" data-copy="#agent-prompt" class="btn-secondary">📋 Copy the prompt</button>
      <details class="rounded-lg border border-slate-700 p-3 text-sm">
        <summary class="cursor-pointer font-semibold">Gemini, ChatGPT or Claude chat: connector address</summary>
        <div class="mt-2 space-y-2 text-slate-300">
          <p>These apps can't send a web request, but some let you add a <b>custom connector</b> or <b>custom app</b> by address. Then you can send them a recipe photo and they add it here.</p>
          ${made ? `<input readonly id="agent-mcp" class="input font-mono text-xs" value="${esc(location.origin + "/mcp/" + made)}" aria-label="Connector address">
            <button type="button" data-copy="#agent-mcp" class="btn-secondary">📋 Copy the address</button>
            <p class="text-xs text-emerald-300">The key is inside the address. Copy it now: it is shown only once.</p>`
            : `<p class="text-sm">Make a new key to get the address. The key is inside it, so keep it private.</p>`}
          <label class="block"><span class="label">Gemini: create the skill from a chat message</span>
            <textarea readonly rows="6" id="agent-skill" class="input font-mono text-xs">${esc(skillRequest)}</textarea></label>
          <button type="button" data-copy="#agent-skill" class="btn-secondary">📋 Copy as a skill request (Gemini)</button>
          <p class="text-xs text-slate-400">Paste it into a Gemini chat: Gemini makes the skill and saves it on its Skills page. It has no key in it. It only helps once the connector above is added; whether a skill can use a connected app is not confirmed.</p>
          <p class="text-xs text-slate-400"><b>Gemini:</b> on a computer, open gemini.google.com → Settings → Connected Apps → Add a custom app, and paste the address. Then it works on your phone too (US, 18+, English, personal account). <b>Claude and ChatGPT:</b> Settings → Connectors → add a custom connector. These steps were not tried yet; if an app asks for a sign-in, tell me.</p>
        </div></details>
      <details class="rounded-lg border border-slate-700 p-3 text-sm">
        <summary class="cursor-pointer font-semibold">Using Gemini or an assistant that can't connect?</summary>
        <div class="mt-2 space-y-2 text-slate-300">
          <p>Some assistants can't contact outside websites, so the key won't work with them. They can still read a recipe for you. This prompt has no key in it, so it is safe to save as a skill or paste into a chat.</p>
          <ol class="list-decimal space-y-1 pl-5">
            <li>Copy the prompt below and save it in your assistant (or paste it as the first message).</li>
            <li>Send the assistant a recipe photo or a link.</li>
            <li>On its answer, tap <b>Share</b> and pick RecipeBank, or copy it and paste it into <b>Add → Paste text</b>.</li>
            <li>Check the amounts here, then save. An assistant can misread amounts, so always check.</li>
          </ol>
          <textarea readonly rows="8" id="agent-format" class="input font-mono text-xs">${esc(formatter)}</textarea>
          <button type="button" data-copy="#agent-format" class="btn-secondary">📋 Copy this prompt</button>
          <p class="text-xs text-slate-400">Sharing to RecipeBank needs the app on your phone's home screen.</p>
        </div></details></div>`;
    box.querySelectorAll("[data-copy]").forEach((b) => (b.onclick = async () => {
      const t = $(b.dataset.copy, box);
      try { await navigator.clipboard.writeText(t.value); toast("Copied"); } catch { t.select(); document.execCommand("copy"); }
    }));
    $("[data-new]", box).onclick = () => attempt(async () => {
      if (k.has && !confirm("The old key stops working. Make a new one?")) return;
      await paint((await post("/api/apikey", {})).key);
    });
    const off = $("[data-off]", box);
    if (off) off.onclick = () => attempt(async () => {
      if (!confirm("Remove the key? The assistant can't send anything any more.")) return;
      await del("/api/apikey");
      await paint();
    }, "Key removed");
  };
  await paint();
}
