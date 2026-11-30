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

// testImage builds a small but non-trivial image: enough distinct pixels that
// the encoded PNG/JPEG/GIF bodies are large enough to truncate meaningfully.
func testImage(w, h int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 7), G: uint8(y * 11), B: uint8(x ^ y), A: 255})
		}
	}
	return img
}

func testPNG(t testing.TB) []byte {
	t.Helper()
	buf := &bytes.Buffer{}
	if err := png.Encode(buf, testImage(32, 32)); err != nil {
		t.Fatalf("encoding test PNG: %v", err)
	}
	return buf.Bytes()
}

func testJPEG(t testing.TB) []byte {
	t.Helper()
	buf := &bytes.Buffer{}
	if err := jpeg.Encode(buf, testImage(32, 32), &jpeg.Options{Quality: 90}); err != nil {
		t.Fatalf("encoding test JPEG: %v", err)
	}
	return buf.Bytes()
}

func testGIF(t testing.TB) []byte {
	t.Helper()
	buf := &bytes.Buffer{}
	if err := gif.Encode(buf, testImage(32, 32), nil); err != nil {
		t.Fatalf("encoding test GIF: %v", err)
	}
	return buf.Bytes()
}

// testWebP loads the real WebP fixture. x/image/webp is decode-only, so unlike
// PNG/JPEG/GIF it cannot be generated in-test. Provenance: encoded with Pillow
// 12.3.0 (lossless, 64x64, 2562 bytes) - a real encoder, not hand-written
// magic bytes.
func testWebP(t testing.TB) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/tiny.webp")
	if err != nil {
		t.Fatalf("reading the WebP fixture: %v", err)
	}
	return data
}

// testAVIF loads the real AVIF fixture. Provenance: encoded with Pillow 12.3.0
// (32x32, quality 60, 340 bytes).
func testAVIF(t testing.TB) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/tiny.avif")
	if err != nil {
		t.Fatalf("reading the AVIF fixture: %v", err)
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
