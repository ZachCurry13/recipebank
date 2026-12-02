// The page a family invite link opens (#/join/<token>): pick a username and password.
import { get, post } from "./api.js";
import { esc } from "./ui.js";

// renderJoin fills the join view; signedIn(user) is called once the account exists.
export async function renderJoin(box, token, signedIn) {
  let inv;
  try {
    inv = await get(`/api/join/${encodeURIComponent(token)}`);
  } catch (e) {
    box.innerHTML = `<p class="text-slate-300">${esc(e.message)}</p><a href="/" class="btn-secondary">Sign in</a>`;
    return;
  }
  box.innerHTML = `<h1 class="text-xl font-bold">Welcome, ${esc(inv.name)}</h1>
    <p class="text-sm text-slate-400">Pick a username and password for RecipeBank. You'll use them to sign in on any device.</p>
    <form id="join-form" class="space-y-3">
      <label class="block"><span class="label">Username</span><input name="username" required minlength="2" maxlength="40"
        autocomplete="username" autocapitalize="none" class="input"></label>
      <label class="block"><span class="label">Password (at least 8 characters)</span><input name="password" type="password"
        required minlength="8" autocomplete="new-password" class="input"></label>
      <label class="block"><span class="label">Password again</span><input name="confirm" type="password" required minlength="8"
        autocomplete="new-password" class="input"></label>
      <p id="join-err" class="hidden text-sm text-rose-300"></p>
      <button class="btn-primary w-full">Create my sign-in</button></form>`;
  const f = box.querySelector("#join-form"), err = box.querySelector("#join-err");
  f.onsubmit = async (e) => {
    e.preventDefault();
    err.classList.add("hidden");
    if (f.password.value !== f.confirm.value) {
      err.textContent = "The two passwords don't match.";
      err.classList.remove("hidden");
      return;
    }
    try {
      const user = await post(`/api/join/${encodeURIComponent(token)}`, { username: f.username.value.trim(), password: f.password.value });
      signedIn(user);
    } catch (ex) {
      err.textContent = ex.message;
      err.classList.remove("hidden");
    }
  };
}
