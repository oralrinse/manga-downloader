package grabber

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestVortexscansChaptersRequestCarriesPostID pins the postId query value used
// for the chapters endpoint. Both implementation and QA stubs used to route on
// the path alone, so a wrong postId (or a hardcoded one) could not be detected
// by the suite (review finding F2).
func TestVortexscansChaptersRequestCarriesPostID(t *testing.T) {
	var gotPostID, gotPostSlug string

	mux := http.NewServeMux()
	mux.HandleFunc("/api/post", func(w http.ResponseWriter, r *http.Request) {
		gotPostSlug = r.URL.Query().Get("postSlug")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"post":{"id":732,"slug":"60-frames-ahead","postTitle":"60 Frames Ahead"},
			"firstChapter":{"number":1,"slug":"chapter-1"},
			"lastChapter":{"number":2,"slug":"chapter-2"},
			"totalChapterCount":2}`))
	})
	mux.HandleFunc("/api/chapters", func(w http.ResponseWriter, r *http.Request) {
		gotPostID = r.URL.Query().Get("postId")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"post":{"chapters":[
			{"id":11,"slug":"chapter-1","number":1,"title":"One"},
			{"id":12,"slug":"chapter-2","number":2,"title":"Two"}]}}`))
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	site := NewVortexscans(&Grabber{URL: srv.URL + "/series/60-frames-ahead", Settings: &Settings{}})
	if _, err := site.FetchTitle(); err != nil {
		t.Fatalf("FetchTitle() error: %v", err)
	}
	if _, errs := site.FetchChapters(); len(errs) > 0 {
		t.Fatalf("FetchChapters() errors: %v", errs)
	}

	if gotPostSlug != "60-frames-ahead" {
		t.Errorf("postSlug query = %q, want %q", gotPostSlug, "60-frames-ahead")
	}
	if gotPostID != "732" {
		t.Errorf("postId query = %q, want %q (the id returned by /api/post)", gotPostID, "732")
	}
}
