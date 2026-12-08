package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
)

// Store persists randomized reports in a CSV file. Columns: version, epsilon,
// then one column per (target, band) bit named "<targetID>_<bandIndex>".
type Store struct {
	mu   sync.Mutex
	path string
	cfg  Config
}

func (c Config) header() []string {
	h := []string{"version", "epsilon"}
	for _, t := range c.Targets {
		for b := range c.Bands {
			h = append(h, fmt.Sprintf("%s_%d", t.ID, b))
		}
	}
	return h
}

func NewStore(dir string, cfg Config) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{path: filepath.Join(dir, "reports.csv"), cfg: cfg}
	f, err := os.Open(s.path)
	if os.IsNotExist(err) {
		return s, s.write(cfg.header())
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	head, err := csv.NewReader(f).Read()
	if err != nil {
		return nil, fmt.Errorf("%s: unreadable header: %w", s.path, err)
	}
	want := cfg.header()
	if len(head) != len(want) {
		return nil, fmt.Errorf("%s was written with a different config; move it aside to start fresh", s.path)
	}
	for i := range want {
		if head[i] != want[i] {
			return nil, fmt.Errorf("%s was written with a different config; move it aside to start fresh", s.path)
		}
	}
	return s, nil
}

func (s *Store) write(row []string) error {
	f, err := os.OpenFile(s.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	err = w.Write(row)
	w.Flush()
	if err == nil {
		err = w.Error()
	}
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

func (s *Store) Append(r Report) error {
	row := []string{strconv.Itoa(r.Version), strconv.FormatFloat(r.Epsilon, 'g', -1, 64)}
	for _, bits := range r.Bits {
		for _, b := range bits {
			row = append(row, strconv.Itoa(b))
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.write(row)
}

// Totals returns the number of reports and, per target and band, how many reports had that bit set.
func (s *Store) Totals() (int, [][]int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.Open(s.path)
	if err != nil {
		return 0, nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return 0, nil, err
	}
	nb := len(s.cfg.Bands)
	sums := make([][]int, len(s.cfg.Targets))
	for i := range sums {
		sums[i] = make([]int, nb)
	}
	for _, row := range rows[1:] {
		if len(row) != len(s.cfg.header()) {
			return 0, nil, fmt.Errorf("corrupt row in %s", s.path)
		}
		for i := range sums {
			for b := 0; b < nb; b++ {
				if row[2+i*nb+b] == "1" {
					sums[i][b]++
				}
			}
		}
	}
	return len(rows) - 1, sums, nil
}
