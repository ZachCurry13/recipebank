// A running note of what happened on this screen (taps, pages, requests, errors),
// kept in memory and attached to a bug report. No imports, so api.js can use it.
// Passwords and secret-looking fields are hidden; photos record only a file name.
const KEEP = 400;
const events = [];
const SECRET = /pass|key|token|secret|auth|cookie|session/i;

export function track(kind, data = {}) {
  events.push({ t: new Date().toISOString(), kind, ...data });
  if (events.length > KEEP) events.shift();
}

export const recentActivity = () => events.slice();

const text = (el) => (el.getAttribute?.("aria-label") || el.textContent || "").trim().replace(/\s+/g, " ").slice(0, 60);

export function watchActivity() {
  document.addEventListener("click", (e) => {
    const el = e.target.closest?.("button, a, summary, label, [role=tab]") || e.target;
    track("click", { tag: el.tagName?.toLowerCase(), text: text(el), id: el.id || undefined, href: el.getAttribute?.("href") || undefined });
  }, true);
  document.addEventListener("change", (e) => {
    const el = e.target;
    const name = el.name || el.id || el.tagName?.toLowerCase();
    const value = el.type === "file" ? [...(el.files || [])].map((f) => `${f.name} (${f.size} bytes)`).join(", ")
      : el.type === "password" || SECRET.test(name) ? "[hidden]" : el.type === "checkbox" ? el.checked : String(el.value).slice(0, 400);
    track("change", { field: name, value });
  }, true);
  addEventListener("hashchange", () => track("page", { hash: location.hash }));
  track("page", { hash: location.hash });
  addEventListener("error", (e) => track("error", { message: e.message, at: `${(e.filename || "").split("/").pop()}:${e.lineno}`, stack: String(e.error?.stack || "").slice(0, 800) }));
  addEventListener("unhandledrejection", (e) => track("error", { message: String(e.reason?.message || e.reason), stack: String(e.reason?.stack || "").slice(0, 800) }));
  addEventListener("online", () => track("network", { online: true }));
  addEventListener("offline", () => track("network", { online: false }));
  const was = console.error;
  console.error = (...a) => { track("console", { message: a.map(String).join(" ").slice(0, 400) }); was.apply(console, a); };
}
