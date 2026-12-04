// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package downloader

import (
	"bytes"
	"encoding/hex"
	"errors"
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

	// minImageEdge and minImagePixels reject a decodable but non-page image:
	// a 1x1 tracking pixel, a 2x2 spacer, a 32x32 "image unavailable" icon or
	// a blank placeholder all pass a header-only check. The narrowest real
	// page (a single webtoon strip) is far wider than 64 px and covers far
	// more than 100x100 pixels, so these bounds do not reject real scans.
	minImageEdge   = 64
	minImagePixels = 10_000

	// uniformColourDelta is how much each channel may vary across the sampled
	// grid for an image to still count as a single-colour placeholder. It
	// absorbs JPEG ringing around a solid colour while staying far below the
	// variance of any real page.
	uniformColourDelta = 2 * 257

	// blankSampleGrid is the number of sample points per axis used by the
	// uniform-colour check (12x12 = 144 samples, cheap on every page).
	blankSampleGrid = 12

	// blankPaperColour is the channel floor for a page that is legitimately
	// empty: a scanned white page samples as ~255 in every channel, while the
	// colours sites use for "not available" cards are grey, saturated or
	// black. Anything below this floor is still a placeholder.
	blankPaperColour = 240

	// blankPaperFloorWebP is the floor for lossy WebP. golang.org/x/image/webp
	// converts YUV with the JPEG formula but does not expand the video range
	// (16..235), so a page that libwebp renders as pure white decodes as 235
	// here. Measured on silentquill.net page 3: Pillow reports (255,255,255),
	// this decoder reports (235,235,235). Keeping the 240 floor would refuse
	// every legitimate white page on every lossy-WebP site, so WebP gets the
	// video-range top instead, plus a neutrality check so a tinted card is
	// still refused.
	blankPaperFloorWebP = 232

	// blankPaperNeutral is how far the three channels may differ on a WebP
	// blank page. Only a page with no ink in any channel is legitimately empty.
	blankPaperNeutral = 8

	// adStripEdge marks a uniform-colour image as an inline advertisement
	// strip rather than a placeholder page. Some sites (renrensm.com) inject
	// a thin solid-colour banner between real pages; failing the whole chapter
	// for it is wrong, while packing it as a page is also wrong. A real page
	// is never this narrow on both axes.
	adStripEdge = 120

	// placeholderAspect marks a uniform-colour image as a site-side
	// placeholder card rather than a blank page: when it is as wide as it is
	// tall (or wider), it cannot be a manga page, which is always portrait.
	// Every observed card - nyxscans.com 800x348, the Baozimh family
	// (twmanga.com) 970x126 - is landscape. A real blank page (a white spread,
	// a page of pure black) is page-shaped and stays fatal, so this rule does
	// not weaken the solid-colour check that caught those.
	placeholderAspect = 1.0

	// imageHeadBytes is how many leading bytes the diagnostic error records.
	imageHeadBytes = 16
)

// ErrAdStrip marks an image that decoded fine but is a thin, solid-colour
// banner: an inline advertisement between pages, not content. Callers may skip
// such a page instead of failing the chapter, but must not silently keep it.
var ErrAdStrip = errors.New("inline ad strip")

// ErrPlaceholder marks an image that decoded fine but is a site-side
// placeholder card: a solid-colour block that is not portrait, i.e. not shaped
// like any page. Some sites (nyxscans.com, the Baozimh family on twmanga.com)
// put one such card in an otherwise complete chapter; failing the whole
// chapter for it loses a readable chapter, while keeping it would archive a
// grey rectangle as art. Callers may skip it, under the same
// "mostly skipped" guard as ErrAdStrip, so a chapter made only of cards still
// fails.
var ErrPlaceholder = errors.New("site placeholder image")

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

	// adStrip marks a thin uniform-colour banner (see ErrAdStrip).
	adStrip bool

	// placeholder marks a non-portrait uniform-colour card (see
	// ErrPlaceholder).
	placeholder bool
}

// Is reports whether the error is the ad-strip or the site-placeholder
// classification, so callers can skip that page with errors.Is(err, ErrAdStrip)
// or errors.Is(err, ErrPlaceholder) without matching strings.
func (e *ImageValidationError) Is(target error) bool {
	if target == ErrAdStrip {
		return e.adStrip
	}
	if target == ErrPlaceholder {
		return e.placeholder
	}
	return false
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
	// failStrip classifies a solid-colour image whose shape says "banner ad"
	// rather than "placeholder page".
	failStrip := func(class string) error {
		e := fail(class, false).(*ImageValidationError)
		e.adStrip = true
		return e
	}
	// failPlaceholder classifies a solid-colour, non-portrait image as a
	// site-side placeholder card (see ErrPlaceholder).
	failPlaceholder := func(class string) error {
		e := fail(class, false).(*ImageValidationError)
		e.placeholder = true
		return e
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
		cfg, err := avif.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return fail("decode failed: "+err.Error(), false)
		}
		// DecodeConfig still reports the real dimensions, so the placeholder
		// and decompression-bomb guards apply to AVIF too. A pixel-level
		// uniform-colour check is deliberately NOT done for AVIF: the WASM
		// decoder has no cheap partial decode, and a full decode of every AVIF
		// page would cost seconds per chapter.
		//
		// The banner-shape rule, however, only needs the header, and without it
		// a thin artwork banner is a *fatal* size error instead of a skippable
		// strip (AVIF readers such as genzupdates.com do splice banners).
		if bannerShaped(cfg.Width, cfg.Height) {
			return failStrip(fmt.Sprintf("banner-shaped image (%dx%d) spliced into the page list", cfg.Width, cfg.Height))
		}
		if problem := checkDimensions(cfg.Width, cfg.Height); problem != "" {
			return fail(problem, false)
		}
	case "jpg", "png", "gif", "webp":
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return fail("decode failed: "+err.Error(), false)
		}
		// A banner is not a page: komiku.org splices 928x60 KOMIKU.ORG
		// watermarks between pages. Unlike renrensm.com's solid-grey bar these
		// have text on them, so the uniform-colour test cannot see them, and
		// the size floor would reject the whole chapter instead of skipping
		// the banner. Shape is the reliable signal: real pages are never four
		// times longer than they are wide with an edge under adStripEdge.
		if bannerShaped(cfg.Width, cfg.Height) {
			return failStrip(fmt.Sprintf("banner-shaped image (%dx%d) spliced into the page list", cfg.Width, cfg.Height))
		}
		if problem := checkDimensions(cfg.Width, cfg.Height); problem != "" {
			return fail(problem, false)
		}
		// A full decode (not just the header) is what catches a body cut at
		// some point: truncated JPEG/WebP data fails here, and the PNG decoder
		// verifies chunk CRCs on the way through.
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return fail("decode failed: "+err.Error(), false)
		}
		// A solid-colour page is what a "loading"/"not available" placeholder
		// looks like once rendered: it decodes fine and passes every size
		// check, but it is not manga content. A solid-colour *strip* is
		// different: sites such as renrensm.com splice a thin banner ad
		// between pages, so it is reported as skippable instead of fatal.
		// A solid-colour *card* is a third case: nyxscans.com and the Baozimh
		// family embed one landscape placeholder in an otherwise complete
		// chapter. Manga pages are always portrait, so a non-portrait solid
		// image cannot be a blank page and is skippable.
		//
		// The fourth case is a page that really is empty. Readfairytail.com
		// serves chapter 1 of Fairy Tail with a plain white page in the middle,
		// and refusing the chapter loses the other 46 real pages with it. A
		// near-white solid is therefore kept as a legitimate blank page; every
		// other solid colour (grey, saturated, black, transparent) stays a hard
		// failure, because those are what sites substitute for pages they
		// cannot serve.
		if problem := uniformImageProblem(img); problem != "" {
			if cfg.Width <= adStripEdge || cfg.Height <= adStripEdge {
				return failStrip(problem + " shaped like an inline ad banner")
			}
			if float64(cfg.Height) <= placeholderAspect*float64(cfg.Width) {
				return failPlaceholder(fmt.Sprintf("%s in a %dx%d non-portrait frame, i.e. a site placeholder card", problem, cfg.Width, cfg.Height))
			}
			if !blankPaper(img, format) {
				return fail(problem, false)
			}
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

// checkDimensions returns a failure class when the decoded dimensions cannot
// be a real page: non-positive, placeholder-sized, or over the bomb guard. An
// empty string means the dimensions are acceptable.
func checkDimensions(w, h int) string {
	if w <= 0 || h <= 0 {
		return fmt.Sprintf("decode failed: invalid dimensions %dx%d", w, h)
	}
	if w < minImageEdge || h < minImageEdge {
		return fmt.Sprintf("placeholder-sized image (%dx%d, minimum edge %d px)", w, h, minImageEdge)
	}
	if w*h < minImagePixels {
		return fmt.Sprintf("placeholder-sized image (%dx%d, minimum area %d px)", w, h, minImagePixels)
	}
	if int64(w)*int64(h) > maxImagePixels {
		return fmt.Sprintf("decode failed: image dimensions %dx%d exceed the %d megapixel limit", w, h, maxImagePixels/1_000_000)
	}
	return ""
}

// bannerShaped reports whether the dimensions are those of a banner ad rather
// than a page: one edge at or under adStripEdge and the other at least four
// times longer. komiku.org inserts 928x60 KOMIKU.ORG watermarks between pages;
// they decode cleanly and are not a single colour, so only their shape gives
// them away. Real pages - including very tall webtoon slices - are never that
// thin.
func bannerShaped(w, h int) bool {
	min, max := w, h
	if min > max {
		min, max = max, min
	}
	return min > 0 && min <= adStripEdge && max >= 4*min
}

// uniformImageProblem returns a failure class when the decoded image is a
// single colour (or fully transparent), i.e. a rendered placeholder rather
// than a page. It samples a 12x12 grid instead of every pixel: cheap, and a
// real manga page differs by far more than uniformColourDelta somewhere in
// that grid.
func uniformImageProblem(img image.Image) string {
	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return "decode failed: empty image bounds"
	}

	type channelRange struct{ lo, hi uint32 }
	r := channelRange{lo: ^uint32(0)}
	g := channelRange{lo: ^uint32(0)}
	bl := channelRange{lo: ^uint32(0)}
	a := channelRange{lo: ^uint32(0)}

	for i := 0; i < blankSampleGrid; i++ {
		x := b.Min.X + (2*i+1)*b.Dx()/(2*blankSampleGrid)
		for j := 0; j < blankSampleGrid; j++ {
			y := b.Min.Y + (2*j+1)*b.Dy()/(2*blankSampleGrid)
			pr, pg, pb, pa := img.At(x, y).RGBA()
			for _, v := range []struct {
				rng *channelRange
				val uint32
			}{{&r, pr}, {&g, pg}, {&bl, pb}, {&a, pa}} {
				if v.val < v.rng.lo {
					v.rng.lo = v.val
				}
				if v.val > v.rng.hi {
					v.rng.hi = v.val
				}
			}
		}
	}

	if a.hi == 0 {
		return fmt.Sprintf("fully transparent placeholder image (%dx%d)", b.Dx(), b.Dy())
	}
	if r.hi-r.lo <= uniformColourDelta && g.hi-g.lo <= uniformColourDelta && bl.hi-bl.lo <= uniformColourDelta {
		return fmt.Sprintf(
			"uniform-colour placeholder image (%dx%d, ~#%02x%02x%02x)",
			b.Dx(), b.Dy(), (r.lo+r.hi)/2>>8, (g.lo+g.hi)/2>>8, (bl.lo+bl.hi)/2>>8,
		)
	}
	return ""
}

// blankPaper reports whether a uniform image is a plain white page. A scanned
// empty page is white in every sampled channel, while placeholder cards are
// grey, coloured or black; transparency never counts as paper.
func blankPaper(img image.Image, format string) bool {
	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return false
	}
	floor := blankPaperColour
	neutral := format == "webp"
	if neutral {
		floor = blankPaperFloorWebP
	}
	for i := 0; i < blankSampleGrid; i++ {
		x := b.Min.X + (2*i+1)*b.Dx()/(2*blankSampleGrid)
		for j := 0; j < blankSampleGrid; j++ {
			y := b.Min.Y + (2*j+1)*b.Dy()/(2*blankSampleGrid)
			pr, pg, pb, pa := img.At(x, y).RGBA()
			if pa < 0xffff {
				return false
			}
			r8, g8, b8 := int(pr>>8), int(pg>>8), int(pb>>8)
			if r8 < floor || g8 < floor || b8 < floor {
				return false
			}
			if neutral {
				lo, hi := r8, r8
				for _, v := range []int{g8, b8} {
					if v < lo {
						lo = v
					}
					if v > hi {
						hi = v
					}
				}
				if hi-lo > blankPaperNeutral {
					return false
				}
			}
		}
	}
	return true
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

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
