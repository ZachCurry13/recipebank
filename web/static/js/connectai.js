// Me → Agent connection: a step-by-step guide that lets an AI assistant add recipes to this person's Read later.
// Step 1 makes the connector address (it holds the key, shown once), step 2 is the pick-your-assistant steps,
// step 3 is how to use it. See docs/CONNECT.md.
import { get, post, del } from "./api.js";
import { $, $$, esc, attempt, toast } from "./ui.js";
import { prompt, formatter } from "./connectprompts.js";

const when = (iso) => (iso ? new Date(iso).toLocaleString() : "");

const copyBox = (id, text, label, rows = 5) => `<textarea readonly rows="${rows}" id="${id}" class="input font-mono text-xs" aria-label="${label}">${esc(text)}</textarea>
  <button type="button" data-copy="#${id}" class="btn-secondary">📋 ${label}</button>`;

// Each assistant: name, the steps to connect it, who can (note), how to call it in a chat (use), and how to take
// RecipeBank out again. Read from their own help pages in December 2026; "tried" when someone has done it for real.
const ASSISTANTS = {
  gemini: { name: "Gemini", tried: true,
    steps: ["Open <b>gemini.google.com</b> in a web browser and sign in. The browser on your phone works; the Gemini app can't do this part.",
      "Open the menu, then <b>Settings → Connected Apps</b> (if it isn't there: <b>Personal Intelligence → Connected Apps</b>), and tap <b>Add a custom app</b>.",
      "Paste the address and tap <b>Next</b>. Keep the name RecipeBank and finish. On a phone that window can be wider than the screen: scroll sideways to reach its last button."],
    note: "After that it works in the Gemini app too. Google offers this to people 18 or older in the US, in English, with a personal Google account and History turned on.",
    use: "If Gemini only writes the recipe out, ask it to use the RecipeBank app.",
    remove: "Settings → Connected Apps → RecipeBank → More details → Remove app" },
  claude: { name: "Claude",
    steps: ["Open <b>claude.ai/customize/connectors</b> in a web browser and sign in.",
      "Tap <b>Add</b>, then <b>Add custom connector</b>. Paste the address and tap <b>Continue</b>.",
      "Keep the name RecipeBank, check that it says <b>No sign-in</b>, and tap <b>Add</b>."],
    note: "A free Claude account can have one custom connector.",
    use: "In the chat, turn RecipeBank on under <b>+ → Connectors</b>.",
    remove: "claude.ai/customize/connectors → RecipeBank → the three dots → Remove" },
  chatgpt: { name: "ChatGPT",
    steps: ["Open <b>chatgpt.com/plugins</b> in a web browser and sign in. The ChatGPT app can't do this part.",
      "Tap <b>+</b>, then <b>Add custom MCP server</b>. Name it RecipeBank, paste the address as the <b>Server URL</b>, and choose <b>No authentication</b>.",
      "Tick <b>I understand and want to continue</b>, tap <b>Create as a plugin</b>, then open it and tap <b>+</b> to install it."],
    note: "If you don't see <b>Add custom MCP server</b>, your ChatGPT plan may not have it: use <b>Another one</b> above.",
    use: "In the chat, type <b>@</b> and pick RecipeBank.",
    remove: "chatgpt.com/plugins → RecipeBank" },
  other: { name: "Another one" },
};
const NOT_TRIED = `<p class="text-xs text-slate-400">These steps are from its own help pages; nobody has tried them with RecipeBank yet. If a screen looks different, tap <b>More → Report a bug</b> and say which step.</p>`;

const list = (items) => `<ol class="list-decimal space-y-2 pl-5">${items.map((s) => `<li>${s}</li>`).join("")}</ol>`;

// setUp is step 2 for the picked assistant.
function setUp(a) {
  if (!a.steps) {
    return `<p>If your assistant can't add a connector, it can still read a recipe and write it out for you. Send it this first, or save it as its instructions:</p>
      ${copyBox("agent-format", formatter, "Copy this prompt", 6)}`;
  }
  return `${list(a.steps)}<p class="text-xs text-slate-400">${a.note}</p>${a.tried ? "" : NOT_TRIED}`;
}

function useIt(a) {
  if (!a.steps) {
    return list(["Send your assistant a recipe photo or link.",
      "Share its answer to RecipeBank from your phone's share menu, or copy it into <b>Add → Paste text</b>.",
      "Check every amount against the original, then save."]);
  }
  return list([`Start a new chat, send a recipe photo or link, and say: <b>Add this recipe to RecipeBank.</b> ${a.use}`,
    "If it asks whether it may send it, say yes.",
    "Here, open <b>Add → Read later</b>, tap <b>Check and save</b>, and check every amount against the original."]);
}

// oldNote: the assistant's copy of the connector is older than this RecipeBank's.
const oldNote = (a) => `<div class="box-caution space-y-2"><p class="font-semibold">Your assistant has an older copy of this connector</p>
  <p>It still adds recipes, but it misses what's new. To update it:</p>
  ${list([`In your assistant, remove RecipeBank${a.remove ? ` (${a.name}: ${a.remove})` : ""}.`,
    "Here, tap <b>Make a new address</b> below and copy it.", "Add the new address, as in step 2."])}
  <p class="text-xs">Some assistants update by themselves. Then this note is gone after you next use it.</p></div>`;

export async function renderConnect(box) {
  let made = "", pick = "gemini";
  const paint = async () => {
    const k = await get("/api/apikey");
    const a = ASSISTANTS[pick];
    const addr = made ? `${location.origin}/mcp/${made}` : "";
    const state = !k.has ? "You don't have one yet."
      : k.last_used ? `You have one, and it works: last used ${esc(when(k.last_used))}.`
        : `You made one ${esc(when(k.created))}. Nothing has used it yet.${made ? "" : " If you didn't copy it then, make a new one."}`;
    box.innerHTML = `<div class="card space-y-4">
      ${k.old_connector ? oldNote(a) : ""}
      <p class="text-sm text-slate-300">Let an AI assistant add recipes for you. Send it a photo of a recipe and it appears under <b>Read later</b>. Nothing is in your recipes until you check it and save. Your assistant can only add recipes and look up titles: it can't read, change or delete anything.</p>
      <div class="space-y-2"><h3 class="font-semibold">Step 1 · Make your connector address</h3>
        <p class="text-sm">${state}</p>
        ${made ? `<div class="space-y-2 rounded-lg border border-emerald-700/50 p-3"><p class="text-sm font-semibold text-emerald-300">Copy it now: it is shown only once. Keep it private, it holds your key.</p>
          <input readonly id="agent-addr" class="input font-mono text-xs" value="${esc(addr)}" aria-label="Connector address">
          <button type="button" data-copy="#agent-addr" class="btn-primary">📋 Copy the address</button></div>` : ""}
        <div class="flex flex-wrap gap-2"><button type="button" data-new class="${k.has ? "btn-secondary" : "btn-primary"}">${k.has ? "🔄 Make a new address (stops the old one)" : "Make my address"}</button>
          ${k.has ? `<button type="button" data-off class="btn-ghost">Remove it</button>` : ""}</div></div>
      <div class="space-y-2"><h3 class="font-semibold">Step 2 · Connect your assistant</h3>
        <div class="flex flex-wrap gap-2" role="group" aria-label="Your assistant">${Object.entries(ASSISTANTS).map(([id, x]) =>
          `<button type="button" data-pick="${id}" aria-pressed="${id === pick}" class="pick ${id === pick ? "on" : ""}">${x.name}</button>`).join("")}</div>
        <div class="space-y-2 text-sm text-slate-200">${setUp(a)}</div></div>
      <div class="space-y-2 text-sm"><h3 class="text-base font-semibold">Step 3 · Use it</h3>${useIt(a)}</div>
      <details class="rounded-lg border border-slate-700 p-3 text-sm"><summary class="cursor-pointer font-semibold">Extra: for assistants that can send web requests</summary>
        <div class="mt-2 space-y-2">${made ? copyBox("agent-prompt", prompt(made), "Copy the prompt", 6) : `<p>Make a new address in step 1 to get this prompt. It holds the key, so don't save it as a Gemini skill.</p>`}</div></details></div>`;
    // The folded section's one-line status says so too.
    const hint = k.old_connector && $("summary .text-xs", box.closest("details"));
    if (hint) hint.textContent = "⚠ Your assistant has an older copy: open to update it";
    $$("[data-copy]", box).forEach((b) => (b.onclick = async () => {
      const t = $(b.dataset.copy, box);
      try { await navigator.clipboard.writeText(t.value); } catch { t.select(); document.execCommand("copy"); } // no clipboard on plain http
      toast("Copied");
    }));
    $$("[data-pick]", box).forEach((b) => (b.onclick = () => { pick = b.dataset.pick; paint(); }));
    $("[data-new]", box).onclick = () => attempt(async () => {
      if (k.has && !confirm("The old address stops working. Make a new one?")) return;
      made = (await post("/api/apikey", {})).key;
      await paint();
    });
    const off = $("[data-off]", box);
    if (off) off.onclick = () => {
      if (!confirm("Remove it? Your assistants can't add recipes any more.")) return;
      attempt(async () => {
        await del("/api/apikey");
        made = "";
        await paint();
      }, "Removed");
    };
  };
  await paint();
}
