// Admin → AI → "Use an online service": pick Google, OpenAI or Claude, paste the key;
// RecipeBank finds a model that exists, saves it and tests it.
import { post, put } from "./api.js";
import { $, esc } from "./ui.js";
import { PRESETS } from "./aipresets.js";

const SERVICES = ["gemini", "openai", "claude"];
const SKIP = /embed|tts|image|audio|vision-preview|realtime|moderation|whisper|imagen|veo/i;

// pickModel keeps the preset's model if the service still has it, else a likely cheap, fast one.
export function pickModel(want, models) {
  if (!models.length || models.includes(want)) return want;
  const ok = models.filter((m) => !SKIP.test(m));
  return ok.find((m) => /flash|mini|haiku/i.test(m) && !/lite|preview|exp/i.test(m)) || ok.find((m) => /flash|mini|haiku/i.test(m)) || ok[0] || want;
}

export function onlineSetup(box, reload) {
  box.innerHTML = `<div class="space-y-3"><div class="flex flex-wrap gap-2" role="group" aria-label="Service">${SERVICES.map((k, i) =>
      `<label class="pick"><input type="radio" name="svc" value="${k}" class="sr-only" ${i ? "" : "checked"}> ${esc(PRESETS[k].label)}</label>`).join("")}</div>
    <p data-hint class="text-xs text-slate-400"></p>
    <label class="block"><span class="label">API key</span><input data-key type="password" autocomplete="off" class="input"></label>
    <p class="text-xs text-slate-500">Photos you add go to that company to be read, and the service may charge for use. Your key stays on this server.</p>
    <div class="flex flex-wrap gap-2"><button type="button" data-go class="btn-primary">Save and test</button><button type="button" data-cancel class="btn-ghost">Cancel</button></div>
    <p data-out class="text-sm" role="status"></p></div>`;
  const svc = () => $("input[name=svc]:checked", box).value;
  const hint = () => { $("[data-hint]", box).textContent = PRESETS[svc()].hint.replace(/, paste it, then press List models:/, ", paste it below (RecipeBank finds a current model itself):"); };
  box.addEventListener("change", hint);
  hint();
  $("[data-cancel]", box).onclick = reload;
  $("[data-go]", box).onclick = async (e) => {
    const out = $("[data-out]", box), btn = e.currentTarget, p = PRESETS[svc()], key = $("[data-key]", box).value.trim();
    if (!key) { out.textContent = "Paste the key first."; return; }
    btn.disabled = true;
    try {
      out.textContent = "Saving and asking which models it has…";
      await put("/api/admin/settings", { llm_provider: p.provider, llm_base_url: p.base || "", llm_api_key: key });
      const list = await post("/api/admin/ai/models", { which: "llm", provider: p.provider, base_url: p.base || "" });
      const model = pickModel(p.text, list.models || []);
      await put("/api/admin/settings", { llm_model: model, llm_vision_model: "", llm_fallback_model: "", llm_json_mode: String(p.json),
        llm_price_in: p.pin, llm_price_out: p.pout, photo_provider: "" });
      out.textContent = `Testing ${model}…`;
      const r = await post("/api/admin/ai/test");
      out.textContent = `✓ ${model} answered in ${r.seconds.toFixed(1)} seconds.`;
      setTimeout(reload, 1500);
    } catch (err) {
      out.textContent = `That didn't work: ${err.message}`;
      btn.disabled = false;
    }
  };
}
