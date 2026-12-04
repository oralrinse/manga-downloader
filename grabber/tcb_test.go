// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestTcbFetchDeclaredChapterPages(t *testing.T) {
	for _, failSecond := range []bool{false, true} {
		t.Run(fmt.Sprintf("failSecond=%t", failSecond), func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("/manga/series/", func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, `<body class="single-wp-manga"><script>window.getChaptersUrl = '/api/chapters?lang=en';</script></body>`)
			})
			mux.HandleFunc("/manga/series/ajax/chapters", http.NotFound)
			mux.HandleFunc("/api/chapters", func(w http.ResponseWriter, r *http.Request) {
				if r.Referer() != "http://"+r.Host+"/manga/series/" || r.URL.Query().Get("lang") != "en" {
					http.Error(w, "missing series Referer or language", http.StatusBadRequest)
					return
				}
				switch r.URL.Query().Get("page") {
				case "1":
					var rows []string
					for n := 11; n >= 2; n-- {
						rows = append(rows, fmt.Sprintf(`{"chapter_num":%d,"chapter_slug":"chapter-%d"}`, n, n))
					}
					fmt.Fprintf(w, `{"success":true,"data":{"current_page":1,"last_page":2,"total":11,"chapters":[%s]}}`, strings.Join(rows, ","))
				case "2":
					if failSecond {
						http.NotFound(w, r)
						return
					}
					fmt.Fprint(w, `{"success":true,"data":{"current_page":2,"last_page":2,"total":11,"chapters":[{"chapter_num":"1.0","chapter_name":"Opening","chapter_slug":"chapter-1"}]}}`)
				default:
					http.NotFound(w, r)
				}
			})
			srv := httptest.NewServer(mux)
			defer srv.Close()
			tcb := NewTcb(&Grabber{URL: srv.URL + "/manga/series/", Settings: &Settings{}})
			if ok, err := tcb.Test(); err != nil || !ok {
				t.Fatalf("Test() = %t, %v", ok, err)
			}
			chapters, errs := tcb.FetchChapters()
			if failSecond {
				if len(chapters) != 0 || len(errs) != 1 {
					t.Fatalf("partial list returned: %d chapters, %v", len(chapters), errs)
				}
				return
			}
			if len(chapters) != 11 || len(errs) != 0 {
				t.Fatalf("got %d chapters, %v", len(chapters), errs)
			}
			last := chapters[10].(*TcbChapter)
			if last.Number != 1 || last.Title != "Opening" || last.URL != srv.URL+"/manga/series/chapter-1/" {
				t.Fatalf("last chapter = %+v", last)
			}
		})
	}
}

// volumeGroupedChaptersHTML mimics the ajax/chapters response of a Madara
// theme that groups chapters under "Volume N" wrappers (e.g. gdscans.com),
// as opposed to a flat chapter list (e.g. lhtranslation.net).
const volumeGroupedChaptersHTML = `
<div class="page-content-listing single-page">
	<div class="listing-chapters_wrap cols-1 show-more">
		<ul class="main version-chap volumns">
			<li class="parent has-child active">
				<a href="javascript:void(0)" class="has-child">Volume 10</a>
				<ul class="sub-chap list-chap">
					<li>
						<ul class="sub-chap-list">
							<li class="wp-manga-chapter">
								<a href="https://gdscans.com/manga/example/volume-10/chapter-50/">Chapter 50</a>
							</li>
						</ul>
					</li>
				</ul>
			</li>
			<li class="parent has-child">
				<a href="javascript:void(0)" class="has-child">Volume 9</a>
				<ul class="sub-chap list-chap">
					<li>
						<ul class="sub-chap-list">
							<li class="wp-manga-chapter">
								<a href="https://gdscans.com/manga/example/volume-9/chapter-49/">Chapter 49</a>
							</li>
							<li class="wp-manga-chapter">
								<a href="https://gdscans.com/manga/example/volume-9/chapter-48/">Chapter 48</a>
							</li>
						</ul>
					</li>
				</ul>
			</li>
		</ul>
	</div>
</div>
`

func TestTcbFetchChaptersSkipsVolumeWrappers(t *testing.T) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(volumeGroupedChaptersHTML))
	if err != nil {
		t.Fatalf("failed to parse fixture: %s", err)
	}

	tcb := Tcb{
		Grabber: &Grabber{URL: "https://gdscans.com/manga/example/"},
		chaps:   doc.Find("li.wp-manga-chapter"),
	}

	chapters, errs := tcb.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	// A naive body.Find("li") would also match the two "Volume N" wrapper
	// <li> elements and their nested list-wrapper <li>, yielding bogus
	// duplicate/garbage entries. Scoped to .wp-manga-chapter we must get
	// exactly the 3 real chapters, none of them "Volume N".
	if len(chapters) != 3 {
		t.Fatalf("expected 3 chapters, got %d", len(chapters))
	}

	wantNumbers := map[float64]bool{50: false, 49: false, 48: false}
	for _, c := range chapters {
		if strings.Contains(c.GetTitle(), "Volume") {
			t.Fatalf("volume wrapper leaked into chapters list: %q", c.GetTitle())
		}
		if _, ok := wantNumbers[c.GetNumber()]; !ok {
			t.Fatalf("unexpected chapter number %v", c.GetNumber())
		}
		wantNumbers[c.GetNumber()] = true
	}
	for num, seen := range wantNumbers {
		if !seen {
			t.Fatalf("expected chapter number %v not found", num)
		}
	}
}

// TestTcbFallsBackToSeriesDOMWhenAjaxChaptersIsMissing covers the Madara
// installs whose admin-ajax chapter endpoint answers 404 (astramanga.org,
// 108read.com, ...) while the series page itself lists every chapter. Before
// the fallback those sites were claimed by no adapter at all and the run ended
// with "no chapters found" on a page that plainly shows them.
func TestTcbFallsBackToSeriesDOMWhenAjaxChaptersIsMissing(t *testing.T) {
	var ajaxHits, pageHits int
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/fallback/", func(w http.ResponseWriter, r *http.Request) {
		pageHits++
		_, _ = w.Write([]byte(`<html><body><h1>Fallback</h1>
<ul><li class="wp-manga-chapter"><a href="/manga/fallback/2/">Chapter 2</a></li>
<li class="wp-manga-chapter"><a href="/manga/fallback/1/">Chapter 1</a></li></ul>
</body></html>`))
	})
	mux.HandleFunc("/manga/fallback/ajax/chapters", func(w http.ResponseWriter, r *http.Request) {
		ajaxHits++
		http.NotFound(w, r)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	g := &Grabber{URL: srv.URL + "/manga/fallback/", Settings: &Settings{}}
	tcb := NewTcb(g)
	ok, err := tcb.Test()
	if err != nil {
		t.Fatalf("Test() error: %v", err)
	}
	if !ok {
		t.Fatal("Test() = false, want true via the series DOM fallback")
	}
	if ajaxHits != 1 || pageHits != 1 {
		t.Fatalf("ajax hits = %d, page hits = %d, want 1 and 1", ajaxHits, pageHits)
	}

	chapters, errs := tcb.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if len(chapters) != 2 {
		t.Fatalf("chapters = %d, want 2", len(chapters))
	}
	if chapters[0].GetNumber() != 2 || chapters[1].GetNumber() != 1 {
		t.Fatalf("chapter numbers = %v, %v", chapters[0].GetNumber(), chapters[1].GetNumber())
	}
	// Relative hrefs must be resolved against the series URL: the downloader
	// rejects scheme-less URLs outright, which used to break whole series.
	if want := srv.URL + "/manga/fallback/2/"; chapters[0].(*TcbChapter).URL != want {
		t.Fatalf("chapter url = %q, want %q", chapters[0].(*TcbChapter).URL, want)
	}
}

// TestTcbRejectsNonMadaraPageWithMangaPath pins the other side of the fallback:
// a /manga/x/ page that is not Madara must still be rejected, so the fallback
// cannot swallow unrelated sites.
func TestTcbRejectsNonMadaraPageWithMangaPath(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/notmadara/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><h1>Not Madara</h1><div class="chapters"><a href="/manga/notmadara/1/">ch 1</a></div></body></html>`))
	})
	mux.HandleFunc("/manga/notmadara/ajax/chapters", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	g := &Grabber{URL: srv.URL + "/manga/notmadara/", Settings: &Settings{}}
	ok, err := NewTcb(g).Test()
	if err != nil {
		t.Fatalf("Test() error: %v", err)
	}
	if ok {
		t.Fatal("Test() = true for a non-Madara page")
	}
}

func TestResolveTcbChapterURL(t *testing.T) {
	const base = "https://manga1st.online"
	tests := []struct {
		name string
		href string
		want string
	}{
		{"absolute", "https://manga1st.online/manga/x/chapter-243/", "https://manga1st.online/manga/x/chapter-243/"},
		{"root relative", "/manga/x/chapter-243/", "https://manga1st.online/manga/x/chapter-243/"},
		{"dot relative", "./chapter-243/", "https://manga1st.online/chapter-243/"},
		{"empty", "", ""},
		{"garbage base", "/a/", "/a/"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := base
			if tc.name == "garbage base" {
				b = ""
			}
			if got := resolveTcbChapterURL(b, tc.href); got != tc.want {
				t.Errorf("resolveTcbChapterURL(%q, %q) = %q, want %q", b, tc.href, got, tc.want)
			}
		})
	}
}

func TestTcbFetchChaptersResolvesRelativeHref(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/x/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<h1>Relative Manga</h1>
<li class="wp-manga-chapter"><a href="/manga/x/chapter-2/">Chapter 2</a></li>
<li class="wp-manga-chapter"><a href="/manga/x/chapter-1/">Chapter 1</a></li>`))
	})
	mux.HandleFunc("/manga/x/ajax/chapters", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	g := &Grabber{URL: srv.URL + "/manga/x/", Settings: &Settings{}}
	tcb := NewTcb(g)
	if ok, err := tcb.Test(); err != nil || !ok {
		t.Fatalf("Test() = %v, %v", ok, err)
	}
	chapters, errs := tcb.FetchChapters()
	if len(errs) != 0 {
		t.Fatalf("FetchChapters errs = %v", errs)
	}
	if len(chapters) != 2 {
		t.Fatalf("chapters = %d, want 2", len(chapters))
	}
	for _, c := range chapters {
		tc := c.(*TcbChapter)
		if !strings.HasPrefix(tc.URL, srv.URL+"/manga/x/") {
			t.Errorf("chapter URL %q was not resolved against the base", tc.URL)
		}
	}
}
