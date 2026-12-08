"""Seeded simulation of the unary randomized-response mechanism used by the game.

Mirrors web/privacy.js (randomization) and estimate.go (estimation) on synthetic data only.
"""
import numpy as np

BANDS = [(0, 20), (21, 40), (41, 60), (61, 80), (81, 100)]
MIDPOINTS = np.array([(lo + hi) / 2 for lo, hi in BANDS])
K = len(BANDS)
Z = 1.96


def pq(eps_total, n_targets):
    e = eps_total / n_targets / 2
    p = np.exp(e) / (np.exp(e) + 1)
    return p, 1 - p


def synthetic_bands(rng, n_players, n_targets, probs):
    """True band index per player and target, drawn from a public-looking known distribution."""
    return rng.choice(K, size=(n_players, n_targets), p=probs)


def randomize(rng, bands, eps_total):
    """bands: (n, N) ints -> noisy bits (n, N, K). Epsilon is split equally across the N targets."""
    n, n_targets = bands.shape
    p, q = pq(eps_total, n_targets)
    onehot = np.eye(K, dtype=bool)[bands]
    prob = np.where(onehot, p, q)
    return rng.random((n, n_targets, K)) < prob


def estimate(bits, eps_total):
    """Unbiased, unclipped estimates plus 95% half-widths (randomization noise only)."""
    n, n_targets, _ = bits.shape
    p, q = pq(eps_total, n_targets)
    frac = (bits.mean(axis=0) - q) / (p - q)  # (N, K)
    se = np.sqrt(p * q / n) / (p - q)
    means = frac @ MIDPOINTS  # (N,)
    var_means = np.sum(MIDPOINTS**2) * se**2  # per target
    overall = means.mean()
    overall_ci = Z * np.sqrt(n_targets * var_means) / n_targets
    return {"frac": frac, "frac_ci": Z * se, "means": means, "overall": overall, "overall_ci": overall_ci}


def truth(bands):
    """Realized (sample) truth: intervals cover the actual players' values, not the population."""
    n, n_targets = bands.shape
    frac = np.stack([np.bincount(bands[:, t], minlength=K) / n for t in range(n_targets)])
    means = frac @ MIDPOINTS
    return {"frac": frac, "means": means, "overall": means.mean()}


def run_trials(seed, n_players, n_targets, eps_total, probs, reps):
    """Repeat the whole study `reps` times; return error statistics."""
    rng = np.random.default_rng(seed)
    frac_err, overall_est, overall_true, covered = [], [], [], []
    for _ in range(reps):
        bands = synthetic_bands(rng, n_players, n_targets, probs)
        est, tru = estimate(randomize(rng, bands, eps_total), eps_total), truth(bands)
        frac_err.append(est["frac"] - tru["frac"])
        overall_est.append(est["overall"])
        overall_true.append(tru["overall"])
        covered.append(abs(est["overall"] - tru["overall"]) <= est["overall_ci"])
    err = np.array(overall_est) - np.array(overall_true)
    return {
        "n": n_players, "N": n_targets, "eps": eps_total,
        "overall_bias": err.mean(),
        "overall_rmse": np.sqrt((err**2).mean()),
        "frac_rmse": np.sqrt((np.array(frac_err) ** 2).mean()),
        "coverage": np.mean(covered),
    }
