package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type Target struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Color string `json:"color"`
}

type Band struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

// Config is the public game/mechanism contract (see docs/CONTRACT.md).
type Config struct {
	Version      int      `json:"version"`
	EpsilonTotal float64  `json:"epsilonTotal"`
	Targets      []Target `json:"targets"`
	Bands        []Band   `json:"bands"`
}

func LoadConfig(path string) (Config, error) {
	var c Config
	data, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return c, err
	}
	return c, c.Validate()
}

func (c Config) Validate() error {
	if c.Version < 1 {
		return errors.New("config: version must be >= 1")
	}
	if !(c.EpsilonTotal > 0) {
		return errors.New("config: epsilonTotal must be > 0")
	}
	if len(c.Targets) == 0 {
		return errors.New("config: targets must not be empty")
	}
	seen := map[string]bool{}
	for _, t := range c.Targets {
		if t.ID == "" || seen[t.ID] {
			return fmt.Errorf("config: empty or duplicate target id %q", t.ID)
		}
		seen[t.ID] = true
	}
	if len(c.Bands) < 2 || c.Bands[0].Min != 0 || c.Bands[len(c.Bands)-1].Max != 100 {
		return errors.New("config: bands must cover 0..100 with at least two bands")
	}
	for i, b := range c.Bands {
		if b.Max < b.Min || (i > 0 && b.Min != c.Bands[i-1].Max+1) {
			return errors.New("config: bands must be contiguous and ordered")
		}
	}
	return nil
}

func (c Config) EpsilonPerTarget() float64 { return c.EpsilonTotal / float64(len(c.Targets)) }

// Report is one randomized game: one randomized bit vector per target, in config order.
type Report struct {
	Version int      `json:"version"`
	Epsilon float64  `json:"epsilon"`
	Targets []string `json:"targets"`
	Bits    [][]int  `json:"bits"`
}

// ValidateReport checks a report against the exact public config it must declare.
func (c Config) ValidateReport(r Report) error {
	if r.Version != c.Version {
		return errors.New("wrong config version")
	}
	if r.Epsilon != c.EpsilonTotal {
		return errors.New("wrong epsilon")
	}
	if len(r.Targets) != len(c.Targets) || len(r.Bits) != len(c.Targets) {
		return errors.New("wrong number of targets")
	}
	for i, t := range c.Targets {
		if r.Targets[i] != t.ID {
			return errors.New("target ids do not match config")
		}
		if len(r.Bits[i]) != len(c.Bands) {
			return errors.New("wrong vector length")
		}
		for _, b := range r.Bits[i] {
			if b != 0 && b != 1 {
				return errors.New("bits must be 0 or 1")
			}
		}
	}
	return nil
}
