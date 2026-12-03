// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"

	"github.com/elboletaire/manga-downloader/http"
)

// Manwa is a grabber for 漫蛙 (MANWA), the Chinese mirror cluster that
// currently lives at manwauu.cc and redirects from manwali.cc / mwuu.cc /
// manwari.cc / manwadz.cc. The series page is server-rendered but the reader
// is a small JS app: chapter pages carry no images at all. Two same-origin,
// public, unauthenticated JSON endpoints back it:
//
//	GET /api/comic/{comicID}/chapters   -> the full chapter list
//	GET /api/comic/image/{cid}?page=N&page_size=100&image_source=
//	                                    -> data.images[].url, paginated
//
// The image files themselves are AES-256-CBC encrypted by the site's own
// reader (a checksum-style obfuscation, not access control): the first 16
// bytes are the IV, the rest is the ciphertext, and the key is the public
// BaseUtil.AES_KEY published in /static/assets/js/base.js. Free chapters
// decrypt to plain WebP/JPEG; nothing is locked, signed in or captcha-gated.
// The adapter exposes the decryption through Page.Transform, the hook that
// exists for exactly this (same pattern as mangadenizi), so it stays a thin
// adapter and never needs a JS runtime.
type Manwa struct {
	*Grabber
	title     string
	titleOnce sync.Once
	titleErr  error
	keyOnce   sync.Once
	aesKey    []byte
}

func NewManwa(g *Grabber) *Manwa {
	return &Manwa{Grabber: g}
}

// ManwaChapter represents a Manwa chapter. The content API addresses it by
// chapter id; there is no image-bearing chapter page to scrape.
type ManwaChapter struct {
	Chapter
	chapterID int64
	comicID   int64
}

// manwaFallbackAESKey is the key published by base.js at the time of writing.
// The adapter re-reads base.js at runtime and only falls back to this when the
// read fails, so a key rotation degrades to a clear decrypt error rather than
// silently corrupt pages.
const manwaFallbackAESKey = "0B6666A0-BB59-1381-B746-a0E4C9AC"

// manwaPageSize is the API's hard cap: it returns 100 rows even when asked for
// more, so multi-page chapters must be walked explicitly.
const manwaPageSize = 100

// manwaMaxPages bounds the pagination loop against a broken feed that never
// reports an end (100 pages = 10k images in one chapter).
const manwaMaxPages = 100

var (
	manwaComicIDRe = regexp.MustCompile(`^/comic/(\d+)(?:/|$)`)
	manwaTitleRe   = regexp.MustCompile(`《([^》]+)》`)
	manwaKeyRe     = regexp.MustCompile(`AES_KEY\s*:\s*'([0-9A-Fa-f]{32})'`)
)

// Test returns true for the MANWA cluster. Matching the hostname exactly
// after stripping "www." keeps lookalikes out; the /comic/{id} route check
// keeps the homepage and listing pages from being claimed.
func (m *Manwa) Test() (bool, error) {
	u, err := url.Parse(m.URL)
	if err != nil {
		return false, err
	}
	switch strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") {
	case "manwauu.cc", "manwali.cc", "mwuu.cc", "manwari.cc", "manwadz.cc":
		return manwaComicIDRe.MatchString(u.Path), nil
	}
	return false, nil
}

// comicID parses the comic id out of any /comic/{id} URL, including a chapter
// URL (/comic/{id}/{cid}).
func (m *Manwa) comicID() (int64, error) {
	u, err := url.Parse(m.URL)
	if err != nil {
		return 0, err
	}
	match := manwaComicIDRe.FindStringSubmatch(u.Path)
	if len(match) != 2 {
		return 0, fmt.Errorf("could not find comic id in url %s", m.URL)
	}
	var id int64
	if _, err := fmt.Sscanf(match[1], "%d", &id); err != nil {
		return 0, err
	}
	return id, nil
}

// apiURL builds an endpoint URL on the host the user opened, so the mirrors
// keep working through their own redirects.
func (m *Manwa) apiURL(path string) (string, error) {
	id, err := m.comicID()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/api/comic/%s/%d", m.BaseUrl(), path, id), nil
}

// seriesURL returns the canonical series page for the comic.
func (m *Manwa) seriesURL() (string, error) {
	id, err := m.comicID()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/comic/%d", m.BaseUrl(), id), nil
}

// FetchTitle fetches and returns the manga title. The server-rendered series
// page carries no title element of its own (the reader fills it with JS), but
// the SEO <title> is "《Title》漫画完整版免费在线阅读_漫蛙漫画(网页入口)".
func (m *Manwa) FetchTitle() (string, error) {
	m.titleOnce.Do(func() {
		seriesURL, err := m.seriesURL()
		if err != nil {
			m.titleErr = err
			return
		}
		body, err := http.GetText(http.RequestParams{URL: seriesURL})
		if err != nil {
			m.titleErr = err
			return
		}
		match := manwaTitleRe.FindStringSubmatch(body)
		if len(match) != 2 {
			m.titleErr = errors.New("no series title found (selector drift?)")
			return
		}
		m.title = sanitizeTitle(match[1])
	})
	return m.title, m.titleErr
}

// manwaChaptersFeed mirrors /api/comic/{comicID}/chapters.
type manwaChaptersFeed struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		List []struct {
			ID       int64   `json:"id"`
			Title    string  `json:"title"`
			ComicID  int64   `json:"comicId"`
			IsVIP    bool    `json:"isVip"`
			Coin     int     `json:"coin"`
			SortID   float64 `json:"sortId"`
			PicCount int     `json:"picCount"`
		} `json:"list"`
	} `json:"data"`
}

// FetchChapters returns the chapters of the manga from the public chapter
// feed. VIP/coin-locked rows are skipped: the adapter only downloads what the
// site serves free, and never tries to decrypt paid content.
func (m *Manwa) FetchChapters() (chapters Filterables, errs []error) {
	id, err := m.comicID()
	if err != nil {
		return nil, []error{err}
	}

	body, err := http.GetText(http.RequestParams{
		URL: fmt.Sprintf("%s/api/comic/%d/chapters", m.BaseUrl(), id),
	})
	if err != nil {
		return nil, []error{err}
	}

	feed := manwaChaptersFeed{}
	if err = json.Unmarshal([]byte(body), &feed); err != nil {
		return nil, []error{err}
	}
	if feed.Code != 200 {
		return nil, []error{fmt.Errorf("manwa api: %s", feed.Msg)}
	}

	order := 0
	for _, c := range feed.Data.List {
		if c.IsVIP || c.Coin > 0 {
			continue
		}
		number, ok := renrensmChapterNumber(c.Title)
		if !ok {
			// 序章/番外 rows carry no number and are not part of the
			// numbered reading order
			continue
		}
		order++
		chapters = append(chapters, &ManwaChapter{
			Chapter: Chapter{
				Number:    number,
				Title:     c.Title,
				SortOrder: float64(order),
			},
			chapterID: c.ID,
			comicID:   c.ComicID,
		})
	}

	if len(chapters) == 0 {
		return nil, []error{errors.New("no chapters found in manwa api feed")}
	}

	return chapters, errs
}

// manwaImagesFeed mirrors /api/comic/image/{cid}.
type manwaImagesFeed struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		Images []struct {
			URL string `json:"url"`
		} `json:"images"`
		Pagination struct {
			CurrentPage int `json:"current_page"`
			PageSize    int `json:"page_size"`
			Total       int `json:"total"`
			TotalPages  int `json:"total_pages"`
		} `json:"pagination"`
	} `json:"data"`
}

// FetchChapter fetches a chapter and its pages from the paginated image feed.
// Every page gets Page.Transform so the site's AES layer is undone before the
// bytes are validated and packed.
func (m *Manwa) FetchChapter(f Filterable) (*Chapter, error) {
	mchap := f.(*ManwaChapter)
	transform := func(data []byte) ([]byte, error) {
		return decryptManwaImage(data, m.imageKey())
	}

	pages := []Page{}
	for page := 1; page <= manwaMaxPages; page++ {
		uri := fmt.Sprintf("%s/api/comic/image/%d?page=%d&page_size=%d",
			m.BaseUrl(), mchap.chapterID, page, manwaPageSize)
		body, err := http.GetText(http.RequestParams{URL: uri})
		if err != nil {
			return nil, err
		}

		feed := manwaImagesFeed{}
		if err = json.Unmarshal([]byte(body), &feed); err != nil {
			return nil, err
		}
		if feed.Code != 200 {
			return nil, fmt.Errorf("manwa api: %s", feed.Msg)
		}

		for _, img := range feed.Data.Images {
			if strings.TrimSpace(img.URL) == "" {
				continue
			}
			pages = append(pages, Page{
				Number:    int64(len(pages) + 1),
				URL:       img.URL,
				Transform: transform,
			})
		}

		// the feed reports the full page count on every response; stop at the
		// last page (or when a page yields nothing, which means the reported
		// total was stale)
		if len(feed.Data.Images) == 0 || page >= feed.Data.Pagination.TotalPages {
			break
		}
	}

	if len(pages) == 0 {
		return nil, fmt.Errorf("chapter %q has no pages (paid/locked chapter?)", f.GetTitle())
	}

	return &Chapter{
		Title:      f.GetTitle(),
		Number:     f.GetNumber(),
		SortOrder:  mchap.GetSortOrder(),
		PagesCount: int64(len(pages)),
		Language:   "zh",
		Pages:      pages,
	}, nil
}

// imageKey returns the site's published AES key, read from base.js once. If
// the read fails the compiled-in fallback keeps the adapter working against
// the published key until it rotates.
func (m *Manwa) imageKey() []byte {
	m.keyOnce.Do(func() {
		m.aesKey = []byte(manwaFallbackAESKey)
		body, err := http.GetText(http.RequestParams{
			URL: m.BaseUrl() + "/static/assets/js/base.js",
		})
		if err != nil {
			return
		}
		if match := manwaKeyRe.FindStringSubmatch(body); len(match) == 2 {
			m.aesKey = []byte(match[1])
		}
	})
	return m.aesKey
}

// decryptManwaImage undoes the site's reader-side AES-256-CBC obfuscation:
// iv = data[0:16], ciphertext = data[16:], AES-256-CBC/PKCS#7 with the
// published 32-byte key. It is a no-op when the bytes are already a plain
// image, so a mirror that stops encrypting keeps working unchanged.
func decryptManwaImage(data, key []byte) ([]byte, error) {
	if isPlainImage(data) {
		return data, nil
	}
	if len(data) < 2*aes.BlockSize {
		return nil, fmt.Errorf("manwa: encrypted page is too short (%d bytes)", len(data))
	}
	if len(key) != 32 {
		return nil, fmt.Errorf("manwa: aes key is %d bytes, want 32", len(key))
	}
	if len(data)%aes.BlockSize != 0 {
		return nil, errors.New("manwa: ciphertext is not a multiple of the AES block size")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	iv, ciphertext := data[:aes.BlockSize], data[aes.BlockSize:]
	plain := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plain, ciphertext)

	plain, err = stripPKCS7Padding(plain, aes.BlockSize)
	if err != nil {
		return nil, err
	}
	if !isPlainImage(plain) {
		return nil, errors.New("manwa: decrypted page is not a known image format (key rotated?)")
	}
	return plain, nil
}

// stripPKCS7Padding validates and removes PKCS#7 padding, so a wrong key or a
// truncated ciphertext fails loudly instead of producing a corrupt page.
func stripPKCS7Padding(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, errors.New("manwa: invalid padded length")
	}
	pad := int(data[len(data)-1])
	if pad == 0 || pad > blockSize || pad > len(data) {
		return nil, errors.New("manwa: invalid padding")
	}
	if !bytes.Equal(data[len(data)-pad:], bytes.Repeat([]byte{byte(pad)}, pad)) {
		return nil, errors.New("manwa: invalid padding")
	}
	return data[:len(data)-pad], nil
}

// isPlainImage reports whether data starts with a known image signature. It
// mirrors the reader's own isImage() check (JPEG/PNG/GIF/RIFF-WEBP).
func isPlainImage(data []byte) bool {
	switch {
	case len(data) >= 3 && bytes.Equal(data[:3], []byte{0xFF, 0xD8, 0xFF}):
		return true
	case len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}):
		return true
	case len(data) >= 6 && (bytes.Equal(data[:6], []byte("GIF87a")) || bytes.Equal(data[:6], []byte("GIF89a"))):
		return true
	case len(data) >= 12 && bytes.Equal(data[:4], []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")):
		return true
	}
	return false
}
