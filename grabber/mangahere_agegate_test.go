// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"os"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

// TestMangahereAgeGatedFixture pins the age-consent interstitial. The saved page
// is the real response www.mangahere.cc gives without the isAdult consent cookie
// (16,350 bytes, #checkAdult notice, zero chapter rows). Before this check the
// adapter reported "no chapters found", which reads like a site problem rather
// than a missing consent flag.
func TestMangahereAgeGatedFixture(t *testing.T) {
	body, err := os.ReadFile("testdata/mangahere/age-gated.html")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}

	if doc.Find(".detail-main-list li a").Length() != 0 {
		t.Fatalf("fixture unexpectedly contains chapter rows; it is not the gated page")
	}
	if err := mangahereAgeGated(doc); err == nil {
		t.Fatal("mangahereAgeGated() = nil on the gated page, want an explicit age-consent error")
	} else if !strings.Contains(err.Error(), "age-consent") {
		t.Errorf("error %q does not name the age-consent notice", err)
	}
}

// TestMangahereAgeGatedAcceptsSeriesPage makes sure the guard does not fire on a
// normal series page that happens to carry the notice markup alongside real rows.
func TestMangahereAgeGatedAcceptsSeriesPage(t *testing.T) {
	body := `<html><body>
<div id="checkAdult"><a href="#">I am 18 or older</a></div>
<ul class="detail-main-list"><li><a href="/manga/x/c1/1.html"><p class="title3">Chapter 1</p></a></li></ul>
</body></html>`
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := mangahereAgeGated(doc); err != nil {
		t.Errorf("mangahereAgeGated() = %v on a page with chapter rows, want nil", err)
	}
}
