// Admin → AI, the simple front: what each job uses and whether it answers, one-button
// setup (own computer or an online service), and the tested models, best first.
// The full settings stay under "Advanced".
import { get, post } from "./api.js";
import { $, $$, esc, attempt, toast } from "./ui.js";
import { ownComputerSetup } from "./aisetup.js";
import { onlineSetup } from "./aionline.js";

const ONLINE = /googleapis\.com|openai\.com|anthropic\.com/;
const first = (csv) => (csv || "").split(",")[0].trim();
const strip = (u) => (u || "").replace(/\/v1\/?$/, "");
const names = (csv) => (csv || "").split(",").map((m) => m.trim()).filter(Boolean);

// jobs says what reads words and what reads photos, from the saved settings and the health check.
function jobs(s, health) {
  const main = health.ais.find((a) => a.which === "main");
  const photo = health.ais.find((a) => a.which === "photo");
  const rows = [];
  if (main) rows.push(["📝 Words and pasted text", first(s.llm_model), main]);
  if (photo) rows.push(["📷 Photos of cards", first(s.photo_model), photo]);
  else if (main) rows.push(["📷 Photos of cards", first(s.llm_vision_model) || first(s.llm_model), main]);
  return rows;
}

const line = ([label, model, h]) => `<li class="break-words">${h.ok ? "✓" : "⚠️"} ${label}: <b>${esc(model)}</b>${h.ok ? ""
  : ` <span class="text-amber-300">${h.missing?.length ? `doesn't have ${esc(h.missing.join(", "))}` : esc(h.error || "not answering")}</span>`}</li>`;

// ranked: the tested models for a job; ones that answered and read the card right, quickest first.
function ranked(results, job) {
  return Object.values(results).filter((b) => b.job === job)
    .sort((a, b) => Number(!!a.error) - Number(!!b.error) || Number(b.read_right) - Number(a.read_right) || a.seconds - b.seconds);
}

const testedRow = (b, inUse, own) => `<li class="flex flex-wrap items-center gap-x-3 gap-y-1 py-1.5">
  <span class="min-w-0 flex-1 basis-40 break-all font-medium">${esc(b.model)}</span>
  ${b.error ? `<span class="basis-full break-words text-xs text-amber-300">${esc(b.error)}</span>`
    : `<span class="tabular-nums">${b.seconds.toFixed(1)} s</span><span>${b.read_right ? "✓ read it right" : "⚠️ missed parts"}</span>`}
  ${inUse.has(b.model) ? `<span class="chip-info">In use</span>`
    : own && !b.error ? `<button type="button" data-use="${esc(b.model)}" data-job="${b.job}" class="btn-ghost min-h-0 px-2 py-1 text-xs">Use this</button>` : ""}</li>`;

export async function renderAIGuide(box, s, reload) {
  const [health, st] = await Promise.all([get("/api/admin/ai/health").catch(() => ({ ais: [] })), get("/api/admin/aitools").catch(() => ({ results: {} }))]);
  const rows = jobs(s, health);
  const inUse = new Set([first(s.llm_model), ...names(s.llm_vision_model), ...names(s.photo_model)]);
  const own = (s.llm_base_url || "") !== "" && !ONLINE.test(s.llm_base_url);
  const tested = [["text", "📝 Words"], ["photo", "📷 Photos"]].map(([job, name]) => [name, ranked(st.results || {}, job)]).filter(([, l]) => l.length);
  box.innerHTML = `<div class="card space-y-3"><h2 class="font-semibold">🤖 AI</h2>
    ${rows.length ? `<ul class="space-y-1 text-sm">${rows.map(line).join("")}</ul>${health.cost?.total > 0.005 ? `<p class="text-xs text-slate-400">Online AI this month: about $${health.cost.total.toFixed(2)}.</p>` : ""}`
      : `<p class="text-sm text-slate-300">No AI is set up yet. It reads photos of recipe cards and pasted text. Allergy checks never depend on it. Pick one way to start:</p>`}
    <div class="flex flex-wrap gap-2"><button type="button" data-own class="${rows.length ? "btn-secondary" : "btn-primary"}">💻 ${rows.length ? "Set up again on" : "Set up on"} my computer (free, private)</button>
      <button type="button" data-online class="btn-secondary">☁️ Use an online service</button>
      ${rows.length ? `<button type="button" data-test class="btn-ghost">⏱ Test the models</button>` : ""}</div>
    <div data-wizard class="min-w-0"></div>
    ${tested.length ? `<div class="space-y-2"><p class="label mb-0">Tested models, best first</p>${tested.map(([name, list]) => `<div><p class="text-xs text-slate-400">${name}</p>
      <ul class="divide-y divide-slate-800 text-sm">${list.map((b) => testedRow(b, inUse, own)).join("")}</ul></div>`).join("")}</div>` : ""}</div>`;
  const wiz = $("[data-wizard]", box);
  $("[data-own]", box).onclick = () => ownComputerSetup(wiz, reload);
  $("[data-online]", box).onclick = () => onlineSetup(wiz, reload);
  const test = $("[data-test]", box);
  if (test) test.onclick = () => attempt(async () => {
    test.disabled = true;
    for (const h of health.ais) {
      toast(`Testing the ${h.which === "main" ? "main" : "photo"} AI… a model on your own computer can take a few minutes`);
      await post("/api/admin/aitools/bench", { which: h.which });
      let now;
      do { await new Promise((r) => setTimeout(r, 3000)); now = await get("/api/admin/aitools"); } while (now.benching);
    }
    reload();
  });
  $$("[data-use]", box).forEach((b) => (b.onclick = () => attempt(async () => {
    const photoAI = b.dataset.job === "photo" && s.photo_base_url && names(s.photo_model).includes(b.dataset.use);
    await post("/api/admin/ollama/use", { url: strip(photoAI ? s.photo_base_url : s.llm_base_url), model: b.dataset.use, use: b.dataset.job === "photo" ? "photos" : "text" });
    reload();
  }, "Switched")));
}
