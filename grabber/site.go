// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// Grabber is the base struct for all grabbers/sites
type Grabber struct {
	// URL is the manga index URL
	URL string
	// Settings are the grabber settings
	Settings *Settings
}

// Settings are grabber settings
type Settings struct {
	// Bundle is a flag to indicate if the chapters should be bundled into a single file
	Bundle bool
	// MaxConcurrency determines max download concurrency
	MaxConcurrency MaxConcurrency
	// Language is the preferred language for downloading chapters
	Language string
	// Scanlator is the preferred scanlation group for sites that host several
	// groups' versions of the same chapters ("all" keeps every group's)
	Scanlator string
	// FilenameTemplate is the template for the filename
	FilenameTemplate string
	// Format is the desired output format ("cbz" or "raw")
	Format string
	// ConvertImages is the comma separated list of source image formats to
	// transcode to JPEG when packing ("avif", "avif,webp" or "none"), so pages
	// served in formats e-readers can't display end up readable
	ConvertImages string
	// Range is the range to be downloaded (in string, i.e. "1-10,23,45-50")
	Range string
	// OutputDir is the output directory for the downloaded files
	OutputDir string
	// BrowserVisible shows the browser window for sites that need one, so
	// interactive challenges (e.g. cloudflare) can be solved manually
	BrowserVisible bool
	// BrowserVisibleTimeout bounds a visible-browser attempt. Zero disables the
	// automatic headless→visible escalation, so a challenge fails immediately
	// instead of blocking an unattended run (sweeps, batches, agents)
	BrowserVisibleTimeout time.Duration
	// Proxy, when set, routes every HTTP request (and the shared browser) through
	// the given HTTP/SOCKS5 proxy, e.g. "socks5h://127.0.0.1:10808". Needed from
	// mainland networks to reach overseas sites/CDNs
	Proxy string
	// Retry is the number of retries for failed page downloads
	Retry uint8
}

// MaxConcurrency is the max concurrency for a site
type MaxConcurrency struct {
	// Chapters is the max concurrency for chapters
	Chapters uint8
	// Pages is the max concurrency for pages
	Pages uint8
}

// Site is the handler interface, base of all manga sites grabbers
type Site interface {
	// InitFlags initializes the command flags
	InitFlags(cmd *cobra.Command)
	// Test tests if the site is the one for the specified url
	Test() (bool, error)
	// FetchChapters fetches the chapters for the manga
	FetchChapters() (Filterables, []error)
	// FetchChapter fetches the specified chapter
	FetchChapter(Filterable) (*Chapter, error)
	// FetchTitle fetches the manga title
	FetchTitle() (string, error)
	// BaseUrl returns the base url of the site
	BaseUrl() string
	// GetFilenameTemplate returns the filename template
	GetFilenameTemplate() string
	// GetFormat returns the desired output format ("cbz" or "raw")
	GetFormat() string
	// GetConvertImages returns the set of source image formats to transcode to
	// JPEG when packing
	GetConvertImages() ConvertFormats
	// GetMaxConcurrency returns the max concurrency for the site
	GetMaxConcurrency() MaxConcurrency
	// GetPreferredLanguage returns the preferred language for the site
	GetPreferredLanguage() string
	// GetPreferredScanlator returns the preferred scanlation group for the site
	GetPreferredScanlator() string
	// GetRetries returns the number of retries for failed page downloads
	GetRetries() uint8
}

// plainHTMLAdapterID is the registry ID of the unconditional, table-driven
// fallback. It must never run in the first identification pass: its Test()
// performs a network fetch and accepts any page matching its selector table,
// so running it alongside the precise adapters lets it preempt them (P13
// D-46). It is tried last instead, preserving every URL it used to handle.
const plainHTMLAdapterID = "plain-html"

// adapterPasses returns the frozen identification order split into two passes.
//
// Pass 1 is every registered adapter except plain-html, in registry order.
// plain-html-browser stays first because it is the only adapter that can render
// challenge pages. Pass 2 is plain-html alone, tried only when pass 1 matched
// nothing, so it can no longer preempt a native, tcb or family adapter.
func adapterPasses(host string) [2][]Adapter {
	var passes [2][]Adapter
	var deferred []Adapter
	for _, adapter := range adapters {
		if adapter.ID == plainHTMLAdapterID {
			passes[1] = append(passes[1], adapter)
			continue
		}
		// Oremanga already has verified archives through PlainHTML.
		if host == "oremanga.net" && adapter.ID == "nextflight" {
			deferred = append(deferred, adapter)
			continue
		}
		passes[0] = append(passes[0], adapter)
	}
	passes[1] = append(passes[1], deferred...)
	return passes
}

// IdentifySite returns the site passing the Test() for the specified url.
// The adapter order is frozen in registry.go and guarded by a golden test;
// identification runs in two passes so plain-html can never preempt another
// adapter (see adapterPasses).
func (g *Grabber) IdentifySite() (Site, []error) {
	var errs []error
	host := ""
	if u, err := url.Parse(g.URL); err == nil {
		host = strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	}
	for _, pass := range adapterPasses(host) {
		for _, adapter := range pass {
			s := adapter.New(g)
			ok, err := s.Test()
			if err != nil {
				errs = append(errs, err)
				if errors.Is(err, errFlightTruncated) || errors.Is(err, errIncompleteNextFlightList) {
					return nil, errs
				}
				continue
			}
			if ok {
				return s, errs
			}
		}
	}

	return nil, errs
}

// BaseUrl returns the base url of the site
func (g Grabber) BaseUrl() string {
	u, _ := url.Parse(g.URL)
	return u.Scheme + "://" + u.Host
}

// GetPreferredLanguage returns the preferred language for the site
func (g Grabber) GetPreferredLanguage() string {
	return g.Settings.Language
}

// GetPreferredScanlator returns the preferred scanlation group for the site
func (g Grabber) GetPreferredScanlator() string {
	return g.Settings.Scanlator
}

// GetMaxConcurrency returns the max concurrency for the site
func (g Grabber) GetMaxConcurrency() MaxConcurrency {
	return g.Settings.MaxConcurrency
}

// SetMaxConcurrency sets the max concurrency for the site
func (g *Grabber) SetMaxConcurrency(m MaxConcurrency) {
	g.Settings.MaxConcurrency = m
}

// GetFilenameTemplate returns the defined filename template
func (g Grabber) GetFilenameTemplate() string {
	return g.Settings.FilenameTemplate
}

// GetRetries returns the number of retries for failed page downloads
func (g Grabber) GetRetries() uint8 {
	return g.Settings.Retry
}

// GetFormat returns the desired output format ("cbz" or "raw")
func (g Grabber) GetFormat() string {
	return g.Settings.Format
}

// GetConvertImages returns the set of source image formats to transcode to
// JPEG when packing. The value is validated at startup, so a parse error here
// can only mean it never went through the command flags; an empty set simply
// converts nothing.
func (g Grabber) GetConvertImages() ConvertFormats {
	formats, _ := ParseConvertFormats(g.Settings.ConvertImages)
	return formats
}

// InitFlags initializes the command flags
func (g *Grabber) InitFlags(cmd *cobra.Command) {
	// A zero concurrency is not usable: downloader.FetchChapterContext and
	// cmd/root.go fill a channel with GetMaxConcurrency() slots before the
	// workers can drain it, so 0 means an unbuffered channel and a deadlock.
	// Clamp it to 1 here. Retry is intentionally left alone: 0 there is a
	// meaningful "do not retry" setting.
	chapters := maxUint8Flag(cmd.Flag("concurrency"), 5)
	if chapters == 0 {
		chapters = 1
	}
	pages := maxUint8Flag(cmd.Flag("concurrency-pages"), 10)
	if pages == 0 {
		pages = 1
	}
	g.SetMaxConcurrency(MaxConcurrency{
		Chapters: chapters,
		Pages:    pages,
	})
	g.Settings.Language = cmd.Flag("language").Value.String()
	g.Settings.Scanlator = cmd.Flag("scanlator").Value.String()
	g.Settings.FilenameTemplate = cmd.Flag("filename-template").Value.String()
	g.Settings.Retry = maxUint8Flag(cmd.Flag("retry"), 3)
	g.Settings.Format = cmd.Flag("format").Value.String()
	g.Settings.ConvertImages = cmd.Flag("convert-images").Value.String()
}

// NewSite returns a new site based on the passed url
func NewSite(url string, settings *Settings) (Site, []error) {
	if !strings.HasPrefix(url, "http") {
		return nil, []error{errors.New("invalid url")}
	}

	g := &Grabber{
		url,
		settings,
	}

	return g.IdentifySite()
}

// getUuid returns the first uuid found in the passed string
func getUuid(s string) string {
	re := regexp.MustCompile(`([\w\d]{8}(:?-[\w\d]{4}){3}-[\w\d]{12})`)
	return re.FindString(s)
}

// maxUint8Flag returns the max value between the flag uint8 value and the passed max
func maxUint8Flag(flag *pflag.Flag, max uint8) uint8 {
	v, _ := strconv.ParseUint(flag.Value.String(), 10, 8)
	if v > uint64(max) {
		return max
	}
	return uint8(v)
}
