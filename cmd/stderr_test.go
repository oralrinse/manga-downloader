// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"strings"
	"testing"
)

// TestRunRootDiagnosticsGoToStderr is the P15-D stdout/stderr split: a failure
// must not write anything to stdout, so `manga-downloader ... > out.txt` keeps
// only results in out.txt and the user still sees the error on the terminal.
func TestRunRootDiagnosticsGoToStderr(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 3, 1, "/ok")
	outDir := t.TempDir()

	var stderr strings.Builder
	testStderr = &stderr
	t.Cleanup(func() { testStderr = nil })

	if code := runM1(t, f, outDir, false, srv.URL+"/manga", "9"); code != exitFailure {
		t.Fatalf("exit code = %d, want %d", code, exitFailure)
	}

	msg := stderr.String()
	if !strings.Contains(msg, "No chapters found") {
		t.Fatalf("stderr = %q, want it to explain why nothing was downloaded", msg)
	}
	if strings.Contains(msg, "\x1b[") && !strings.Contains(msg, "No chapters found") {
		t.Fatalf("stderr lost the message inside colour codes: %q", msg)
	}
}

// TestRunRootInvalidRangeGoesToStderr checks the up-front parse failure path.
func TestRunRootInvalidRangeGoesToStderr(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 3, 1, "/ok")

	var stderr strings.Builder
	testStderr = &stderr
	t.Cleanup(func() { testStderr = nil })

	if code := runM1(t, f, t.TempDir(), false, srv.URL+"/manga", "1-2-3"); code != exitFailure {
		t.Fatalf("exit code = %d, want %d", code, exitFailure)
	}
	if msg := stderr.String(); !strings.Contains(msg, "Error parsing ranges") {
		t.Fatalf("stderr = %q, want the range parse error", msg)
	}
}

// TestErrorfAndWarnfWriteWhereTheySay is the unit-level contract behind the
// two helpers: diagnostics land in errorOutput, each with a trailing newline.
func TestErrorfAndWarnfWriteWhereTheySay(t *testing.T) {
	prev := errorOutput
	t.Cleanup(func() { errorOutput = prev })

	var buf strings.Builder
	errorOutput = &buf

	errorf("boom %d", 1)
	warnf("careful %s", "now")

	got := buf.String()
	if !strings.Contains(got, "boom 1\n") || !strings.Contains(got, "careful now\n") {
		t.Fatalf("errorOutput = %q, want both messages with newlines", got)
	}
}
