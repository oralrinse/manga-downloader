// Copyright (C) 2023-2026 Òscar Casajuana Alonso

// Package profile defines the constrained, declarative site profiles used by
// the generic family adapters. A profile is pure data: it may describe where a
// page lives and which CSS selectors to use, but it can never carry code,
// shell commands, filesystem paths or credentials.
package profile

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/elboletaire/manga-downloader/content"
)

// SchemaVersion is the only accepted profile schema.
const SchemaVersion = 1

// Families with a native generic adapter.
const (
	FamilyMadara        = "madara"
	FamilyMangaReader   = "mangareader"
	FamilyMangaThemesia = "mangathemesia"
	// FamilyFoolSlide covers the long-lived FoolSlide reader theme: an HTML
	// chapter list plus a JS-array page manifest, not a DOM image listing. The
	// verified set is nine Kotatsu FoolSlideParser subclasses; the older "66
	// KeiSource sites" figure counted a generic /read/ URL heuristic, not
	// actual FoolSlide installations.
	FamilyFoolSlide = "foolslide"
)

// Authorization states. "unknown" always keeps a profile disabled.
const (
	AuthUnknown     = "unknown"
	AuthDocumented  = "documented"
	AuthNotRequired = "not-required"
	AuthTestFixture = "test-fixture"
)

// Verification states.
const (
	VerifyUnverified = "unverified"
	VerifyFixture    = "fixture-verified"
	VerifyLive       = "live-verified"
)

var (
	idRe     = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,63}$`)
	domainRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)
)

// Selectors are optional overrides for a family's built-in selectors.
type Selectors struct {
	Title       string `json:"title,omitempty"`
	ChapterList string `json:"chapter_list,omitempty"`
	ChapterLink string `json:"chapter_link,omitempty"`
	PageImage   string `json:"page_image,omitempty"`
	SearchItem  string `json:"search_item,omitempty"`
	SearchTitle string `json:"search_title,omitempty"`
	// SearchPath overrides the family's relative search endpoint (FoolSlide's
	// default "search/"). Some installations mount the reader under a prefix,
	// e.g. Menudo-Fansub's "slide/search/". It is a relative path only: a
	// profile can never point the search at another host.
	SearchPath string `json:"search_path,omitempty"`
}

// Limits bound a profile's parsing and network behaviour.
type Limits struct {
	MaxChapters int `json:"max_chapters,omitempty"`
	// MaxPages bounds the HTML page walk of a chapter (pagination links).
	MaxPages int `json:"max_pages,omitempty"`
	// MaxImages bounds the number of image URLs accepted from one chapter. It
	// used to share MaxPages, which silently truncated chapters that paginate
	// their reader without one HTML page per image batch.
	MaxImages      int `json:"max_images,omitempty"`
	MaxBodyBytes   int `json:"max_body_bytes,omitempty"`
	TimeoutSeconds int `json:"timeout_seconds,omitempty"`
	MaxRedirects   int `json:"max_redirects,omitempty"`
	// AllowPrivateHosts permits loopback/private addresses. It exists only for
	// local fixtures and is rejected unless the profile is both a test fixture
	// and verified; production profiles can never reach internal networks.
	AllowPrivateHosts bool `json:"allow_private_hosts,omitempty"`
}

// Metadata describes the site for humans and for CLI filters.
type Metadata struct {
	Name     string `json:"name"`
	Language string `json:"language,omitempty"`
	Region   string `json:"region,omitempty"`
	// NSFW is the upstream label as published by the research bundle. It is
	// preserved verbatim and never rewritten by classification.
	NSFW bool `json:"nsfw,omitempty"`
	// ContentRating, AgeGate and AccessStatus are the classified view. They
	// are optional: a bundle that only carries the boolean still loads, and
	// Rating() falls back to the boolean. They are deliberately independent
	// of each other — an ADULT profile may be publicly reachable, and a
	// GENERAL one may be behind a login.
	ContentRating string `json:"content_rating,omitempty"`
	AgeGate       string `json:"age_gate,omitempty"`
	AccessStatus  string `json:"access_status,omitempty"`
}

// Rating is the effective content classification: an explicit, recognised
// content_rating wins, otherwise the upstream boolean decides. Classification
// says nothing about whether the profile may be fetched or enabled.
func (m Metadata) Rating() string { return content.Rating(m.ContentRating, m.NSFW) }

// Adult reports whether the profile is classified as adult content. It is a
// labelling helper only; it must never be used as a usability check.
func (m Metadata) Adult() bool { return content.IsAdult(m.Rating()) }

// Gate is the normalised age-gate posture (UNKNOWN when nothing was recorded).
func (m Metadata) Gate() string { return content.AgeGate(m.AgeGate) }

// Access is the normalised access posture (UNKNOWN when nothing was recorded).
func (m Metadata) Access() string { return content.Access(m.AccessStatus) }

// Provenance points back to the research repository and rule files.
type Provenance struct {
	Repos []string `json:"repos,omitempty"`
	Files []string `json:"files,omitempty"`
}

// Profile is a candidate or verified declarative site adapter.
type Profile struct {
	SchemaVersion       int        `json:"schema_version"`
	ID                  string     `json:"profile_id"`
	Family              string     `json:"family"`
	Domains             []string   `json:"domains"`
	BaseURL             string     `json:"base_url"`
	Metadata            Metadata   `json:"metadata"`
	Provenance          Provenance `json:"provenance"`
	License             string     `json:"license"`
	AuthorizationStatus string     `json:"authorization_status"`
	VerificationStatus  string     `json:"verification_status"`
	Enabled             bool       `json:"enabled"`
	Selectors           Selectors  `json:"selectors,omitempty"`
	Limits              Limits     `json:"limits,omitempty"`
}

// Bundle is the versioned export shared with the research repository.
type Bundle struct {
	SchemaVersion int       `json:"schema_version"`
	GeneratedAt   string    `json:"generated_at"`
	Generator     string    `json:"generator,omitempty"`
	Profiles      []Profile `json:"profiles"`
}

// Set is a validated bundle plus its payload digest.
type Set struct {
	SchemaVersion int
	GeneratedAt   string
	Profiles      []Profile
	Digest        string
	// OverlayPath and OverlayDigest describe the local runtime store applied on
	// top of the embedded bundle. OverlayProfiles is its decision count.
	OverlayPath     string
	OverlayDigest   string
	OverlayProfiles int
}

// ErrDisabled is returned when a profile is not eligible for use.
var ErrDisabled = errors.New("profile is not enabled")

// FamilyOf reports whether family is one of the generic families.
func FamilyOf(family string) bool {
	switch family {
	case FamilyMadara, FamilyMangaReader, FamilyMangaThemesia, FamilyFoolSlide:
		return true
	}
	return false
}

// Validate normalises and checks a profile in place.
func (p *Profile) Validate() error {
	if p.SchemaVersion != SchemaVersion {
		return fmt.Errorf("profile %q: unsupported schema_version %d", p.ID, p.SchemaVersion)
	}
	if !idRe.MatchString(p.ID) {
		return fmt.Errorf("profile %q: invalid profile_id", p.ID)
	}
	if !FamilyOf(p.Family) {
		return fmt.Errorf("profile %q: unsupported family %q", p.ID, p.Family)
	}
	if len(p.Domains) == 0 || len(p.Domains) > 16 {
		return fmt.Errorf("profile %q: need 1-16 domains", p.ID)
	}
	seen := map[string]bool{}
	for i, d := range p.Domains {
		d = strings.ToLower(strings.TrimSpace(strings.TrimSuffix(d, ".")))
		if !domainRe.MatchString(d) {
			return fmt.Errorf("profile %q: invalid domain %q", p.ID, d)
		}
		if seen[d] {
			return fmt.Errorf("profile %q: duplicate domain %q", p.ID, d)
		}
		seen[d] = true
		p.Domains[i] = d
	}
	u, err := url.Parse(p.BaseURL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil {
		return fmt.Errorf("profile %q: invalid base_url", p.ID)
	}
	if p.Metadata.Name == "" || len(p.Metadata.Name) > 256 {
		return fmt.Errorf("profile %q: invalid name", p.ID)
	}
	if err := p.validateClassification(); err != nil {
		return err
	}
	if p.License == "" || len(p.License) > 64 {
		return fmt.Errorf("profile %q: license is required", p.ID)
	}
	switch p.AuthorizationStatus {
	case AuthUnknown, AuthDocumented, AuthNotRequired, AuthTestFixture:
	default:
		return fmt.Errorf("profile %q: invalid authorization_status %q", p.ID, p.AuthorizationStatus)
	}
	switch p.VerificationStatus {
	case VerifyUnverified, VerifyFixture, VerifyLive:
	default:
		return fmt.Errorf("profile %q: invalid verification_status %q", p.ID, p.VerificationStatus)
	}
	if p.Enabled && (p.VerificationStatus == VerifyUnverified || p.AuthorizationStatus == AuthUnknown) {
		return fmt.Errorf("profile %q: cannot be enabled before authorization and verification", p.ID)
	}
	if p.Limits.AllowPrivateHosts && (p.AuthorizationStatus != AuthTestFixture || p.VerificationStatus == VerifyUnverified) {
		return fmt.Errorf("profile %q: allow_private_hosts is restricted to verified test fixtures", p.ID)
	}
	for name, sel := range map[string]string{
		"title": p.Selectors.Title, "chapter_list": p.Selectors.ChapterList,
		"chapter_link": p.Selectors.ChapterLink, "page_image": p.Selectors.PageImage,
		"search_item": p.Selectors.SearchItem, "search_title": p.Selectors.SearchTitle,
	} {
		if len(sel) > 200 || strings.ContainsAny(sel, "\x00\r\n") {
			return fmt.Errorf("profile %q: invalid %s selector", p.ID, name)
		}
	}
	if sp := p.Selectors.SearchPath; sp != "" {
		if len(sp) > 120 || strings.HasPrefix(sp, "/") || strings.Contains(sp, "..") ||
			strings.ContainsAny(sp, "\\\x00\r\n:") || strings.Contains(sp, "//") {
			return fmt.Errorf("profile %q: search_path must be a relative path", p.ID)
		}
	}
	return p.Limits.validate(p.ID)
}

// validateClassification normalises the optional classified fields. Unlike the
// catalog, which must tolerate whatever an upstream snapshot contains, a
// profile is authored here: an unrecognised value is a mistake worth refusing,
// because silently falling back to the boolean would reclassify a site without
// anyone noticing.
func (p *Profile) validateClassification() error {
	m := &p.Metadata
	if v := strings.ToUpper(strings.TrimSpace(m.ContentRating)); v != "" {
		switch v {
		case content.General, content.Teen, content.Adult, content.Unknown:
			m.ContentRating = v
		default:
			return fmt.Errorf("profile %q: invalid content_rating %q", p.ID, m.ContentRating)
		}
	}
	if v := strings.ToUpper(strings.TrimSpace(m.AgeGate)); v != "" {
		switch v {
		case content.AgeNone, content.AgeSelfAttest, content.AgeVerified,
			content.AgeLogin, content.AgeUnknown:
			m.AgeGate = v
		default:
			return fmt.Errorf("profile %q: invalid age_gate %q", p.ID, m.AgeGate)
		}
	}
	if v := strings.ToUpper(strings.TrimSpace(m.AccessStatus)); v != "" {
		switch v {
		case content.AccessPublic, content.AccessConsent, content.AccessLogin,
			content.AccessPaywall, content.AccessCaptcha, content.AccessWAF,
			content.AccessDead, content.AccessUnknown:
			m.AccessStatus = v
		default:
			return fmt.Errorf("profile %q: invalid access_status %q", p.ID, m.AccessStatus)
		}
	}
	return nil
}

func (l *Limits) validate(id string) error {
	if l.MaxChapters < 0 || l.MaxChapters > 2000 {
		return fmt.Errorf("profile %q: max_chapters out of range", id)
	}
	if l.MaxPages < 0 || l.MaxPages > 500 {
		return fmt.Errorf("profile %q: max_pages out of range", id)
	}
	if l.MaxImages < 0 || l.MaxImages > 2000 {
		return fmt.Errorf("profile %q: max_images out of range", id)
	}
	if l.MaxBodyBytes < 0 || l.MaxBodyBytes > 16<<20 {
		return fmt.Errorf("profile %q: max_body_bytes out of range", id)
	}
	if l.TimeoutSeconds < 0 || l.TimeoutSeconds > 60 {
		return fmt.Errorf("profile %q: timeout_seconds out of range", id)
	}
	if l.MaxRedirects < 0 || l.MaxRedirects > 5 {
		return fmt.Errorf("profile %q: max_redirects out of range", id)
	}
	return nil
}

// Normalized copies defaults into unset limits. It is applied at load time so
// callers can rely on non-zero bounds.
func (p *Profile) Normalized() Profile {
	c := *p
	if c.Limits.MaxChapters == 0 {
		c.Limits.MaxChapters = 1000
	}
	if c.Limits.MaxPages == 0 {
		c.Limits.MaxPages = 300
	}
	if c.Limits.MaxImages == 0 {
		c.Limits.MaxImages = 300
	}
	if c.Limits.MaxBodyBytes == 0 {
		c.Limits.MaxBodyBytes = 8 << 20
	}
	if c.Limits.TimeoutSeconds == 0 {
		c.Limits.TimeoutSeconds = 15
	}
	if c.Limits.MaxRedirects == 0 {
		c.Limits.MaxRedirects = 3
	}
	return c
}

// MatchesHost reports whether host is covered by the profile. Only an exact
// host or a dot-suffixed subdomain matches; "evil-example.com" never matches
// "example.com".
func (p *Profile) MatchesHost(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	for _, d := range p.Domains {
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}

// ValidateBundle checks all profiles and cross-profile constraints.
func ValidateBundle(b *Bundle) error {
	if b.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported bundle schema_version %d", b.SchemaVersion)
	}
	if len(b.Profiles) > 5000 {
		return errors.New("too many profiles")
	}
	ids := map[string]bool{}
	domains := map[string]string{}
	for i := range b.Profiles {
		p := &b.Profiles[i]
		if err := p.Validate(); err != nil {
			return err
		}
		if ids[p.ID] {
			return fmt.Errorf("duplicate profile_id %q", p.ID)
		}
		ids[p.ID] = true
		for _, d := range p.Domains {
			if owner, ok := domains[d]; ok && owner != p.ID {
				return fmt.Errorf("domain %q claimed by both %q and %q", d, owner, p.ID)
			}
			domains[d] = p.ID
		}
		b.Profiles[i] = p.Normalized()
	}
	return nil
}

// Stats summarises a validated set.
type Stats struct {
	Total    int            `json:"total"`
	Enabled  int            `json:"enabled"`
	Verified int            `json:"verified"`
	ByFamily map[string]int `json:"by_family"`
	ByAuth   map[string]int `json:"by_authorization"`
	ByVerify map[string]int `json:"by_verification"`
}

// Stats computes counters for CLI output.
func (s *Set) Stats() Stats {
	st := Stats{Total: len(s.Profiles), ByFamily: map[string]int{}, ByAuth: map[string]int{}, ByVerify: map[string]int{}}
	for _, p := range s.Profiles {
		st.ByFamily[p.Family]++
		st.ByAuth[p.AuthorizationStatus]++
		st.ByVerify[p.VerificationStatus]++
		if p.VerificationStatus != VerifyUnverified {
			st.Verified++
		}
		if p.Enabled {
			st.Enabled++
		}
	}
	return st
}

// Enabled returns profiles usable by the generic adapters, sorted by ID.
func (s *Set) Enabled() []Profile {
	out := make([]Profile, 0)
	for _, p := range s.Profiles {
		if p.Enabled && p.AuthorizationStatus != AuthUnknown && p.VerificationStatus != VerifyUnverified {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Find returns a profile by ID.
func (s *Set) Find(id string) (Profile, bool) {
	for _, p := range s.Profiles {
		if p.ID == id {
			return p, true
		}
	}
	return Profile{}, false
}

// Match returns the enabled profile for a family and host.
func (s *Set) Match(family, host string) (Profile, bool) {
	for _, p := range s.Enabled() {
		if p.Family == family && p.MatchesHost(host) {
			return p, true
		}
	}
	return Profile{}, false
}
