// Game rules: pure functions, no DOM.
export const WINDOW_S = 3; // an opportunity ends with no tap after this many seconds
export const IDEAL_S = 1.5; // the glow reaches the target's edge: ideal tap time

// Integer 0-100, linear decay from the ideal time; 0 if outside the window.
export function scoreTap(tapSeconds) {
  if (tapSeconds < 0 || tapSeconds > WINDOW_S) return 0;
  return Math.round(100 * Math.max(0, 1 - Math.abs(tapSeconds - IDEAL_S) / IDEAL_S));
}

// Final game score: average of the target scores, rounded.
export function finalScore(scores) {
  return Math.round(scores.reduce((a, b) => a + b, 0) / scores.length);
}
