// "Invite to sign in" (Family, admins): a one-time link a family member opens to make their own
// sign-in, already linked to them. The admin never handles their password.
import { post } from "./api.js";
import { $, esc, attempt, busy, sheet, toast } from "./ui.js";

export function inviteSheet(person) {
  const d = sheet(`<div class="space-y-3">
    <div class="flex items-center"><h2 class="min-w-0 break-words text-lg font-semibold">Invite ${esc(person.name)}</h2>
      <button type="button" data-close class="btn-ghost ml-auto" aria-label="Close">✕</button></div>
    <p class="text-sm text-slate-300">You get a link to send by text or email. ${esc(person.name)} opens it and picks a username and
      password. It works once, for 7 days.</p>
    <label class="block"><span class="label">They can</span><select id="inv-role" class="input">
      <option value="editor" ${person.is_kid ? "" : "selected"}>Parent: add and change recipes and people</option>
      <option value="kid" ${person.is_kid ? "selected" : ""}>Kid: read recipes and cook</option></select></label>
    <button type="button" id="inv-make" class="btn-primary w-full">Make the link</button>
    <div id="inv-out"></div></div>`);
  $("#inv-make", d).onclick = (e) => attempt(() => busy(e.currentTarget, "Making…", async () => {
    const res = await post("/api/admin/invites", { person_id: person.id, role: $("#inv-role", d).value });
    const url = location.origin + res.path;
    $("#inv-out", d).innerHTML = `<div class="space-y-2"><input readonly class="input font-mono text-xs" value="${esc(url)}">
      <div class="flex flex-wrap gap-2"><button type="button" id="inv-copy" class="btn-secondary">📋 Copy</button>
      ${navigator.share ? `<button type="button" id="inv-share" class="btn-secondary">📤 Send</button>` : ""}</div>
      <p class="text-xs text-slate-400">Making a new link stops the old one. Only send it to ${esc(person.name)}.</p></div>`;
    $("#inv-copy", d).onclick = () => attempt(async () => { await navigator.clipboard.writeText(url); toast("Copied"); });
    const share = $("#inv-share", d);
    if (share) share.onclick = () => navigator.share({ title: "RecipeBank", text: `Your RecipeBank invite, ${person.name}:`, url }).catch(() => {});
  }));
}
