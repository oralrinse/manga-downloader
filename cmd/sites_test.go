// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/elboletaire/manga-downloader/catalog"
	"github.com/elboletaire/manga-downloader/grabber"
)

func TestReadSiteMatrixMissingFileIsNotAnError(t *testing.T) {
	_, err := readSiteMatrix(filepath.Join(t.TempDir(), "does-not-exist.csv"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("err = %v, want fs.ErrNotExist so callers can degrade", err)
	}

	// An empty path means "no evidence configured" and must behave the same.
	if _, err := readSiteMatrix(""); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("readSiteMatrix(\"\") err = %v, want fs.ErrNotExist", err)
	}
}

func TestReadSiteMatrixRequiresDomainAndStatus(t *testing.T) {
	path := filepath.Join(t.TempDir(), "matrix.csv")
	if err := os.WriteFile(path, []byte("domain,notes\nexample.com,hi\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := readSiteMatrix(path)
	if err == nil {
		t.Fatal("readSiteMatrix accepted a CSV without a status column")
	}
	if !strings.Contains(err.Error(), "status") {
		t.Errorf("err = %q, want it to name the missing status column", err)
	}
}

func TestReadSiteMatrixParsesEvidenceAndAliases(t *testing.T) {
	path := filepath.Join(t.TempDir(), "matrix.csv")
	body := `domain,content_rating,adapter,status,evidence_level,evidence_date,notes
mangapark1.com,ADULT,Mangapark,LIVE_DOWNLOAD_VERIFIED,7,2026-12-01,
mangapark.page,ADULT,Mangapark,ALIAS,7,2026-12-01,"alias of mangapark1.com"
broken.example,UNKNOWN,plain-html,UNREACHABLE,0,2026-11-30,timeout
`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	ev, err := readSiteMatrix(path)
	if err != nil {
		t.Fatalf("readSiteMatrix: %s", err)
	}
	if len(ev.Rows) != 3 {
		t.Fatalf("rows = %d, want 3", len(ev.Rows))
	}
	if got := ev.Rows["mangapark1.com"]; got.Status != "LIVE_DOWNLOAD_VERIFIED" || got.EvidenceLevel != "7" || got.ContentRating != ratingAdult {
		t.Errorf("mangapark1.com row = %+v", got)
	}
	if got := ev.Aliases["mangapark.page"]; got != "mangapark1.com" {
		t.Errorf("alias mangapark.page = %q, want mangapark1.com", got)
	}
	if got := ev.Rows["broken.example"].ContentRating; got != ratingUnknown {
		t.Errorf("broken.example rating = %q, want UNKNOWN", got)
	}
}

func TestBuildSiteDirectoryFoldsAliasesIntoCanonicalRow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "matrix.csv")
	body := `domain,content_rating,adapter,status,evidence_level,evidence_date,notes
mangapark1.com,ADULT,Mangapark,LIVE_DOWNLOAD_VERIFIED,7,2026-12-01,
mangapark.page,ADULT,Mangapark,ALIAS,7,2026-12-01,"alias of mangapark1.com"
`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	ev, err := readSiteMatrix(path)
	if err != nil {
		t.Fatal(err)
	}

	rows := buildSiteDirectory(nil, grabber.Adapters(), ev)
	byDomain := map[string]siteDirectoryRow{}
	for _, row := range rows {
		byDomain[row.Domain] = row
	}

	canonical, ok := byDomain["mangapark1.com"]
	if !ok {
		t.Fatalf("mangapark1.com missing from %d rows", len(rows))
	}
	if len(canonical.Aliases) != 1 || canonical.Aliases[0] != "mangapark.page" {
		t.Errorf("aliases = %v, want [mangapark.page]", canonical.Aliases)
	}
	if canonical.Verification != siteStateVerified || canonical.Download != "yes" {
		t.Errorf("state/download = %s/%s, want verified/yes", canonical.Verification, canonical.Download)
	}
	if canonical.AdapterID != "mangapark" {
		t.Errorf("adapter = %q, want mangapark", canonical.AdapterID)
	}
	if _, exists := byDomain["mangapark.page"]; exists {
		t.Error("mangapark.page still has its own row after alias folding")
	}
}

func TestBuildSiteDirectoryMapsEvidenceStates(t *testing.T) {
	adapters := []grabber.Adapter{
		{ID: "alpha", Name: "Alpha", Mode: "http", Domains: []string{"alpha.example"}},
		{ID: "beta", Name: "Beta", Mode: "browser", Domains: []string{"beta.example"}},
		{ID: "gamma", Name: "Gamma", Mode: "http", Domains: []string{"gamma.example"}},
		{ID: "delta", Name: "Delta", Mode: "http", Domains: []string{"delta.example"}},
	}
	ev := &siteEvidence{
		Rows: map[string]evidenceRow{
			"alpha.example": {Domain: "alpha.example", Status: "LIVE_DOWNLOAD_VERIFIED", EvidenceLevel: "7", EvidenceDate: "2026-12-01"},
			"beta.example":  {Domain: "beta.example", Status: "BLOCKED"},
			"gamma.example": {Domain: "gamma.example", Status: "UNREACHABLE"},
			"delta.example": {Domain: "delta.example", Status: "IDENTIFIED"},
		},
		Aliases: map[string]string{},
	}

	rows := buildSiteDirectory(nil, adapters, ev)
	byDomain := map[string]siteDirectoryRow{}
	for _, row := range rows {
		byDomain[row.Domain] = row
	}

	want := map[string]struct{ state, download string }{
		"alpha.example": {siteStateVerified, "yes"},
		"beta.example":  {siteStateBlocked, "no"},
		"gamma.example": {siteStateUnreach, "no"},
		"delta.example": {siteStateIdentified, "unknown"},
	}
	for domain, expected := range want {
		row, ok := byDomain[domain]
		if !ok {
			t.Errorf("%s missing", domain)
			continue
		}
		if row.Verification != expected.state || row.Download != expected.download {
			t.Errorf("%s = %s/%s, want %s/%s", domain, row.Verification, row.Download, expected.state, expected.download)
		}
	}
	if got := byDomain["alpha.example"].Search; got != "no" {
		t.Errorf("alpha search = %q, want no for an adapter without Search", got)
	}
	if got := byDomain["alpha.example"].EvidenceDate; got != "2026-12-01" {
		t.Errorf("alpha evidence date = %q", got)
	}
}

func TestBuildSiteDirectoryCatalogEnrichesMetadataOnly(t *testing.T) {
	adapters := []grabber.Adapter{
		{ID: "alpha", Name: "Alpha", Mode: "http", Domains: []string{"alpha.example"}},
	}
	cat := &catalog.Catalog{Sites: []catalog.Site{{
		Domain:        "alpha.example",
		Language:      "es",
		ContentRating: "TEEN",
	}}}

	rows := buildSiteDirectory(cat, adapters, nil)
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(rows))
	}
	row := rows[0]
	if row.Language != "es" || row.ContentRating != ratingTeen {
		t.Errorf("language/rating = %s/%s, want es/TEEN", row.Language, row.ContentRating)
	}
	// Catalog metadata is not proof of a download.
	if row.Verification != siteStateIdentified || row.Download != "unknown" {
		t.Errorf("state/download = %s/%s, want identified/unknown", row.Verification, row.Download)
	}
}

func TestSiteDirectoryFilterValidatesAndFilters(t *testing.T) {
	rows := []siteDirectoryRow{
		{Domain: "a.example", AdapterID: "alpha", Adapter: "Alpha", Verification: siteStateVerified, Language: "en", ContentRating: ratingGeneral},
		{Domain: "b.example", AdapterID: "beta", Adapter: "Beta", Verification: siteStateBlocked, Language: "es", ContentRating: ratingAdult},
	}

	if _, err := (siteDirectoryFilter{statuses: []string{"broken"}}).apply(rows); err == nil {
		t.Fatal("unknown --status was accepted")
	} else if !strings.Contains(err.Error(), "unknown --status") {
		t.Errorf("err = %q", err)
	}
	if _, err := (siteDirectoryFilter{ratings: []string{"SAFE"}}).apply(rows); err == nil {
		t.Fatal("unknown --content-rating was accepted")
	}

	got, err := (siteDirectoryFilter{statuses: []string{"blocked"}}).apply(rows)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Domain != "b.example" {
		t.Errorf("filtered by blocked = %+v", got)
	}

	got, err = (siteDirectoryFilter{adapter: "alph"}).apply(rows)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Domain != "a.example" {
		t.Errorf("filtered by adapter = %+v", got)
	}

	// Language matching is case-insensitive, like the matrix ratings.
	got, err = (siteDirectoryFilter{languages: []string{"ES"}}).apply(rows)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Domain != "b.example" {
		t.Errorf("filtered by language = %+v", got)
	}
}

func TestMatchAdapterResolvesMatrixLabels(t *testing.T) {
	adapters := []grabber.Adapter{
		{ID: "tcb", Name: "TCB / Madara (domain-agnostic)"},
		{ID: "baozimh", Name: "Baozimh"},
		{ID: "plain-html", Name: "PlainHTML (generic CSS selectors)"},
		{ID: "mycomic", Name: "MyComic"},
	}
	cases := map[string]string{
		"Tcb":                       "tcb",
		"Baozimh":                   "baozimh",
		"native (baozimh)":          "baozimh",
		"grabber/mycomic.go":        "mycomic",
		"plain-html (theme family)": "plain-html",
	}
	for label, want := range cases {
		adapter := matchAdapter(label, adapters)
		if adapter == nil {
			t.Errorf("matchAdapter(%q) = nil, want %s", label, want)
			continue
		}
		if adapter.ID != want {
			t.Errorf("matchAdapter(%q) = %s, want %s", label, adapter.ID, want)
		}
	}
	if adapter := matchAdapter("mystery site", adapters); adapter != nil {
		t.Errorf("matchAdapter(mystery site) = %s, want nil", adapter.ID)
	}
	if adapter := matchAdapter("", adapters); adapter != nil {
		t.Errorf("matchAdapter(\"\") = %s, want nil", adapter.ID)
	}
}

func TestAdapterSupportsSearchIsDefensive(t *testing.T) {
	if adapterSupportsSearch(grabber.Adapter{}) {
		t.Error("an adapter with a nil constructor reports Search support")
	}
	// plain-html does not implement Searcher; probing it must not panic.
	if adapterSupportsSearch(grabber.Adapter{ID: "plain-html", New: nil}) {
		t.Error("nil constructor reported Search support")
	}
}

func TestVerificationAndDownloadMapping(t *testing.T) {
	cases := []struct {
		status string
		state  string
	}{
		{"LIVE_DOWNLOAD_VERIFIED", siteStateVerified},
		{"live_download_verified", siteStateVerified},
		{"LIVE_HISTORICAL_2026-11-29", siteStateHistorical},
		{"BLOCKED", siteStateBlocked},
		{"UNREACHABLE", siteStateUnreach},
		{"ALIAS", siteStateAlias},
		{"IDENTIFIED", siteStateIdentified},
		{"", siteStateIdentified},
	}
	for _, tc := range cases {
		if got := verificationFor(tc.status); got != tc.state {
			t.Errorf("verificationFor(%q) = %q, want %q", tc.status, got, tc.state)
		}
	}

	if downloadFor(siteStateVerified) != "yes" || downloadFor(siteStateHistorical) != "yes" {
		t.Error("verified/historical should report download=yes")
	}
	for _, state := range []string{siteStateBlocked, siteStateUnreach, siteStateAlias} {
		if downloadFor(state) != "no" {
			t.Errorf("downloadFor(%s) = %q, want no", state, downloadFor(state))
		}
	}
	if downloadFor(siteStateIdentified) != "unknown" {
		t.Error("identified should report download=unknown")
	}
}

func TestPrintSiteDirectoryShowsCapabilitiesAndCaveat(t *testing.T) {
	rows := []siteDirectoryRow{{
		Domain:        "mangapark1.com",
		Aliases:       []string{"mangapark.page"},
		AdapterID:     "mangapark",
		Adapter:       "MangaPark",
		ContentRating: ratingAdult,
		Language:      "en",
		Search:        "yes",
		Download:      "yes",
		Verification:  siteStateVerified,
		EvidenceDate:  "2026-12-01",
		EvidenceLevel: "7",
	}}
	var buf bytes.Buffer
	printSiteDirectory(&buf, rows, "docs/matrix.csv")
	out := buf.String()

	for _, want := range []string{
		"DOMAIN", "ALIASES", "ADAPTER", "RATING", "LANG", "SEARCH", "DOWNLOAD", "STATE", "EVIDENCE",
		"mangapark1.com", "mangapark.page", "MangaPark", "ADULT", "verified", "L7 2026-12-01",
		"1 site(s)", "evidence: docs/matrix.csv", "download=yes means a live download was recorded",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q:\n%s", want, out)
		}
	}
}

func TestResolveSiteEvidencePathPrecedence(t *testing.T) {
	saved := sitesEvidenceCSV
	t.Cleanup(func() { sitesEvidenceCSV = saved })
	sitesEvidenceCSV = ""

	t.Setenv(siteMatrixEnv, "")
	path, explicit := resolveSiteEvidencePath()
	if explicit || path != defaultSiteMatrix {
		t.Errorf("default = (%q, %t), want (%q, false)", path, explicit, defaultSiteMatrix)
	}

	t.Setenv(siteMatrixEnv, "/tmp/env-matrix.csv")
	path, explicit = resolveSiteEvidencePath()
	if !explicit || path != "/tmp/env-matrix.csv" {
		t.Errorf("env = (%q, %t), want (/tmp/env-matrix.csv, true)", path, explicit)
	}

	sitesEvidenceCSV = "/tmp/flag-matrix.csv"
	path, explicit = resolveSiteEvidencePath()
	if !explicit || path != "/tmp/flag-matrix.csv" {
		t.Errorf("flag = (%q, %t), want (/tmp/flag-matrix.csv, true)", path, explicit)
	}
}

func TestShortAliases(t *testing.T) {
	if got := shortAliases(nil); got != "-" {
		t.Errorf("shortAliases(nil) = %q, want -", got)
	}
	if got := shortAliases([]string{"a", "b"}); got != "a,b" {
		t.Errorf("shortAliases(a,b) = %q, want a,b", got)
	}
	if got := shortAliases([]string{"a", "b", "c", "d"}); got != "a,b,c +1" {
		t.Errorf("shortAliases(4) = %q, want a,b,c +1", got)
	}
}
