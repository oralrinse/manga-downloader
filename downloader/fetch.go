// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package downloader

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/elboletaire/manga-downloader/http"
)

// retryDelay is the base delay between retry attempts (multiplied by the
// attempt number). It's a package-level var so tests can shrink it.
var retryDelay = time.Second

// imageAcceptHeader is the Accept sent when fetching a page image. It lists
// image types first and only falls back to */*, because some CDNs pick the
// response representation from Accept: WordPress.com (files.wordpress.com,
// behind manhuaplus.com) returns the HTML attachment page for an HTML-first
// Accept even though the URL is a .jpg.
const imageAcceptHeader = "image/avif,image/webp,image/apng,image/*,*/*;q=0.8"

// File represents a downloaded file
type File struct {
	Data []byte
	Page uint
}

// ProgressCallback is a function type for progress updates with optional error
type ProgressCallback func(page, progress int, err error)

// FetchChapter downloads all the pages of a chapter
func FetchChapter(site grabber.Site, chapter *grabber.Chapter, onprogress ProgressCallback) ([]*File, error) {
	return FetchChapterContext(context.Background(), site, chapter, onprogress)
}

// FetchChapterContext is FetchChapter with cancellation. When ctx is done the
// in-flight page requests are aborted, no further pages are started and the
// partial result is discarded, so an interrupted download can never reach the
// packer as if it had succeeded (A27).
func FetchChapterContext(ctx context.Context, site grabber.Site, chapter *grabber.Chapter, onprogress ProgressCallback) ([]*File, error) {
	// An adapter that knows the chapter's real length but hands over fewer
	// page URLs has already lost pages before this function runs (a failed
	// parse, a dropped entry, an off-by-one). Downloading the remainder and
	// reporting success would archive a silently short chapter, which is the
	// failure mode this package exists to prevent, so refuse it outright.
	// PagesCount == 0 means "length unknown" (older adapters and tests) and is
	// checked only against what was actually downloaded.
	if chapter.PagesCount > 0 && int64(len(chapter.Pages)) != chapter.PagesCount {
		return nil, fmt.Errorf(
			"chapter %q declares %d pages but listed %d page URLs: pages were lost before download",
			chapter.GetTitle(), chapter.PagesCount, len(chapter.Pages),
		)
	}

	// pageCtx is cancelled as soon as one page fails, so a failing chapter
	// never leaves page requests running after the caller has moved on: the
	// chapter concurrency slot is released only once every page goroutine has
	// exited (P14 P1-5). Returning early on the first error used to leave up to
	// Pages-1 requests in flight, uncancelled and uncounted, which both
	// defeated -c and hammered the site.
	pageCtx, cancelPages := context.WithCancel(ctx)
	defer cancelPages()

	wg := sync.WaitGroup{}
	guard := make(chan struct{}, site.GetMaxConcurrency().Pages)
	errChan := make(chan error, 1)
	done := make(chan bool)
	// A local (not the named return) so page goroutines write into a slice that
	// can never be nilled out from under them. If a page fails, the partial
	// result is discarded; res is only handed to the caller on success.
	res := make([]*File, len(chapter.Pages)) // Pre-allocate slice with correct size

	// adStrips counts pages dropped because they were inline banner ads (see
	// ErrAdStrip): they leave a nil in res, which is filtered out below.
	var adStrips int32
	// placeholders counts pages dropped because they were site-side
	// placeholder cards (see ErrPlaceholder); same nil-in-res treatment.
	var placeholders int32

launch:
	for i, page := range chapter.Pages {
		select {
		case guard <- struct{}{}:
		case <-pageCtx.Done():
			break launch
		}
		wg.Add(1)
		go func(page grabber.Page, idx int) {
			defer wg.Done()
			// Released on every path, including an early return, so the guard
			// channel always reflects the number of live page requests.
			defer func() { <-guard }()

			if pageCtx.Err() != nil {
				return
			}

			params := http.RequestParams{
				URL:     resolvePageURL(site.BaseUrl(), page.URL),
				Referer: site.BaseUrl(),
				Context: pageCtx,
				// A page download is not a navigation, so it must not advertise
				// HTML first. Some CDNs content-negotiate on Accept: WordPress.com
				// (files.wordpress.com, used by manhuaplus.com) answers an
				// HTML-first Accept with the attachment page - HTTP 200,
				// text/html, ~19 KiB - instead of the JPEG, which the image
				// validator then rejects as "html page instead of image".
				// Fetch Metadata headers describe what the request is for, and
				// a browser attaches all three to every <img> load. Some image
				// hosts gate on them by design: mangarama.com.ua's media host
				// answers 403 to a request carrying none of them and 200 to the
				// identical request carrying all three (verified by bisection;
				// Referer, User-Agent and Accept make no difference). Sending
				// the browser's own values is request fidelity for an image
				// fetch - no cookie, token, JavaScript or challenge is involved
				// - and it is the only header set a real browser would use here.
				Headers: map[string]string{
					"Accept":         imageAcceptHeader,
					"Sec-Fetch-Dest": "image",
					"Sec-Fetch-Mode": "no-cors",
					"Sec-Fetch-Site": "same-site",
				},
			}
			// An explicitly self-hosted profile (or a test fixture) may opt in
			// to loopback/RFC1918 image hosts. It is opt-in through the Site, so
			// no untrusted URL can enable it for itself.
			if a, ok := site.(interface{ AllowPrivateHosts() bool }); ok && a.AllowPrivateHosts() {
				params.AllowPrivateHosts = true
			}
			// Adapters that define their own redirect policy keep it. The
			// transport already enforces the host policy (first hop and every
			// redirect) with the effective AllowPrivateHosts flag, so there is
			// no default validator here: adding one would re-check the target
			// with the process-wide flag and wrongly re-block an authorized
			// private/loopback redirect.
			if rv, ok := site.(interface {
				ValidateRedirect(*url.URL) error
				MaxRedirects() int
			}); ok {
				params.ValidateRedirect = rv.ValidateRedirect
				params.MaxRedirects = rv.MaxRedirects()
			}

			file, err := FetchFile(params, uint(page.Number), site.GetRetries(), page.Transform)

			if err != nil {
				// An inline banner ad spliced between pages is not a page and
				// not a chapter failure: skip it, but never let a chapter be
				// made of nothing but strips (that is a placeholder wall).
				// Half the pages is already too much: a chapter that lost half
				// of its art is not a download, so the guard trips at >= 50%,
				// not only above it.
				if errors.Is(err, ErrAdStrip) {
					dropped := int(atomic.AddInt32(&adStrips, 1)) + int(atomic.LoadInt32(&placeholders))
					if dropped*2 >= len(chapter.Pages) {
						select {
						case errChan <- fmt.Errorf("page %d: chapter is mostly inline ad strips: %w", page.Number, err):
						default:
						}
						cancelPages()
						return
					}
					onprogress(0, idx, nil)
					return
				}
				// A site-side placeholder card (a solid grey block that is not
				// page-shaped) is the same deal: dropping one keeps a readable
				// chapter, but a chapter of nothing but cards is a placeholder
				// wall. The guard counts both kinds of skip together.
				if errors.Is(err, ErrPlaceholder) {
					dropped := int(atomic.AddInt32(&placeholders, 1)) + int(atomic.LoadInt32(&adStrips))
					if dropped*2 >= len(chapter.Pages) {
						select {
						case errChan <- fmt.Errorf("page %d: chapter is mostly placeholder cards: %w", page.Number, err):
						default:
						}
						cancelPages()
						return
					}
					onprogress(0, idx, nil)
					return
				}
				select {
				case errChan <- fmt.Errorf("page %d: %w", page.Number, err):
					onprogress(idx, idx, err)
				default:
				}
				// Stop the sibling requests: they can no longer contribute to a
				// successful chapter.
				cancelPages()
				return
			}

			res[idx] = file         // Store file directly in pre-allocated slice
			onprogress(1, idx, nil) // Progress by 1 page at a time
		}(page, i)
	}

	go func() {
		wg.Wait()
		close(done)
	}()

	// Wait for the first failure, the caller's cancellation, or every page.
	var firstErr error
	select {
	case firstErr = <-errChan:
		cancelPages()
	case <-ctx.Done():
		firstErr = ctx.Err()
		cancelPages()
	case <-done:
	}
	// No page goroutine may outlive this function: the caller releases the
	// chapter slot as soon as it returns.
	<-done

	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if firstErr != nil {
		return nil, firstErr
	}

	// sort files by page number
	sort.SliceStable(res, func(i, j int) bool {
		if res[i] == nil {
			return false
		}
		if res[j] == nil {
			return true
		}
		return res[i].Page < res[j].Page
	})

	if n := atomic.LoadInt32(&adStrips) + atomic.LoadInt32(&placeholders); n > 0 {
		kept := res[:0]
		for _, f := range res {
			if f != nil {
				kept = append(kept, f)
			}
		}
		res = kept
	}

	for _, f := range res {
		if f == nil {
			return nil, errors.New("chapter download is incomplete")
		}
	}
	if len(res) == 0 {
		return nil, errors.New("chapter download produced no usable pages")
	}

	return res, nil
}

// FetchFile gets an online file returning a new *File with its contents.
// On failure (either the GET itself, a mid-body read, or the optional
// transform) it retries up to `retries` additional times, with a short
// growing delay between attempts. transform, if non-nil, post-processes the
// downloaded bytes (e.g. a site's own page.Transform) before they're stored.
func FetchFile(params http.RequestParams, page uint, retries uint8, transform func([]byte) ([]byte, error)) (file *File, err error) {
	for attempt := uint8(0); ; attempt++ {
		var data []byte
		// A page with a Transform is validated after the transform runs, on
		// the bytes that actually get packed: encrypted/obfuscated readers
		// (MANWA's AES-256-CBC WebP, plainhtml's encrypted chapters) hand over
		// bytes that are deliberately not an image until transformed, so
		// judging the raw body would reject a page that is perfectly valid.
		data, err = fetchFileOnce(params, transform == nil)
		if err == nil && transform != nil {
			data, err = transform(data)
			if err == nil && len(data) == 0 {
				// An empty body can never become a page, and re-running the
				// same deterministic transform will not change that.
				err = &permanentError{errors.New("page transform produced an empty body")}
			}
			if err == nil {
				// The transform is site code that rewrites the page bytes
				// (mangadenizi.com's tile descrambler re-encodes to PNG). The
				// bytes it returns are what gets packed, so they must pass the
				// same image validation as a raw body: otherwise a broken or
				// empty transform silently archives an unusable page while
				// every download is reported as successful.
				if err = validateImage(data, imageContext{url: params.URL, statusCode: 200}); err != nil {
					err = fmt.Errorf("page transform produced an unusable image: %w", err)
				}
			}
		}
		if err == nil {
			file = &File{
				Data: data,
				Page: page,
			}
			return
		}

		// A provably permanent failure (a body over the size cap, a typed
		// 4xx that says the page will not come back) must not be retried:
		// re-requesting it only delays the error and hammers the site.
		if !isRetryable(err) {
			return
		}
		if attempt >= retries {
			return
		}
		// A cancelled download must not sit in the retry backoff.
		if ctxErr := params.GetContext().Err(); ctxErr != nil {
			return nil, ctxErr
		}
		select {
		case <-time.After(retryDelay * time.Duration(attempt+1)):
		case <-params.GetContext().Done():
			return nil, params.GetContext().Err()
		}
	}
}

// fetchFileOnce performs a single GET + bounded body read attempt, then
// validates the body as a real image. The validation is what turns a 200 OK
// HTML challenge page into a failed download instead of a 001.jpg full of
// markup (M1/T1): the error carries URL, status, Content-Type, length and the
// first bytes so the failure is diagnosable from the log.
// fetchFileOnce performs one GET and returns the body. When validate is true the
// body is checked as an image here; when it is false the caller owns that check
// because it still has to run a page transform, and validation must judge the
// bytes that actually get packed rather than the raw response.
func fetchFileOnce(params http.RequestParams, validate bool) (data []byte, err error) {
	body, err := http.Get(params)
	if err != nil {
		return
	}
	defer body.Close()

	// D-19: never buffer an unbounded body. maxImageBytes+1 is enough to
	// detect and reject an over-limit response with a precise error.
	data, err = io.ReadAll(io.LimitReader(body, maxImageBytes+1))
	if err != nil {
		return
	}
	if int64(len(data)) > maxImageBytes {
		return nil, &permanentError{fmt.Errorf("response body exceeds the %d MiB image limit", maxImageBytes>>20)}
	}

	meta := imageContext{url: params.URL, statusCode: 200}
	// The http transport may expose the response metadata through optional
	// interfaces (net-guard's ResponseBody). Treat their absence as unknown:
	// the body still gets fully validated.
	if v, ok := body.(interface{ StatusCode() int }); ok && v.StatusCode() != 0 {
		meta.statusCode = v.StatusCode()
	}
	if v, ok := body.(interface{ ContentType() string }); ok {
		meta.contentType = v.ContentType()
	}
	if v, ok := body.(interface{ FinalURL() string }); ok && v.FinalURL() != "" {
		meta.url = v.FinalURL()
	}
	if validate {
		if err = validateImage(data, meta); err != nil {
			return nil, err
		}
	}
	return data, nil
}

// resolvePageURL turns a page URL into an absolute one. Adapters built from
// HTML frequently emit relative URLs (src="/ch/1.png" or "1.png"); the HTTP
// layer only accepts http/https, so resolving against the site base is the
// difference between downloading the page and failing with `blocked URL scheme
// ""`. Absolute URLs pass through unchanged.
func resolvePageURL(base, ref string) string {
	target, err := url.Parse(ref)
	if err != nil || target.IsAbs() {
		return ref
	}
	baseURL, err := url.Parse(base)
	if err != nil || !baseURL.IsAbs() {
		return ref
	}
	return baseURL.ResolveReference(target).String()
}

// isRetryable reports whether another attempt at the same URL could
// plausibly succeed. Errors that opt into the contract
// `interface{ Retryable() bool }` (net-guard's *http.HTTPStatusError, this
// package's *ImageValidationError) decide for themselves; cancelled and
// expired contexts are never retried because the caller has already given up.
func isRetryable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var r interface{ Retryable() bool }
	if errors.As(err, &r) {
		return r.Retryable()
	}
	return true
}

// permanentError marks a local, provably non-recoverable failure (for example a
// response body over the hard size cap) so it opts out of the retry loop
// without pretending to be a remote status error.
type permanentError struct{ err error }

func (e *permanentError) Error() string   { return e.err.Error() }
func (e *permanentError) Unwrap() error   { return e.err }
func (e *permanentError) Retryable() bool { return false }
