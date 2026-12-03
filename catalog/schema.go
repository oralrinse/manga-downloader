// Package catalog provides a read-only, offline view over the MangaResources
// snapshot. It is deliberately metadata-only: nothing here fetches a page,
// executes a rule, or trusts a string as a URL to request.
package catalog

import (
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/elboletaire/manga-downloader/content"
)

// SchemaVersion is the only snapshot schema this build understands.
const SchemaVersion = 1

const (
	maxSites = 20000
	maxRules = 20000
	maxRepos = 2000

	maxNameLen  = 256
	maxURLLen   = 512
	maxPathLen  = 512
	maxListLen  = 24
	maxTextLen  = 160
	maxNoteLen  = 512
	maxHTTPCode = 599
)

// Source records how the snapshot was produced.
type Source struct {
	DBSHA256 string `json:"db_sha256"`
	Sites    int    `json:"sites"`
	Rules    int    `json:"rules"`
	Repos    int    `json:"repos"`
}

// Site is one archived public website. Status values come from the research
// catalog (ok, error, captcha, login, parked, http_<code>, unknown).
type Site struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	URL              string   `json:"url"`
	Domain           string   `json:"domain"`
	BaseDomain       string   `json:"base_domain"`
	Language         string   `json:"language"`
	Languages        []string `json:"languages"`
	Region           string   `json:"region"`
	Category         string   `json:"category"`
	Ecosystems       []string `json:"ecosystems"`
	PrimaryEcosystem string   `json:"primary_ecosystem"`
	Repos            []string `json:"repos"`
	Files            []string `json:"files"`
	// NSFW is the upstream label exactly as exported by MangaResources. It is
	// never rewritten: the classification below is derived from it and can be
	// overridden by a newer snapshot without losing the original value.
	NSFW       bool   `json:"nsfw"`
	Status     string `json:"status"`
	HTTPStatus *int   `json:"http_status"`
	CheckedAt  string `json:"checked_at"`

	// ContentRating, AgeGate and AccessStatus separate "what the site
	// publishes" from "what the site demands" from "whether the site answers".
	// They are optional on the wire: an older snapshot that only carries the
	// boolean label still decodes, and Classify fills the gaps at load time.
	ContentRating string `json:"content_rating,omitempty"`
	AgeGate       string `json:"age_gate,omitempty"`
	AccessStatus  string `json:"access_status,omitempty"`
}

// Content classification. ADULT says nothing about whether the site works, and
// GENERAL is the upstream "not labelled NSFW" value, not a content inspection.
// The vocabulary itself lives in the content package so the catalog and the
// declarative profiles cannot drift apart; these aliases keep the catalog API
// stable for existing callers.
const (
	ContentGeneral = content.General
	ContentTeen    = content.Teen
	ContentAdult   = content.Adult
	ContentUnknown = content.Unknown
)

// Age-gate postures, in increasing order of what the site demands from a
// visitor before it shows a series page.
const (
	AgeGateNone       = content.AgeNone
	AgeGateSelfAttest = content.AgeSelfAttest
	AgeGateVerified   = content.AgeVerified
	AgeGateLogin      = content.AgeLogin
	AgeGateUnknown    = content.AgeUnknown
)

// Access status describes reachability only. It is deliberately orthogonal to
// ContentRating: an ADULT site with PUBLIC access is technically usable, and a
// GENERAL site behind a login is not.
const (
	AccessPublic  = content.AccessPublic
	AccessConsent = content.AccessConsent
	AccessLogin   = content.AccessLogin
	AccessPaywall = content.AccessPaywall
	AccessCaptcha = content.AccessCaptcha
	AccessWAF     = content.AccessWAF
	AccessDead    = content.AccessDead
	AccessUnknown = content.AccessUnknown
)

// Classify fills the three classification fields when the snapshot did not
// carry them. It is idempotent and it never overwrites a valid explicit value,
// so a newer exporter that decides these fields itself stays authoritative.
//
// The derivation is intentionally conservative: the only content signal we
// have is the upstream boolean, so nsfw=1 becomes ADULT and nsfw=0 becomes
// GENERAL (its documented meaning upstream: "not marked NSFW"). There is no
// "missing" state in the boolean, so a site whose label the upstream importer
// never resolved can only be recognised through an explicit classification.
func (s *Site) Classify() {
	s.ContentRating = content.Rating(s.ContentRating, s.NSFW)
	s.AgeGate = content.AgeGate(s.AgeGate)
	if s.AccessStatus == "" {
		s.AccessStatus = content.AccessFromCheck(s.Status, s.HTTPStatus)
	} else {
		s.AccessStatus = content.Access(s.AccessStatus)
	}
}

// Rule is one archived adapter/rule file. It is provenance only; the file
// itself is never loaded by this package.
type Rule struct {
	ID        string `json:"id"`
	Ecosystem string `json:"ecosystem"`
	Repo      string `json:"repo"`
	Path      string `json:"path"`
	Format    string `json:"format"`
	Name      string `json:"name"`
	Language  string `json:"language"`
	Version   string `json:"version"`
	SHA256    string `json:"sha256"`
	License   string `json:"license"`
	AppliesTo string `json:"applies_to"`
	Count     int    `json:"count"`
}

// Repo is one archived repository.
type Repo struct {
	FullName string `json:"full_name"`
	License  string `json:"license"`
	Category string `json:"category"`
	Stars    int    `json:"stars"`
	Archived bool   `json:"archived"`
	IsFork   bool   `json:"is_fork"`
	HeadSHA  string `json:"head_sha"`
	PushedAt string `json:"pushed_at"`
}

// Catalog is the decoded snapshot.
type Catalog struct {
	SchemaVersion int    `json:"schema_version"`
	GeneratedAt   string `json:"generated_at"`
	Generator     string `json:"generator"`
	Source        Source `json:"source"`
	Sites         []Site `json:"sites"`
	Rules         []Rule `json:"rules"`
	Repos         []Repo `json:"repos"`

	// Digest is the SHA-256 of the uncompressed JSON payload. Not part of the
	// wire format; set by the loader.
	Digest string `json:"-"`
}

// Sanitize makes an untrusted display string printable and bounded. It also
// strips ANSI escape sequences by dropping every control character.
func Sanitize(s string, limit int) string {
	if s == "" {
		return ""
	}
	s = strings.ToValidUTF8(s, "\uFFFD")
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == '\n' || r == '\t':
			b.WriteByte(' ')
		case unicode.IsPrint(r):
			b.WriteRune(r)
		}
	}
	out := strings.TrimSpace(b.String())
	if limit > 0 && utf8.RuneCountInString(out) > limit {
		out = string([]rune(out)[:limit])
	}
	return out
}

func validateURL(raw string) (string, error) {
	if raw == "" {
		return "", fmt.Errorf("empty url")
	}
	if len(raw) > maxURLLen {
		return "", fmt.Errorf("url too long")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("unsupported url scheme %q", u.Scheme)
	}
	if u.Host == "" {
		return "", fmt.Errorf("url without host")
	}
	if u.User != nil {
		return "", fmt.Errorf("url must not contain credentials")
	}
	return u.String(), nil
}

func validateDomain(d string) error {
	if d == "" || len(d) > 255 {
		return fmt.Errorf("invalid domain length")
	}
	if strings.ContainsAny(d, "/:@ \t") || strings.HasPrefix(d, ".") {
		return fmt.Errorf("invalid domain %q", d)
	}
	if strings.ToLower(d) != d {
		return fmt.Errorf("domain not lowercase %q", d)
	}
	return nil
}

func isHexSHA256(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func cleanList(in []string, max int, limit int) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, item := range in {
		item = Sanitize(item, limit)
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
		if len(out) >= max {
			break
		}
	}
	return out
}

func (c *Catalog) validate() error {
	if c.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported schema_version %d (want %d)", c.SchemaVersion, SchemaVersion)
	}
	if len(c.Sites) > maxSites {
		return fmt.Errorf("too many sites: %d", len(c.Sites))
	}
	if len(c.Rules) > maxRules {
		return fmt.Errorf("too many rules: %d", len(c.Rules))
	}
	if len(c.Repos) > maxRepos {
		return fmt.Errorf("too many repos: %d", len(c.Repos))
	}
	if c.Source.Sites != 0 && c.Source.Sites != len(c.Sites) {
		return fmt.Errorf("source.sites=%d but %d sites decoded", c.Source.Sites, len(c.Sites))
	}
	if c.Source.Rules != 0 && c.Source.Rules != len(c.Rules) {
		return fmt.Errorf("source.rules=%d but %d rules decoded", c.Source.Rules, len(c.Rules))
	}
	if c.Source.Repos != 0 && c.Source.Repos != len(c.Repos) {
		return fmt.Errorf("source.repos=%d but %d repos decoded", c.Source.Repos, len(c.Repos))
	}
	if c.Source.DBSHA256 != "" && !isHexSHA256(c.Source.DBSHA256) {
		return fmt.Errorf("source.db_sha256 is not a sha256")
	}

	ids := make(map[string]struct{}, len(c.Sites))
	for i := range c.Sites {
		s := &c.Sites[i]
		s.ID = Sanitize(s.ID, 16)
		s.Name = Sanitize(s.Name, maxNameLen)
		s.Language = Sanitize(s.Language, 32)
		s.Region = Sanitize(s.Region, 32)
		s.Category = Sanitize(s.Category, 64)
		s.Status = Sanitize(s.Status, 32)
		s.CheckedAt = Sanitize(s.CheckedAt, 40)
		s.PrimaryEcosystem = Sanitize(s.PrimaryEcosystem, 32)
		s.Languages = cleanList(s.Languages, 8, 32)
		s.Ecosystems = cleanList(s.Ecosystems, 16, 32)
		s.Repos = cleanList(s.Repos, 16, maxTextLen)
		s.Files = cleanList(s.Files, maxListLen, maxPathLen)

		if s.ID == "" {
			return fmt.Errorf("site #%d has empty id", i)
		}
		if _, dup := ids[s.ID]; dup {
			return fmt.Errorf("duplicate site id %q", s.ID)
		}
		ids[s.ID] = struct{}{}

		if s.Name == "" {
			return fmt.Errorf("site %s has empty name", s.ID)
		}

		u, err := validateURL(s.URL)
		if err != nil {
			return fmt.Errorf("site %s: %w", s.ID, err)
		}
		s.URL = u

		host := strings.ToLower(s.Domain)
		if host == "" {
			parsed, _ := url.Parse(s.URL)
			host = strings.ToLower(parsed.Hostname())
		}
		if err := validateDomain(host); err != nil {
			return fmt.Errorf("site %s: %w", s.ID, err)
		}
		s.Domain = host

		if s.BaseDomain == "" {
			s.BaseDomain = host
		}
		s.BaseDomain = strings.ToLower(s.BaseDomain)
		if err := validateDomain(s.BaseDomain); err != nil {
			return fmt.Errorf("site %s base_domain: %w", s.ID, err)
		}
		if s.Language == "" {
			s.Language = "unknown"
		}
		if s.Status == "" {
			s.Status = "unknown"
		}
		if s.HTTPStatus != nil && (*s.HTTPStatus < 100 || *s.HTTPStatus > maxHTTPCode) {
			return fmt.Errorf("site %s: invalid http_status %d", s.ID, *s.HTTPStatus)
		}
		s.Classify()
	}

	ruleIDs := make(map[string]struct{}, len(c.Rules))
	for i := range c.Rules {
		r := &c.Rules[i]
		r.ID = Sanitize(r.ID, 32)
		r.Ecosystem = Sanitize(r.Ecosystem, 32)
		r.Repo = Sanitize(r.Repo, maxTextLen)
		r.Path = Sanitize(r.Path, maxPathLen)
		r.Format = Sanitize(r.Format, 64)
		r.Name = Sanitize(r.Name, maxNameLen)
		r.Language = Sanitize(r.Language, 32)
		r.Version = Sanitize(r.Version, 64)
		r.License = Sanitize(r.License, 64)
		r.AppliesTo = Sanitize(r.AppliesTo, 128)
		r.SHA256 = strings.ToLower(strings.TrimSpace(r.SHA256))
		if r.ID == "" {
			return fmt.Errorf("rule #%d has empty id", i)
		}
		if _, dup := ruleIDs[r.ID]; dup {
			return fmt.Errorf("duplicate rule id %q", r.ID)
		}
		ruleIDs[r.ID] = struct{}{}
		if r.SHA256 != "" && !isHexSHA256(r.SHA256) {
			return fmt.Errorf("rule %s: invalid sha256", r.ID)
		}
		if r.Count < 0 {
			return fmt.Errorf("rule %s: negative count", r.ID)
		}
	}

	seenRepos := make(map[string]struct{}, len(c.Repos))
	for i := range c.Repos {
		r := &c.Repos[i]
		r.FullName = Sanitize(r.FullName, maxTextLen)
		r.License = Sanitize(r.License, 64)
		r.Category = Sanitize(r.Category, 32)
		r.HeadSHA = strings.ToLower(Sanitize(r.HeadSHA, 40))
		r.PushedAt = Sanitize(r.PushedAt, 40)
		if r.FullName == "" {
			return fmt.Errorf("repo #%d has empty full_name", i)
		}
		if _, dup := seenRepos[r.FullName]; dup {
			return fmt.Errorf("duplicate repo %q", r.FullName)
		}
		seenRepos[r.FullName] = struct{}{}
		if r.HeadSHA != "" && len(r.HeadSHA) != 40 {
			return fmt.Errorf("repo %s: invalid head_sha", r.FullName)
		}
	}
	return nil
}

func sanitizeKeep(s string) string {
	if s == "" {
		return ""
	}
	out := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return ' '
		}
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	}, s)
	return strings.TrimSpace(out)
}

// SortSites orders by usability then name. Content classification is not an
// ordering key: an adult site that answers is as usable as any other, and the
// old "NSFW last" rule encoded the filter this round removes.
func SortSites(sites []Site) {
	sort.SliceStable(sites, func(i, j int) bool {
		ri, rj := statusRank(sites[i].Status), statusRank(sites[j].Status)
		if ri != rj {
			return ri < rj
		}
		return sites[i].Name < sites[j].Name
	})
}

func statusRank(status string) int {
	switch status {
	case "ok":
		return 0
	case "login":
		return 1
	case "unknown":
		return 2
	case "captcha":
		return 3
	case "parked":
		return 4
	case "error":
		return 5
	}
	if strings.HasPrefix(status, "http_") {
		return 3
	}
	return 2
}
