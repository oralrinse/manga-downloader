package grabber

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// madaraSeriesPage is the shape that made kaliscan.org look like it had no
// chapters: a real <h1>, and an empty #manga-chapters-holder that the theme
// fills from /ajax/chapters after load.
const madaraSeriesPage = `<!doctype html><html><body>
<h1 class="entry-title">Jinx</h1>
<div id="manga-chapters-holder" data-id="4824"></div>
</body></html>`

// madaraAjaxFragment is what the ajax endpoint returns: the same rows the
// server-rendered themes put straight into the page.
const madaraAjaxFragment = `<ul>
<li class="wp-manga-chapter"><a href="https://example.test/manga/jinx/chapter-88-5-uncensored/">Chapter 88.5</a></li>
<li class="wp-manga-chapter"><a href="https://example.test/manga/jinx/chapter-59-6-zinchan/">Chapter 59.6</a></li>
</ul>`

func madaraTestServer(t *testing.T, ajaxHits *int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/ajax/chapters") {
			atomic.AddInt32(ajaxHits, 1)
			if r.Method != http.MethodPost {
				t.Errorf("ajax chapters requested with %s, want POST", r.Method)
			}
			if r.Header.Get("X-Requested-With") != "XMLHttpRequest" {
				t.Errorf("ajax chapters sent X-Requested-With %q", r.Header.Get("X-Requested-With"))
			}
			_, _ = w.Write([]byte(madaraAjaxFragment))
			return
		}
		_, _ = w.Write([]byte(madaraSeriesPage))
	}))
}

func TestPlainHTMLAcceptsMadaraHolderWithoutRows(t *testing.T) {
	var ajaxHits int32
	srv := madaraTestServer(t, &ajaxHits)
	defer srv.Close()

	g := &Grabber{URL: srv.URL + "/manga/jinx/", Settings: &Settings{}}
	p := NewPlainHTML(g)
	p.URL = srv.URL + "/manga/jinx/"

	ok, err := p.Test()
	if err != nil {
		t.Fatalf("Test: %v", err)
	}
	if !ok {
		t.Fatal("Test rejected a Madara page whose chapter list loads by ajax")
	}
	if got := atomic.LoadInt32(&ajaxHits); got != 0 {
		t.Fatalf("Test issued %d ajax requests, want 0 (identification stays one GET)", got)
	}
}

func TestPlainHTMLFetchesMadaraChaptersFromAjax(t *testing.T) {
	var ajaxHits int32
	srv := madaraTestServer(t, &ajaxHits)
	defer srv.Close()

	g := &Grabber{URL: srv.URL + "/manga/jinx/", Settings: &Settings{}}
	p := NewPlainHTML(g)
	p.URL = srv.URL + "/manga/jinx/"
	if ok, err := p.Test(); err != nil || !ok {
		t.Fatalf("Test = %v, %v", ok, err)
	}

	chapters, errs := p.FetchChapters()
	if len(errs) != 0 {
		t.Fatalf("FetchChapters errors: %v", errs)
	}
	if len(chapters) != 2 {
		t.Fatalf("chapters = %d, want 2", len(chapters))
	}
	first := chapters[0].(*PlainHTMLChapter)
	second := chapters[1].(*PlainHTMLChapter)
	if first.Number != 88.5 || first.URL != "https://example.test/manga/jinx/chapter-88-5-uncensored/" {
		t.Fatalf("first chapter = %+v", first)
	}
	if second.Number != 59.6 {
		t.Fatalf("second chapter number = %v, want 59.6", second.Number)
	}
	if got := atomic.LoadInt32(&ajaxHits); got != 1 {
		t.Fatalf("ajax hits = %d, want 1", got)
	}
}

// A server-rendered Madara page must not trigger the fallback request at all.
func TestPlainHTMLSkipsAjaxWhenRowsArePresent(t *testing.T) {
	var ajaxHits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/ajax/chapters") {
			atomic.AddInt32(&ajaxHits, 1)
			_, _ = w.Write([]byte(madaraAjaxFragment))
			return
		}
		_, _ = w.Write([]byte(`<!doctype html><html><body><h1>Jinx</h1><ul>` +
			`<li class="wp-manga-chapter"><a href="https://example.test/manga/jinx/chapter-1/">Chapter 1</a></li>` +
			`</ul></body></html>`))
	}))
	defer srv.Close()

	g := &Grabber{URL: srv.URL + "/manga/jinx/", Settings: &Settings{}}
	p := NewPlainHTML(g)
	p.URL = srv.URL + "/manga/jinx/"
	if ok, err := p.Test(); err != nil || !ok {
		t.Fatalf("Test = %v, %v", ok, err)
	}
	chapters, errs := p.FetchChapters()
	if len(errs) != 0 || len(chapters) != 1 {
		t.Fatalf("chapters = %d (errs %v), want 1", len(chapters), errs)
	}
	if got := atomic.LoadInt32(&ajaxHits); got != 0 {
		t.Fatalf("ajax hits = %d, want 0", got)
	}
}

// madaraAjaxStatusServer serves the holder page plus an ajax endpoint with a
// chosen status. Used to pin the difference between "no chapters" and "the
// request was refused".
func madaraAjaxStatusServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/ajax/chapters") {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
			return
		}
		_, _ = w.Write([]byte(madaraSeriesPage))
	}))
}

func madaraHolderAdapter(t *testing.T, srv *httptest.Server) *PlainHTML {
	t.Helper()
	g := &Grabber{URL: srv.URL + "/manga/jinx/", Settings: &Settings{}}
	p := NewPlainHTML(g)
	p.URL = srv.URL + "/manga/jinx/"
	if ok, err := p.Test(); err != nil || !ok {
		t.Fatalf("Test = %v, %v", ok, err)
	}
	return p
}

// An empty but successful answer means the series really has no chapters; that
// must stay a silent "nothing to do", not an error.
func TestPlainHTMLMadaraEmptyAjaxIsNotAnError(t *testing.T) {
	srv := madaraAjaxStatusServer(t, http.StatusOK, `<ul></ul>`)
	defer srv.Close()

	chapters, errs := madaraHolderAdapter(t, srv).FetchChapters()
	if len(chapters) != 0 {
		t.Fatalf("chapters = %d, want 0", len(chapters))
	}
	if len(errs) != 0 {
		t.Fatalf("empty ajax answer produced errors: %v", errs)
	}
}

// A refused request must be reported as such, naming the status and endpoint,
// instead of being flattened into "no chapters found".
func TestPlainHTMLMadaraAjaxRefusalIsReported(t *testing.T) {
	srv := madaraAjaxStatusServer(t, http.StatusForbidden, `<html>forbidden</html>`)
	defer srv.Close()

	chapters, errs := madaraHolderAdapter(t, srv).FetchChapters()
	if len(chapters) != 0 {
		t.Fatalf("chapters = %d, want 0", len(chapters))
	}
	if len(errs) == 0 {
		t.Fatal("a 403 from the ajax endpoint was reported as an empty chapter list")
	}
	msg := errs[0].Error()
	for _, want := range []string{"403", "/ajax/chapters"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("error %q does not mention %q", msg, want)
		}
	}
}
