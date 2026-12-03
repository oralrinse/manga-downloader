package catalog

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"strings"
	"testing"
)

func fixture() Catalog {
	code := 200
	return Catalog{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   "2026-11-29T00:00:00+00:00",
		Generator:     "test",
		Source:        Source{DBSHA256: strings.Repeat("a", 64), Sites: 3, Rules: 1, Repos: 1},
		Sites: []Site{
			{
				ID: "w00001", Name: "Alpha", URL: "https://alpha.example/", Domain: "alpha.example",
				BaseDomain: "alpha.example", Language: "en", Languages: []string{"en"},
				Region: "unknown", Category: "unknown", PrimaryEcosystem: "mihon",
				Status: "ok", HTTPStatus: &code, CheckedAt: "2026-11-28T00:00:00",
			},
			{
				ID: "w00002", Name: "Beta 漫画", URL: "https://beta.example/", Domain: "beta.example",
				BaseDomain: "beta.example", Language: "zh-Hans", Languages: []string{"zh-Hans", "en"},
				Region: "CN", Category: "unknown", PrimaryEcosystem: "venera",
				Status: "captcha",
			},
			{
				ID: "w00003", Name: "Gamma", URL: "https://gamma.example/", Domain: "gamma.example",
				BaseDomain: "gamma.example", Language: "en", Languages: []string{"en"},
				Region: "unknown", Category: "unknown", PrimaryEcosystem: "mihon",
				Status: "ok", NSFW: true,
			},
		},
		Rules: []Rule{{
			ID: "r0001", Ecosystem: "mihon", Repo: "owner/repo", Path: "src/en/a/build.gradle.kts",
			Format: "gradle-kts", Name: "Alpha", Language: "en", Version: "3", License: "Apache-2.0",
			SHA256: strings.Repeat("b", 64), AppliesTo: "Mihon", Count: 1,
		}},
		Repos: []Repo{{
			FullName: "owner/repo", License: "Apache-2.0", Category: "source",
			HeadSHA: strings.Repeat("c", 40),
		}},
	}
}

func encode(t *testing.T, c Catalog) []byte {
	t.Helper()
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestParseValid(t *testing.T) {
	c, err := Parse(encode(t, fixture()))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(c.Sites) != 3 || len(c.Rules) != 1 || len(c.Repos) != 1 {
		t.Fatalf("unexpected counts: %d/%d/%d", len(c.Sites), len(c.Rules), len(c.Repos))
	}
	if c.Digest == "" {
		t.Fatal("digest not set")
	}
	if c.Sites[0].Domain != "alpha.example" {
		t.Fatalf("domain: %q", c.Sites[0].Domain)
	}
}

func TestParseGzip(t *testing.T) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(encode(t, fixture())); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(buf.Bytes()); err != nil {
		t.Fatalf("gzip parse: %v", err)
	}
}

func TestRejectUnsupportedSchema(t *testing.T) {
	c := fixture()
	c.SchemaVersion = 99
	if _, err := Parse(encode(t, c)); err == nil {
		t.Fatal("expected schema error")
	}
}

func TestRejectBadURLScheme(t *testing.T) {
	c := fixture()
	c.Sites[0].URL = "javascript:alert(1)"
	if _, err := Parse(encode(t, c)); err == nil {
		t.Fatal("expected url scheme error")
	}
}

func TestRejectCredentialsInURL(t *testing.T) {
	c := fixture()
	c.Sites[0].URL = "https://user:pass@alpha.example/"
	if _, err := Parse(encode(t, c)); err == nil {
		t.Fatal("expected credentials error")
	}
}

func TestRejectDuplicateSiteID(t *testing.T) {
	c := fixture()
	c.Sites[1].ID = c.Sites[0].ID
	if _, err := Parse(encode(t, c)); err == nil {
		t.Fatal("expected duplicate id error")
	}
}

func TestRejectCountMismatch(t *testing.T) {
	c := fixture()
	c.Source.Sites = 42
	if _, err := Parse(encode(t, c)); err == nil {
		t.Fatal("expected count mismatch error")
	}
}

func TestSanitizesControlCharacters(t *testing.T) {
	c := fixture()
	c.Sites[0].Name = "Evil\x1b[31mName\x00"
	parsed, err := Parse(encode(t, c))
	if err != nil {
		t.Fatal(err)
	}
	name := parsed.Sites[0].Name
	if strings.ContainsAny(name, "\x1b\x00") {
		t.Fatalf("control characters survived: %q", name)
	}
	if !strings.Contains(name, "Evil") {
		t.Fatalf("name mangled: %q", name)
	}
}

// TestSearchIncludesEveryClassification pins the P25.1 default: the catalog is
// a complete directory, so an unfiltered search no longer hides adult sites.
func TestSearchIncludesEveryClassification(t *testing.T) {
	c, err := Parse(encode(t, fixture()))
	if err != nil {
		t.Fatal(err)
	}
	got := c.Search(Filter{})
	if len(got) != 3 {
		t.Fatalf("unfiltered search returned %d sites, want 3", len(got))
	}
	for _, s := range got {
		if s.ContentRating == "" || s.AccessStatus == "" || s.AgeGate == "" {
			t.Fatalf("site %s was not classified: %+v", s.ID, s)
		}
	}

	if got := c.Search(Filter{ContentRatings: []string{"adult"}}); len(got) != 1 || got[0].ID != "w00003" {
		t.Fatalf("adult filter: %+v", got)
	}
	if got := c.Search(Filter{ContentRatings: []string{"GENERAL"}}); len(got) != 2 {
		t.Fatalf("general filter: got %d sites, want 2", len(got))
	}
	if got := c.Search(Filter{ContentRatings: []string{"all"}}); len(got) != 3 {
		t.Fatalf("all filter: got %d sites, want 3", len(got))
	}
	// The pre-classification switch is inert rather than harmful.
	if got := c.Search(Filter{IncludeNSFW: true}); len(got) != 3 {
		t.Fatalf("IncludeNSFW search: got %d sites, want 3", len(got))
	}
}

func TestClassifyDerivesFromUpstreamLabel(t *testing.T) {
	c, err := Parse(encode(t, fixture()))
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]Site{}
	for _, s := range c.Sites {
		byID[s.ID] = s
	}
	if s := byID["w00001"]; s.ContentRating != ContentGeneral || s.AccessStatus != AccessPublic {
		t.Fatalf("general/ok site = %+v", s)
	}
	if s := byID["w00002"]; s.AccessStatus != AccessCaptcha {
		t.Fatalf("captcha site access = %q, want CAPTCHA", s.AccessStatus)
	}
	if s := byID["w00003"]; s.ContentRating != ContentAdult || s.AccessStatus != AccessPublic {
		t.Fatalf("adult/ok site = %+v", s)
	}
	if s := byID["w00003"]; s.AgeGate != AgeGateUnknown {
		t.Fatalf("age gate was invented: %q", s.AgeGate)
	}
}

// TestClassifyKeepsExplicitClassification covers a newer snapshot that decides
// the fields itself: the explicit value must survive even when it contradicts
// the upstream boolean, because the boolean is provenance, not authority.
func TestClassifyKeepsExplicitClassification(t *testing.T) {
	old := encode(t, fixture())
	raw := bytes.Replace(old,
		[]byte(`"nsfw":true`),
		[]byte(`"nsfw":true,"content_rating":"TEEN","age_gate":"SELF_ATTEST","access_status":"PAYWALL"`), 1)
	if bytes.Equal(raw, old) {
		t.Fatal("fixture did not contain the expected nsfw field")
	}
	c, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	var adult Site
	for _, s := range c.Sites {
		if s.ID == "w00003" {
			adult = s
		}
	}
	if adult.ContentRating != ContentTeen || adult.AgeGate != AgeGateSelfAttest || adult.AccessStatus != AccessPaywall {
		t.Fatalf("explicit classification was overwritten: %+v", adult)
	}
	if !adult.NSFW {
		t.Fatal("upstream label was rewritten")
	}
}

// TestOldSnapshotWithoutClassificationStillLoads proves backward
// compatibility: the encoded payload of the old schema has no classification
// keys at all, and it must still decode and be classified on load.
func TestOldSnapshotWithoutClassificationStillLoads(t *testing.T) {
	raw := encode(t, fixture())
	if bytes.Contains(raw, []byte("content_rating")) {
		t.Fatal("fixture unexpectedly carries classification keys")
	}
	c, err := Parse(raw)
	if err != nil {
		t.Fatalf("old snapshot rejected: %v", err)
	}
	if len(c.Sites) != 3 {
		t.Fatalf("sites = %d", len(c.Sites))
	}
	if c.Stats().ByContent[ContentAdult] != 1 {
		t.Fatalf("adult count = %d, want 1", c.Stats().ByContent[ContentAdult])
	}
}

func TestSearchFilters(t *testing.T) {
	c, _ := Parse(encode(t, fixture()))
	if got := c.Search(Filter{Language: "zh"}); len(got) != 1 || got[0].ID != "w00002" {
		t.Fatalf("language filter: %+v", got)
	}
	if got := c.Search(Filter{Ecosystem: "venera"}); len(got) != 1 || got[0].ID != "w00002" {
		t.Fatalf("ecosystem filter: %+v", got)
	}
	if got := c.Search(Filter{Status: "captcha"}); len(got) != 1 || got[0].ID != "w00002" {
		t.Fatalf("status filter: %+v", got)
	}
	if got := c.Search(Filter{Query: "漫画"}); len(got) != 1 || got[0].ID != "w00002" {
		t.Fatalf("text filter: %+v", got)
	}
}

func TestByDomain(t *testing.T) {
	c, _ := Parse(encode(t, fixture()))
	for _, input := range []string{"alpha.example", "https://www.Alpha.example/path?q=1", "WWW.ALPHA.EXAMPLE"} {
		got := c.ByDomain(input)
		if len(got) != 1 || got[0].ID != "w00001" {
			t.Fatalf("ByDomain(%q): %+v", input, got)
		}
	}
	if got := c.ByDomain("none.example"); len(got) != 0 {
		t.Fatalf("unexpected match: %+v", got)
	}
}

func TestEmbeddedCatalogLoads(t *testing.T) {
	c, err := Embedded()
	if err != nil {
		t.Fatalf("embedded: %v", err)
	}
	if c.SchemaVersion != SchemaVersion {
		t.Fatalf("schema: %d", c.SchemaVersion)
	}
	if len(c.Sites) < 1000 || len(c.Rules) < 1000 {
		t.Fatalf("suspiciously small embedded catalog: %d sites, %d rules", len(c.Sites), len(c.Rules))
	}
	st := c.Stats()
	if st.ByStatus["ok"] == 0 {
		t.Fatalf("no ok sites in embedded catalog")
	}
}
