// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package packer

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/elboletaire/manga-downloader/packer/imgfmt"
)

// SaveRaw saves the given named files as plain image files inside dirname,
// one file per page, honoring directory prefixes in entry names (bundles).
//
// The whole tree is written into a sibling temp directory and only renamed to
// dirname once it is complete, so an interrupted run (ctx cancelled, disk
// full, transform/mkdir error) can never leave a directory that looks like a
// finished chapter. dirname must not already exist: an existing path returns
// an os.IsExist-compatible error, matching ArchiveCBZ's behaviour and letting
// the same version-bump loop in pack() handle the dedup.
func SaveRaw(ctx context.Context, dirname string, files []File, progress func(page, progress int)) error {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(files) == 0 {
		return errors.New("no files to pack")
	}

	// Fail before doing any work when the target is taken. This also keeps the
	// "existing dir -> os.IsExist" contract that pack()'s version bump uses.
	if _, err := os.Lstat(dirname); err == nil {
		return &os.PathError{Op: "mkdir", Path: dirname, Err: fs.ErrExist}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	// A template may legitimately put chapters in a subdirectory
	// (`-t '{{.Series}}/{{.Number}}'`), so create the parent of the target
	// directory before the temp directory is made next to it.
	if err := os.MkdirAll(filepath.Dir(dirname), 0o755); err != nil {
		return err
	}

	tmpDir, err := os.MkdirTemp(filepath.Dir(dirname), "."+filepath.Base(dirname)+".part-*")
	if err != nil {
		return err
	}
	published := false
	defer func() {
		if !published {
			_ = os.RemoveAll(tmpDir)
		}
	}()

	for _, file := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		path := filepath.Join(tmpDir, filepath.FromSlash(file.Name))
		if dir := filepath.Dir(path); dir != tmpDir {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return err
			}
		}
		if err := os.WriteFile(path, file.Data, 0644); err != nil {
			return err
		}
		if progress != nil {
			progress(1, 0) // Report progress by single page increments
		}
	}

	if err := ctx.Err(); err != nil {
		return err
	}
	// Re-check immediately before publishing: the earlier check is only a fast
	// path. Renaming a directory onto an existing *empty* directory would
	// silently replace it on POSIX, so this second check is what keeps the
	// no-clobber promise in practice. (Renaming a directory cannot be made
	// atomically no-clobber on POSIX, unlike ArchiveCBZ's hard link; the
	// remaining race is only with another process creating the exact same
	// chapter name during this function, which the version bump resolves on
	// the next run.)
	if _, err := os.Lstat(dirname); err == nil {
		return &os.PathError{Op: "mkdir", Path: dirname, Err: fs.ErrExist}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.Rename(tmpDir, dirname); err != nil {
		return err
	}
	published = true
	return nil
}

// extFromContent detects the file extension to use from the image bytes, so
// page files can be browsed directly with real extensions. It shares the
// format sniff with tools/verify-cbz via packer/imgfmt, and falls back to
// "jpg" for anything unrecognised so a page always gets a browsable extension.
func extFromContent(data []byte) string {
	if ext := imgfmt.Sniff(data); ext != "" {
		return ext
	}
	return "jpg"
}
