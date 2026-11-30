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

func TestSearchDefaultsToSFW(t *testing.T) {
	c, err := Parse(encode(t, fixture()))
	if err != nil {
		t.Fatal(err)
	}
	got := c.Search(Filter{Query: ""})
	if len(got) != 2 {
		t.Fatalf("expected 2 SFW sites, got %d", len(got))
	}
	for _, s := range got {
		if s.NSFW {
			t.Fatalf("NSFW site leaked: %s", s.ID)
		}
	}
	got = c.Search(Filter{IncludeNSFW: true})
	if len(got) != 3 {
		t.Fatalf("expected 3 sites with NSFW, got %d", len(got))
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
