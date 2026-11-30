// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package downloader

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"image"
	"mime"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	// Register the raster decoders image.Decode needs. AVIF is imported for
	// its DecodeConfig below; importing it also registers it with image.Decode.
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"github.com/elboletaire/manga-downloader/packer/imgfmt"
	"github.com/gen2brain/avif"
	_ "golang.org/x/image/webp"
)

const (
	// maxImageBytes bounds a single page download (D-19): a page that claims
	// to be an image but streams more than this is a broken/hostile response,
	// never a manga page, and must not be buffered without limit.
	maxImageBytes = 64 << 20

	// minImageBytes is the smallest byte count that can plausibly encode a
	// real raster image. Anything below it is a truncated body, a stub, or an
	// error page, not a page we should pack.
	minImageBytes = 64

	// maxImagePixels bounds the decoded bitmap, so a tiny compressed file can
	// not make the decoder allocate an unbounded buffer (decompression bomb).
	// A double-page scan is well under this.
	maxImagePixels = 100_000_000

	// imageHeadBytes is how many leading bytes the diagnostic error records.
	imageHeadBytes = 16
)

// ImageValidationError reports why a downloaded body was rejected as a page.
// It deliberately carries the diagnosable facts (URL, HTTP status, declared
// Content-Type, length, first bytes) so a failed page can be investigated from
// the log alone, instead of the old behaviour where an HTML challenge page was
// silently archived as 001.jpg.
type ImageValidationError struct {
	// URL is the page URL with its query string stripped (see redactURL).
	URL string
	// HTTPStatus is the response status; 0 when unknown.
	HTTPStatus int
	// ContentType is the declared Content-Type; "" when the transport did not
	// expose it.
	ContentType string
	// Length is len(data).
	Length int
	// Head holds at most the first imageHeadBytes bytes of the body.
	Head []byte
	// Class is the human-readable failure classification, e.g.
	// "html page instead of image" or "decode failed: ...".
	Class string

	// permanent marks errors a retry cannot fix (the size cap): FetchFile
	// stops immediately instead of re-downloading.
	permanent bool
}

// Error implements error.
func (e *ImageValidationError) Error() string {
	var b strings.Builder
	b.WriteString("image validation failed")
	if e.URL != "" {
		b.WriteString(" for ")
		b.WriteString(e.URL)
	}
	b.WriteString(": ")
	b.WriteString(e.Class)
	b.WriteString(" (")
	sep := ""
	if e.HTTPStatus != 0 {
		fmt.Fprintf(&b, "HTTP %d", e.HTTPStatus)
		sep = ", "
	}
	if e.ContentType != "" {
		fmt.Fprintf(&b, "%scontent-type %q", sep, e.ContentType)
	} else {
		fmt.Fprintf(&b, "%scontent-type <unset>", sep)
	}
	fmt.Fprintf(&b, ", %d bytes, head %x)", e.Length, e.Head)
	return b.String()
}

// Retryable reports whether another attempt could plausibly succeed. A page
// that was too large will be too large again, so that error is permanent; all
// other classifications (challenge page, truncation, bad decode) can clear on
// a retry, matching the pre-existing retry policy for failed downloads.
func (e *ImageValidationError) Retryable() bool { return !e.permanent }

// imageContext is the response metadata the validator can include in its
// error. All fields are optional.
type imageContext struct {
	url         string
	statusCode  int
	contentType string
}

// ValidateImage reports whether data is a real, fully decodable raster image
// of a format the packer can name (JPEG, PNG, GIF, WebP or AVIF). contentType
// is the response's declared Content-Type; it may be empty. The error, when
// non-nil, is an *ImageValidationError.
//
// It is exported so the gate can be tested and reused without a live HTTP
// response; the downloader calls it on every fetched page before a *File is
// produced.
func ValidateImage(data []byte, contentType string) error {
	return validateImage(data, imageContext{contentType: contentType})
}

// validateImage is ValidateImage plus the response facts used for diagnostics.
func validateImage(data []byte, meta imageContext) error {
	fail := func(class string, permanent bool) error {
		return &ImageValidationError{
			URL:         redactURL(meta.url),
			HTTPStatus:  meta.statusCode,
			ContentType: strings.TrimSpace(meta.contentType),
			Length:      len(data),
			Head:        headBytes(data),
			Class:       class,
			permanent:   permanent,
		}
	}

	if len(data) == 0 {
		return fail("empty response body", false)
	}
	// The hard cap is checked before any classification: an over-limit body is
	// permanent (retrying only re-downloads 64 MiB) regardless of what its
	// first bytes look like.
	if len(data) > maxImageBytes {
		return fail(fmt.Sprintf("response body exceeds the %d MiB image limit", maxImageBytes>>20), true)
	}

	// Sniff first: a real image's magic bytes must be present before any
	// decoder gets to interpret arbitrary attacker-controlled content. This
	// also runs before the size floor so a small HTML/CAPTCHA/JSON page is
	// reported by what it is ("html page instead of image") rather than by the
	// less actionable "too small", which would hide a large challenge page's
	// real failure mode behind a size heuristic.
	format := imgfmt.Sniff(data)
	if format == "" {
		return fail(classifyNonImage(data), false)
	}
	if len(data) < minImageBytes {
		return fail(fmt.Sprintf("too small to be an image (%d bytes, minimum %d)", len(data), minImageBytes), false)
	}

	switch format {
	case "avif":
		// AVIF is container-heavy; the box header was already checked by
		// imgfmt.Sniff. DecodeConfig is enough to catch truncation/corruption
		// here, and it is the same WASM decoder packer uses for conversion.
		if _, err := avif.DecodeConfig(bytes.NewReader(data)); err != nil {
			return fail("decode failed: "+err.Error(), false)
		}
	case "jpg", "png", "gif", "webp":
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return fail("decode failed: "+err.Error(), false)
		}
		if cfg.Width <= 0 || cfg.Height <= 0 {
			return fail(fmt.Sprintf("decode failed: invalid dimensions %dx%d", cfg.Width, cfg.Height), false)
		}
		if int64(cfg.Width)*int64(cfg.Height) > maxImagePixels {
			return fail(fmt.Sprintf("decode failed: image dimensions %dx%d exceed the %d megapixel limit", cfg.Width, cfg.Height, maxImagePixels/1_000_000), false)
		}
		// A full decode (not just the header) is what catches a body cut at
		// some point: truncated JPEG/WebP data fails here, and the PNG decoder
		// verifies chunk CRCs on the way through.
		if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
			return fail("decode failed: "+err.Error(), false)
		}
	}

	// Checked last: a mislabelled Content-Type must never rescue bytes that
	// are already known not to be an image, and bytes that do decode are only
	// rejected here when the declaration is clearly non-image.
	if !contentTypeLooksLikeImage(meta.contentType) {
		return fail(fmt.Sprintf("declared content-type %q is not an image", strings.TrimSpace(meta.contentType)), false)
	}
	return nil
}

// classifyNonImage names what an unrecognised body actually is. It is only
// reached when the magic-byte sniff found no image format.
func classifyNonImage(data []byte) string {
	trimmed := trimLeadingSpace(data)
	lower := bytes.ToLower(trimmed)

	switch {
	case bytes.HasPrefix(lower, []byte("<!doctype")),
		bytes.HasPrefix(lower, []byte("<html")),
		bytes.HasPrefix(lower, []byte("<head")),
		bytes.HasPrefix(lower, []byte("<body")),
		bytes.HasPrefix(lower, []byte("<script")),
		bytes.HasPrefix(lower, []byte("<div")),
		bytes.HasPrefix(lower, []byte("<meta")),
		bytes.HasPrefix(lower, []byte("<!--")):
		return "html page instead of image"
	case bytes.HasPrefix(lower, []byte("<?xml")),
		bytes.HasPrefix(lower, []byte("<svg")):
		return "xml document instead of image"
	case len(trimmed) > 0 && (trimmed[0] == '<'):
		return "markup instead of image"
	case len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '['):
		return "json document instead of image"
	case bytes.HasPrefix(data, []byte("PK\x03\x04")),
		bytes.HasPrefix(data, []byte("PK\x05\x06")):
		return "zip archive instead of image"
	case bytes.HasPrefix(data, []byte("%PDF-")):
		return "pdf document instead of image"
	case looksLikeText(data):
		return "plain text instead of image"
	default:
		return "unrecognised image format"
	}
}

// contentTypeLooksLikeImage reports whether a declared Content-Type is
// compatible with an image body. A missing header and generic binary types
// are accepted (the bytes already passed the decode gate); only declarations
// that clearly contradict an image are rejected.
func contentTypeLooksLikeImage(contentType string) bool {
	mediaType := strings.TrimSpace(contentType)
	if mediaType == "" {
		return true
	}
	if parsed, _, err := mime.ParseMediaType(mediaType); err == nil {
		mediaType = parsed
	} else if i := strings.IndexByte(mediaType, ';'); i >= 0 {
		mediaType = strings.TrimSpace(mediaType[:i])
	}
	mediaType = strings.ToLower(mediaType)

	switch {
	case mediaType == "", mediaType == "application/octet-stream", mediaType == "binary/octet-stream":
		return true
	case strings.HasPrefix(mediaType, "image/"):
		return true
	case strings.HasPrefix(mediaType, "text/"):
		return false
	case strings.HasSuffix(mediaType, "+xml"), strings.HasSuffix(mediaType, "+json"):
		return false
	}
	switch mediaType {
	case "application/json", "application/xml", "application/pdf",
		"application/zip", "application/x-zip-compressed",
		"application/javascript", "application/xhtml+xml":
		return false
	}
	// Unknown application/* types are tolerated: a CDN that says
	// application/x-download for a real image must keep working.
	return true
}

// looksLikeText reports whether data reads as human-readable text rather than
// binary. It only inspects the head, enough to separate a text/error page from
// unrecognised binary data.
func looksLikeText(data []byte) bool {
	sample := data
	if len(sample) > 4096 {
		sample = sample[:4096]
	}
	// A fixed-size cut can split the last UTF-8 rune; trim up to three bytes
	// until the prefix is valid again before deciding it is binary.
	for len(sample) > 0 && !utf8.Valid(sample) && len(data) > 4096 && len(sample) > 4093 {
		sample = sample[:len(sample)-1]
	}
	if !utf8.Valid(sample) {
		return false
	}
	total, printable := 0, 0
	for _, r := range string(sample) {
		total++
		if r == '\n' || r == '\r' || r == '\t' || unicode.IsPrint(r) {
			printable++
		}
	}
	return total > 0 && printable*100/total >= 95
}

// trimLeadingSpace strips ASCII whitespace and a UTF-8 BOM, so a challenge
// page prefixed with blank lines is still recognised.
func trimLeadingSpace(data []byte) []byte {
	data = bytes.TrimLeft(data, " \t\r\n\f\v")
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	return bytes.TrimLeft(data, " \t\r\n\f\v")
}

// headBytes returns a copy of at most the first imageHeadBytes bytes.
func headBytes(data []byte) []byte {
	n := len(data)
	if n > imageHeadBytes {
		n = imageHeadBytes
	}
	head := make([]byte, n)
	copy(head, data[:n])
	return head
}

// redactURL keeps only scheme, host and path: download URLs can carry
// tokens/signatures in the query, which must not end up in logs.
func redactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return raw
	}
	return u.Scheme + "://" + u.Host + u.Path
}

// hexHead is a tiny helper for tests and diagnostics that need the head as a
// plain hex string.
func hexHead(data []byte) string { return hex.EncodeToString(headBytes(data)) }
