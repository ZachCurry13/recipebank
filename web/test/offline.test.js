// What the service worker (static/sw.js) keeps for opening the app without signal, run with a stand-in browser.
import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import vm from "node:vm";

const source = fs.readFileSync(new URL("../static/sw.js", import.meta.url), "utf8");
const origin = "https://recipes.example.com";

// open visits a page through the service worker: what the person gets, and what was kept.
async function open(path, fetch) {
  const kept = [], on = {};
  const caches = { open: async () => ({ put: async (key) => kept.push(key) }), match: async () => "the kept app" };
  vm.runInNewContext(source, { self: { addEventListener: (name, fn) => { on[name] = fn; } }, location: { origin }, caches, fetch, URL });
  let answer;
  on.fetch({ request: { url: origin + path, method: "GET", mode: "navigate" }, respondWith: (a) => { answer = a; } });
  const got = await answer;
  await new Promise((done) => setTimeout(done)); // keeping a page isn't waited for
  return { got, kept };
}
const page = (status) => async () => new Response("page", { status });

test("only the app's own page is kept", async () => {
  assert.deepEqual((await open("/", page(200))).kept, ["/"]);
  assert.deepEqual((await open("/s/shared-recipe", page(200))).kept, []);
  assert.deepEqual((await open("/", page(502))).kept, [], "a tunnel's error page");
});

test("without signal the kept app opens", async () => {
  assert.equal((await open("/", async () => { throw new TypeError("offline"); })).got, "the kept app");
});
