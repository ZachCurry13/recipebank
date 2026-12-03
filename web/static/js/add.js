// Add a recipe: from a link, photos of a card or page, pasted text, or typed in.
// Every import comes back as an unsaved draft, checked for everyone.
import { post, postJob } from "./api.js";
import { $, $$, esc, attempt, busy, featureOn, toast } from "./ui.js";
import { shrinkPhoto, rotatePhoto } from "./photo.js";
import { editRecipe } from "./editor.js";
import { renderDish } from "./dish.js";
import { renderAppImport } from "./appimport.js";
import { askExtras } from "./photoextras.js";
import { photoPicker, wirePhotoPicker, cameraTip } from "./camera.js";
import { peekPending, clearPending, pendingNote } from "./booklink.js";
import { laterList, offerLater } from "./later.js";

const WAYS = [
  ["link", "🔗", "From a link", "Paste the address of a recipe page."],
  ["photo", "📷", "From photos", "A handwritten card, a cookbook page or a clipping (up to 4 photos)."],
  ["text", "📋", "Paste text", "Copy the recipe from anywhere and paste it here."],
  ["dish", "🍽️", "From a dish", "A photo of a meal: similar recipes, or the AI's best guess."],
  ["app", "📦", "From another app", "Paprika, Mealie or Tandoor: bring all your recipes over."],
  ["type", "✍️", "Type it in", "Start from an empty recipe."],
];

export function renderAdd(view, params, state) {
  const homeOn = featureOn(state, "home");
  const area = params.area === "home" && homeOn ? "home" : "kitchen";
  const ai = state.info?.ai_ready;
  let way = params.way || "link";
  if (way === "dish" && area === "home") way = "link";
  const ways = WAYS.filter(([k]) => k !== "dish" || area === "kitchen");
  let photos = []; // data: URLs
  if (!params.from) clearPending(); // only a cookbook page or a card from the pile sets one
  const draw = () => {
    view.innerHTML = `
      <h1 class="text-2xl font-bold">➕ Add a recipe</h1>
      <p class="mb-4 text-sm text-slate-400">It's checked for everyone before you save it.</p>
      ${pendingNote(peekPending())}
      <div id="later"></div>
      ${homeOn ? `<div class="mb-4 flex flex-wrap gap-2" role="radiogroup" aria-label="Goes in">
        ${[["kitchen", "🍲 Kitchen"], ["home", "🧴 Home & Care"]].map(([a, l]) =>
          `<a href="#/add?area=${a}&way=${way}" class="pick ${area === a ? "on" : ""}">${l}</a>`).join("")}
      </div>` : ""}
      <div class="mb-4 grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-6">${ways.map(([k, ico, label, help]) => `
        <button data-way="${k}" class="card flex min-w-0 items-center gap-2 p-3 text-left sm:block sm:p-4 ${way === k ? "ring-2 ring-emerald-600" : ""}">
          <span class="text-2xl" aria-hidden="true">${ico}</span><span class="min-w-0 text-sm font-semibold sm:block sm:text-base">${label}</span>
          <span class="hidden text-xs text-slate-400 sm:block">${help}</span></button>`).join("")}</div>
      <p class="-mt-2 mb-3 text-xs text-slate-400 sm:hidden">${ways.find(([k]) => k === way)?.[3] || ""}</p>
      <div id="way" class="card space-y-3"></div>`;
    $$("[data-way]", view).forEach((b) => (b.onclick = () => { way = b.dataset.way; draw(); }));
    laterList($("#later", view), view);
    const notFrom = $("#pending-clear", view);
    if (notFrom) notFrom.onclick = () => { clearPending(); draw(); };
    const box = $("#way", view);
    const needAI = !ai ? `<p class="box-caution">This needs the AI, and none is set up yet. An admin can add one under Admin → AI.</p>` : "";
    if (way === "link") {
      box.innerHTML = `<form id="f" class="space-y-3"><label class="block"><span class="label">Recipe page address</span>
        <input name="url" type="url" required class="input" placeholder="https://…" inputmode="url" value="${esc(params.url || "")}"></label>
        <p class="text-xs text-slate-400">Most recipe sites include the recipe in a standard format RecipeBank reads exactly. For other pages the AI reads it${ai ? "" : " (not set up yet)"}.</p>
        <button class="btn-primary">Read the recipe</button></form>`;
      $("#f", box).onsubmit = (e) => { e.preventDefault(); run(e.submitter, "Reading the page…", "/api/import/url", { url: e.target.url.value }); };
    } else if (way === "photo") {
      box.innerHTML = `${needAI}
        <div class="flex flex-wrap gap-2">${photoPicker("card", { choose: "🖼️ Choose photos", multiple: true })}</div>
        ${cameraTip()}
        <p class="text-xs text-slate-400">Lay the card flat in good light. Add the back or the next page as another photo.</p>
        <div id="thumbs" class="flex flex-wrap gap-2">${photos.map((p, i) => `
          <div class="relative"><img src="${p}" alt="Photo ${i + 1}" class="h-28 rounded-lg object-cover">
          <button data-rm="${i}" class="absolute right-1 top-1 rounded-full bg-slate-900/80 px-2 text-sm text-white" aria-label="Remove">✕</button>
          <button data-rot="${i}" class="absolute bottom-1 left-1 rounded-full bg-slate-900/80 px-2 text-sm text-white" aria-label="Turn a quarter turn">⟳</button></div>`).join("")}</div>
        ${photos.length ? `<p class="text-xs text-slate-400">Is the writing the right way up? Tap ⟳ to turn a photo.</p>` : ""}
        <button id="go" class="btn-primary" ${photos.length && ai ? "" : "disabled"}>Read ${photos.length > 1 ? `these ${photos.length} photos` : "the photo"}</button>
        <p class="text-xs text-slate-500">Reading handwriting can take a minute, longer on a home AI server.</p>`;
      wirePhotoPicker(box, "card", (files) => attempt(async () => {
        for (const f of files.slice(0, 4 - photos.length)) photos.push(await shrinkPhoto(f, 2000));
        draw();
      }));
      $$("[data-rm]", box).forEach((b) => (b.onclick = () => { photos.splice(Number(b.dataset.rm), 1); draw(); }));
      $$("[data-rot]", box).forEach((b) => (b.onclick = () => attempt(async () => {
        const i = Number(b.dataset.rot);
        photos[i] = await rotatePhoto(photos[i]);
        draw();
      })));
      $("#go", box).onclick = (e) => run(e.currentTarget, "The AI is reading it…", "/api/import/photo", { images: photos });
    } else if (way === "dish") {
      renderDish(box, view, ai);
    } else if (way === "app") {
      renderAppImport(box, area);
    } else if (way === "text") {
      box.innerHTML = `<form id="f" class="space-y-3"><label class="block"><span class="label">The recipe</span>
        <textarea name="text" rows="12" required class="input" placeholder="Title, ingredients and steps…">${esc(params.text || "")}</textarea></label>
        ${ai ? "" : `<p class="text-xs text-slate-400">Without the AI, put the title first, then a line saying <b>Ingredients</b>, then a line saying <b>Directions</b>.</p>`}
        <button class="btn-primary">Read the recipe</button></form>`;
      $("#f", box).onsubmit = (e) => { e.preventDefault(); run(e.submitter, "The AI is reading it…", "/api/import/text", { text: e.target.text.value }); };
    } else {
      editRecipe(view, { id: 0, area, title: "", summary: "", servings: 0, heat: -1, ingredients: [], steps: [], notes: "",
        storage: "", source_kind: "manual", source_url: "", source_note: "", source_photos: [], photo: "" }, null);
    }
  };
  const run = (btn, label, path, body) => attempt(() => busy(btn, label, async () => {
    try {
      let draft = await postJob(path, { ...body, area });
      const pick = path === "/api/import/photo" ? await askExtras(draft) : "photo";
      if (pick === "more") return; // the photos stay on this screen for the next page
      if (pick === "web") {
        const web = await post("/api/import/url", { url: draft.web_url, area });
        web.recipe.source_photos = draft.recipe.source_photos; // the card photos stay with the recipe
        draft = web;
      }
      editRecipe(view, draft.recipe, draft);
    } catch (e) {
      if (e.data?.kept_later) { // read while the phone was away: it waits under Read later
        photos = [];
        draw();
        toast(e.message);
        return;
      }
      const cut = (e.status === 0 && navigator.onLine !== false) || ([502, 504, 524].includes(e.status) && !e.data?.error); // from the tunnel, not RecipeBank (524: its ~100 s limit)
      if (cut && path === "/api/import/photo") {
        // The connection was cut (screen off, weak signal, or a slow read through the tunnel); the server keeps reading.
        photos = [];
        draw();
        toast("The connection was cut before the reading finished. If the photo reached the server, it keeps reading and the recipe shows up under Read later on this page. If nothing shows up in a few minutes, try again.");
        return;
      }
      if (!e.data?.later) throw e;
      // No AI can read it right now: offer to keep it and read it later.
      const kind = body.text === undefined ? "photo" : "text";
      offerLater($("#way", view), e, { kind, photos: e.data.photos, text: body.text, area }, () => { photos = []; draw(); });
    }
  }));
  draw();
}

