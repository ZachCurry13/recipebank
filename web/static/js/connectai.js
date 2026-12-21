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
        <textarea readonly rows="8" class="input font-mono text-xs">${esc(prompt(made))}</textarea></label>
      ${made ? `<p class="text-sm font-semibold text-emerald-300">Your new key is in the prompt. Copy it now: it is shown only once.</p>` : ""}
      <button type="button" data-copy class="btn-secondary">📋 Copy the prompt</button></div>`;
    $("[data-copy]", box).onclick = async () => {
      const t = $("textarea", box);
      try { await navigator.clipboard.writeText(t.value); toast("Copied"); } catch { t.select(); document.execCommand("copy"); }
    };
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
