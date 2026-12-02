// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"net/url"
	"strings"
)

// Elftoon is a grabber for elftoon.net (the legacy elftoon.com domain now 301s
// here, path preserved). It runs the same server-rendered Next.js RSC comic
// platform as witchtoons.net and kaynscans.com, implemented in rsccomic.go:
// series live under /series/comic/{slug}, the chapter list ships inside the RSC
// flight payload, and the reader page embeds its complete, ordered page list as
// a "pages":[{imageUrl}] array.
//
// The DOM is not a source of truth here: a chapter only renders the first few
// <img alt="Page N"> tags (3 of 24 in the captured chapter), so a
// selector-driven grabber would silently pack a truncated archive. Reading the
// flight payload through rscComic gives the full list without any new parsing
// primitive.
type Elftoon struct {
	rscComic
}

func NewElftoon(g *Grabber) *Elftoon {
	return &Elftoon{rscComic{Grabber: g}}
}

// Test returns true for elftoon.net and its legacy elftoon.com domain,
// rewriting legacy URLs to the live domain first. This mutates the shared
// *Grabber other candidates in IdentifySite() also hold a pointer to — harmless
// only because IdentifySite() stops testing at the first match.
func (e *Elftoon) Test() (bool, error) {
	uri, err := url.Parse(e.URL)
	if err != nil {
		return false, nil
	}

	host := strings.ToLower(strings.TrimPrefix(uri.Hostname(), "www."))
	if host != "elftoon.net" && host != "elftoon.com" {
		return false, nil
	}

	if host == "elftoon.com" {
		uri.Scheme = "https"
		uri.Host = "elftoon.net"
		e.URL = uri.String()
	}

	return true, nil
}
