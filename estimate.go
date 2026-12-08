package main

import "math"

const (
	z           = 1.96 // normal-approximation 95% interval
	minSampleOK = 100  // below this, the dashboard shows a small-sample warning
)

type BandEstimate struct {
	Min        int     `json:"min"`
	Max        int     `json:"max"`
	NoisyCount int     `json:"noisyCount"`
	Count      float64 `json:"count"`    // unbiased, unclipped
	Fraction   float64 `json:"fraction"` // unbiased, unclipped
	FractionCI float64 `json:"fractionCI"`
}

type TargetEstimate struct {
	ID     string         `json:"id"`
	Label  string         `json:"label"`
	Bands  []BandEstimate `json:"bands"`
	Mean   float64        `json:"mean"`
	MeanCI float64        `json:"meanCI"`
}

type Summary struct {
	Version          int              `json:"version"`
	N                int              `json:"n"`
	EpsilonTotal     float64          `json:"epsilonTotal"`
	EpsilonPerTarget float64          `json:"epsilonPerTarget"`
	P                float64          `json:"p"`
	Q                float64          `json:"q"`
	SmallSample      bool             `json:"smallSample"`
	Targets          []TargetEstimate `json:"targets"`
	OverallMean      float64          `json:"overallMean"`
	OverallMeanCI    float64          `json:"overallMeanCI"`
}

// Estimate inverts the unary randomized-response noise. For fraction f_i of band i,
// f_hat = (sum/n - q) / (p - q), with variance pq / (n (p-q)^2) because p = 1-q.
// Intervals describe mechanism noise only (independent randomization), not attendee representativeness.
func Estimate(cfg Config, n int, sums [][]int) Summary {
	eps := cfg.EpsilonPerTarget()
	p := math.Exp(eps/2) / (math.Exp(eps/2) + 1)
	q := 1 / (math.Exp(eps/2) + 1)
	s := Summary{Version: cfg.Version, N: n, EpsilonTotal: cfg.EpsilonTotal, EpsilonPerTarget: eps,
		P: p, Q: q, SmallSample: n < minSampleOK}
	if n == 0 {
		return s
	}
	fn := float64(n)
	se := math.Sqrt(p*q/fn) / (p - q)
	var overall, overallVar float64
	for i, t := range cfg.Targets {
		te := TargetEstimate{ID: t.ID, Label: t.Label}
		var varMean float64
		for b, band := range cfg.Bands {
			frac := (float64(sums[i][b])/fn - q) / (p - q)
			mid := float64(band.Min+band.Max) / 2
			te.Bands = append(te.Bands, BandEstimate{Min: band.Min, Max: band.Max, NoisyCount: sums[i][b],
				Count: frac * fn, Fraction: frac, FractionCI: z * se})
			te.Mean += mid * frac
			varMean += mid * mid * se * se
		}
		te.MeanCI = z * math.Sqrt(varMean)
		s.Targets = append(s.Targets, te)
		overall += te.Mean
		overallVar += varMean
	}
	nt := float64(len(cfg.Targets))
	s.OverallMean = overall / nt
	s.OverallMeanCI = z * math.Sqrt(overallVar) / nt
	return s
}
