const $ = (id) => document.getElementById(id);
const pct = (x) => `${(100 * x).toFixed(1)}%`;
const num = (x) => x.toFixed(1);

function render(s) {
  const html = [
    `<p>Completed games: <b>${s.n}</b> &middot; total &epsilon; per game: <b>${s.epsilonTotal}</b>` +
      ` (&epsilon; per target: ${s.epsilonPerTarget.toFixed(3)}; p = ${s.p.toFixed(3)}, q = ${s.q.toFixed(3)}) &middot; config v${s.version}</p>`,
  ];
  if (s.smallSample) {
    html.push(`<p class="warn">Small sample (n = ${s.n}): estimates are very noisy. Expect large intervals.</p>`);
  }
  if (s.n > 0) {
    html.push(`<p>Overall average score (approx.): <b>${num(s.overallMean)}</b> &plusmn; ${num(s.overallMeanCI)}</p>`);
    for (const t of s.targets) {
      html.push(`<h2>${t.label}: average ${num(t.mean)} &plusmn; ${num(t.meanCI)}</h2>`);
      html.push("<table><tr><th>Score band</th><th>Est. fraction</th><th>&plusmn; 95%</th><th>Est. count</th></tr>");
      for (const b of t.bands) {
        html.push(
          `<tr><td>${b.min}&ndash;${b.max}</td><td>${pct(b.fraction)}</td><td>${pct(b.fractionCI)}</td><td>${b.count.toFixed(1)}</td></tr>`,
        );
      }
      html.push("</table>");
    }
  }
  $("content").innerHTML = html.join("");
}

async function refresh() {
  try {
    const res = await fetch("/api/summary");
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    render(await res.json());
    $("error").hidden = true;
  } catch (err) {
    $("error").textContent = `Could not load summary: ${err.message}`;
    $("error").hidden = false;
  }
}

refresh();
setInterval(refresh, 3000);
