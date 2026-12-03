// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"

	mangahttp "github.com/elboletaire/manga-downloader/http"
)

// describeFetchError turns a fetch/pack error into a human-readable failure
// class. The CLI prints the class plus the underlying detail, so a user can tell
// "the site denied access" from "my proxy is down" from "the chapter is gone"
// without reading a stack trace (deliverable 3: distinct messages per class).
func describeFetchError(err error) string {
	if err == nil {
		return ""
	}

	var statusErr *mangahttp.HTTPStatusError
	if errors.As(err, &statusErr) {
		switch {
		case statusErr.Code == 401 || statusErr.Code == 403:
			return fmt.Sprintf("access denied (HTTP %d): %s", statusErr.Code, err)
		case statusErr.Code == 404 || statusErr.Code == 410:
			return fmt.Sprintf("not found (HTTP %d): %s", statusErr.Code, err)
		case statusErr.Code == 429:
			return fmt.Sprintf("rate limited (HTTP %d): %s", statusErr.Code, err)
		case statusErr.Code >= 500:
			return fmt.Sprintf("site server error (HTTP %d): %s", statusErr.Code, err)
		}
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return "timed out: " + err.Error()
	}
	if errors.Is(err, context.Canceled) {
		return "cancelled"
	}

	var netErr net.Error
	if errors.As(err, &netErr) {
		return "network error: " + err.Error()
	}

	return err.Error()
}

// verifySavedArchive checks that a saved file is usable: a raw-format chapter is
// a directory, a CBZ must open as a zip and must not contain empty entries. It
// deliberately does not decompress every page (that is O(file size) and already
// done by the packer); it catches the failure modes that used to exit 0: a
// truncated file, a non-zip file and a zero-byte archive.
func verifySavedArchive(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("saved file missing: %s: %w", filepath.Base(path), err)
	}
	if info.IsDir() {
		// --format raw keeps the images in a directory; nothing to unzip.
		return nil
	}

	zr, err := zip.OpenReader(path)
	if err != nil {
		return fmt.Errorf("corrupt CBZ %s: %w", filepath.Base(path), err)
	}
	defer zr.Close()

	if len(zr.File) == 0 {
		return fmt.Errorf("corrupt CBZ %s: archive has no entries", filepath.Base(path))
	}
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if f.UncompressedSize64 == 0 {
			return fmt.Errorf("corrupt CBZ %s: entry %q is empty", filepath.Base(path), f.Name)
		}
	}

	return nil
}
