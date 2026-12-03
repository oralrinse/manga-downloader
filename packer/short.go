// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package packer

import (
	"fmt"
	"strconv"
	"strings"
)

// ShortChapterPrefix marks a chapter archive whose image count is below the
// verify-cbz default minimum but whose pages the site's own reader manifest
// declared in advance. It is written as the ZIP archive comment by PackSingle
// and read by tools/verify-cbz, so a genuinely short chapter (a site that
// serves two-page chapters, such as toonhunter.com) can be told apart from a
// truncated or corrupt one without lowering the default minimum for anybody.
const ShortChapterPrefix = "mangadl-short:v1"

// ShortChapterMinimum is the verify-cbz default minimum a chapter has to fall
// below before the evidence comment is worth writing. An archive with at least
// this many pages passes the normal check on its own, so marking it would only
// change its bytes and blur what the marker means.
const ShortChapterMinimum = 3

// shortChapterComment returns the archive comment that vouches for a chapter's
// page count, or "" when the chapter does not carry that evidence.
//
// The comment is minted only when three separately kept numbers agree: the
// count the site's reader declared (chapter.PagesCount, taken from the reader
// JSON/HTML before any image was fetched), the page URLs the adapter listed,
// and the files the downloader produced. Every file must also hold a
// non-empty, recognisable image. Any disagreement means a page was lost
// between the reader and the archive, and then no comment is written: the
// archive stays subject to the normal minimum.
//
// It is also only minted below ShortChapterMinimum. Writing it on every
// chapter made every archive differ from the ones this project already
// archived, for no gain: the marker exists to explain an archive that looks
// short, not to annotate normal ones.
func shortChapterComment(chapter *DownloadedChapter) string {
	if chapter == nil || chapter.Chapter == nil {
		return ""
	}
	declared := chapter.PagesCount
	if declared <= 0 || declared >= ShortChapterMinimum {
		return ""
	}
	if int64(len(chapter.Pages)) != declared || int64(len(chapter.Files)) != declared {
		return ""
	}
	for _, file := range chapter.Files {
		if file == nil || len(file.Data) == 0 || extFromContent(file.Data) == "" {
			return ""
		}
	}
	return fmt.Sprintf("%s pages=%d declared=%d", ShortChapterPrefix, declared, declared)
}

// ShortChapterComment is the exported form of shortChapterComment, used by
// tests and by any caller that packs a DownloadedChapter itself.
func ShortChapterComment(chapter *DownloadedChapter) string {
	return shortChapterComment(chapter)
}

// ParseShortChapterComment parses the evidence comment written by
// shortChapterComment. ok is false for an absent, unknown or malformed
// comment, so a caller can fall back to its normal minimum.
func ParseShortChapterComment(comment string) (pages, declared int64, ok bool) {
	rest, found := strings.CutPrefix(comment, ShortChapterPrefix+" ")
	if !found {
		return 0, 0, false
	}
	fields := strings.Fields(rest)
	if len(fields) != 2 {
		return 0, 0, false
	}
	pageField, okPages := strings.CutPrefix(fields[0], "pages=")
	declaredField, okDeclared := strings.CutPrefix(fields[1], "declared=")
	if !okPages || !okDeclared {
		return 0, 0, false
	}
	pages, err := strconv.ParseInt(pageField, 10, 64)
	if err != nil || pages <= 0 {
		return 0, 0, false
	}
	declared, err = strconv.ParseInt(declaredField, 10, 64)
	if err != nil || declared <= 0 {
		return 0, 0, false
	}
	return pages, declared, true
}
