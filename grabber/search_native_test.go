// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func withZaimanhuaServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(handler)
	oldSearch, oldSeries := zaimanhuaSearchBase, zaimanhuaSeriesBase
	zaimanhuaSearchBase = srv.URL + "/api/v1/comic2/search"
	zaimanhuaSeriesBase = srv.URL + "/details"
	t.Cleanup(func() {
		zaimanhuaSearchBase, zaimanhuaSeriesBase = oldSearch, oldSeries
		srv.Close()
	})
	return srv
}

func TestSearchZaimanhuaParsesResults(t *testing.T) {
	var gotQuery string
	withZaimanhuaServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"errno":0,"errmsg":"","data":{"comicList":[
			{"id":73103,"name":"萤火","cover":"https://img.example/1.jpg","authors":"人离影依","last_update_chapter_name":"第03话"},
			{"id":69849,"name":"九喇嘛子与鸣人的日常生活（火影同人）","cover":"https://img.example/2.jpg","authors":"casyes"},
			{"id":0,"name":"broken"},
			{"id":73103,"name":"duplicate"}
		],"totalNum":4}}`))
	})
	results, err := searchZaimanhua("火影 忍者", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("results = %d, want 2: %+v", len(results), results)
	}
	if results[0].URL != zaimanhuaSeriesBase+"/73103" {
		t.Fatalf("url = %q", results[0].URL)
	}
	if results[0].Language != "zh" || results[0].Family != "native" || results[0].Site == "" {
		t.Fatalf("metadata = %+v", results[0])
	}
	if results[0].Authors != "人离影依" || results[0].Cover == "" {
		t.Fatalf("cover/authors not parsed: %+v", results[0])
	}
	if !strings.Contains(gotQuery, "keyword=%E7%81%AB%E5%BD%B1+%E5%BF%8D%E8%80%85") {
		t.Fatalf("query not URL-encoded: %q", gotQuery)
	}
	if !strings.Contains(gotQuery, "page=1") || !strings.Contains(gotQuery, "size=20") {
		t.Fatalf("query missing paging: %q", gotQuery)
	}
}

func TestSearchZaimanhuaEmptyAndErrors(t *testing.T) {
	withZaimanhuaServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "2" {
			w.Write([]byte(`{"errno":0,"data":{"comicList":null,"totalNum":0}}`))
			return
		}
		w.Write([]byte(`{"errno":1,"errmsg":"bad request"}`))
	})
	if results, err := searchZaimanhua("nothing", 2); err != nil || len(results) != 0 {
		t.Fatalf("empty result = %v, %v", results, err)
	}
	if _, err := searchZaimanhua("anything", 1); err == nil {
		t.Fatal("errno != 0 was accepted")
	}
	if _, err := searchZaimanhua("", 1); err == nil {
		t.Fatal("empty query accepted")
	}
	if _, err := searchZaimanhua("x", 0); err == nil {
		t.Fatal("page 0 accepted")
	}
	if _, err := searchZaimanhua("x", 101); err == nil {
		t.Fatal("page 101 accepted")
	}
}

func TestSearchZaimanhuaInvalidJSONAndHTTPError(t *testing.T) {
	withZaimanhuaServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("keyword") == "500" {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		w.Write([]byte(`not json`))
	})
	if _, err := searchZaimanhua("x", 1); err == nil || !strings.Contains(err.Error(), "invalid JSON") {
		t.Fatalf("err = %v, want invalid JSON", err)
	}
	if _, err := searchZaimanhua("500", 1); err == nil {
		t.Fatal("HTTP 500 was accepted")
	}
}

func TestNativeSearchersExposeZaimanhua(t *testing.T) {
	found := false
	for _, s := range NativeSearchers() {
		if s.ID != "zaimanhua" {
			continue
		}
		found = true
		if s.Name == "" || len(s.Languages) == 0 || s.SearchFunc == nil {
			t.Fatalf("incomplete searcher: %+v", s)
		}
	}
	if !found {
		t.Fatal("zaimanhua searcher missing")
	}
}
