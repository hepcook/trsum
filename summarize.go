package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// Record is one decoded trace span from the JSONL input.
type Record struct {
	TraceID    string  `json:"trace_id"`
	Route      string  `json:"route"`
	Method     string  `json:"method"`
	Status     int     `json:"status"`
	DurationMS float64 `json:"duration_ms"`
}

// Summary aggregates latency samples for one group key.
type Summary struct {
	Group    string  `json:"group"`
	Count    int     `json:"count"`
	Failures int     `json:"failures"`
	Min      float64 `json:"min_ms"`
	P50      float64 `json:"p50_ms"`
	P90      float64 `json:"p90_ms"`
	P99      float64 `json:"p99_ms"`
	Max      float64 `json:"max_ms"`
	Mean     float64 `json:"mean_ms"`
}

// ParseError reports a malformed JSONL line with its 1-based line number.
type ParseError struct {
	Line int
	Err  error
}

func (e *ParseError) Error() string { return fmt.Sprintf("line %d: %v", e.Line, e.Err) }

// Unwrap exposes the decoder error so callers can inspect it with errors.As.
func (e *ParseError) Unwrap() error { return e.Err }

// ReadRecords decodes JSONL records and skips blank lines.
func ReadRecords(r io.Reader) ([]Record, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1<<20)
	records := make([]Record, 0, 128)
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		var rec Record
		if err := json.Unmarshal([]byte(text), &rec); err != nil {
			return nil, &ParseError{Line: line, Err: err}
		}
		records = append(records, rec)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return records, nil
}

// GroupKey returns the bucket label for a record under the chosen field.
func GroupKey(rec Record, groupBy string) string {
	switch groupBy {
	case "method":
		if rec.Method == "" {
			return "unknown"
		}
		return strings.ToUpper(rec.Method)
	case "status":
		if rec.Status == 0 {
			return "unknown"
		}
		return strconv.Itoa(rec.Status)
	default:
		if rec.Route == "" {
			return "unknown"
		}
		return rec.Route
	}
}

// Summarize buckets records by field and computes latency percentiles.
func Summarize(records []Record, groupBy string) []Summary {
	buckets := make(map[string][]float64, 16)
	failures := make(map[string]int, 16)
	for _, rec := range records {
		key := GroupKey(rec, groupBy)
		buckets[key] = append(buckets[key], rec.DurationMS)
		if rec.Status >= 500 {
			failures[key]++
		}
	}
	groups := make([]string, 0, len(buckets))
	for key := range buckets {
		groups = append(groups, key)
	}
	sort.Strings(groups)

	out := make([]Summary, 0, len(groups))
	for _, key := range groups {
		sorted := SortedDurations(buckets[key])
		out = append(out, Summary{
			Group:    key,
			Count:    len(sorted),
			Failures: failures[key],
			Min:      sorted[0],
			P50:      Percentile(sorted, 50),
			P90:      Percentile(sorted, 90),
			P99:      Percentile(sorted, 99),
			Max:      sorted[len(sorted)-1],
			Mean:     Mean(sorted),
		})
	}
	return out
}

// SortSummaries orders summaries in place by count, p99, or group name.
func SortSummaries(summaries []Summary, order string) {
	switch order {
	case "count":
		sort.SliceStable(summaries, func(i, j int) bool {
			if summaries[i].Count != summaries[j].Count {
				return summaries[i].Count > summaries[j].Count
			}
			return summaries[i].Group < summaries[j].Group
		})
	case "p99":
		sort.SliceStable(summaries, func(i, j int) bool {
			if summaries[i].P99 != summaries[j].P99 {
				return summaries[i].P99 > summaries[j].P99
			}
			return summaries[i].Group < summaries[j].Group
		})
	default:
		sort.SliceStable(summaries, func(i, j int) bool {
			return summaries[i].Group < summaries[j].Group
		})
	}
}
