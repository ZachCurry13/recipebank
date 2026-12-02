// Admin → one link that lists every bug report (30 days; a new link replaces the old one).
import { $, esc, attempt, toast } from "./ui.js";
import { post, del } from "./api.js";

export function renderBugAccess(box) {
  box.innerHTML = `<div class="card space-y-3"><h2 class="font-semibold">🐞 Bug reports link</h2>
    <p class="text-sm text-slate-400">One link that lists every saved bug report (each lasts 30 days), to hand to whoever is fixing problems.
      Anyone with it can read the reports, which include recipes, names and allergies. Making a new link ends the old one.</p>
    <div class="flex flex-wrap gap-2"><button type="button" id="bl-new" class="btn-secondary">Make a link</button>
      <button type="button" id="bl-stop" class="btn-ghost">End the link</button></div><div id="bl-out"></div></div>`;
  const out = $("#bl-out", box);
  $("#bl-new", box).onclick = () => attempt(async () => {
    const r = await post("/api/admin/bugs/link");
    const link = location.origin + r.path;
    out.innerHTML = `<input readonly class="input" value="${esc(link)}"><p class="mt-1 text-xs text-slate-500">Works for ${r.days} days.</p>
      <button type="button" class="btn mt-2">Copy link</button>`;
    $("input", out).onclick = (e) => e.target.select();
    $("button", out).onclick = () => navigator.clipboard.writeText(link).then(() => toast("Link copied"), () => $("input", out).select());
  });
  $("#bl-stop", box).onclick = () => attempt(async () => { await del("/api/admin/bugs/link"); out.textContent = ""; }, "Link ended");
}
