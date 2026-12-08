import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { scoreTap, finalScore } from "../web/rules.js";
import { scoresToOutcome } from "../web/adapter.js";
import { randomizeOutcome, probabilities, cryptoUint32 } from "../web/privacy.js";

const config = JSON.parse(readFileSync(new URL("../config.json", import.meta.url)));

test("scoring follows the linear-decay rule", () => {
  assert.equal(scoreTap(1.5), 100);
  assert.equal(scoreTap(0), 0);
  assert.equal(scoreTap(3), 0);
  assert.equal(scoreTap(0.75), 50);
  assert.equal(scoreTap(Infinity), 0);
  assert.equal(finalScore([100, 0, 0, 1]), 25);
});

test("adapter maps scores to band indices at the boundaries", () => {
  const cfg = { ...config, targets: [{ id: "a" }, { id: "b" }, { id: "c" }, { id: "d" }] };
  assert.deepEqual(scoresToOutcome(cfg, [0, 20, 21, 100]).bands, [0, 0, 1, 4]);
  assert.throws(() => scoresToOutcome(cfg, [0, 0, 0]));
  assert.throws(() => scoresToOutcome(cfg, [0, 0, 0, 101]));
});

test("randomized report has one vector per configured target, for any target count", () => {
  for (const n of [1, 4, 9]) {
    const cfg = { ...config, targets: Array.from({ length: n }, (_, i) => ({ id: `t${i}` })) };
    const report = randomizeOutcome(cfg, { bands: Array(n).fill(2) });
    assert.equal(report.bits.length, n);
    assert.ok(report.bits.every((v) => v.length === cfg.bands.length));
    assert.deepEqual(report.targets, cfg.targets.map((t) => t.id));
  }
});

test("bit flip frequencies match p and q", () => {
  const { p, q } = probabilities(config);
  const e = config.epsilonTotal / config.targets.length / 2;
  assert.ok(Math.abs(p - Math.exp(e) / (Math.exp(e) + 1)) < 1e-12);
  const trials = 20000;
  const ones = Array(config.bands.length).fill(0);
  for (let i = 0; i < trials; i++) {
    randomizeOutcome(config, { bands: config.targets.map(() => 3) }).bits[0].forEach((b, j) => (ones[j] += b));
  }
  ones.forEach((c, j) => {
    const expected = j === 3 ? p : q;
    assert.ok(Math.abs(c / trials - expected) < 0.02, `bit ${j}: ${c / trials} vs ${expected}`);
  });
});

test("randomizer rejects invalid outcomes and a missing CSPRNG", () => {
  assert.throws(() => randomizeOutcome(config, { bands: [0] }));
  assert.throws(() => randomizeOutcome(config, { bands: config.targets.map(() => 9) }));
  const original = Object.getOwnPropertyDescriptor(globalThis, "crypto");
  Object.defineProperty(globalThis, "crypto", { value: undefined, configurable: true });
  try {
    assert.throws(() => cryptoUint32(), /unavailable/);
  } finally {
    Object.defineProperty(globalThis, "crypto", original);
  }
});
