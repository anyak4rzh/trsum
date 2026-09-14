package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestParsePercentiles(t *testing.T) {
	got, err := ParsePercentiles("99, 50, 50, 90")
	if err != nil {
		t.Fatalf("ParsePercentiles returned error: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d percentiles, want 3", len(got))
	}
	want := []float64{50, 90, 99}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("percentile %d = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestParsePercentilesRejectsInvalid(t *testing.T) {
	if _, err := ParsePercentiles("50,101"); err == nil {
		t.Fatal("expected error for percentile above 100")
	}
	if _, err := ParsePercentiles(""); err == nil {
		t.Fatal("expected error for empty percentile list")
	}
}

func TestPercentileInterpolation(t *testing.T) {
	values := []float64{10, 30}
	if got := percentile(values, 50); got != 20 {
		t.Fatalf("p50 = %v, want 20", got)
	}
	if got := percentile(values, 90); got != 28 {
		t.Fatalf("p90 = %v, want 28", got)
	}
	if got := percentile([]float64{7}, 99); got != 7 {
		t.Fatalf("single-sample p99 = %v, want 7", got)
	}
}

func TestScanTracesSkipsMalformed(t *testing.T) {
	summarizer, err := NewSummarizer("route", []float64{50})
	if err != nil {
		t.Fatal(err)
	}
	input := "{\"route\":\"/a\",\"duration_ms\":12}\nnot json\n{\"route\":\"\",\"duration_ms\":4}\n{\"route\":\"/a\",\"duration_ms\":-1}\n"
	stats, err := ScanTraces(strings.NewReader(input), summarizer)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Lines != 4 || stats.Accepted != 2 || stats.Skipped != 2 {
		t.Fatalf("unexpected scan stats: %+v", stats)
	}
	groups := summarizer.Summaries()
	if len(groups) != 2 {
		t.Fatalf("got %d groups, want 2", len(groups))
	}
	if groups[0].Group != "(unknown)" || groups[1].Group != "/a" {
		t.Fatalf("unexpected groups: %+v", groups)
	}
}

func TestSummariesGroupByMethod(t *testing.T) {
	summarizer, err := NewSummarizer("method", []float64{50, 90})
	if err != nil {
		t.Fatal(err)
	}
	for _, trace := range []Trace{
		{Method: "GET", DurationMS: 10},
		{Method: "GET", DurationMS: 30},
		{DurationMS: 5},
	} {
		summarizer.Add(trace)
	}
	groups := summarizer.Summaries()
	if len(groups) != 2 {
		t.Fatalf("got %d groups, want 2", len(groups))
	}
	if groups[0].Group != "(unknown)" || groups[1].Group != "GET" {
		t.Fatalf("unexpected groups: %+v", groups)
	}
	if groups[1].PercentilesMS["p50"] != 20 {
		t.Fatalf("p50 = %v, want 20", groups[1].PercentilesMS["p50"])
	}
}

func TestWriteTable(t *testing.T) {
	groups := []GroupSummary{{
		Group:         "/a",
		Count:         2,
		MinMS:         10,
		MaxMS:         30,
		MeanMS:        20,
		PercentilesMS: map[string]float64{"p50": 20},
	}}
	var buf bytes.Buffer
	writeTable(&buf, []float64{50}, groups)
	out := buf.String()
	if !strings.Contains(out, "P50") || !strings.Contains(out, "20.00") {
		t.Fatalf("unexpected table output: %q", out)
	}
}
