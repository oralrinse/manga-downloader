package grabber

import "testing"

// mangapark1.com, mangapark.page and mangapark.to serve the same reader app.
// mangapark.tv does not: it is a separate Cloudflare zone running WordPress +
// Madara, so the adapter must leave it to generic page parsing. Claiming it made
// the CLI wait five minutes for a #chapter-list that is never rendered.
func TestMangaparkRecognisesItsOwnDomains(t *testing.T) {
	t.Parallel()

	for _, rawURL := range []string{
		"https://mangapark1.com/manga/some-title",
		"https://www.mangapark1.com/manga/some-title",
		"https://mangapark.page/series/some-title",
		"https://mangapark.to/manga/some-title",
	} {
		m := NewMangapark(&Grabber{URL: rawURL})

		ok, err := m.Test()
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", rawURL, err)
		}
		if !ok {
			t.Errorf("%s: adapter did not claim a real mangapark host", rawURL)
		}
	}
}

func TestMangaparkLeavesMangaparkTVToGenericParsing(t *testing.T) {
	t.Parallel()

	for _, rawURL := range []string{
		"https://mangapark.tv/manga/i-became-a-mage-in-a-medieval-fantasy-world",
		"https://www.mangapark.tv/manhwa/some-title/",
	} {
		m := NewMangapark(&Grabber{URL: rawURL})

		ok, err := m.Test()
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", rawURL, err)
		}
		if ok {
			t.Errorf("%s: adapter claimed mangapark.tv, which runs a different platform", rawURL)
		}
	}
}

func TestMangaparkRejectsLookalikeHosts(t *testing.T) {
	t.Parallel()

	for _, rawURL := range []string{
		"https://mangapark1.com.evil.test/manga/some-title",
		"https://notmangapark1.com/manga/some-title",
		"https://mangapark.tv.evil.test/manga/some-title",
		"https://example.com/manga/some-title",
	} {
		m := NewMangapark(&Grabber{URL: rawURL})

		ok, err := m.Test()
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", rawURL, err)
		}
		if ok {
			t.Errorf("%s: adapter claimed a host it does not own", rawURL)
		}
	}
}

func TestMangaparkRegistryListsOnlyItsOwnDomains(t *testing.T) {
	t.Parallel()

	for _, entry := range Adapters() {
		if entry.ID != "mangapark" {
			continue
		}
		for _, domain := range entry.Domains {
			if domain == "mangapark.tv" {
				t.Fatalf("registry lists mangapark.tv, which the adapter no longer claims: %v", entry.Domains)
			}
		}
		if len(entry.Domains) != 3 {
			t.Fatalf("registry entry for mangapark should list three domains, got %v", entry.Domains)
		}
		return
	}

	t.Fatal("no mangapark entry in the registry")
}
