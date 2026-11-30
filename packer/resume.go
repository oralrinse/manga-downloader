// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package packer

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/elboletaire/manga-downloader/grabber"
)

// ErrArchiveCorrupt marks an archive that exists but cannot be trusted.
var ErrArchiveCorrupt = errors.New("archive is corrupt")

// VerifyCBZ checks that path is a readable CBZ with at least one non-empty
// entry whose CRC matches. Reading every entry fully is what makes this a real
// check: archive/zip only validates a CRC when the entry reaches EOF, so a
// truncated or bit-rotted page fails here instead of at reading time.
func VerifyCBZ(path string) error {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return fmt.Errorf("%w: %s: %v", ErrArchiveCorrupt, filepath.Base(path), err)
	}
	defer zr.Close()

	if len(zr.File) == 0 {
		return fmt.Errorf("%w: %s has no entries", ErrArchiveCorrupt, filepath.Base(path))
	}

	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if f.UncompressedSize64 == 0 {
			return fmt.Errorf("%w: %s: entry %q is empty", ErrArchiveCorrupt, filepath.Base(path), f.Name)
		}
		rc, err := f.Open()
		if err != nil {
			return fmt.Errorf("%w: %s: entry %q: %v", ErrArchiveCorrupt, filepath.Base(path), f.Name, err)
		}
		_, copyErr := io.Copy(io.Discard, rc)
		closeErr := rc.Close()
		if copyErr != nil {
			return fmt.Errorf("%w: %s: entry %q: %v", ErrArchiveCorrupt, filepath.Base(path), f.Name, copyErr)
		}
		if closeErr != nil {
			return fmt.Errorf("%w: %s: entry %q: %v", ErrArchiveCorrupt, filepath.Base(path), f.Name, closeErr)
		}
	}

	return nil
}

// ExistingChapterArchive reports whether a trustworthy archive for chapter is
// already published under outputdir.
//
// It returns (path, true, nil) when the archive exists and passes VerifyCBZ,
// (path, false, ErrArchiveCorrupt-wrapped error) when it exists but is damaged
// — the caller can then decide to re-download it — and ("", false, nil) when
// there is nothing there.
//
// The copy of the chapter handed to this function must be the fetched one (the
// same value PackSingle uses), otherwise the computed name can differ from the
// archive on disk and the skip would silently miss.
//
// Only CBZ output is supported: a raw-output chapter is a directory, and
// "exists" there means "was interrupted", not "was finished", so it is left to
// the caller.
func ExistingChapterArchive(outputdir string, s grabber.Site, chapter *grabber.Chapter) (string, bool, error) {
	if s.GetFormat() != FormatCBZ {
		return "", false, nil
	}

	title, _ := s.FetchTitle()
	parts := NewChapterFileTemplateParts(title, chapter)
	parts.Version = 1
	name, err := NewFilenameFromTemplate(s.GetFilenameTemplate(), parts)
	if err != nil {
		return "", false, err
	}

	path := filepath.Join(outputdir, name+".cbz")
	fi, err := os.Stat(path)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() == 0 {
		return "", false, nil
	}

	if err := VerifyCBZ(path); err != nil {
		return path, false, err
	}

	return path, true, nil
}
