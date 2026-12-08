import { WINDOW_S, IDEAL_S, scoreTap, finalScore } from "./rules.js";
import { scoresToOutcome } from "./adapter.js";
import { randomizeOutcome } from "./privacy.js";
import { submitReport } from "./submit.js";

const $ = (id) => document.getElementById(id);
const show = (id) => {
  for (const s of ["intro", "play", "done"]) $(s).hidden = s !== id;
};
const fail = (msg) => {
  $("error").textContent = msg;
  $("error").hidden = false;
};
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

let config;

// One timing opportunity: grow the glow, resolve with the score of the first tap (or 0 at the window end).
function runOpportunity(el) {
  const glow = el.querySelector(".glow");
  return new Promise((resolve) => {
    let finished = false;
    const start = performance.now();
    const finish = (seconds) => {
      if (finished) return;
      finished = true;
      el.removeEventListener("pointerdown", onTap);
      glow.style.width = glow.style.height = "0";
      resolve(scoreTap(seconds));
    };
    const onTap = () => finish((performance.now() - start) / 1000);
    el.addEventListener("pointerdown", onTap);
    const frame = (now) => {
      if (finished) return;
      const t = (now - start) / 1000;
      if (t > WINDOW_S) return finish(Infinity);
      glow.style.width = glow.style.height = `${Math.min(1, t / IDEAL_S) * 100}%`;
      requestAnimationFrame(frame);
    };
    requestAnimationFrame(frame);
  });
}

async function play() {
  $("error").hidden = true;
  show("play");
  $("targets").replaceChildren(
    ...config.targets.map((t) => {
      const el = document.createElement("div");
      el.className = "target";
      el.style.background = t.color;
      el.innerHTML = '<div class="glow"></div>';
      return el;
    }),
  );
  const els = [...$("targets").children];
  const scores = [];
  for (let i = 0; i < els.length; i++) {
    $("progress").textContent = `Target ${i + 1} of ${els.length}`;
    $("feedback").textContent = "";
    els[i].classList.add("active");
    await sleep(500);
    const score = await runOpportunity(els[i]);
    scores.push(score);
    els[i].classList.replace("active", "done");
    $("feedback").textContent = `Score: ${score}`;
    await sleep(800);
  }

  $("final").textContent = finalScore(scores);
  $("status").textContent = "Submitting randomized result...";
  show("done");
  try {
    const report = randomizeOutcome(config, scoresToOutcome(config, scores));
    await submitReport(report);
    $("status").textContent = "Submitted. Only randomized values were sent. Thanks for playing!";
  } catch (err) {
    $("status").textContent = "";
    fail(`Your result was NOT submitted: ${err.message}`);
  }
}

async function init() {
  try {
    const res = await fetch("/config.json");
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    config = await res.json();
    $("start").onclick = () => play().catch((e) => fail(e.message));
    $("again").onclick = () => play().catch((e) => fail(e.message));
  } catch (err) {
    fail(`Could not load game configuration: ${err.message}`);
    $("start").disabled = true;
  }
}

init();
