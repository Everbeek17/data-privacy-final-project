// Outcome adapter: turns this game's scores into the contract outcome
// { bands: [bandIndex per target, in config order] }. A replacement game only
// needs to produce the same outcome shape (see docs/CONTRACT.md).
export function scoresToOutcome(config, scores) {
  if (scores.length !== config.targets.length) throw new Error("score count does not match targets");
  const bands = scores.map((s) => {
    const i = config.bands.findIndex((b) => s >= b.min && s <= b.max);
    if (!Number.isInteger(s) || i < 0) throw new Error("score out of range");
    return i;
  });
  return { bands };
}
