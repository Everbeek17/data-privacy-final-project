import unittest

import numpy as np

import ldp


class MechanismTests(unittest.TestCase):
    def test_epsilon_per_vector(self):
        for n_targets in (1, 4, 8):
            p, q = ldp.pq(2, n_targets)
            self.assertAlmostEqual(np.log(p * (1 - q) / ((1 - p) * q)), 2 / n_targets)

    def test_estimates_are_unbiased_including_extreme_distributions(self):
        for probs in ([0.2] * 5, [0, 0, 0, 0, 1], [1, 0, 0, 0, 0]):
            rng = np.random.default_rng(1)
            bands = ldp.synthetic_bands(rng, 100_000, 3, probs)
            est = ldp.estimate(ldp.randomize(rng, bands, 2), 2)
            tru = ldp.truth(bands)
            self.assertLess(np.abs(est["frac"] - tru["frac"]).max(), 4 * est["frac_ci"] / 1.96)
            self.assertLess(abs(est["overall"] - tru["overall"]), 4 * est["overall_ci"] / 1.96)

    def test_interval_coverage_is_near_95_percent(self):
        r = ldp.run_trials(2, 500, 4, 2, [0.1, 0.2, 0.4, 0.2, 0.1], reps=400)
        self.assertGreater(r["coverage"], 0.90)


if __name__ == "__main__":
    unittest.main()
