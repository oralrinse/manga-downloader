// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package packer

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/elboletaire/manga-downloader/downloader"
	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/fatih/color"
)

// Supported output formats (see grabber.Settings.Format)
const (
	FormatCBZ = "cbz"
	FormatRaw = "raw"
)

// maxFilenameVersions caps how many " v2", " v3", ... candidates pack() will
// try before giving up. Without it, a filename template that cannot produce a
// free name would spin forever creating and deleting temp files.
const maxFilenameVersions = 1000

// DownloadedChapter represents a downloaded chapter (a Chapter + Files)
type DownloadedChapter struct {
	*grabber.Chapter
	Files []*downloader.File
}

// PackSingle packs a single downloaded chapter.
//
// ctx aborts packing between pages and before the final artifact is
// published; when it is cancelled the caller gets ctx.Err() and no new file
// or directory is left behind.
func PackSingle(ctx context.Context, outputdir string, s grabber.Site, chapter *DownloadedChapter, progress func(page, progress int)) (string, error) {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return "", err
	}
	title, _ := s.FetchTitle()
	// A chapter that the site's reader manifest declared complete while the
	// downloader holds exactly that many images gets the short-chapter
	// evidence comment (see ShortChapterPrefix); otherwise "" and the archive
	// keeps the default minimum.
	comment := shortChapterComment(chapter)
	return pack(ctx, outputdir, s.GetFormat(), s.GetFilenameTemplate(), title, NewChapterFileTemplateParts(title, chapter.Chapter), namePages(chapter.Files, s.GetConvertImages()), comment, progress)
}

// PackBundle packs a bundle of downloaded chapters, grouping each chapter's
// pages into its own folder inside the archive (Chapter 0001/000.jpg, ...)
// so chapter boundaries survive bundling instead of a single flat renumbering.
//
// ctx aborts packing between chapters and pages and before the final artifact
// is published; when it is cancelled the caller gets ctx.Err() and no new file
// or directory is left behind.
func PackBundle(ctx context.Context, outputdir string, s grabber.Site, chapters []*DownloadedChapter, rng string, progress func(page, progress int)) (string, error) {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return "", err
	}
	title, _ := s.FetchTitle()
	files := []File{}
	// Several chapters can share a number (a site re-releasing the same chapter,
	// or two genuinely distinct chapters both numbered, e.g. a pair of
	// season-finale entries). Each chapter gets its own "Chapter 0001/" folder
	// so chapter boundaries survive bundling, so repeated numbers are
	// disambiguated with a " (2)", " (3)" suffix instead of silently merging
	// both chapters' pages into one folder (which would lose the first one's).
	usedFolders := map[string]int{}
	for _, chapter := range chapters {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		base := SanitizeFilename(fmt.Sprintf("Chapter %s", paddedChapterNumber(chapter.GetNumber())))
		folder := base
		if n := usedFolders[base]; n > 0 {
			folder = fmt.Sprintf("%s (%d)", base, n+1)
		}
		usedFolders[base]++

		for _, page := range namePages(chapter.Files, s.GetConvertImages()) {
			files = append(files, File{
				Name: fmt.Sprintf("%s/%s", folder, page.Name),
				Data: page.Data,
			})
		}
	}

	// The series title goes through the same SanitizeFilename as the single
	// chapter path (NewChapterFileTemplateParts): bundle filenames are written
	// to the filesystem too, and titles legally contain characters Windows
	// forbids in names ("My New Girlfriend Is Not Human?" was saved with a
	// literal '?', which drvfs turns into unaddressable U+F03F on NTFS).
	// Bundles mix chapters, so they carry no single-chapter evidence.
	return pack(ctx, outputdir, s.GetFormat(), s.GetFilenameTemplate(), title, FilenameTemplateParts{
		Series: SanitizeFilename(title),
		Number: rng,
		Title:  "bundle",
	}, files, "", progress)
}

// namePages names a chapter's pages sequentially (000.jpg, 001.png, ...),
// restarting at 000 for each call, with extensions detected from the image
// bytes. Pages whose format is listed in formats are transcoded to JPEG first,
// so e-readers that can't render AVIF (or WebP) still get a readable archive.
func namePages(pages []*downloader.File, formats grabber.ConvertFormats) []File {
	named := make([]File, len(pages))
	for i, page := range pages {
		data, ext := page.Data, extFromContent(page.Data)

		if formats.Has(ext) {
			converted, err := convertToJPEG(data)
			if err != nil {
				// keep both the original bytes and the original extension:
				// aborting would lose the whole chapter (the whole bundle, when
				// bundling) over a single bad page, and naming undecodable
				// bytes .jpg would only make the failure more confusing
				color.Yellow("- warning: page %03d: converting %s to jpeg: %s (keeping the original)", i, ext, err)
			} else {
				data, ext = converted, "jpg"
			}
		}

		named[i] = File{
			Name: fmt.Sprintf("%03d.%s", i, ext),
			Data: data,
		}
	}
	return named
}

// pack writes the files under a filename derived from template, bumping the
// {{.Version}} part when an earlier version exists. The number of attempts is
// bounded (maxFilenameVersions) and a template that cannot express a version
// fails immediately instead of looping forever on the same existing name.
func pack(ctx context.Context, outputdir, format, template, title string, parts FilenameTemplateParts, files []File, comment string, progress func(page, progress int)) (string, error) {
	ctx = normalizeContext(ctx)
	parts.Version = 1

	// Probe once whether {{.Version}} actually changes the produced name. A
	// template without it produces the same name for every version, so the
	// "already exists -> bump version" loop below could never terminate.
	usesVersion, err := templateVariesWithVersion(template, parts)
	if err != nil {
		return "", fmt.Errorf("- error creating filename for chapter %s: %s", title, err)
	}

	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if parts.Version > maxFilenameVersions {
			return "", fmt.Errorf("- refusing to try more than %d filename versions for chapter %s (template %q)", maxFilenameVersions, title, template)
		}

		filename, err := NewFilenameFromTemplate(template, parts)
		if err != nil {
			return "", fmt.Errorf("- error creating filename for chapter %s: %s", title, err.Error())
		}

		var name string
		if format == FormatRaw {
			name = filename
			err = SaveRaw(ctx, filepath.Join(outputdir, name), files, progress)
		} else {
			name = filename + ".cbz"
			err = archiveCBZ(ctx, filepath.Join(outputdir, name), files, comment, progress)
		}

		if os.IsExist(err) {
			if !usesVersion {
				return "", fmt.Errorf("- refusing to overwrite %q: filename template %q does not contain {{.Version}}; add {{.Version}} to the template so versions can be told apart", name, template)
			}
			parts.Version++
			continue
		}
		if err != nil {
			// A cancellation is the caller's answer, not a packing failure:
			// surface context.Canceled/DeadlineExceeded unwrapped so callers
			// and tests can compare it with errors.Is.
			if ctxErr := ctx.Err(); ctxErr != nil {
				return "", ctxErr
			}
			return "", fmt.Errorf("- error saving file %s: %s", name, err.Error())
		}

		return name, nil
	}
}

// templateVariesWithVersion reports whether rendering the template with
// Version=1 and Version=2 yields different names, i.e. whether bumping the
// version can ever produce a free filename.
func templateVariesWithVersion(template string, parts FilenameTemplateParts) (bool, error) {
	v1, v2 := parts, parts
	v1.Version, v2.Version = 1, 2
	name1, err := NewFilenameFromTemplate(template, v1)
	if err != nil {
		return false, err
	}
	name2, err := NewFilenameFromTemplate(template, v2)
	if err != nil {
		return false, err
	}
	return name1 != name2, nil
}
