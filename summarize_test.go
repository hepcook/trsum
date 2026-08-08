package main

import (
	"strings"
	"testing"
)

func TestPercentile(t *testing.T) {
	sorted := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	cases := []struct {
		name string
		p    float64
		want float64
	}{
		{"floor", 0, 1},
		{"median", 50, 5},
		{"p90", 90, 9},
		{"ceiling", 100, 10},
		{"beyond-range", 140, 10},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Percentile(sorted, tc.p); got != tc.want {
				t.Fatalf("Percentile(%v) = %v, want %v", tc.p, got, tc.want)
			}
		})
	}
	if got := Percentile(nil, 50); got != 0 {
		t.Fatalf("Percentile(nil, 50) = %v, want 0", got)
	}
}

func TestGroupKey(t *testing.T) {
	rec := Record{Route: "/v1/orders", Method: "get", Status: 503}
	cases := []struct {
		name    string
		groupBy string
		want    string
	}{
		{"route", "route", "/v1/orders"},
		{"method", "method", "GET"},
		{"status", "status", "503"},
		{"fallback", "unknown", "/v1/orders"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := GroupKey(rec, tc.groupBy); got != tc.want {
				t.Fatalf("GroupKey(%q) = %q, want %q", tc.groupBy, got, tc.want)
			}
		})
	}
}

func TestSummarize(t *testing.T) {
	records := []Record{
		{Route: "/a", Status: 200, DurationMS: 10},
		{Route: "/a", Status: 500, DurationMS: 30},
		{Route: "/a", Status: 200, DurationMS: 20},
		{Route: "/b", Status: 200, DurationMS: 5},
	}
	cases := []struct {
		name    string
		groupBy string
		want    map[string]Summary
	}{
		{
			"by-route",
			"route",
			map[string]Summary{
				"/a": {Group: "/a", Count: 3, Failures: 1, Min: 10, P50: 20, P90: 30, P99: 30, Max: 30},
				"/b": {Group: "/b", Count: 1, Min: 5, P50: 5, P90: 5, P99: 5, Max: 5},
			},
		},
		{
			"by-status",
			"status",
			map[string]Summary{
				"200": {Group: "200", Count: 3, Min: 5, P50: 10, P90: 20, P99: 20, Max: 20},
				"500": {Group: "500", Count: 1, Failures: 1, Min: 30, P50: 30, P90: 30, P99: 30, Max: 30},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Summarize(records, tc.groupBy)
			if len(got) != len(tc.want) {
				t.Fatalf("got %d groups, want %d", len(got), len(tc.want))
			}
			for _, summary := range got {
				want := tc.want[summary.Group]
				if summary.Count != want.Count || summary.Failures != want.Failures || summary.P50 != want.P50 || summary.Max != want.Max {
					t.Fatalf("summary %+v, want %+v", summary, want)
				}
			}
		})
	}
}

func TestSortSummaries(t *testing.T) {
	base := []Summary{
		{Group: "/b", Count: 2, P99: 5},
		{Group: "/a", Count: 9, P99: 1},
		{Group: "/c", Count: 2, P99: 9},
	}
	cases := []struct {
		order string
		want  []string
	}{
		{"count", []string{"/a", "/b", "/c"}},
		{"p99", []string{"/c", "/b", "/a"}},
		{"group", []string{"/a", "/b", "/c"}},
	}
	for _, tc := range cases {
		t.Run(tc.order, func(t *testing.T) {
			got := append([]Summary(nil), base...)
			SortSummaries(got, tc.order)
			for i, want := range tc.want {
				if got[i].Group != want {
					t.Fatalf("position %d = %q, want %q", i, got[i].Group, want)
				}
			}
		})
	}
}

func TestRunTableOutput(t *testing.T) {
	input := "{\"route\":\"/a\",\"status\":200,\"duration_ms\":10}\n"
	var out, errOut strings.Builder
	if err := run([]string{"--group", "route"}, strings.NewReader(input), &out, &errOut); err != nil {
		t.Fatalf("run returned %v", err)
	}
	if !strings.Contains(out.String(), "GROUP") || !strings.Contains(out.String(), "/a") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestRunRejectsUnknownGroup(t *testing.T) {
	var out, errOut strings.Builder
	if err := run([]string{"--group", "host"}, strings.NewReader(""), &out, &errOut); err == nil {
		t.Fatal("expected an error for an unknown group field")
	}
}
