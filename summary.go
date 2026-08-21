package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Trace is one request observation from a JSONL stream.
type Trace struct {
	Route      string  `json:"route"`
	Method     string  `json:"method"`
	Status     int     `json:"status"`
	DurationMS float64 `json:"duration_ms"`
}

// GroupSummary holds latency statistics for one grouping key.
type GroupSummary struct {
	Group         string             `json:"group"`
	Count         int                `json:"count"`
	MinMS         float64            `json:"min_ms"`
	MaxMS         float64            `json:"max_ms"`
	MeanMS        float64            `json:"mean_ms"`
	PercentilesMS map[string]float64 `json:"percentiles_ms"`
}

// ScanStats records how many input lines were seen and accepted.
type ScanStats struct {
	Lines    int `json:"lines"`
	Accepted int `json:"accepted"`
	Skipped  int `json:"skipped"`
}

// Summarizer accumulates durations under a selected grouping key.
type Summarizer struct {
	groupBy     string
	percentiles []float64
	values      map[string][]float64
}

// NewSummarizer validates the grouping key and percentile list.
func NewSummarizer(groupBy string, percentiles []float64) (*Summarizer, error) {
	switch groupBy {
	case "route", "method", "status":
	default:
		return nil, fmt.Errorf("unsupported group %q", groupBy)
	}
	if len(percentiles) == 0 {
		return nil, fmt.Errorf("at least one percentile is required")
	}
	for _, p := range percentiles {
		if math.IsNaN(p) || p < 0 || p > 100 {
			return nil, fmt.Errorf("invalid percentile %v", p)
		}
	}
	return &Summarizer{
		groupBy:     groupBy,
		percentiles: append([]float64(nil), percentiles...),
		values:      make(map[string][]float64),
	}, nil
}

// Add records one trace under the configured grouping key.
func (s *Summarizer) Add(t Trace) {
	key := s.key(t)
	s.values[key] = append(s.values[key], t.DurationMS)
}

func (s *Summarizer) key(t Trace) string {
	switch s.groupBy {
	case "method":
		if strings.TrimSpace(t.Method) == "" {
			return "(unknown)"
		}
		return t.Method
	case "status":
		if t.Status == 0 {
			return "(unknown)"
		}
		return strconv.Itoa(t.Status)
	default:
		if strings.TrimSpace(t.Route) == "" {
			return "(unknown)"
		}
		return t.Route
	}
}

// Summaries returns sorted statistics for every observed group.
func (s *Summarizer) Summaries() []GroupSummary {
	out := make([]GroupSummary, 0, len(s.values))
	for group, values := range s.values {
		sort.Float64s(values)
		var sum float64
		for _, value := range values {
			sum += value
		}
		gs := GroupSummary{
			Group:         group,
			Count:         len(values),
			MinMS:         values[0],
			MaxMS:         values[len(values)-1],
			MeanMS:        sum / float64(len(values)),
			PercentilesMS: make(map[string]float64, len(s.percentiles)),
		}
		for _, p := range s.percentiles {
			gs.PercentilesMS[percentileLabel(p)] = percentile(values, p)
		}
		out = append(out, gs)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Group < out[j].Group })
	return out
}

// ScanTraces reads JSONL records and skips malformed or negative durations.
func ScanTraces(r io.Reader, s *Summarizer) (ScanStats, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	stats := ScanStats{}
	for scanner.Scan() {
		stats.Lines++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var trace Trace
		if err := json.Unmarshal([]byte(line), &trace); err != nil {
			stats.Skipped++
			continue
		}
		if trace.DurationMS < 0 || math.IsNaN(trace.DurationMS) || math.IsInf(trace.DurationMS, 0) {
			stats.Skipped++
			continue
		}
		s.Add(trace)
		stats.Accepted++
	}
	return stats, scanner.Err()
}

// ParsePercentiles parses, validates, deduplicates, and sorts percentile values.
func ParsePercentiles(raw string) ([]float64, error) {
	parts := strings.Split(raw, ",")
	seen := make(map[float64]bool, len(parts))
	out := make([]float64, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		value, err := strconv.ParseFloat(part, 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 100 {
			return nil, fmt.Errorf("invalid percentile %q", part)
		}
		if !seen[value] {
			seen[value] = true
			out = append(out, value)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("at least one percentile is required")
	}
	sort.Float64s(out)
	return out, nil
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if len(sorted) == 1 {
		return sorted[0]
	}
	rank := (p / 100) * float64(len(sorted)-1)
	lo := int(math.Floor(rank))
	hi := int(math.Ceil(rank))
	if lo == hi {
		return sorted[lo]
	}
	weight := rank - float64(lo)
	return sorted[lo]*(1-weight) + sorted[hi]*weight
}

func percentileLabel(p float64) string {
	if p == math.Trunc(p) {
		return fmt.Sprintf("p%.0f", p)
	}
	return fmt.Sprintf("p%.1f", p)
}
