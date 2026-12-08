// On-device randomization. Each target's band is one-hot encoded and every bit is
// flipped independently (unary randomized response) with epsilon_total / N per target.
const TWO32 = 2 ** 32;

export function cryptoUint32() {
  const c = globalThis.crypto;
  if (!c || typeof c.getRandomValues !== "function") {
    throw new Error("crypto.getRandomValues is unavailable; cannot randomize safely");
  }
  return c.getRandomValues(new Uint32Array(1))[0];
}

export function probabilities(config) {
  const e = config.epsilonTotal / config.targets.length / 2;
  const p = Math.exp(e) / (Math.exp(e) + 1);
  return { p, q: 1 - p };
}

// Returns 1 with probability round(prob * 2^32) / 2^32 (finite-precision approximation of prob;
// the error is below 2^-32, so the realized epsilon differs from the ideal one negligibly).
function bernoulli(prob, rand) {
  return rand() < Math.round(prob * TWO32) ? 1 : 0;
}

export function randomizeOutcome(config, outcome, rand = cryptoUint32) {
  const { p, q } = probabilities(config);
  const nb = config.bands.length;
  if (!Array.isArray(outcome.bands) || outcome.bands.length !== config.targets.length) {
    throw new Error("outcome does not match targets");
  }
  const bits = outcome.bands.map((band) => {
    if (!Number.isInteger(band) || band < 0 || band >= nb) throw new Error("band out of range");
    return Array.from({ length: nb }, (_, i) => bernoulli(i === band ? p : q, rand));
  });
  return {
    version: config.version,
    epsilon: config.epsilonTotal,
    targets: config.targets.map((t) => t.id),
    bits,
  };
}
