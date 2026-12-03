// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/elboletaire/manga-downloader/grabber"
	mangahttp "github.com/elboletaire/manga-downloader/http"
	"github.com/elboletaire/manga-downloader/ranges"
)

func chaptersWithNumbers(numbers ...float64) grabber.Filterables {
	out := make(grabber.Filterables, 0, len(numbers))
	for _, number := range numbers {
		out = append(out, &grabber.Chapter{Title: fmt.Sprintf("Chapter %g", number), Number: number})
	}
	return out
}

func TestChapterSelectionString(t *testing.T) {
	cases := []struct {
		numbers []float64
		want    string
	}{
		{nil, ""},
		{[]float64{1, 2, 3}, "1-3"},
		{[]float64{1, 3, 5}, "1, 3, 5"},
		{[]float64{1, 2, 2, 3}, "1-3"},
		{[]float64{1, 1.5, 2}, "1, 1.5, 2"},
		{[]float64{0, 1}, "0-1"},
		{[]float64{10.5}, "10.5"},
		{[]float64{3, 1, 2}, "1-3"},
	}
	for _, tc := range cases {
		if got := chapterSelectionString(chaptersWithNumbers(tc.numbers...)); got != tc.want {
			t.Errorf("chapterSelectionString(%v) = %q, want %q", tc.numbers, got, tc.want)
		}
	}
}

func TestRangeString(t *testing.T) {
	if got := rangeString(ranges.Range{Begin: 4, End: 4}); got != "4" {
		t.Errorf("single = %q, want 4", got)
	}
	if got := rangeString(ranges.Range{Begin: 2, End: 5}); got != "2-5" {
		t.Errorf("span = %q, want 2-5", got)
	}
}

func TestRunRootPrintsSelectedChaptersBeforeDownloading(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 5, 1, "/ok")
	var progress bytes.Buffer

	code := runM1WithCapture(t, f, t.TempDir(), false, nil, &progress, srv.URL+"/manga", "2-4")
	if code != exitOK {
		t.Fatalf("exit code = %d, want exitOK", code)
	}
	if want := "Selected 3 of 5 listed chapter(s): 2-4"; !strings.Contains(progress.String(), want) {
		t.Errorf("progress output missing %q:\n%s", want, progress.String())
	}
}

func TestRunRootPrintsSavedFileForEachChapter(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 2, 1, "/ok")
	var progress bytes.Buffer

	code := runM1WithCapture(t, f, t.TempDir(), false, nil, &progress, srv.URL+"/manga", "1-2")
	if code != exitOK {
		t.Fatalf("exit code = %d, want exitOK", code)
	}
	if got := strings.Count(progress.String(), "- saved file "); got != 2 {
		t.Errorf("saved-file lines = %d, want 2:\n%s", got, progress.String())
	}
}

func TestRunRootDecimalRangeSelectsDecimalChapter(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := &fakeSite{
		Grabber:  &grabber.Grabber{URL: srv.URL + "/manga", Settings: &grabber.Settings{}},
		pages:    map[float64][]grabber.Page{},
		fail:     map[float64]error{},
		chapters: grabber.Filterables{&grabber.Chapter{Title: "Chapter 24.3", Number: 24.3}},
	}
	f.pages[24.3] = []grabber.Page{{Number: 1, URL: srv.URL + "/ok/24-3-0.png"}}
	outDir := t.TempDir()

	code := runM1(t, f, outDir, false, srv.URL+"/manga", "24.3")
	if code != exitOK {
		t.Fatalf("exit code = %d, want exitOK", code)
	}
	if files := cbzFiles(t, outDir); len(files) != 1 {
		t.Fatalf("cbz files = %v, want exactly 1", files)
	}
}

func TestRunRootUnmatchedRangeExplainsCatalogue(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 5, 1, "/ok")

	var stderr bytes.Buffer
	testStderr = &stderr
	t.Cleanup(func() { testStderr = nil })

	code := runM1(t, f, t.TempDir(), false, srv.URL+"/manga", "9")
	if code != exitFailure {
		t.Fatalf("exit code = %d, want exitFailure", code)
	}
	out := stderr.String()
	for _, want := range []string{
		`No chapters found for the specified ranges "9"`,
		"5 chapter(s), 1..5",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("stderr missing %q:\n%s", want, out)
		}
	}
}

func TestRunRootYesFlagBundleCarriesRange(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 2, 1, "/ok")
	outDir := t.TempDir()

	code := runM1WithCapture(t, f, outDir, true, map[string]string{"yes": "true"}, io.Discard, srv.URL+"/manga")
	if code != exitOK {
		t.Fatalf("exit code = %d, want exitOK", code)
	}

	files := cbzFiles(t, outDir)
	if len(files) != 1 {
		t.Fatalf("cbz files = %v, want exactly 1", files)
	}
	base := strings.TrimSuffix(filepath.Base(files[0]), ".cbz")
	if !strings.Contains(base, "1-2") {
		t.Errorf("bundle name %q lacks the downloaded range 1-2", base)
	}
	if strings.Contains(base, "  ") {
		t.Errorf("bundle name %q has the empty-range double space", base)
	}
}

// runRootWithSite drives runRoot with a stubbed site identification, for the
// failure classes that happen before any site object exists.
func runRootWithSite(t *testing.T, url string, siteFn func(string, *grabber.Settings) (grabber.Site, []error)) (int, string) {
	t.Helper()

	prevSite, prevCtx := newSite, newSignalContext
	prevOut, prevErr := progressOutput, errorOutput
	prevSettings, prevAllow, prevResume := settings, allowPartial, resumeDownloads
	t.Cleanup(func() {
		newSite, newSignalContext = prevSite, prevCtx
		progressOutput, errorOutput = prevOut, prevErr
		settings, allowPartial, resumeDownloads = prevSettings, prevAllow, prevResume
	})

	var stderr bytes.Buffer
	newSite = siteFn
	newSignalContext = func() (context.Context, context.CancelFunc) {
		return context.WithCancel(context.Background())
	}
	progressOutput = io.Discard
	errorOutput = &stderr
	settings = grabber.Settings{}

	for k, v := range map[string]string{
		"output-dir":     t.TempDir(),
		"format":         "cbz",
		"convert-images": "none",
		"version":        "false",
		"bundle":         "false",
		"yes":            "false",
	} {
		target := rootCmd.Flags()
		if target.Lookup(k) == nil {
			target = rootCmd.PersistentFlags()
		}
		if err := target.Set(k, v); err != nil {
			t.Fatalf("setting flag %q: %v", k, err)
		}
	}

	return runRoot(rootCmd, []string{url}), stderr.String()
}

func TestRunRootInvalidURLIsNotSiteNotRecognised(t *testing.T) {
	code, stderr := runRootWithSite(t, "not-a-url", func(string, *grabber.Settings) (grabber.Site, []error) {
		t.Error("newSite was called for an invalid URL")
		return nil, nil
	})
	if code != exitFailure {
		t.Fatalf("exit code = %d, want exitFailure", code)
	}
	if !strings.Contains(stderr, "invalid URL") || strings.Contains(stderr, "site not recognised") {
		t.Errorf("stderr = %q, want an invalid-URL message only", stderr)
	}
}

func TestRunRootUnrecognisedDomainSuggestsSitesCommand(t *testing.T) {
	code, stderr := runRootWithSite(t, "https://unknown.example/series/x", func(string, *grabber.Settings) (grabber.Site, []error) {
		return nil, nil
	})
	if code != exitFailure {
		t.Fatalf("exit code = %d, want exitFailure", code)
	}
	for _, want := range []string{"site not recognised", "manga-downloader sites"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr missing %q:\n%s", want, stderr)
		}
	}
}

func TestRunRootIdentificationNetworkErrorIsDistinct(t *testing.T) {
	code, stderr := runRootWithSite(t, "https://down.example/series/x", func(string, *grabber.Settings) (grabber.Site, []error) {
		return nil, []error{&mangahttp.HTTPStatusError{Code: 503, URL: "https://down.example/series/x"}}
	})
	if code != exitFailure {
		t.Fatalf("exit code = %d, want exitFailure", code)
	}
	for _, want := range []string{"could not be identified: network or access error", "site server error (HTTP 503)"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr missing %q:\n%s", want, stderr)
		}
	}
	if strings.Contains(stderr, "site not recognised") {
		t.Errorf("a network failure was reported as an unknown site:\n%s", stderr)
	}
}
