// Folded sections for long settings pages (Admin, Me): one line each with what it is for,
// opened one at a time, and the open one remembered on this device (docs/DESIGN.md, rule 3).

// section is one folded block; body is its HTML (cards inside it lose their own frame).
export const section = (id, icon, title, hint, body) => `
  <details class="fold card" name="fold" data-fold="${id}">
    <summary class="fold-head"><span class="text-xl" aria-hidden="true">${icon}</span>
      <span class="min-w-0 flex-1"><span class="block font-semibold">${title}</span>
        ${hint ? `<span class="block text-xs text-slate-400">${hint}</span>` : ""}</span>
      <span class="fold-mark text-slate-500" aria-hidden="true">›</span></summary>
    <div class="fold-body">${body}</div>
  </details>`;

// wireSections opens the section last used on this page (or first, when none was) and remembers the choice.
export function wireSections(view, page, first = "") {
  const key = `rb:fold:${page}`;
  let open = first;
  try { open = localStorage.getItem(key) ?? first; } catch { /* private mode */ }
  view.querySelectorAll("details.fold").forEach((d) => {
    if (d.dataset.fold === open) d.open = true;
    d.addEventListener("toggle", () => {
      if (d.open) view.querySelectorAll("details.fold").forEach((o) => { if (o !== d) o.open = false; });
      try { localStorage.setItem(key, d.open ? d.dataset.fold : ""); } catch { /* private mode */ }
    });
  });
}
