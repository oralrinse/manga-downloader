// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package downloader

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"strconv"
	"strings"
	"testing"
)

// testPageW/testPageH size the generated fixtures like a real page. They must
// clear minImageEdge and minImagePixels, otherwise every "valid image" test
// would be rejected as a placeholder: the fixtures are meant to model a page,
// not an icon.
const (
	testPageW = 640
	testPageH = 960
)

// testImage builds a page-sized but non-trivial image: enough distinct pixels
// that the encoded PNG/JPEG/GIF bodies are large enough to truncate
// meaningfully, and varied enough that the uniform-colour check does not treat
// it as a placeholder.
func testImage(w, h int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 7), G: uint8(y * 11), B: uint8(x ^ y), A: 255})
		}
	}
	return img
}

func encodePNG(t testing.TB, img image.Image) []byte {
	t.Helper()
	buf := &bytes.Buffer{}
	if err := png.Encode(buf, img); err != nil {
		t.Fatalf("encoding test PNG: %v", err)
	}
	return buf.Bytes()
}

func testPNG(t testing.TB) []byte {
	t.Helper()
	return encodePNG(t, testImage(testPageW, testPageH))
}

func testJPEG(t testing.TB) []byte {
	t.Helper()
	buf := &bytes.Buffer{}
	if err := jpeg.Encode(buf, testImage(testPageW, testPageH), &jpeg.Options{Quality: 90}); err != nil {
		t.Fatalf("encoding test JPEG: %v", err)
	}
	return buf.Bytes()
}

func testGIF(t testing.TB) []byte {
	t.Helper()
	buf := &bytes.Buffer{}
	if err := gif.Encode(buf, testImage(testPageW, testPageH), nil); err != nil {
		t.Fatalf("encoding test GIF: %v", err)
	}
	return buf.Bytes()
}

// testWebP loads a real page-sized WebP fixture. x/image/webp is decode-only,
// so unlike PNG/JPEG/GIF it cannot be generated in-test. Provenance: a real
// 800x1019 page extracted from the project's own verified CBZ for 情绪病
// (Chapter 0053 (2)/001.webp, 88,478 bytes), so the bytes come from a site the
// downloader actually fetched.
func testWebP(t testing.TB) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/page.webp")
	if err != nil {
		t.Fatalf("reading the WebP fixture: %v", err)
	}
	return data
}

// testAVIF loads a page-sized AVIF fixture. Provenance: encoded in-repo with
// gen2brain/avif (640x960, quality 60, speed 10, 68,714 bytes) from the same
// gradient generator testImage uses.
func testAVIF(t testing.TB) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/page.avif")
	if err != nil {
		t.Fatalf("reading the AVIF fixture: %v", err)
	}
	return data
}

// tinyWebP/tinyAVIF are the old 64x64 / 32x32 fixtures. They are kept as
// *rejection* cases: they decode fine, so only a dimension check catches them.
func tinyWebP(t testing.TB) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/tiny.webp")
	if err != nil {
		t.Fatalf("reading the tiny WebP fixture: %v", err)
	}
	return data
}

func tinyAVIF(t testing.TB) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/tiny.avif")
	if err != nil {
		t.Fatalf("reading the tiny AVIF fixture: %v", err)
	}
	return data
}

func TestValidateImageAcceptsRealImages(t *testing.T) {
	cases := []struct {
		name string
		data []byte
	}{
		{"png", testPNG(t)},
		{"jpeg", testJPEG(t)},
		{"gif", testGIF(t)},
		{"webp", testWebP(t)},
		{"avif", testAVIF(t)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := ValidateImage(c.data, ""); err != nil {
				t.Fatalf("valid %s rejected: %v", c.name, err)
			}
			// A generic binary declaration must not reject a real image.
			if err := ValidateImage(c.data, "application/octet-stream"); err != nil {
				t.Fatalf("valid %s rejected for octet-stream: %v", c.name, err)
			}
		})
	}
}

// TestValidateImageRejectsPlaceholders covers P14 P0-3: a body that decodes
// perfectly well but is not a page. These are the shapes seen in the wild when
// a CDN answers with a spacer, a "loading" tile or a tracking pixel instead of
// the scan; before P14 they were packed into CBZs as if they were pages.
func TestValidateImageRejectsPlaceholders(t *testing.T) {
	solid := image.NewNRGBA(image.Rect(0, 0, testPageW, testPageH))
	for y := 0; y < testPageH; y++ {
		for x := 0; x < testPageW; x++ {
			solid.SetNRGBA(x, y, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
		}
	}

	// A grey solid is the placeholder shape; a white one is a real empty page
	// (readfairytail.com serves those), so the two are separated here.
	grey := image.NewNRGBA(image.Rect(0, 0, testPageW, testPageH))
	for y := 0; y < testPageH; y++ {
		for x := 0; x < testPageW; x++ {
			grey.SetNRGBA(x, y, color.NRGBA{R: 0xd0, G: 0xd0, B: 0xd0, A: 0xff})
		}
	}

	transparent := image.NewNRGBA(image.Rect(0, 0, testPageW, testPageH))

	cases := []struct {
		name string
		data []byte
		want string
	}{
		{"1x1 tracking pixel", encodePNG(t, image.NewNRGBA(image.Rect(0, 0, 1, 1))), "placeholder-sized"},
		{"32x32 icon", encodePNG(t, image.NewNRGBA(image.Rect(0, 0, 32, 32))), "placeholder-sized"},
		{"64x64 webp fixture", tinyWebP(t), "placeholder-sized"},
		{"32x32 avif fixture", tinyAVIF(t), "placeholder-sized"},
		{"solid grey page", encodePNG(t, grey), "uniform-colour placeholder"},
		{"fully transparent page", encodePNG(t, transparent), "fully transparent"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := ValidateImage(c.data, "image/png")
			if err == nil {
				t.Fatalf("%s was accepted as a page", c.name)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %q, want it to contain %q", err, c.want)
			}
		})
	}

	// A pure white page is a legitimate empty page, not a placeholder: the
	// site cannot be blamed for a chapter that contains one (see
	// TestValidateImageKeepsBlankWhitePage for the full rule).
	if err := ValidateImage(encodePNG(t, solid), "image/png"); err != nil {
		t.Fatalf("a solid white page must be accepted, got %v", err)
	}

	// The checks must not become a size floor that rejects real pages: a
	// mostly-white credits page with a single black strip is legitimate.
	credits := image.NewNRGBA(image.Rect(0, 0, testPageW, testPageH))
	for y := 0; y < testPageH; y++ {
		for x := 0; x < testPageW; x++ {
			shade := uint8(0xff)
			if y >= testPageH-60 {
				shade = 0x00
			}
			credits.SetNRGBA(x, y, color.NRGBA{R: shade, G: shade, B: shade, A: 0xff})
		}
	}
	if err := ValidateImage(encodePNG(t, credits), "image/png"); err != nil {
		t.Fatalf("a mostly-white credits page was rejected: %v", err)
	}
}

func TestValidateImageRejectsNonImages(t *testing.T) {
	pngData := testPNG(t)
	jpegData := testJPEG(t)

	const htmlPage = `<!DOCTYPE html>
<html lang="en"><head><title>Just a moment...</title></head>
<body><h1>Checking your browser before accessing the site.</h1></body></html>`
	const captchaPage = `<html><head><script>window._cf_chl_opt={cvId:"3"};</script></head>
<body><div id="challenge">Please complete the security check (captcha) to continue.</div></body></html>`
	const jsonBody = `{"error":"forbidden","detail":"captcha required for this request, please enable cookies and retry"}`

	cases := []struct {
		name        string
		data        []byte
		contentType string
		wantErr     string
	}{
		{"empty body", nil, "", "empty response body"},
		{"64 bytes of garbage", bytes.Repeat([]byte{0x00}, 64), "", "unrecognised image format"},
		{"html page", []byte(htmlPage), "text/html", "html page instead of image"},
		{"captcha page", []byte(captchaPage), "text/html; charset=utf-8", "html page instead of image"},
		{"json document", []byte(jsonBody), "application/json", "json document instead of image"},
		{"xml document", []byte(`<?xml version="1.0"?><error>blocked</error>` + strings.Repeat(" ", 64)), "application/xml", "xml document instead of image"},
		{"zip archive", append([]byte("PK\x03\x04"), bytes.Repeat([]byte{0}, 80)...), "application/zip", "zip archive instead of image"},
		{"pdf document", append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte("x"), 80)...), "application/pdf", "pdf document instead of image"},
		{"plain text", []byte(strings.Repeat("Sorry, this page is not available in your region. ", 3)), "text/plain", "plain text instead of image"},
		{"truncated png", pngData[:len(pngData)/2], "image/png", "decode failed"},
		{"truncated jpeg", jpegData[:len(jpegData)/2], "image/jpeg", "decode failed"},
		// The declaration must not rescue bytes that are not an image...
		{"html declared as png", []byte(htmlPage), "image/png", "html page instead of image"},
		// ...and must not be ignored when it clearly contradicts an image.
		{"png declared as html", pngData, "text/html", "declared content-type"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := ValidateImage(c.data, c.contentType)
			if err == nil {
				t.Fatalf("expected %q to be rejected", c.name)
			}
			if !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("error = %q, want it to contain %q", err, c.wantErr)
			}
			var verr *ImageValidationError
			if !errors.As(err, &verr) {
				t.Fatalf("error is %T, want *ImageValidationError", err)
			}
			if verr.Head == nil || len(verr.Head) > imageHeadBytes {
				t.Errorf("diagnostic head = %x (len %d), want at most %d bytes", verr.Head, len(verr.Head), imageHeadBytes)
			}
			if verr.Length != len(c.data) {
				t.Errorf("diagnostic length = %d, want %d", verr.Length, len(c.data))
			}
		})
	}
}

// TestImageValidationErrorDiagnostics pins the "diagnosable facts" contract:
// URL host+path, HTTP status, declared Content-Type, byte count and the first
// bytes in hex, with the query string (which can carry tokens) redacted.
func TestImageValidationErrorDiagnostics(t *testing.T) {
	body := []byte("<!DOCTYPE html><html><body><h1>Checking your browser</h1><p>challenge page served instead of the image</p></body></html>")
	err := validateImage(body, imageContext{
		url:         "https://cdn.example.com/chapters/1/page-3.jpg?token=super-secret",
		statusCode:  503,
		contentType: "text/html; charset=utf-8",
	})
	if err == nil {
		t.Fatal("expected an error")
	}
	msg := err.Error()
	for _, want := range []string{
		"https://cdn.example.com/chapters/1/page-3.jpg",
		"HTTP 503",
		"text/html; charset=utf-8",
		strconv.Itoa(len(body)) + " bytes",
		"head " + hex.EncodeToString(headBytes(body)),
		"html page instead of image",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q does not contain %q", msg, want)
		}
	}
	if strings.Contains(msg, "super-secret") {
		t.Errorf("error leaks the query token: %q", msg)
	}
}

// TestImageSizeCap checks the D-19 upper bound: an over-limit body is rejected
// with the cap named, and the error is marked permanent so FetchFile does not
// download 64 MiB over and over.
func TestImageSizeCap(t *testing.T) {
	data := make([]byte, maxImageBytes+1)
	err := ValidateImage(data, "image/jpeg")
	if err == nil {
		t.Fatalf("a %d-byte body was accepted", len(data))
	}
	if !strings.Contains(err.Error(), "64 MiB") {
		t.Errorf("error = %q, want it to name the 64 MiB cap", err)
	}
	var verr *ImageValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("error is %T, want *ImageValidationError", err)
	}
	if verr.Retryable() {
		t.Error("over-limit body is retryable, want permanent")
	}
}

// TestIsRetryable covers the retry-policy seam directly, including a typed
// error that opts into the Retryable() contract (net-guard's
// *http.HTTPStatusError uses the same shape) and the context errors.
func TestIsRetryable(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"plain error", errors.New("boom"), true},
		{"nil", nil, false},
		{"canceled", context.Canceled, false},
		{"deadline", context.DeadlineExceeded, false},
		{"typed permanent", &typedRetryableError{retry: false}, false},
		{"typed transient", &typedRetryableError{retry: true}, true},
		{"permanent image error", &ImageValidationError{Class: "too big", permanent: true}, false},
	}
	for _, c := range cases {
		if got := isRetryable(c.err); got != c.want {
			t.Errorf("%s: isRetryable = %v, want %v", c.name, got, c.want)
		}
	}
}

// typedRetryableError stands in for net-guard's http.HTTPStatusError: the
// downloader must honour any error that implements Retryable() bool, without
// importing that concrete type.
type typedRetryableError struct{ retry bool }

func (e *typedRetryableError) Error() string   { return "typed status error" }
func (e *typedRetryableError) Retryable() bool { return e.retry }
