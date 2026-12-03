// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"archive/zip"
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	mangahttp "github.com/elboletaire/manga-downloader/http"
)

func TestDescribeFetchErrorClassifiesHTTPStatuses(t *testing.T) {
	cases := []struct {
		code int
		want string
	}{
		{401, "access denied"},
		{403, "access denied"},
		{404, "not found"},
		{410, "not found"},
		{429, "rate limited"},
		{500, "site server error"},
		{503, "site server error"},
	}
	for _, tc := range cases {
		err := &mangahttp.HTTPStatusError{Code: tc.code, URL: "https://example.com/page"}
		got := describeFetchError(err)
		if !strings.Contains(got, tc.want) {
			t.Errorf("HTTP %d = %q, want it to contain %q", tc.code, got, tc.want)
		}
	}
}

func TestDescribeFetchErrorClassifiesNetworkAndTimeout(t *testing.T) {
	networkErr := &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}
	if got := describeFetchError(networkErr); !strings.HasPrefix(got, "network error:") {
		t.Errorf("net.OpError = %q, want a network error prefix", got)
	}

	if got := describeFetchError(context.DeadlineExceeded); !strings.HasPrefix(got, "timed out:") {
		t.Errorf("deadline = %q, want a timeout prefix", got)
	}
	if got := describeFetchError(context.Canceled); got != "cancelled" {
		t.Errorf("canceled = %q, want cancelled", got)
	}

	plain := errors.New("packer exploded")
	if got := describeFetchError(plain); got != "packer exploded" {
		t.Errorf("plain error = %q, want it unchanged", got)
	}
	if got := describeFetchError(nil); got != "" {
		t.Errorf("nil = %q, want empty", got)
	}
}

func writeZip(t *testing.T, path string, entries map[string]string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, body := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestVerifySavedArchiveAcceptsValidCBZAndDirectory(t *testing.T) {
	dir := t.TempDir()
	cbz := filepath.Join(dir, "chapter.cbz")
	writeZip(t, cbz, map[string]string{"001.png": "png-bytes"})

	if err := verifySavedArchive(cbz); err != nil {
		t.Errorf("valid CBZ rejected: %s", err)
	}

	// --format raw saves a directory of images; that is a valid result.
	raw := filepath.Join(dir, "chapter-raw")
	if err := os.Mkdir(raw, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := verifySavedArchive(raw); err != nil {
		t.Errorf("raw directory rejected: %s", err)
	}
}

func TestVerifySavedArchiveRejectsMissingCorruptAndEmpty(t *testing.T) {
	dir := t.TempDir()

	if err := verifySavedArchive(filepath.Join(dir, "absent.cbz")); err == nil || !strings.Contains(err.Error(), "missing") {
		t.Errorf("missing file err = %v, want a missing-file message", err)
	}

	corrupt := filepath.Join(dir, "corrupt.cbz")
	if err := os.WriteFile(corrupt, []byte("not a zip"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := verifySavedArchive(corrupt); err == nil || !strings.Contains(err.Error(), "corrupt CBZ") {
		t.Errorf("corrupt file err = %v, want a corrupt-CBZ message", err)
	}

	empty := filepath.Join(dir, "empty.cbz")
	writeZip(t, empty, nil)
	if err := verifySavedArchive(empty); err == nil || !strings.Contains(err.Error(), "no entries") {
		t.Errorf("empty archive err = %v, want a no-entries message", err)
	}
}

func TestShortDigestNeverPanics(t *testing.T) {
	cases := map[string]string{
		"":                 "",
		"abc":              "abc",
		"0123456789ab":     "0123456789ab",
		"0123456789abcdef": "0123456789ab",
	}
	for input, want := range cases {
		if got := shortDigest(input); got != want {
			t.Errorf("shortDigest(%q) = %q, want %q", input, got, want)
		}
	}
}
