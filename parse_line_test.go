package main

import (
	"errors"
	"strings"
	"testing"
)

func TestParseErrorKeepsLineNumber(t *testing.T) {
	input := "{\"route\":\"/a\",\"duration_ms\":1}\n{\"route\":\"/a\",\"duration_ms\":}\n"
	_, err := ReadRecords(strings.NewReader(input))
	var perr *ParseError
	if !errors.As(err, &perr) {
		t.Fatalf("error = %v, want *ParseError", err)
	}
	if perr.Line != 2 {
		t.Fatalf("line = %d, want 2", perr.Line)
	}
	if !strings.HasPrefix(perr.Error(), "line 2") {
		t.Fatalf("message = %q, want line 2 prefix", perr.Error())
	}
}

func TestRunPropagatesParseError(t *testing.T) {
	var out, errOut strings.Builder
	err := run([]string{"--group", "route"}, strings.NewReader("not-json\n"), &out, &errOut)
	var perr *ParseError
	if !errors.As(err, &perr) {
		t.Fatalf("error = %v, want *ParseError", err)
	}
}
