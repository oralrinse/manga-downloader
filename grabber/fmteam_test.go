package grabber

import "testing"

// The site links its comics as /manga/<slug>, but the adapter was written
// against the /comics/ alias. Both must identify, both must yield the slug, and
// lookalike hosts must not identify.
func TestFmteamRecognisesBothPaths(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://fmteam.fr/comics/kingdom", true},
		{"https://fmteam.fr/manga/kingdom", true},
		{"https://fmteam.fr/manga/one-punch-man", true},
		{"https://www.fmteam.fr/manga/kingdom", true},
		{"https://fmteam.fr.evil.test/manga/kingdom", false},
		{"https://notfmteam.fr/manga/kingdom", false},
		{"https://fmteam.fr/", false},
		{"https://example.com/manga/kingdom", false},
	}
	f := &Fmteam{Grabber: &Grabber{URL: ""}}
	for _, tc := range cases {
		f.URL = tc.url
		got, err := f.Test()
		if err != nil {
			t.Fatalf("%s: unexpected error %v", tc.url, err)
		}
		if got != tc.want {
			t.Errorf("%s: Test() = %v, want %v", tc.url, got, tc.want)
		}
	}
}

func TestFmteamSeriesSlugFromBothPaths(t *testing.T) {
	cases := map[string]string{
		"https://fmteam.fr/comics/kingdom":          "kingdom",
		"https://fmteam.fr/manga/kingdom":           "kingdom",
		"https://fmteam.fr/manga/one-punch-man?x=1": "one-punch-man",
	}
	for url, want := range cases {
		f := Fmteam{Grabber: &Grabber{URL: url}}
		got, err := f.seriesSlug()
		if err != nil {
			t.Fatalf("%s: %v", url, err)
		}
		if got != want {
			t.Errorf("%s: slug = %q, want %q", url, got, want)
		}
	}
	if _, err := (Fmteam{Grabber: &Grabber{URL: "https://fmteam.fr/"}}).seriesSlug(); err == nil {
		t.Error("expected an error for a URL without a series slug")
	}
}
