package main

import "testing"

func TestPercentileSingleSample(t *testing.T) {
	if got := percentile([]float64{0}, 50); got != 0 {
		t.Fatalf("p50 = %v, want 0", got)
	}
	if got := percentile([]float64{12.5}, 99); got != 12.5 {
		t.Fatalf("p99 = %v, want 12.5", got)
	}
}

func TestZeroDurationIsAccepted(t *testing.T) {
	summarizer, err := NewSummarizer("route", []float64{50})
	if err != nil {
		t.Fatal(err)
	}
	summarizer.Add(Trace{Route: "/ready", DurationMS: 0})
	groups := summarizer.Summaries()
	if len(groups) != 1 || groups[0].Count != 1 || groups[0].MinMS != 0 {
		t.Fatalf("unexpected summary: %+v", groups)
	}
}
