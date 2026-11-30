// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"os"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestBaozimhTwbzmgUnnumberedListing(t *testing.T) {
	// twbzmg.com/twmanga.com serve 19天 with every chapter under a bare title
	// (序章, 日常追逐, 意外。) and only three rows that happen to start with a
	// digit ("520特別篇", "520特別番外", "1000米考試"). Those three used to be
	// taken as the page's numbering scheme, so FetchChapters returned three
	// chapters numbered 520/520/1000 while the other 485 rows were dropped, and
	// every range request failed with "Only chapters 520 and up are listed for
	// this series".
	f, err := os.Open("testdata/twbzmg/series.html")
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer f.Close()
	doc, err := goquery.NewDocumentFromReader(f)
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}

	chapters := baozimhChaptersFromDoc(doc, "https://www.twbzmg.com")
	if len(chapters) != 488 {
		t.Fatalf("got %d chapters, want 488 (the fixture lists 488 unique chapter_slot values)", len(chapters))
	}

	sorted := chapters.SortByNumber()
	if got := sorted[0].GetTitle(); got != "序章" {
		t.Errorf("chapter 1 title = %q, want 序章 (slot 0)", got)
	}
	if got := sorted[len(sorted)-1].GetTitle(); got != "小短篇——犬系賀天（賀狗雞）上線" {
		t.Errorf("last chapter title = %q, want the slot-487 short", got)
	}
	for i, c := range sorted {
		if want := float64(i + 1); c.GetNumber() != want {
			t.Fatalf("sorted[%d].GetNumber() = %v, want %v (titles are not a numbering scheme)", i, c.GetNumber(), want)
		}
	}
	// the pun titles keep their text but must not keep their bogus numbers
	for _, c := range chapters {
		if strings.HasPrefix(c.GetTitle(), "520特別") && c.GetNumber() > 488 {
			t.Errorf("%q numbered %v, want its position (< 488)", c.GetTitle(), c.GetNumber())
		}
	}
}
