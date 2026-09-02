package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("trsum", flag.ContinueOnError)
	fs.SetOutput(stderr)
	group := fs.String("group", "route", "group key: route, method, or status")
	percentileList := fs.String("percentiles", "50,90,99", "comma-separated percentiles in 0..100")
	format := fs.String("format", "table", "output format: table or json")
	minSamples := fs.Int("min-samples", 1, "omit groups with fewer samples")
	fs.Usage = func() {
		fmt.Fprintf(stderr, "Usage: trsum [flags] [traces.jsonl]\n\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "trsum: expected at most one input file")
		return 2
	}
	if *minSamples < 1 {
		fmt.Fprintln(stderr, "trsum: --min-samples must be at least 1")
		return 2
	}
	if *format != "table" && *format != "json" {
		fmt.Fprintln(stderr, "trsum: --format must be table or json")
		return 2
	}
	percentiles, err := ParsePercentiles(*percentileList)
	if err != nil {
		fmt.Fprintf(stderr, "trsum: %v\n", err)
		return 2
	}
	summarizer, err := NewSummarizer(*group, percentiles)
	if err != nil {
		fmt.Fprintf(stderr, "trsum: %v\n", err)
		return 2
	}
	input := io.Reader(os.Stdin)
	var closer io.Closer
	if fs.NArg() == 1 {
		file, err := os.Open(fs.Arg(0))
		if err != nil {
			fmt.Fprintf(stderr, "trsum: %v\n", err)
			return 1
		}
		input = file
		closer = file
	}
	if closer != nil {
		defer closer.Close()
	}
	stats, err := ScanTraces(input, summarizer)
	if err != nil {
		fmt.Fprintf(stderr, "trsum: %v\n", err)
		return 1
	}
	groups := summarizer.Summaries()
	filtered := groups[:0]
	for _, groupSummary := range groups {
		if groupSummary.Count >= *minSamples {
			filtered = append(filtered, groupSummary)
		}
	}
	if *format == "json" {
		payload := struct {
			Groups []GroupSummary `json:"groups"`
			Scan   ScanStats      `json:"scan"`
		}{Groups: filtered, Scan: stats}
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(payload); err != nil {
			fmt.Fprintf(stderr, "trsum: %v\n", err)
			return 1
		}
	} else {
		writeTable(stdout, percentiles, filtered)
	}
	if stats.Skipped > 0 {
		fmt.Fprintf(stderr, "trsum: skipped %d malformed lines\n", stats.Skipped)
	}
	return 0
}

func writeTable(w io.Writer, percentiles []float64, groups []GroupSummary) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprint(tw, "GROUP\tCOUNT")
	for _, p := range percentiles {
		fmt.Fprintf(tw, "\t%s", strings.ToUpper(percentileLabel(p)))
	}
	fmt.Fprint(tw, "\tMEAN\tMIN\tMAX\n")
	for _, group := range groups {
		fmt.Fprintf(tw, "%s\t%d", group.Group, group.Count)
		for _, p := range percentiles {
			fmt.Fprintf(tw, "\t%.2f", group.PercentilesMS[percentileLabel(p)])
		}
		fmt.Fprintf(tw, "\t%.2f\t%.2f\t%.2f\n", group.MeanMS, group.MinMS, group.MaxMS)
	}
	tw.Flush()
}
