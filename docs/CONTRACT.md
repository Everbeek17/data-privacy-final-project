# Contract (config version 1)

The public configuration in [config.json](../config.json) is the single source of truth for the game, the privacy module, the server, and the dashboard. Nothing else hardcodes the target count or score bands.

## Config

| Field | Meaning |
| --- | --- |
| `version` | Integer identifying this exact configuration and mechanism. Public; never chosen from gameplay. |
| `epsilonTotal` | Total epsilon per completed game. Each target uses `epsilonTotal / N`, where `N = targets.length`. |
| `targets` | Non-empty list with unique `id`s (plus display `label`/`color`). Order defines report order. |
| `bands` | Contiguous, ordered integer score bands covering 0-100. |

Changing targets, bands, epsilon, or their meaning requires a new `version` and a review of validation, storage, aggregation, dashboard labels, and evaluation. The server refuses to reuse a `data/reports.csv` written with a different config, so versions are never mixed.

## Outcome (on device only, never sent)

`{ "bands": [b_0, ..., b_{N-1}] }` where `b_i` is the index into `config.bands` of target `i`'s integer 0-100 score. Any game (or simulated adapter) that produces this outcome can use the same privacy module and backend. The built-in game scores each target with `round(100 * max(0, 1 - |t - 1.5| / 1.5))` for tap time `t` in seconds (0 if no tap by 3 s).

## Randomization

Each band index is one-hot encoded into `len(bands)` bits, and each bit is independently reported as 1 with probability `p = e^(eps_t/2) / (e^(eps_t/2) + 1)` if the true bit is 1, or `q = 1 - p` if it is 0 (`eps_t = epsilonTotal / N`). Randomness comes from `crypto.getRandomValues` (32-bit draws; the probability is rounded to a multiple of 2^-32, which changes epsilon negligibly). The game fails if it is unavailable.

## Report (the only thing sent: `POST /api/report`)

```json
{ "version": 1, "epsilon": 2, "targets": ["red", "blue", "green", "gold"],
  "bits": [[0,0,1,0,1], [0,0,0,1,0], [0,0,1,0,1], [1,0,0,0,0]] }
```

The server accepts it only if `version`, `epsilon`, the target ids and order, the vector lengths, and the 0/1 values match the config exactly. Unknown fields are rejected.

## Estimation

For band `i` of a target with `n` reports and `s` observed ones: `fraction = (s/n - q) / (p - q)`, `count = n * fraction`. Estimates are unbiased and are never clipped. The standard error of each fraction is `sqrt(pq/n) / (p - q)` (since `p + q = 1`); intervals are 95% normal approximations (`1.96 * SE`) for randomization noise only. Target means use band midpoints; the overall mean is the average of target means (target means are independent given the players' true scores).
