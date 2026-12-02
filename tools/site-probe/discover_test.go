package main

import "testing"

// The shapes below are the ones the P24 frontier triage found discovery missing
// on real sites, next to the shapes it already had. A discovery regex that is too
// narrow silently drops sites; one that is too wide only costs probe requests, so
// each new shape is recorded together with the site that motivated it.
func TestDetailPathReShapes(t *testing.T) {
	cases := []struct {
		path string
		want bool
		why  string
	}{
		{"/manga/solo-leveling/", true, "the four families"},
		{"/comic/batman-bad-seeds-2026/", true, "madara behind /comic/"},
		{"/manhua/2/", true, "chinese themes"},
		{"/series/one-piece/", true, "mangathemesia"},
		{"/webtoon/im-the-only-man-in-this-clan/", true, "manhwaus.net"},
		{"/title/2369", true, "inkwelt.xyz (inkrush.site redirect target)"},
		{"/title-detail/1234/bastard", true, "baetoon"},
		{"/obra/1234/", true, "portuguese themes"},
		{"/detail/998877/", true, "many themes"},
		{"/read/ballerino/", true, "yaoiscan.me"},
		{"/work/9999", true, "discovery missed this shape entirely"},
		{"/komik/one-piece", true, "indonesian themes"},
		{"/seri/one-piece", true, "turkish themes"},
		{"/truyen-tranh/one-piece", true, "vietnamese themes"},
		{"/creations/1234", true, "creative platforms"},
		{"/index.php/manga/solo-leveling/", true, "catalogue behind index.php"},
		{"/en/manga/solo-leveling/", true, "language prefix"},
		{"/en/comic/1234/", true, "language prefix with id only"},
		// chapter readers, catalogues and unrelated pages must stay out
		{"/manga/solo-leveling/chapter-12/", true, "chapter of a known shape still derives the series"},
		{"/", false, "home"},
		{"/manga/", false, "catalogue"},
		{"/comics/", false, "catalogue"},
		{"/genres/action/", false, "genre index"},
		{"/search?q=one", false, "search"},
		{"/product/1234", false, "shop item"},
		{"/news/2026/one-piece-anime/", false, "news"},
	}
	for _, c := range cases {
		if got := detailPathRe.MatchString(c.path); got != c.want {
			t.Errorf("detailPathRe(%q) = %v, want %v (%s)", c.path, got, c.want, c.why)
		}
	}
}

func TestDetailPathReRejectsBareCatalogue(t *testing.T) {
	for _, path := range []string{"/manga", "/comic", "/series", "/book", "/products"} {
		m := detailPathRe.MatchString(path)
		if m {
			t.Errorf("detailPathRe(%q) = true, the catalogue itself is not a series page", path)
		}
	}
}
