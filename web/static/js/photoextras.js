// After a photo is read: the page may have printed its web address (offer the website's exact
// recipe) or a page number showing a page is missing (offer to add it).
import { sheet, esc } from "./ui.js";

// askExtras resolves with "web", "more" (go back and add the other page) or "photo" (keep the reading).
export function askExtras(draft) {
  const url = draft.web_url, pm = draft.pages_missing;
  if (!url && !pm) return Promise.resolve("photo");
  return new Promise((resolve) => {
    let host = "";
    try { host = new URL(url).hostname.replace(/^www\./, ""); } catch { /* no address */ }
    const d = sheet(url
      ? `<div class="space-y-3"><h2 class="text-lg font-semibold">Found the original online</h2>
          <p class="text-sm text-slate-300">The page has a web address printed on it, and ${esc(host)} has this recipe in a standard format.
            Its amounts are exact text, with no reading mistakes. Your photos are kept either way.</p>
          <button type="button" data-pick="web" class="btn-primary w-full">Use the website's recipe</button>
          <button type="button" data-pick="photo" class="btn-secondary w-full">Use my photo reading</button></div>`
      : `<div class="space-y-3"><h2 class="text-lg font-semibold">Is there another page?</h2>
          <p class="text-sm text-slate-300">The page number looks like ${pm.have} of ${pm.of}, but you added ${pm.have} photo${pm.have > 1 ? "s" : ""}.
            Without the other page, steps or ingredients may be missing.</p>
          <button type="button" data-pick="more" class="btn-primary w-full">Add the other page</button>
          <button type="button" data-pick="photo" class="btn-secondary w-full">Continue with what I have</button></div>`);
    let picked = "photo";
    d.querySelectorAll("[data-pick]").forEach((b) => (b.onclick = () => { picked = b.dataset.pick; d.close(); }));
    d.addEventListener("close", () => resolve(picked), { once: true });
  });
}
