// Me: units, theme, a simpler view, password, sign out.
import { put } from "./api.js";
import { $, esc, attempt, featureOn, canManage } from "./ui.js";
import { applyAppearance } from "./appearance.js";
import { signOut } from "./app.js";
import { renderPushCard } from "./push.js";
import { welcome } from "./firstrun.js";
import { renderSimpler } from "./simpler.js";
import { renderCalendar } from "./calendarlink.js";
import { renderConnect } from "./connectai.js";
import { section, wireSections } from "./sections.js";

export function renderProfile(view, params, state) {
  const u = state.user;
  const opt = (v, cur, l) => `<option value="${v}" ${cur === v ? "selected" : ""}>${l}</option>`;
  const house = state.info?.default_units === "metric" ? "metric" : "US";
  view.innerHTML = `
    <h1 class="mb-4 text-2xl font-bold">🙂 ${esc(u.username)}</h1>
    <a href="#/family" class="card mb-4 flex min-w-0 items-center gap-3"><span class="text-3xl" aria-hidden="true">👪</span>
      <span class="min-w-0 flex-1"><span class="block font-semibold">Family</span>
        <span class="block text-sm text-slate-400">Everyone who eats here: their allergies, diets and dislikes, and the pets.</span></span>
      <span class="text-xl text-slate-400" aria-hidden="true">›</span></a>
    <div class="space-y-2">
    ${section("look", "🎨", "Look", "Theme and units", `
      <form id="prefs" class="card space-y-3">
        <label class="block"><span class="label">Units</span><select name="units" class="input">
          ${opt("", u.units, `The house setting (${house})`)}${opt("us", u.units, "US (cups, °F)")}${opt("metric", u.units, "Metric (grams, ml, °C)")}</select></label>
        <label class="block"><span class="label">Theme</span><select name="theme" class="input">
          ${opt("", u.theme, "Match this device")}${opt("dark", u.theme, "Dark")}${opt("light", u.theme, "Light")}${opt("warm", u.theme, "Warm (light, kitchen card)")}</select></label>
        <button class="btn-primary">Save</button>
      </form>`)}
    ${section("push", "🔔", "Phone notifications", "Timers, new recipes, reminders", `<div id="push-card" class="card space-y-3"></div>`)}
    ${section("simpler", "🌿", "Keep it simple", "Hide pages you don't use", `<div id="simpler"></div>`)}
    ${canManage(u) ? section("connect", "🤖", "Agent connection", "Let an AI assistant add recipes", `<div id="connect"></div>`) : ""}
    ${featureOn(state, "plan") ? section("calendar", "📅", "Calendar link", "The meal plan in your phone's calendar", `<div id="calendar"></div>`) : `<div id="calendar" hidden></div>`}
    ${section("password", "🔑", "Password", "", `
      <form id="pw" class="card space-y-3">
        <input name="current" type="password" autocomplete="current-password" required placeholder="Current password" class="input">
        <input name="next" type="password" autocomplete="new-password" required minlength="8" placeholder="New password (at least 8 characters)" class="input">
        <button class="btn-primary">Change password</button>
      </form>`)}
    ${section("help", "❓", "Help", "The welcome tour and what's new", `
    <div class="card space-y-3">
      <div class="flex flex-wrap gap-2"><button type="button" id="welcome" class="btn-secondary">👋 The welcome tour</button>
        <a href="#/whatsnew" class="btn-secondary">🆕 What's new</a>
        ${u.role === "admin" ? `<button type="button" id="setup-guide" class="btn-secondary">🧭 Getting started</button>` : ""}</div></div>`)}
    </div>
    <button id="out" class="btn-ghost mt-4">Sign out</button>`;
  wireSections(view, "me");
  renderSimpler($("#simpler", view), state);
  renderCalendar($("#calendar", view), state).catch(() => {});
  if ($("#connect", view)) renderConnect($("#connect", view)).catch(() => {});
  renderPushCard($("#push-card", view), u).catch(() => {});
  $("#welcome", view).onclick = () => welcome(state);
  const guide = $("#setup-guide", view);
  if (guide) guide.onclick = () => attempt(async () => { await put("/api/admin/guide", { step: "hidden", done: false }); location.hash = "#/tonight"; });
  $("#prefs", view).onsubmit = (e) => {
    e.preventDefault();
    const f = e.target;
    attempt(async () => {
      await put("/api/me/prefs", { units: f.units.value, theme: f.theme.value });
      u.units = f.units.value;
      u.theme = f.theme.value;
      applyAppearance(u);
    }, "Saved");
  };
  $("#pw", view).onsubmit = (e) => {
    e.preventDefault();
    const f = e.target;
    attempt(async () => {
      await put("/api/me/password", { current_password: f.current.value, new_password: f.next.value });
      f.reset();
    }, "Password changed");
  };
  $("#out", view).onclick = signOut;
}
