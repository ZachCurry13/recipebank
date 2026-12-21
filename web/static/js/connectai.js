// Me → Agent connection: a step-by-step guide that lets an AI assistant add recipes to this person's Read later.
// Step 1 makes the connector address (it holds the key, shown once), step 2 is the pick-your-assistant steps,
// step 3 is how to use it. The key can do nothing else. See docs/CONNECT.md.
import { get, post, del } from "./api.js";
import { $, esc, attempt, toast } from "./ui.js";
import { prompt, formatter, skillRequest } from "./connectprompts.js";

const when = (iso) => (iso ? new Date(iso).toLocaleString() : "");
const ASSISTANTS = [["gemini", "Gemini"], ["claude", "Claude"], ["chatgpt", "ChatGPT"], ["other", "Another one"]];
const NOTE = `<p class="text-xs text-slate-400">These steps come from each app's help pages and were not tried yet. If a screen looks different or something fails, tap <b>More → Report a bug</b> and say which step.</p>`;

const copyBox = (id, text, label, rows = 5) => `<textarea readonly rows="${rows}" id="${id}" class="input font-mono text-xs" aria-label="${label}">${esc(text)}</textarea>
  <button type="button" data-copy="#${id}" class="btn-secondary">📋 ${label}</button>`;

// connect: the steps for an assistant that can add a connector by address. addr is the address, or "" when not made now.
const connect = (name, where, extra = "") => `<ol class="list-decimal space-y-3 pl-5">
  <li>Send the address to yourself so you can paste it on a computer. <button type="button" data-send class="btn-secondary mt-1">📤 Send it to myself</button></li>
  <li>On a computer, ${where} Paste the address and click <b>Next</b>. If it asks for a sign-in, a client ID or a secret, stop and report a bug.</li>
  ${extra}</ol>`;

const STEPS = {
  gemini: (made) => connect("Gemini", "open <b>gemini.google.com</b> and sign in. Click <b>Settings</b>, then <b>Connected Apps</b> (or <b>Personal Intelligence</b> if you don't see it), then <b>Add a custom app</b>.", `
    <li>Back in any Gemini chat (your phone is fine), paste this message and send it. Gemini saves a "RecipeBank helper" skill. It has no key in it.
      ${copyBox("agent-skill", skillRequest, "Copy the skill message", 4)}</li>`)
    + `<p class="mt-2 text-xs text-slate-400">Gemini only offers this for people 18 or older in the US, using a personal Google account with History on, in English.</p>`,
  claude: () => connect("Claude", "open <b>claude.ai</b>, click your name, then <b>Settings</b> → <b>Connectors</b> → <b>Add custom connector</b>.")
    + `<p class="mt-2 text-xs text-slate-400">You may need a paid Claude plan for this.</p>`,
  chatgpt: () => connect("ChatGPT", "open <b>chatgpt.com</b>, go to <b>Settings</b> → <b>Connectors</b> (or <b>Apps</b>) and add a custom connector.")
    + `<p class="mt-2 text-xs text-slate-400">This may need a paid ChatGPT plan, and may ask for a sign-in that RecipeBank can't give. If it does, use the "can't connect" way below.</p>`,
  other: () => `<p>If your assistant can't add a connector, it can still read the recipe and write it out for you. Save this in it as a skill or paste it as your first message. Then share its answer to RecipeBank, or paste it into <b>Add → Paste text</b>.</p>
    ${copyBox("agent-format", formatter, "Copy this prompt", 6)}`,
};

export async function renderConnect(box) {
  let made = "", pick = "gemini";
  const paint = async () => {
    const k = await get("/api/apikey");
    const addr = made ? `${location.origin}/mcp/${made}` : "";
    box.innerHTML = `<div class="card space-y-4">
      <p class="text-sm text-slate-300">Let an AI assistant add recipes for you. Send it a photo of a recipe and it appears under <b>Read later</b>. Nothing is saved to your library until you check it. It can't read, change or delete anything else.</p>
      <div class="space-y-2"><h3 class="font-semibold">Step 1 · Make your connector address</h3>
        <p class="text-sm">${k.has ? `You have one, made ${esc(when(k.created))}. ${k.last_used ? `Last used ${esc(when(k.last_used))}.` : "Not used yet."}` : "You don't have one yet."}</p>
        ${made ? `<div class="space-y-2 rounded-lg border border-emerald-700/50 p-3"><p class="text-sm font-semibold text-emerald-300">Copy it now. It is shown only once, and it is private: it holds your key.</p>
          <input readonly id="agent-addr" class="input font-mono text-xs" value="${esc(addr)}" aria-label="Connector address">
          <button type="button" data-copy="#agent-addr" class="btn-secondary">📋 Copy the address</button></div>` : ""}
        <div class="flex flex-wrap gap-2"><button type="button" data-new class="${k.has ? "btn-secondary" : "btn-primary"}">${k.has ? "🔄 Make a new address (stops the old one)" : "Make my address"}</button>
          ${k.has ? `<button type="button" data-off class="btn-ghost">Remove it</button>` : ""}</div></div>
      <div class="space-y-2"><h3 class="font-semibold">Step 2 · Which assistant do you use?</h3>
        <div class="flex flex-wrap gap-2" role="tablist">${ASSISTANTS.map(([id, n]) => `<button type="button" data-pick="${id}" class="pick ${id === pick ? "on" : ""}">${n}</button>`).join("")}</div>
        ${pick !== "other" && !made ? `<p class="rounded-lg border border-amber-700/50 p-2 text-sm text-amber-200">Make your address in step 1 first. It is only shown once, so these steps need it.</p>` : ""}
        <div class="space-y-2 text-sm text-slate-200">${STEPS[pick](made)}</div>${pick === "other" ? "" : NOTE}</div>
      <div class="space-y-2"><h3 class="font-semibold">Step 3 · Use it</h3>
        <ol class="list-decimal space-y-1 pl-5 text-sm"><li>Open a chat with your assistant and send a recipe photo or link. Say "Add this recipe to RecipeBank." If it doesn't use RecipeBank, type <b>@RecipeBank</b> first.</li>
          <li>Open <b>Add → Read later</b> here, check the amounts, and save.</li></ol></div>
      <details class="rounded-lg border border-slate-700 p-3 text-sm"><summary class="cursor-pointer font-semibold">Extra: for assistants that can send web requests</summary>
        <div class="mt-2 space-y-2">${made ? copyBox("agent-prompt", prompt(made), "Copy the prompt", 6) : `<p>Make a new address in step 1 to get this prompt. It holds the key, so don't save it as a Gemini skill.</p>`}</div></details></div>`;
    box.querySelectorAll("[data-copy]").forEach((b) => (b.onclick = async () => {
      const t = $(b.dataset.copy, box);
      try { await navigator.clipboard.writeText(t.value); toast("Copied"); } catch { t.select(); document.execCommand("copy"); }
    }));
    box.querySelectorAll("[data-pick]").forEach((b) => (b.onclick = () => { pick = b.dataset.pick; paint(); }));
    const send = $("[data-send]", box);
    if (send) send.onclick = async () => {
      if (!made) return toast("Make your address in step 1 first", true);
      try { await navigator.share({ title: "RecipeBank connector address", text: addr }); } catch { try { await navigator.clipboard.writeText(addr); toast("Copied. Paste it into a message to yourself."); } catch { /* the address is in step 1 */ } }
    };
    $("[data-new]", box).onclick = () => attempt(async () => {
      if (k.has && !confirm("The old address stops working. Make a new one?")) return;
      made = (await post("/api/apikey", {})).key;
      await paint();
    });
    const off = $("[data-off]", box);
    if (off) off.onclick = () => attempt(async () => {
      if (!confirm("Remove it? Your assistants can't add recipes any more.")) return;
      await del("/api/apikey");
      made = "";
      await paint();
    }, "Removed");
  };
  await paint();
}
