// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package packer

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// File represents a named entry to be written into a CBZ archive
type File struct {
	// Name is the zip entry name (may include a directory prefix, e.g. "Chapter 0001/000.jpg")
	Name string
	// Data is the raw file contents
	Data []byte
}

// ArchiveCBZ archives the given named files into a CBZ file.
//
// The archive is written to a temporary file in the destination directory and
// only linked to its final name once the zip central directory has been
// flushed, synced and read back end to end. An interrupted or failed write
// therefore leaves either no file at all or an intact one, never a truncated
// .cbz that a later run (or a reader) would mistake for a finished download.
// Publishing uses a hard link, which is atomic and fails with fs.ErrExist
// instead of silently replacing an existing archive; the caller relies on
// that to pick the next filename version.
//
// ctx aborts the write between pages and immediately before publishing; on
// cancellation the temporary file is removed and ctx.Err() is returned, so a
// cancelled run can never leave a final artifact behind.
//
// The archive carries no comment; archiveCBZ adds one.
func ArchiveCBZ(ctx context.Context, filename string, files []File, progress func(page, progress int)) error {
	return archiveCBZ(ctx, filename, files, "", progress)
}

// archiveCBZ writes a CBZ with an optional ZIP archive comment. The comment is
// how a complete but short chapter records the site reader's page manifest
// (see ShortChapterPrefix); it is verified on the temp file before publishing,
// exactly like the entries themselves.
func archiveCBZ(ctx context.Context, filename string, files []File, comment string, progress func(page, progress int)) error {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(files) == 0 {
		return errors.New("no files to pack")
	}

	dir := filepath.Dir(filename)
	// A template may legitimately put chapters in a subdirectory
	// (`-t '{{.Series}}/{{.Number}}'`), so create the parent before writing
	// the temp file; without this the documented template shape fails at
	// creation time on every platform.
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(filename)+".part-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	// published flips to true once the temp file has been linked under its
	// final name; until then every return path removes the partial file.
	published := false
	defer func() {
		_ = tmp.Close()
		if !published {
			_ = os.Remove(tmpName)
		}
	}()

	w := zip.NewWriter(tmp)
	if comment != "" {
		if err := w.SetComment(comment); err != nil {
			return fmt.Errorf("setting archive comment: %w", err)
		}
	}
	for _, file := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		name, err := safeZipEntryName(file.Name)
		if err != nil {
			return err
		}
		// An empty entry is not a page: it would make the archive count a page
		// that no reader can display, so refuse it here as the last line of
		// defence behind downloader's image validation.
		if len(file.Data) == 0 {
			return fmt.Errorf("entry %q has no data: refusing to pack an empty page", name)
		}
		f, err := w.Create(name)
		if err != nil {
			return err
		}
		if _, err = f.Write(file.Data); err != nil {
			return err
		}
		if progress != nil {
			progress(1, 0) // Report progress by single page increments
		}
	}
	if err = w.Close(); err != nil {
		return err
	}
	// Flush to disk before publishing: a crash right after the rename must not
	// leave a name pointing at a file whose blocks were never written.
	if err = tmp.Sync(); err != nil {
		return err
	}

	// Pre-publish self-verification (T5): reopen the temp file as a real zip
	// and read every entry to EOF. The zip reader checks each entry's CRC32
	// while reading; this additionally asserts the entry count and each
	// uncompressed size against what this process wrote. A corrupt temp file
	// is therefore unpublishable even though it is still just a temp name.
	if err = verifyArchive(tmpName, files); err != nil {
		return fmt.Errorf("refusing to publish unverified archive %s: %w", filepath.Base(filename), err)
	}
	if comment != "" {
		if err = verifyArchiveComment(tmpName, comment); err != nil {
			return fmt.Errorf("refusing to publish unverified archive %s: %w", filepath.Base(filename), err)
		}
	}

	// Last gate: a cancellation that arrived during verification must not be
	// followed by a publish.
	if err = ctx.Err(); err != nil {
		return err
	}

	// 0644 (honouring the process umask is not possible with Chmod, so this is
	// the explicit final mode): the archive is ordinary content, and 0666 left
	// every downloaded CBZ world-writable (P12 D-38).
	if err = tmp.Chmod(0o644); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}

	if err = os.Link(tmpName, filename); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return err
		}
		// Filesystems without hard links (e.g. some FUSE/network mounts)
		// cannot publish atomically; fall back to a checked rename, keeping
		// the no-clobber contract.
		if _, statErr := os.Lstat(filename); statErr == nil {
			return &os.PathError{Op: "open", Path: filename, Err: fs.ErrExist}
		}
		if renameErr := os.Rename(tmpName, filename); renameErr != nil {
			return renameErr
		}
	}
	published = true
	// The archive is safely published under its final name; a leftover temp
	// name here is cosmetic, never a correctness problem.
	_ = os.Remove(tmpName)
	return nil
}

// verifyArchive reads a just-written archive back and proves it matches the
// files that were meant to go into it: same entry count, same names in the
// same order, same uncompressed sizes, and every entry readable to EOF (which
// makes archive/zip verify the CRC32 of each entry). It is the publish gate
// ArchiveCBZ runs against its own temp file; tests call it directly to prove a
// corrupted archive would be rejected.
func verifyArchive(filename string, files []File) error {
	r, err := zip.OpenReader(filename)
	if err != nil {
		return fmt.Errorf("opening written archive: %w", err)
	}
	defer r.Close()

	if len(r.File) != len(files) {
		return fmt.Errorf("archive has %d entries, expected %d", len(r.File), len(files))
	}
	for i, file := range files {
		entry := r.File[i]
		wantName, err := safeZipEntryName(file.Name)
		if err != nil {
			return err
		}
		if entry.Name != wantName {
			return fmt.Errorf("entry %d is named %q, expected %q", i, entry.Name, wantName)
		}
		if entry.UncompressedSize64 != uint64(len(file.Data)) {
			return fmt.Errorf("entry %q records %d uncompressed bytes, wrote %d", entry.Name, entry.UncompressedSize64, len(file.Data))
		}
		rc, err := entry.Open()
		if err != nil {
			return fmt.Errorf("opening entry %q: %w", entry.Name, err)
		}
		n, readErr := io.Copy(io.Discard, rc)
		closeErr := rc.Close()
		if readErr != nil {
			// CRC mismatches surface here: the reader compares the computed
			// CRC32 with the central-directory value at EOF.
			return fmt.Errorf("reading entry %q: %w", entry.Name, readErr)
		}
		if closeErr != nil {
			return fmt.Errorf("closing entry %q: %w", entry.Name, closeErr)
		}
		if n != int64(len(file.Data)) {
			return fmt.Errorf("entry %q yielded %d bytes, wrote %d", entry.Name, n, len(file.Data))
		}
	}
	return nil
}

// verifyArchiveComment proves the archive comment survived the write. The
// comment is evidence (see ShortChapterPrefix), so a truncated or absent
// comment must stop the publish instead of silently downgrading a short
// chapter to "refused".
func verifyArchiveComment(filename, want string) error {
	r, err := zip.OpenReader(filename)
	if err != nil {
		return fmt.Errorf("reopening written archive: %w", err)
	}
	defer r.Close()
	if r.Comment != want {
		return fmt.Errorf("archive comment is %q, expected %q", r.Comment, want)
	}
	return nil
}

// normalizeContext turns a nil ctx into context.Background(), so the exported
// packer API stays usable from callers that have no context to give while the
// internal checks stay uniform.
func normalizeContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

// safeZipEntryName normalizes a zip entry name to the forward-slash form the
// ZIP spec requires and rejects names that would extract outside the target
// directory (absolute paths, "..", "." or empty segments). Entry names are
// built from site-provided titles, so this is a trust boundary: a title like
// "../../etc/passwd" must never become a zip entry.
func safeZipEntryName(name string) (string, error) {
	name = strings.ReplaceAll(name, "\\", "/")
	if name == "" {
		return "", errors.New("empty zip entry name")
	}
	if path.IsAbs(name) || strings.HasPrefix(name, "/") {
		return "", fmt.Errorf("absolute zip entry name %q", name)
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("unsafe zip entry name %q", name)
		}
	}
	return name, nil
}
