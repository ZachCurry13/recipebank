// The banner under the header: for parents when a newer RecipeBank is out
// (once per version), and for everyone when the server was updated while
// this page stayed open ("Reload").
import { get } from "./api.js";
import { $ } from "./ui.js";
import { setBadge } from "./nav.js";

const DISMISS_KEY = "recipebank.dismissedUpdate";

function banner(text, action, onDismiss) {
  $("#update-text").textContent = text;
  $("#update-action").innerHTML = action;
  $("#update-banner").classList.remove("hidden");
  $("#update-dismiss").onclick = () => {
    onDismiss?.();
    $("#update-banner").classList.add("hidden");
  };
}

export async function checkForUpdates() {
  let data;
  try {
    data = await get("/api/updates");
  } catch {
    return; // best effort
  }
  const st = data.status;
  let dismissed = null;
  try {
    dismissed = localStorage.getItem(DISMISS_KEY);
  } catch { /* private mode */ }
  if (!st?.update_available || dismissed === st.latest) return;
  banner(`RecipeBank ${st.latest.replace(/^v/, "")} is out (you have ${st.current}).`,
    `<a href="#/whatsnew" class="underline">See what's new</a>`, () => {
      try {
        localStorage.setItem(DISMISS_KEY, st.latest);
      } catch { /* private mode: hidden for now only */ }
    });
}

// watchServerVersion: when the app comes back to the front, and once a minute while it
// stays open, ask which version the server runs; a different one means this page is out of date.
// The same answer says how many recipes wait to be checked (the Add tab's badge).
export function watchServerVersion(loaded) {
  const check = async () => {
    if (document.visibilityState !== "visible") return;
    try {
      const me = await get("/api/me");
      setBadge(me.ready || 0);
      if (!me.version || me.version === loaded || $("#update-reload")) return;
      banner("RecipeBank was updated.", `<button type="button" id="update-reload" class="btn-secondary min-h-0 px-3 py-1 text-sm">Reload</button>`);
      $("#update-reload").onclick = freshReload;
    } catch { /* offline or signed out */ }
  };
  document.addEventListener("visibilitychange", check);
  setInterval(check, 60000);
}

// freshReload drops the app's saved copies and the old service worker, then loads again.
async function freshReload() {
  try {
    for (const k of await caches.keys()) await caches.delete(k);
    for (const r of await navigator.serviceWorker.getRegistrations()) await r.unregister();
  } catch { /* no service worker: a plain reload is enough */ }
  location.reload();
}
