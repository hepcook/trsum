package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
)

const usageText = `trsum summarises request traces into latency percentiles.

Usage:
  trsum traces.jsonl --group route
  cat traces.jsonl | trsum --group method --json
`

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "trsum: %v\n", err)
		var perr *ParseError
		if errors.As(err, &perr) {
			os.Exit(2)
		}
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("trsum", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usageText) }
	groupBy := fs.String("group", "route", "bucket key: route, method, or status")
	order := fs.String("sort", "count", "row order: count, p99, or group")
	minCount := fs.Int("min-count", 1, "drop groups with fewer samples")
	asJSON := fs.Bool("json", false, "emit the summary array as JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := validate(*groupBy, *order, *minCount, fs.NArg()); err != nil {
		return err
	}
	input := stdin
	if fs.NArg() == 1 && fs.Arg(0) != "-" {
		file, err := os.Open(fs.Arg(0))
		if err != nil {
			return err
		}
		defer file.Close()
		input = file
	}
	records, err := ReadRecords(input)
	if err != nil {
		return err
	}
	summaries := Summarize(records, *groupBy)
	kept := summaries[:0]
	for _, s := range summaries {
		if s.Count >= *minCount {
			kept = append(kept, s)
		}
	}
	SortSummaries(kept, *order)
	if *asJSON {
		return writeJSON(stdout, kept)
	}
	return writeTable(stdout, kept)
}

func validate(groupBy, order string, minCount, argCount int) error {
	switch groupBy {
	case "route", "method", "status":
	default:
		return fmt.Errorf("unsupported group field %q", groupBy)
	}
	switch order {
	case "count", "p99", "group":
	default:
		return fmt.Errorf("unsupported sort order %q", order)
	}
	if minCount < 1 {
		return errors.New("min-count must be at least 1")
	}
	if argCount > 1 {
		return fmt.Errorf("expected at most one input file, got %d", argCount)
	}
	return nil
}

func writeTable(w io.Writer, summaries []Summary) error {
	if len(summaries) == 0 {
		_, err := fmt.Fprintln(w, "no groups matched")
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "GROUP\tCOUNT\tFAIL\tP50\tP90\tP99\tMAX\tMEAN")
	for _, s := range summaries {
		fmt.Fprintf(tw, "%s\t%d\t%d\t%.1f\t%.1f\t%.1f\t%.1f\t%.1f\n",
			s.Group, s.Count, s.Failures, s.P50, s.P90, s.P99, s.Max, s.Mean)
	}
	return tw.Flush()
}

func writeJSON(w io.Writer, summaries []Summary) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(summaries)
}
