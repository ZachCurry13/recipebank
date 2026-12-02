// Admin → AI → "Set up on my computer": finds Ollama, checks the graphics card, picks the best
// text and photo model that fit, asks before downloading, then downloads, switches to them and
// runs the speed test, using the same calls as the Ollama card.
import { get, post, qs } from "./api.js";
import { $, esc } from "./ui.js";

const readVram = (url) => { try { return localStorage.getItem(`rb:vram:${url}`) || ""; } catch { return ""; } };
const have = (srv, name) => srv.models.includes(name) || srv.models.includes(`${name}:latest`);
const spin = (msg) => `<p class="text-sm text-slate-300">⏳ ${esc(msg)}</p>`;
const FITS = ["best_powerful", "best", "powerful", "fits", "cpu_ok"];

// choose picks, for each job, the best model that fits the graphics card.
export function choose(recs) {
  const first = (list, fits) => { for (const f of fits) { const m = list.find((x) => x.fit === f); if (m) return m; } return null; };
  const small = (list) => [...(list.some((m) => m.fit !== "too_big") ? list.filter((m) => m.fit !== "too_big") : list)].sort((a, b) => a.size_gb - b.size_gb)[0];
  return { text: first(recs.text, ["best_powerful", "best", "cpu_ok"]) || small(recs.text),
    photos: first(recs.photos, ["best_powerful", "best"]) || small(recs.photos) };
}

// nextBigger is a larger photo model that fits, to try when the first one missed parts of the test card.
export function nextBigger(recs, current) {
  const cur = recs.photos.find((m) => m.name === current);
  return recs.photos.filter((m) => FITS.includes(m.fit) && (!cur || m.size_gb > cur.size_gb)).sort((a, b) => a.size_gb - b.size_gb)[0];
}

function pull(url, model, show) {
  return new Promise((ok, bad) => {
    post("/api/admin/ollama/pull", { url, model }).then(() => {
      const t = setInterval(async () => {
        const st = await get("/api/admin/ollama/pull").catch(() => null);
        if (!st) return;
        show(st);
        if (!st.active) { clearInterval(t); st.done ? ok() : bad(new Error(st.error || "The download stopped")); }
      }, 1000);
    }, bad);
  });
}

export function ownComputerSetup(box, reload) {
  const say = (html) => { box.innerHTML = html; };
  const retry = (msg) => { say(`<p class="text-sm text-amber-300">${esc(msg)}</p><button type="button" data-go class="btn-secondary mt-2">Try again</button>`);
    $("[data-go]", box).onclick = () => start(); };

  async function start(url = "", vram = "") {
    say(spin("Looking for Ollama…"));
    const f = await get("/api/admin/ollama/find" + qs({ url })).catch((e) => ({ error: e.message }));
    const srv = f.servers?.[0];
    if (!srv) {
      say(`<p class="text-sm text-amber-300">${esc(f.error || "Ollama wasn't found.")} Install the Ollama app (on TrueNAS: Apps → Discover Apps, with its graphics card turned on),
        or type its address and port, usually 11434.</p><div class="mt-2 flex flex-wrap gap-2"><input data-addr class="input min-w-0 flex-1 basis-56" placeholder="e.g. 192.168.1.50:11434">
        <button type="button" data-go class="btn-primary">Look again</button></div>`);
      $("[data-go]", box).onclick = () => start($("[data-addr]", box).value.trim());
      return;
    }
    say(spin("Checking what its graphics card can hold…"));
    const v = vram || readVram(srv.url);
    let g = await get("/api/admin/ollama/gpu" + qs({ url: srv.url, vram_gb: v })).catch((e) => ({ error: e.message }));
    if (!v && !g.error && g.gpu.kind === "unknown" && srv.models.length) { // nothing loaded to measure from: load one briefly
      say(spin("Measuring its graphics card by loading a model for a moment (up to a minute)…"));
      g = await get("/api/admin/ollama/gpu" + qs({ url: srv.url, probe: "1" })).catch((e) => ({ error: e.message }));
    }
    if (g.error || g.gpu.kind === "unknown") {
      say(`<p class="text-sm text-slate-300">I couldn't tell how much graphics memory it has. How much does it have?</p>
        <div class="mt-2 flex flex-wrap gap-2"><select data-mem class="input w-auto"><option value="0">No graphics card</option>
        ${[4, 6, 8, 10, 12, 16, 20, 24, 32, 48].map((n) => `<option value="${n}">${n} GB</option>`).join("")}</select>
        <button type="button" data-go class="btn-primary">Continue</button></div>`);
      $("[data-go]", box).onclick = () => { try { localStorage.setItem(`rb:vram:${srv.url}`, $("[data-mem]", box).value); } catch { /* private mode */ } start(srv.url, $("[data-mem]", box).value); };
      return;
    }
    plan(srv, g);
  }

  function plan(srv, g) {
    const c = choose(g.models);
    const jobs = [["Words and pasted text", c.text, "text"], ["Photos of cards", c.photos, "photos"]];
    const need = jobs.filter(([, m]) => !have(srv, m.name));
    const gb = need.reduce((n, [, m]) => n + m.size_gb, 0);
    say(`<p class="text-sm text-slate-300">Found Ollama ${esc(srv.version)}. ${g.gpu.kind === "none" ? "⚠️ It has no graphics card, so reading will be slow." : "Here is what fits its graphics card best:"}</p>
      <ul class="mt-2 space-y-1 text-sm">${jobs.map(([label, m]) => `<li>${label}: <b>${esc(m.label)}</b> <span class="text-slate-400">(${have(srv, m.name) ? "already downloaded" : `${m.size_gb} GB to download`})</span></li>`).join("")}</ul>
      <p class="mt-2 text-xs text-slate-400">${need.length ? `This downloads about ${gb.toFixed(1)} GB, then switches RecipeBank to these models and tests them.` : "Nothing to download. This switches RecipeBank to these models and tests them."}
        The old choices can be changed back under Advanced.</p>
      ${g.gpu.kind === "at_least" ? `<label class="mt-2 block text-xs text-slate-400">I could only measure the minimum, so these are cautious picks. Its card has more memory:
        <select data-mem class="input ml-1 inline-block w-auto py-1 text-xs"><option value="">keep these picks</option>${[6, 8, 10, 12, 16, 20, 24, 32, 48].map((n) => `<option value="${n}">${n} GB</option>`).join("")}</select></label>` : ""}
      <div class="mt-3 flex flex-wrap gap-2"><button type="button" data-go class="btn-primary">${need.length ? `Download ${gb.toFixed(1)} GB and set up` : "Set up"}</button>
      <button type="button" data-cancel class="btn-ghost">Cancel</button></div>`);
    $("[data-go]", box).onclick = () => run(srv, g, { text: c.text.name, photos: c.photos.name });
    $("[data-cancel]", box).onclick = reload;
    const mem = $("[data-mem]", box);
    if (mem) mem.onchange = () => { if (!mem.value) return; try { localStorage.setItem(`rb:vram:${srv.url}`, mem.value); } catch { /* private mode */ } start(srv.url, mem.value); };
  }

  // run downloads what's missing, switches to the models and tests them; only the jobs in "models" are done.
  async function run(srv, g, models) {
    try {
      const todo = Object.values(models).filter(Boolean).filter((m) => !have(srv, m));
      for (const m of todo) {
        say(`<p class="text-sm text-slate-300">⬇️ Downloading ${esc(m)} (${todo.indexOf(m) + 1} of ${todo.length})…</p><progress max="100" value="0" class="w-full" data-bar></progress><p class="text-xs text-slate-400" data-st></p>`);
        await pull(srv.url, m, (st) => { $("[data-bar]", box).value = Math.round(st.percent || 0); $("[data-st]", box).textContent = `${st.status || "working"} · ${Math.round(st.percent || 0)}%`; });
      }
      say(spin("Switching to the new models…"));
      if (models.text) await post("/api/admin/ollama/use", { url: srv.url, model: models.text, use: "text" });
      if (models.photos) await post("/api/admin/ollama/use", { url: srv.url, model: models.photos, use: "photos" });
      say(spin("Testing them on a made-up recipe card (a minute or two on your own computer)…"));
      await post("/api/admin/aitools/bench", { which: "main" });
      let st;
      do { await new Promise((r) => setTimeout(r, 3000)); st = await get("/api/admin/aitools"); } while (st.benching);
      finish(srv, g, models, st.results || {});
    } catch (e) { retry(`That didn't finish: ${e.message}`); }
  }

  function finish(srv, g, models, results) {
    const rows = Object.values(results).filter((b) => Object.values(models).includes(b.model));
    const photo = rows.find((b) => b.job === "photo" && b.model === models.photos);
    const better = photo && (!photo.read_right || photo.error) ? nextBigger(g.models, models.photos) : null;
    say(`<p class="text-sm font-semibold text-emerald-300">✓ Set up.</p>
      <ul class="mt-1 space-y-1 text-sm">${rows.map((b) => `<li><b>${esc(b.model)}</b> ${b.job === "photo" ? "reading a card photo" : "organizing a card's words"}: ${b.error ? `⚠️ ${esc(b.error)}`
        : `${b.seconds.toFixed(1)} s, ${b.read_right ? "read the test card right" : "⚠️ missed parts of the test card"}`}</li>`).join("")}</ul>
      ${better ? `<p class="mt-2 text-sm text-amber-300">That photo model missed parts. A bigger one that fits your card: <b>${esc(better.label)}</b> (${better.size_gb} GB).</p>` : ""}
      <p class="mt-2 text-xs text-slate-400">Results are kept below, so you can see which model did best.</p>
      <div class="mt-3 flex flex-wrap gap-2">${better ? `<button type="button" data-try class="btn-secondary">Download ${esc(better.label)} and try it</button>` : ""}
      <button type="button" data-done class="btn-primary">Done</button></div>`);
    $("[data-done]", box).onclick = reload;
    if (better) $("[data-try]", box).onclick = () => run(srv, g, { photos: better.name });
  }

  start();
}
