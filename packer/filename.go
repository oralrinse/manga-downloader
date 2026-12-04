// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package packer

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"text/template"

	"github.com/elboletaire/manga-downloader/grabber"
)

// FilenameTemplateParts represents the parts of a filename
type FilenameTemplateParts struct {
	// Series represents the series name (e.g. "One Piece")
	Series string
	// Number represents the chapter number (e.g. "1.0")
	Number string
	// Title represents the chapter title (e.g. "The Beginning")
	Title string
	// Version placeholder appended to the title in case of duplicate filenames (e.g. "3")
	Version int
}

// FilenameTemplateDefault is the default filename template
const FilenameTemplateDefault = "{{.Series}} {{.Number}} - {{.Title}}{{if gt .Version 1}} v{{.Version}}{{end}}"

// NewFilenameFromTemplate returns a new filename from a series title, a chapter and a template
func NewFilenameFromTemplate(templ string, parts FilenameTemplateParts) (string, error) {
	tmpl, err := template.New("filename").Parse(templ)
	if err != nil {
		return "", err
	}

	buffer := new(bytes.Buffer)
	err = tmpl.Execute(buffer, parts)
	if err != nil {
		return "", err
	}

	// The template's *literal* text is user input too: `-t '{{.Series}}: {{.Title}}'`
	// would otherwise put a colon (or `*`, `?`, `<`, `>`, `|`) straight into a
	// file name and fail at creation time on Windows only, leaving a
	// zero-byte residue behind. Sanitising the rendered result - rather than
	// only the substituted parts - closes that hole while still allowing
	// templates that create a subdirectory per series.
	return SanitizeFilenamePath(buffer.String()), nil
}

// SanitizeFilenamePath sanitises every segment of a rendered file-name
// template and rejoins them with "/". Each segment goes through
// SanitizeFilename, so an illegal character anywhere in the template can no
// longer reach the filesystem; ".." and "." segments are dropped so a template
// cannot escape the output directory, and empty segments collapse.
func SanitizeFilenamePath(rendered string) string {
	normalised := strings.ReplaceAll(rendered, "\\", "/")
	var segments []string
	for _, segment := range strings.Split(normalised, "/") {
		if segment == "" || segment == "." || segment == ".." {
			continue
		}
		segment = strings.TrimSpace(SanitizeFilename(segment))
		if segment == "" {
			continue
		}
		segments = append(segments, segment)
	}
	if len(segments) == 0 {
		return "untitled"
	}
	return strings.Join(segments, "/")
}

// NewChapterFileTemplateParts returns a new FilenameTemplateParts from a title and a chapter
func NewChapterFileTemplateParts(title string, chapter *grabber.Chapter) FilenameTemplateParts {
	return FilenameTemplateParts{
		Series: SanitizeFilename(title),
		Number: strings.Replace(fmt.Sprintf("%.1f", chapter.GetNumber()), ".0", "", 1),
		Title:  SanitizeFilename(chapter.GetTitle()),
	}
}

// paddedChapterNumber formats a chapter number zero-padded to (at least) 4
// integer digits so lexicographic ordering matches numeric ordering (e.g.
// 1 -> "0001", 10.5 -> "0010.5", 1186 -> "1186"). Reuses the same
// "%.1f, strip trailing .0" idea as NewChapterFileTemplateParts.
func paddedChapterNumber(number float64) string {
	numStr := strings.Replace(fmt.Sprintf("%.1f", number), ".0", "", 1)

	intPart, fracPart := numStr, ""
	if i := strings.IndexByte(numStr, '.'); i >= 0 {
		intPart, fracPart = numStr[:i], numStr[i:]
	}

	intVal, err := strconv.Atoi(intPart)
	if err != nil {
		// Fall back to the unpadded representation if parsing ever fails.
		return numStr
	}

	return fmt.Sprintf("%04d%s", intVal, fracPart)
}

// windowsReservedNames are the device names Windows refuses to create, with or
// without an extension ("CON", "con.cbz", "aux.txt"). A series called "CON" is
// unlikely, but a chapter titled "NUL" or "PRN" is not impossible, and the
// failure is a hard error at file creation time.
var windowsReservedNames = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true,
	"COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true,
	"LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
}

// SanitizeFilename sanitizes a filename
func SanitizeFilename(filename string) string {
	sanitized := strings.Replace(filename, "/", "_", -1)
	sanitized = strings.Replace(sanitized, "\\", "_", -1)
	sanitized = strings.Replace(sanitized, ":", ";", -1)
	sanitized = strings.Replace(sanitized, "?", "¿", -1)
	sanitized = strings.Replace(sanitized, `"`, "'", -1)
	// The remaining Windows-forbidden characters: a title like "Re:Zero *" or
	// "A|B" would otherwise fail on Windows only, which is the worst kind of
	// platform-specific bug to debug from a bug report.
	sanitized = strings.Map(func(r rune) rune {
		switch r {
		case '*', '<', '>', '|':
			return '_'
		}
		return r
	}, sanitized)

	// Drop ASCII control characters: they come from remote HTML (chapter or
	// series titles) and can make file creation fail or corrupt terminal
	// output. Path separators were already replaced above, so the result can
	// never escape the output directory.
	sanitized = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, sanitized)

	// Windows rejects trailing dots and spaces in file names; trimming them
	// here keeps behavior identical across platforms.
	sanitized = strings.TrimRight(sanitized, " .")

	// A title made only of control characters would leave an empty name; the
	// caller appends " - .cbz" and the file would be unusable.
	if sanitized == "" {
		return "untitled"
	}

	// Windows treats "CON", "NUL", "COM1"… as devices even with an extension,
	// so a name whose stem matches one is prefixed rather than rejected.
	stem := sanitized
	if i := strings.IndexByte(stem, '.'); i > 0 {
		stem = stem[:i]
	}
	if windowsReservedNames[strings.ToUpper(stem)] {
		sanitized = "_" + sanitized
	}

	return sanitized
}
