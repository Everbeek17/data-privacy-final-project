// End to end: a simulated replacement game (no UI) submits through the real privacy
// module to the real Go server, with no backend changes.
import test from "node:test";
import assert from "node:assert/strict";
import { spawn, spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { randomizeOutcome } from "../web/privacy.js";

const port = 18080 + Math.floor(Math.random() * 1000);
const base = `http://127.0.0.1:${port}`;
const dataDir = mkdtempSync(join(tmpdir(), "dpgame-"));
let server;

test.before(async () => {
  const build = spawnSync("go", ["build", "-o", join(dataDir, "server.exe"), "."], { encoding: "utf8" });
  assert.equal(build.status, 0, build.stderr);
  server = spawn(join(dataDir, "server.exe"), ["-addr", `127.0.0.1:${port}`, "-data", dataDir], { stdio: "ignore" });
  for (let i = 0; i < 50; i++) {
    try {
      await fetch(`${base}/config.json`);
      return;
    } catch {
      await new Promise((r) => setTimeout(r, 100));
    }
  }
  throw new Error("server did not start");
});

test.after(() => {
  server?.kill();
  setTimeout(() => rmSync(dataDir, { recursive: true, force: true }), 300);
});

test("simulated game submits valid randomized reports; dashboard summary reflects them", async () => {
  const config = await (await fetch(`${base}/config.json`)).json();
  const outcome = { bands: config.targets.map(() => 4) };
  for (let i = 0; i < 5; i++) {
    const res = await fetch(`${base}/api/report`, {
      method: "POST",
      body: JSON.stringify(randomizeOutcome(config, outcome)),
    });
    assert.equal(res.status, 204);
  }
  const bad = await fetch(`${base}/api/report`, { method: "POST", body: JSON.stringify({ version: 1 }) });
  assert.equal(bad.status, 400);

  const summary = await (await fetch(`${base}/api/summary`)).json();
  assert.equal(summary.n, 5);
  assert.equal(summary.targets.length, config.targets.length);
  assert.equal(readFileSync(join(dataDir, "reports.csv"), "utf8").trim().split("\n").length, 6);
});
