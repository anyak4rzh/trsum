package main

import "testing"

func TestMethodGroupingFallback(t *testing.T) {
	summarizer, err := NewSummarizer("method", []float64{50})
	if err != nil {
		t.Fatal(err)
	}
	summarizer.Add(Trace{Method: "GET", DurationMS: 10})
	summarizer.Add(Trace{DurationMS: 20})
	groups := summarizer.Summaries()
	if len(groups) != 2 {
		t.Fatalf("got %d groups, want 2", len(groups))
	}
	if groups[0].Group != "(unknown)" || groups[1].Group != "GET" {
		t.Fatalf("unexpected groups: %+v", groups)
	}
}

func TestStatusGroupingUsesStringLabels(t *testing.T) {
	summarizer, err := NewSummarizer("status", []float64{50})
	if err != nil {
		t.Fatal(err)
	}
	summarizer.Add(Trace{Status: 200, DurationMS: 10})
	summarizer.Add(Trace{DurationMS: 20})
	groups := summarizer.Summaries()
	if len(groups) != 2 {
		t.Fatalf("got %d groups, want 2", len(groups))
	}
	if groups[0].Group != "(unknown)" || groups[1].Group != "200" {
		t.Fatalf("unexpected groups: %+v", groups)
	}
}
