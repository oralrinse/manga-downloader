// Copyright (C) 2023-2026 Òscar Casajuana Alonso

// verify-cbz checks that the given .cbz files are real chapter archives:
//
//   - the file is a readable ZIP archive;
//   - every entry's data passes the ZIP CRC check (a flipped byte, a truncated
//     data stream or a half-written archive is reported, not ignored);
//   - every entry is a non-empty image (JPG/PNG/GIF/WebP, checked by magic
//     bytes) that decodes completely, so truncated pages are caught;
//   - each entry's extension matches its actual content;
//   - the archive holds at least MinPages image entries.
//
// A chapter the site genuinely serves short (toonhunter.com chapters are two
// pages) is not corrupt, so the minimum has an evidence-based exception: when
// the downloader's packer recorded the reader manifest in the archive comment
// (mangadl-short:v1 pages=N declared=N, see packer.ShortChapterPrefix) and the
// archive holds exactly those N images, the archive passes. The evidence is
// only honoured at the default minimum: raising -min-pages disables it, and a
// comment that disagrees with the actual entry count is a failure, never a
// pass. There is no per-site allowlist and the default minimum is unchanged.
//
// AVIF entries are a failure by default: the downloader converts AVIF pages
// to JPEG (--convert-images, on by default) precisely because no dedicated
// e-reader can render them, so an AVIF entry means that conversion silently
// didn't happen - the most likely cause being a build that lost its
// "-tags nodynamic". Pass -allow-avif to check an archive downloaded with
// --convert-images=none.
//
// Since P13-M1 the downloader exits non-zero when any chapter or page fails,
// but a zero exit still only proves it *believed* every page was an image.
// This tool re-checks the bytes independently, so smoke tests should inspect
// the produced archives to detect broken sites.
//
// Usage: go run ./tools/verify-cbz [-allow-avif] [-min-pages N] file1.cbz [...]
package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/elboletaire/manga-downloader/packer"
	"github.com/elboletaire/manga-downloader/packer/imgfmt"

	// Image decoders: image.Decode must recognise every format imgfmt.Sniff
	// accepts, otherwise a valid WebP/AVIF page would be reported as corrupt.
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	_ "github.com/gen2brain/avif"
	_ "golang.org/x/image/webp"
)

// MinPages is the default minimum number of image entries a chapter archive
// must contain to be considered valid.
const MinPages = 3

// maxEntryBytes bounds how much of a single entry is read for verification.
// Real manga pages are well under this; a larger entry means the archive holds
// something that is not a page (the downloader's downloader.maxImageBytes is
// 64 MiB, so this mirrors it).
const maxEntryBytes = 64 << 20

// maxDecodePixels bounds the decoded bitmap of one entry. Without it a 64 MiB
// PNG that declares 30000x30000 makes the decoder allocate ~3.6 GiB and the
// verifier dies with an OOM instead of reporting a bad archive (P14 S-16). A
// real double-page scan is far below this.
const maxDecodePixels = 100_000_000

// minPageEdge / minPagePixels reject a decodable but placeholder-sized entry
// (a 1x1 tracking pixel, a 32x32 icon). Real pages are far larger; these match
// the downloader's own validateImage bounds.
const (
	minPageEdge   = 64
	minPagePixels = 10_000
)

var (
	allowAvif = flag.Bool("allow-avif", false, "accept AVIF entries (for archives downloaded with --convert-images=none)")
	minPages  = flag.Int("min-pages", MinPages, "minimum number of image entries per archive")
)

func main() {
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "usage: verify-cbz [-allow-avif] [-min-pages N] file1.cbz [file2.cbz ...]")
		os.Exit(2)
	}

	failed := false
	for _, path := range flag.Args() {
		note, err := verifyDetailed(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "FAIL %s: %v\n", path, err)
			failed = true
			continue
		}
		if note != "" {
			fmt.Printf("OK   %s (%s)\n", path, note)
			continue
		}
		fmt.Printf("OK   %s\n", path)
	}

	if failed {
		os.Exit(1)
	}
}

// verify checks one archive. It is exported to tests through the same package,
// so the production checks and the tests that prove them can never drift.
func verify(path string) error {
	_, err := verifyDetailed(path)
	return err
}

// verifyDetailed is verify plus a human-readable note for archives that passed
// only through the short-chapter evidence (so the OK line shows why a 2-page
// archive was accepted instead of silently hiding the exception).
func verifyDetailed(path string) (note string, err error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return "", fmt.Errorf("cannot open as zip: %w", err)
	}
	defer r.Close()

	images := 0
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if f.UncompressedSize64 == 0 {
			return "", fmt.Errorf("entry %q is empty", f.Name)
		}
		if f.UncompressedSize64 > maxEntryBytes {
			return "", fmt.Errorf("entry %q is %d bytes, larger than a page should be", f.Name, f.UncompressedSize64)
		}

		// Reading to EOF makes archive/zip verify the entry's CRC: a flipped
		// byte or a truncated stream fails here even when the bytes still
		// look like an image header.
		data, err := readEntry(f)
		if err != nil {
			return "", fmt.Errorf("entry %q: %w", f.Name, err)
		}

		format, err := imageFormat(data)
		if err != nil {
			return "", fmt.Errorf("entry %q: %w", f.Name, err)
		}
		if format == "" {
			return "", fmt.Errorf("entry %q is not a recognised image", f.Name)
		}
		if format == "avif" && !*allowAvif {
			return "", fmt.Errorf("entry %q is AVIF; it should have been converted to JPEG (pass -allow-avif if it was downloaded with --convert-images=none)", f.Name)
		}
		// a page whose name disagrees with its bytes breaks reader software in
		// confusing ways, and is exactly what a half-done conversion produces
		if ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(f.Name), ".")); ext != format {
			return "", fmt.Errorf("entry %q is named %q but its content is %s", f.Name, ext, format)
		}
		// A header alone is not proof: a truncated JPEG keeps its SOI marker
		// and would pass a magic-byte-only check, so decode the whole page.
		if err := decodeImage(data); err != nil {
			return "", fmt.Errorf("entry %q is not a decodable %s image: %w", f.Name, format, err)
		}

		images++
	}

	// A short-chapter comment must agree with the archive even when the archive
	// is long enough: a stale or copied comment is a defect in either case, so
	// check it before deciding anything from it.
	shortOK, shortErr := shortChapterVerdict(r.Comment, images)
	if shortErr != nil {
		return "", shortErr
	}
	if images >= *minPages {
		return "", nil
	}
	if shortOK {
		if *minPages > MinPages {
			return "", fmt.Errorf("only %d image entries, expected at least %d (the archive declares a complete short chapter, but -min-pages was raised above the default %d)", images, *minPages, MinPages)
		}
		return fmt.Sprintf("short chapter: %d page(s), declared by the site reader", images), nil
	}
	return "", fmt.Errorf("only %d image entries, expected at least %d", images, *minPages)
}

// shortChapterVerdict decides whether an archive comment is the downloader's
// short-chapter evidence (packer.ShortChapterPrefix) and whether it matches
// what the archive actually holds.
func shortChapterVerdict(comment string, images int) (ok bool, err error) {
	if !strings.HasPrefix(comment, packer.ShortChapterPrefix) {
		return false, nil
	}
	pages, declared, parsed := packer.ParseShortChapterComment(comment)
	if !parsed {
		return false, fmt.Errorf("archive carries a malformed short-chapter comment %q", comment)
	}
	if pages != int64(images) || declared != int64(images) {
		return false, fmt.Errorf("archive comment declares %d page(s) (site reader: %d) but the archive holds %d image entries", pages, declared, images)
	}
	return true, nil
}

// readEntry reads one entry to EOF, which is what triggers archive/zip's CRC
// verification (zip.ErrChecksum).
func readEntry(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	data, err := io.ReadAll(io.LimitReader(rc, maxEntryBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxEntryBytes {
		return nil, fmt.Errorf("entry longer than %d bytes", maxEntryBytes)
	}

	return data, nil
}

// imageFormat sniffs an image format from its leading bytes via the shared
// packer/imgfmt sniff (the same one packer's extFromContent uses to name
// pages), returning "" when nothing is recognised.
func imageFormat(data []byte) (string, error) {
	head := data
	if len(head) > 12 {
		head = head[:12]
	}

	return imgfmt.Sniff(head), nil
}

// decodeImage fully decodes the page, so truncated or corrupt image data is
// reported as a failure instead of being packed as a "valid" image. The
// config pass catches a plausible header with impossible dimensions; the full
// decode catches a truncated pixel stream (a JPEG that keeps its SOI marker
// but lost its scan data).
func decodeImage(data []byte) error {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return fmt.Errorf("image reports %dx%d dimensions", cfg.Width, cfg.Height)
	}
	if cfg.Width < minPageEdge || cfg.Height < minPageEdge || cfg.Width*cfg.Height < minPagePixels {
		return fmt.Errorf("image is %dx%d, too small to be a page (placeholder?)", cfg.Width, cfg.Height)
	}
	// Checked before the full decode: the config pass already reports the
	// dimensions, so a decompression bomb never reaches the allocator.
	if int64(cfg.Width)*int64(cfg.Height) > maxDecodePixels {
		return fmt.Errorf("image is %dx%d, above the %d megapixel decode limit", cfg.Width, cfg.Height, maxDecodePixels/1_000_000)
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return err
	}
	if img.Bounds().Empty() {
		return errors.New("decoded image has empty bounds")
	}

	return nil
}
