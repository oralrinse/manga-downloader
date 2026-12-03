// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/elboletaire/manga-downloader/grabber"
	mangahttp "github.com/elboletaire/manga-downloader/http"
	"github.com/elboletaire/manga-downloader/packer"
)

// These tests are the exit-code acceptance matrix for P13-M1 T2/A3: a run that
// did not download, validate and pack every requested chapter must never exit
// 0. They drive runRoot (not the cobra command) so the exact code is asserted
// instead of inferred from log text, and they use a real httptest origin plus
// the real downloader/packer path, so "success" means files were actually
// written and can be re-opened.

// fakeSite is a grabber.Site whose chapters and page bytes a test controls.
// Embedding *grabber.Grabber supplies the flag/format/concurrency plumbing.
type fakeSite struct {
	*grabber.Grabber
	chapters grabber.Filterables
	// pages holds the page list per chapter number.
	pages map[float64][]grabber.Page
	// fail makes FetchChapter return an error for the named chapter.
	fail map[float64]error
	// cancel is the run's context cancel func, set by runM1.
	cancel context.CancelFunc
	// beforeFetch runs at the start of each FetchChapter (used to simulate
	// Ctrl+C mid-download).
	beforeFetch func()
}

func (f *fakeSite) Test() (bool, error) { return true, nil }

func (f *fakeSite) FetchTitle() (string, error) { return "M1 Test Series", nil }

func (f *fakeSite) FetchChapters() (grabber.Filterables, []error) {
	return f.chapters, nil
}

func (f *fakeSite) FetchChapter(cf grabber.Filterable) (*grabber.Chapter, error) {
	if f.beforeFetch != nil {
		f.beforeFetch()
	}
	if err, ok := f.fail[cf.GetNumber()]; ok {
		return nil, err
	}

	chapter := &grabber.Chapter{
		Title:  cf.GetTitle(),
		Number: cf.GetNumber(),
	}
	chapter.Pages = f.pages[cf.GetNumber()]
	chapter.PagesCount = int64(len(chapter.Pages))

	return chapter, nil
}

// pagePNG returns a decodable PNG page; the same encoder the packer's tests
// use, so "valid image" here means what it means in production.
func pagePNG(t *testing.T, w, h int) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 0x80, A: 0xff})
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encoding page: %v", err)
	}

	return buf.Bytes()
}

// origin serves the three page flavours the matrix needs.
func origin(t *testing.T, pngBytes []byte) *httptest.Server {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/html"):
			// A challenge/CAPTCHA page served with 200 and an image-ish
			// content type is exactly what D-02 let into the CBZ.
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte("<!DOCTYPE html><html><body>Just a moment...</body></html>"))
		case strings.HasPrefix(r.URL.Path, "/notimage"):
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write([]byte("definitely not a jpeg"))
		default:
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(pngBytes)
		}
	}))
	t.Cleanup(srv.Close)

	return srv
}

// newFake builds a site with n chapters, each with pagesPerChapter pages at
// pagePath (e.g. "/ok") on the given origin.
func newFake(srv *httptest.Server, chapters, pagesPerChapter int, pagePath string) *fakeSite {
	f := &fakeSite{
		Grabber: &grabber.Grabber{
			URL: srv.URL + "/manga",
			// InitFlags writes the concurrency/format/template choices here,
			// the same way a real adapter's embedded Grabber receives them.
			Settings: &grabber.Settings{},
		},
		pages:    map[float64][]grabber.Page{},
		fail:     map[float64]error{},
		chapters: grabber.Filterables{},
	}
	for i := 1; i <= chapters; i++ {
		num := float64(i)
		f.chapters = append(f.chapters, &grabber.Chapter{Title: "Chapter " + strconv.Itoa(i), Number: num})
		for p := 0; p < pagesPerChapter; p++ {
			f.pages[num] = append(f.pages[num], grabber.Page{
				Number: int64(p + 1),
				URL:    srv.URL + pagePath + "/" + strconv.Itoa(i) + "-" + strconv.Itoa(p) + ".png",
			})
		}
	}

	return f
}

// runM1 runs the download with a fake site and isolated flags, and returns the
// exit code. It also allows loopback fetches, which the production dialer
// blocks (D-01); the httptest origin is the only allowed target.
// testStderr, when set, receives the diagnostics runM1 would otherwise discard.
// It exists so a test can assert that failures go to stderr and not stdout.
var testStderr io.Writer

func runM1(t *testing.T, f *fakeSite, outDir string, bundle bool, args ...string) int {
	t.Helper()
	return runM1WithCapture(t, f, outDir, bundle, nil, io.Discard, args...)
}

// runM1WithCapture is runM1 with two extras tests need: additional flag values
// (e.g. --yes) and a writer that captures the progress/selected-chapter output.
func runM1WithCapture(t *testing.T, f *fakeSite, outDir string, bundle bool, extra map[string]string, progress io.Writer, args ...string) int {
	t.Helper()

	prevSite, prevCtx, prevOut, prevErr := newSite, newSignalContext, progressOutput, errorOutput
	prevSettings, prevAllow, prevResume := settings, allowPartial, resumeDownloads
	t.Cleanup(func() {
		newSite, newSignalContext, progressOutput, errorOutput = prevSite, prevCtx, prevOut, prevErr
		settings, allowPartial, resumeDownloads = prevSettings, prevAllow, prevResume
	})

	progressOutput = progress
	if testStderr != nil {
		errorOutput = testStderr
	} else {
		errorOutput = io.Discard
	}
	settings = grabber.Settings{}
	allowPartial = false
	newSite = func(string, *grabber.Settings) (grabber.Site, []error) { return f, nil }
	newSignalContext = func() (context.Context, context.CancelFunc) {
		ctx, cancel := context.WithCancel(context.Background())
		// Keep the cancel func reachable so a test can simulate Ctrl+C from
		// inside FetchChapter (cancelOnFetch) without touching internals.
		f.cancel = cancel
		return ctx, cancel
	}

	flags := map[string]string{
		"bundle":            strconv.FormatBool(bundle),
		"format":            packer.FormatCBZ,
		"filename-template": packer.FilenameTemplateDefault,
		"convert-images":    "none",
		"concurrency":       "3",
		"concurrency-pages": "2",
		"retry":             "0",
		"language":          "",
		"scanlator":         "",
		"proxy":             "",
		"browser-visible":   "false",
		"output-dir":        outDir,
		"allow-partial":     "false",
		"resume":            strconv.FormatBool(resumeDownloads),
		"version":           "false",
		"yes":               "false",
	}
	for k, v := range flags {
		// --output-dir is a persistent flag (shared by subcommands)
		target := rootCmd.Flags()
		if target.Lookup(k) == nil {
			target = rootCmd.PersistentFlags()
		}
		if err := target.Set(k, v); err != nil {
			t.Fatalf("setting flag %q: %v", k, err)
		}
	}
	for k, v := range extra {
		target := rootCmd.Flags()
		if target.Lookup(k) == nil {
			target = rootCmd.PersistentFlags()
		}
		if err := target.Set(k, v); err != nil {
			t.Fatalf("setting extra flag %q: %v", k, err)
		}
	}

	mangahttp.SetAllowPrivateHosts(true)
	t.Cleanup(func() { mangahttp.SetAllowPrivateHosts(false) })

	return runRoot(rootCmd, args)
}

func cbzFiles(t *testing.T, dir string) []string {
	t.Helper()

	matches, err := filepath.Glob(filepath.Join(dir, "*.cbz"))
	if err != nil {
		t.Fatalf("globbing output: %v", err)
	}

	return matches
}

// assertArchiveImages checks that path is a readable zip whose entries all
// decode as images, and returns the entry count.
func assertArchiveImages(t *testing.T, path string, want int) {
	t.Helper()

	r, err := zip.OpenReader(path)
	if err != nil {
		t.Fatalf("%s is not a readable zip: %v", path, err)
	}
	defer r.Close()

	if len(r.File) != want {
		t.Fatalf("%s has %d entries, want %d", path, len(r.File), want)
	}
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("opening %q: %v", f.Name, err)
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatalf("reading %q (CRC?): %v", f.Name, err)
		}
		if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
			t.Fatalf("entry %q is not an image: %v", f.Name, err)
		}
	}
}

func TestRunRootAllChaptersSucceedExitZero(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 2, 2, "/ok")
	outDir := t.TempDir()

	if code := runM1(t, f, outDir, false, srv.URL+"/manga", "1-2"); code != exitOK {
		t.Fatalf("exit code = %d, want %d", code, exitOK)
	}

	files := cbzFiles(t, outDir)
	if len(files) != 2 {
		t.Fatalf("got %d archives, want 2", len(files))
	}
	for _, path := range files {
		assertArchiveImages(t, path, 2)
	}
	if leftovers, _ := filepath.Glob(filepath.Join(outDir, "*.part-*")); len(leftovers) > 0 {
		t.Fatalf("temporary part files left behind: %v", leftovers)
	}
}

func TestRunRootPartialFailureExitsPartial(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 3, 1, "/ok")
	f.fail[2] = errors.New("404 not found")
	outDir := t.TempDir()

	if code := runM1(t, f, outDir, false, srv.URL+"/manga", "1-3"); code != exitPartial {
		t.Fatalf("exit code = %d, want %d", code, exitPartial)
	}
	if files := cbzFiles(t, outDir); len(files) != 2 {
		t.Fatalf("got %d archives, want the 2 successful chapters", len(files))
	}
}

func TestRunRootAllChaptersFailExitOne(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 2, 1, "/ok")
	f.fail[1] = errors.New("boom")
	f.fail[2] = errors.New("boom")
	outDir := t.TempDir()

	if code := runM1(t, f, outDir, false, srv.URL+"/manga", "1-2"); code != exitFailure {
		t.Fatalf("exit code = %d, want %d", code, exitFailure)
	}
	if files := cbzFiles(t, outDir); len(files) != 0 {
		t.Fatalf("got %d archives from a fully failed run, want 0", len(files))
	}
}

// TestRunRootHTMLPageIsFailure is the D-02 acceptance case at CLI level: a
// 200 HTML page must not be packed as a page, and must fail the run.
func TestRunRootHTMLPageIsFailure(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 1, 1, "/html")
	outDir := t.TempDir()

	if code := runM1(t, f, outDir, false, srv.URL+"/manga", "1"); code != exitFailure {
		t.Fatalf("exit code = %d, want %d (HTML page accepted)", code, exitFailure)
	}
	if files := cbzFiles(t, outDir); len(files) != 0 {
		t.Fatalf("HTML bytes were packed into %d archive(s)", len(files))
	}
}

// TestRunRootFakeJPEGIsFailure covers the "declared image, wrong bytes" case:
// the origin answers 200 with content-type image/jpeg and a non-image body, so
// only content validation can reject it. Nothing may be packed and the run
// must exit non-zero.
func TestRunRootFakeJPEGIsFailure(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 1, 1, "/notimage")
	outDir := t.TempDir()

	if code := runM1(t, f, outDir, false, srv.URL+"/manga", "1"); code != exitFailure {
		t.Fatalf("exit code = %d, want %d (fake JPEG accepted)", code, exitFailure)
	}
	if files := cbzFiles(t, outDir); len(files) != 0 {
		t.Fatalf("non-image bytes were packed into %d archive(s)", len(files))
	}
}

// TestRunRootPackFailureIsNotSuccess forces the packer to fail after a
// successful download (an unparseable filename template), which is the "download
// worked but nothing was published" case that used to exit 0.
func TestRunRootPackFailureIsNotSuccess(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 1, 1, "/ok")
	outDir := t.TempDir()

	if code := runM1(t, f, outDir, false, srv.URL+"/manga", "1"); code != exitOK {
		t.Fatalf("baseline run exit code = %d, want %d", code, exitOK)
	}
	// second run with a template that cannot render: {{.NotAField}} fails to
	// execute, so the chapter is downloaded but cannot be packed
	if err := rootCmd.Flags().Set("filename-template", "{{.NotAField}}"); err != nil {
		t.Fatalf("setting template: %v", err)
	}
	code := runRoot(rootCmd, []string{srv.URL + "/manga", "1"})
	if code != exitFailure {
		t.Fatalf("exit code = %d, want %d when packing failed", code, exitFailure)
	}
}

// TestRunRootInterruptExit130 proves Ctrl+C neither publishes a half archive
// nor reports success. The fake site cancels the run's context from inside
// FetchChapter, i.e. after downloading started.
func TestRunRootInterruptExit130(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 2, 2, "/ok")
	outDir := t.TempDir()

	f.beforeFetch = func() {
		if f.cancel != nil {
			f.cancel()
		}
	}

	if code := runM1(t, f, outDir, false, srv.URL+"/manga", "1-2"); code != exitInterrupt {
		t.Fatalf("exit code = %d, want %d after Ctrl+C", code, exitInterrupt)
	}
	if files := cbzFiles(t, outDir); len(files) != 0 {
		t.Fatalf("interrupted run published %d archive(s)", len(files))
	}
	if leftovers, _ := filepath.Glob(filepath.Join(outDir, "*.part-*")); len(leftovers) > 0 {
		t.Fatalf("interrupted run left temporary files: %v", leftovers)
	}
}

// TestRunRootDeclinedPromptIsInterrupt covers the "download all?" prompt: when
// the prompt cannot be answered (non-interactive stdin, or the user answers
// no) nothing is downloaded, so the run must not report success. Observed in
// P13 site integration: `manga-downloader <url>` with no range exited 0 and
// wrote nothing (E17).
func TestRunRootDeclinedPromptIsInterrupt(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 2, 2, "/ok")
	outDir := t.TempDir()

	// no range argument => the "download all N chapters?" prompt runs; under
	// `go test` stdin is not a terminal, which is exactly the scripted case
	if code := runM1(t, f, outDir, false, srv.URL+"/manga"); code != exitInterrupt {
		t.Fatalf("exit code = %d, want %d when the prompt is declined", code, exitInterrupt)
	}
	if files := cbzFiles(t, outDir); len(files) != 0 {
		t.Fatalf("declined run published %d archive(s)", len(files))
	}
}

func TestRunRootBundleCompleteExitZero(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 2, 2, "/ok")
	outDir := t.TempDir()

	if code := runM1(t, f, outDir, true, srv.URL+"/manga", "1-2"); code != exitOK {
		t.Fatalf("exit code = %d, want %d", code, exitOK)
	}
	files := cbzFiles(t, outDir)
	if len(files) != 1 {
		t.Fatalf("got %d bundles, want 1", len(files))
	}
	if strings.Contains(filepath.Base(files[0]), "partial") {
		t.Fatalf("complete bundle named as partial: %s", files[0])
	}
	assertArchiveImages(t, files[0], 4)
}

// TestRunRootBundlePartialIsNamedPartial is the D-04 acceptance case: a bundle
// missing chapters must say so in its name and exit 3, never claim the range.
func TestRunRootBundlePartialIsNamedPartial(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 3, 1, "/ok")
	f.fail[3] = errors.New("chapter 3 is gone")
	outDir := t.TempDir()

	if code := runM1(t, f, outDir, true, srv.URL+"/manga", "1-3"); code != exitPartial {
		t.Fatalf("exit code = %d, want %d", code, exitPartial)
	}
	files := cbzFiles(t, outDir)
	if len(files) != 1 {
		t.Fatalf("got %d bundles, want 1", len(files))
	}
	if !strings.Contains(filepath.Base(files[0]), "partial") {
		t.Fatalf("incomplete bundle not marked partial: %s", files[0])
	}
	assertArchiveImages(t, files[0], 2)
}

func TestRunRootBundlePartialAllowPartialExitsZero(t *testing.T) {
	srv := origin(t, pagePNG(t, 400, 600))
	f := newFake(srv, 2, 1, "/ok")
	f.fail[2] = errors.New("chapter 2 is gone")
	outDir := t.TempDir()

	if code := runM1(t, f, outDir, true, srv.URL+"/manga", "1-2"); code != exitPartial {
		t.Fatalf("baseline exit code = %d, want %d", code, exitPartial)
	}
	if err := os.RemoveAll(outDir); err != nil {
		t.Fatalf("resetting output dir: %v", err)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("recreating output dir: %v", err)
	}

	if err := rootCmd.Flags().Set("allow-partial", "true"); err != nil {
		t.Fatalf("setting allow-partial: %v", err)
	}
	if code := runRoot(rootCmd, []string{srv.URL + "/manga", "1-2"}); code != exitOK {
		t.Fatalf("exit code = %d, want 0 with --allow-partial", code)
	}
}

// TestRunRootOverallTimeoutExitsFailure is the P14 P0-1 acceptance test: a run
// that exceeds --timeout must stop, report the deadline instead of a page error,
// exit non-zero and leave no archive behind.
func TestRunRootOverallTimeoutExitsFailure(t *testing.T) {
	var slow = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(10 * time.Second):
		}
	}))
	t.Cleanup(slow.Close)

	f := newFake(slow, 1, 2, "/slow")
	outDir := t.TempDir()

	prev := overallTimeout
	overallTimeout = 300 * time.Millisecond
	t.Cleanup(func() { overallTimeout = prev })

	start := time.Now()
	code := runM1(t, f, outDir, false, slow.URL+"/manga", "1")
	elapsed := time.Since(start)

	if code != exitFailure {
		t.Fatalf("exit code = %d, want %d (failure) on timeout", code, exitFailure)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("run took %s; --timeout did not bound it", elapsed)
	}
	if files := cbzFiles(t, outDir); len(files) != 0 {
		t.Fatalf("a timed-out run published %d archive(s): %v", len(files), files)
	}
}
