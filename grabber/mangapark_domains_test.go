package grabber

import "testing"

// mangapark1.com's front page started advertising mangapark.tv as its new home
// in Dec 2026, and asurascans.us now redirects there too. The adapter has to
// keep claiming the domain or the CLI answers "Site not recognised".
func TestMangaparkRecognisesEveryDomain(t *testing.T) {
	t.Parallel()

	for _, rawURL := range []string{
		"https://mangapark.tv/manga/i-became-a-mage-in-a-medieval-fantasy-world",
		"https://www.mangapark.tv/manga/some-title",
		"https://mangapark1.com/manga/some-title",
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

func TestMangaparkRejectsLookalikeHosts(t *testing.T) {
	t.Parallel()

	for _, rawURL := range []string{
		"https://mangapark.tv.evil.test/manga/some-title",
		"https://notmangapark.tv/manga/some-title",
		"https://mangapark1.com.evil.test/manga/some-title",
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

func TestMangaparkRegistryListsTheNewDomain(t *testing.T) {
	t.Parallel()

	for _, entry := range Adapters() {
		if entry.ID != "mangapark" {
			continue
		}
		for _, domain := range entry.Domains {
			if domain == "mangapark.tv" {
				return
			}
		}
		t.Fatalf("registry entry for mangapark does not list mangapark.tv: %v", entry.Domains)
	}

	t.Fatal("no mangapark entry in the registry")
}
