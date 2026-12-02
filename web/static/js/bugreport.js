// "Report a bug": the person says what went wrong; the app saves that with the
// recent activity on this screen and on the server, behind a link good for 30 days.
import { $, esc, sheet, toast, attempt, busy } from "./ui.js";
import { post, del } from "./api.js";
import { recentActivity } from "./activity.js";

function context() {
  return {
    page: location.hash, browser: navigator.userAgent, screen: `${innerWidth}x${innerHeight}`,
    online: navigator.onLine, installed: matchMedia("(display-mode: standalone)").matches,
    now: new Date().toString(), events: recentActivity(),
  };
}

function done(r) {
  const link = location.origin + r.path;
  const d = sheet(`<h2 class="text-lg font-semibold">Report saved</h2>
    <p class="mt-2 text-sm text-slate-300">Share this link. It works for ${r.days} days.</p>
    <input id="bug-link" readonly class="input mt-2" value="${esc(link)}">
    <p class="mt-2 text-xs text-slate-500">Anyone with the link can read the report: what you typed, recipes, names and allergies the app handled. Passwords and AI keys are never included. Delete it when it's no longer needed.</p>
    <div class="mt-3 flex flex-wrap gap-2"><button type="button" id="bug-copy" class="btn">Copy link</button>
    <button type="button" id="bug-del" class="btn-ghost">Delete report</button><button type="button" data-close class="btn-ghost ml-auto">Close</button></div>`);
  $("#bug-link", d).onclick = (e) => e.target.select();
  $("#bug-copy", d).onclick = () => navigator.clipboard.writeText(link).then(() => toast("Link copied"), () => { $("#bug-link", d).select(); toast("Press copy on the selected link"); });
  $("#bug-del", d).onclick = () => attempt(async () => { await del("/api/bug/" + r.token); d.close(); }, "Report deleted");
}

export function openBugReport() {
  const d = sheet(`<h2 class="text-lg font-semibold">🐞 Report a bug</h2>
    <p class="mt-2 text-sm text-slate-300">Say what went wrong, then send. The report includes what you did on this screen just before.</p>
    <textarea id="bug-note" rows="4" class="input mt-2" placeholder="What happened? What did you expect?"></textarea>
    <div class="mt-3 flex gap-2"><button type="button" id="bug-send" class="btn">Create report</button><button type="button" data-close class="btn-ghost">Cancel</button></div>`);
  $("#bug-note", d).focus();
  $("#bug-send", d).onclick = (e) => busy(e.currentTarget, "Saving…", async () => {
    const note = $("#bug-note", d).value.trim();
    if (!note) return toast("Say what went wrong first.", true);
    const r = await attempt(() => post("/api/bug", { note, client: context() }));
    if (r) done(r);
  });
}

// Anything marked data-bug (More menu) opens the form.
document.addEventListener("click", (e) => { if (e.target.closest?.("[data-bug]")) openBugReport(); });
