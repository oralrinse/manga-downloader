// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import "github.com/elboletaire/manga-downloader/profile"

// Adapter describes one site adapter registered for identification.
//
// The slice below is the single source of truth for IdentifySite order. That
// order is behaviour: precisely-tested domain/URL adapters run before the
// generic PlainHTML matcher, and PlainHTMLBrowser runs first because it is the
// only adapter that can render challenge pages. Do not sort or reorder entries
// without updating the golden test and the P00 baseline list.
type Adapter struct {
	// ID is stable, kebab-case, and used by `manga-downloader sites`.
	ID string
	// Name is a human-readable label (English, matching the project UI).
	Name string
	// Ecosystem is "native" for adapters implemented in this repository.
	Ecosystem string
	// Mode is one of "http", "browser", "generic" or "api".
	Mode string
	// Domains are display metadata only. Identification still runs Test();
	// an empty list means the adapter is domain-agnostic or resolves its
	// domain at runtime.
	Domains []string
	// New builds the adapter for the current invocation.
	New func(*Grabber) Site
}

var adapters = []Adapter{
	{ID: "plain-html-browser", Name: "PlainHTML (browser selectors)", Ecosystem: "native", Mode: "browser",
		Domains: []string{"toongod.org", "dragontea.ink", "manhuaus.com", "toonily.com", "setsuscans.com",
			"kappabeast.com", "sushiscan.net", "mangahub.com", "manhuatop.com"},
		New: func(g *Grabber) Site { return NewPlainHTMLBrowser(g) }},
	{ID: "baozimh", Name: "Baozimh", Ecosystem: "native", Mode: "http",
		Domains: []string{"baozimh.com", "twmanga.com", "cn.bzmgcn.com", "twbzmg.com",
			"cn.twbzmg.com", "cn.bzmanga.com", "cn.webmota.com", "cn.dinnerku.com",
			"cn.kukuc.co", "cn.czmanga.com"},
		New: func(g *Grabber) Site { return NewBaozimh(g) }},
	{ID: "renrensm", Name: "Renrensm", Ecosystem: "native", Mode: "http",
		Domains: []string{"renrensm.org", "renrensm.com"},
		New:     func(g *Grabber) Site { return NewRenrensm(g) }},
	{ID: "mycomic", Name: "MyComic", Ecosystem: "native", Mode: "http",
		Domains: []string{"mycomic.com"},
		New:     func(g *Grabber) Site { return NewMycomic(g) }},
	{ID: "zaimanhua", Name: "Zaimanhua", Ecosystem: "native", Mode: "api",
		Domains: []string{"zaimanhua.com", "manhua.zaimanhua.com"},
		New:     func(g *Grabber) Site { return NewZaimanhua(g) }},
	{ID: "jjmhw", Name: "Jjmhw", Ecosystem: "native", Mode: "http",
		Domains: []string{"jjmhw.cc", "jjmhw2.top", "mxshm.top"},
		New:     func(g *Grabber) Site { return NewJjmhw(g) }},
	{ID: "manwa", Name: "MANWA", Ecosystem: "native", Mode: "api",
		Domains: []string{"manwauu.cc", "manwali.cc", "mwuu.cc", "manwari.cc", "manwadz.cc"},
		New:     func(g *Grabber) Site { return NewManwa(g) }},
	// webtoonoku.org is a static catalogue: the series page lists every chapter
	// as a plain anchor, so it needs less than the generic Madara matcher.
	{ID: "webtoonoku", Name: "OkuToon", Ecosystem: "native", Mode: "http",
		Domains: []string{"webtoonoku.org"},
		New:     func(g *Grabber) Site { return NewWebtoonoku(g) }},
	// tonarinoyj.jp has no series page: the catalogue is a prev-chain over
	// static episode JSON documents, seeded from an RSS feed.
	{ID: "tonarinoyj", Name: "Tonarinoyj", Ecosystem: "native", Mode: "http",
		Domains: []string{"tonarinoyj.jp"},
		New:     func(g *Grabber) Site { return NewTonarinoyj(g) }},
	// readfairytail.com and its three sibling hosts serve the same WordPress
	// network: one series page, server-rendered chapter anchors, Referer-gated CDN.
	{ID: "readfairy", Name: "Read Fairy Tail network", Ecosystem: "native", Mode: "http",
		Domains: []string{"readfairytail.com", "read7deadlysins.com", "readjujutsukaisen.com", "readkingdom.com"},
		New:     func(g *Grabber) Site { return NewReadFairy(g) }},
	{ID: "weebcentral", Name: "WeebCentral", Ecosystem: "native", Mode: "http",
		Domains: []string{"weebcentral.com"},
		New:     func(g *Grabber) Site { return NewWeebCentral(g) }},
	{ID: "leercapitulo", Name: "LeerCapitulo", Ecosystem: "native", Mode: "browser",
		Domains: []string{"leercapitulo.co"},
		New:     func(g *Grabber) Site { return NewLeerCapitulo(g) }},
	{ID: "mangak", Name: "Mangak", Ecosystem: "native", Mode: "http",
		Domains: []string{"mangak.io"},
		New:     func(g *Grabber) Site { return NewMangak(g) }},
	{ID: "manganelo", Name: "Manganelo", Ecosystem: "native", Mode: "http",
		Domains: []string{"manganelo.com", "mangakakalot.com", "natomanga.com", "mangabats.com"},
		New:     func(g *Grabber) Site { return NewManganelo(g) }},
	{ID: "mgeko", Name: "Mgeko", Ecosystem: "native", Mode: "http",
		Domains: []string{"mgeko.cc"},
		New:     func(g *Grabber) Site { return NewMgeko(g) }},
	{ID: "mangapark", Name: "MangaPark", Ecosystem: "native", Mode: "http",
		Domains: []string{"mangapark.page", "mangapark.to", "mangapark1.com"},
		New:     func(g *Grabber) Site { return NewMangapark(g) }},
	{ID: "guya", Name: "Guya", Ecosystem: "native", Mode: "http",
		Domains: []string{"guya.moe", "guya.cubari.moe", "danke.moe"},
		New:     func(g *Grabber) Site { return NewGuya(g) }},
	{ID: "atsumaru", Name: "Atsumaru", Ecosystem: "native", Mode: "api",
		Domains: []string{"atsu.moe"},
		New:     func(g *Grabber) Site { return NewAtsumaru(g) }},
	{ID: "vortexscans", Name: "VortexScans", Ecosystem: "native", Mode: "http",
		Domains: []string{"vortexscans.org"},
		New:     func(g *Grabber) Site { return NewVortexscans(g) }},
	{ID: "bigsolo", Name: "BigSolo", Ecosystem: "native", Mode: "http",
		Domains: []string{"bigsolo.org"},
		New:     func(g *Grabber) Site { return NewBigsolo(g) }},
	{ID: "drakecomic", Name: "DrakeComic", Ecosystem: "native", Mode: "http",
		Domains: []string{"drakecomic.net"},
		New:     func(g *Grabber) Site { return NewDrakecomic(g) }},
	{ID: "fmteam", Name: "FMTeam", Ecosystem: "native", Mode: "http",
		Domains: []string{"fmteam.fr"},
		New:     func(g *Grabber) Site { return NewFmteam(g) }},
	{ID: "genztoon", Name: "GenzToon", Ecosystem: "native", Mode: "http",
		Domains: []string{"genzupdates.com", "genztoons.org"},
		New:     func(g *Grabber) Site { return NewGenzToon(g) }},
	{ID: "hivetoons", Name: "HiveToons", Ecosystem: "native", Mode: "http",
		Domains: []string{"hivetoons.org"},
		New:     func(g *Grabber) Site { return NewHivetoons(g) }},
	{ID: "kaynscan", Name: "KaynScan", Ecosystem: "native", Mode: "http",
		Domains: []string{"kaynscan.org"},
		New:     func(g *Grabber) Site { return NewKaynscan(g) }},
	{ID: "elftoon", Name: "Elftoon", Ecosystem: "native", Mode: "http",
		Domains: []string{"elftoon.net", "elftoon.com"},
		New:     func(g *Grabber) Site { return NewElftoon(g) }},
	{ID: "readcomics", Name: "ReadComicsOnline", Ecosystem: "native", Mode: "http",
		Domains: []string{"readcomicsonline.lol"},
		New:     func(g *Grabber) Site { return NewReadcomics(g) }},
	{ID: "hijala", Name: "Hijala", Ecosystem: "native", Mode: "api",
		Domains: []string{"en-hijala.com"},
		New:     func(g *Grabber) Site { return NewHijala(g) }},
	{ID: "mangaball", Name: "MangaBall", Ecosystem: "native", Mode: "api",
		Domains: []string{"mangaball.net", "mangaball.com"},
		New:     func(g *Grabber) Site { return NewMangaball(g) }},
	{ID: "mangataro", Name: "MangaTaro", Ecosystem: "native", Mode: "http",
		Domains: []string{"mangataro.org"},
		New:     func(g *Grabber) Site { return NewMangataro(g) }},
	{ID: "mangitto", Name: "Mangitto", Ecosystem: "native", Mode: "http",
		Domains: []string{"mangtto.com", "mangitto.com"},
		New:     func(g *Grabber) Site { return NewMangitto(g) }},
	{ID: "mangalib", Name: "Mangalib", Ecosystem: "native", Mode: "api",
		Domains: []string{"mangalib.me"},
		New:     func(g *Grabber) Site { return NewMangalib(g) }},
	{ID: "mangadenizi", Name: "MangaDenizi", Ecosystem: "native", Mode: "http",
		Domains: []string{"mangadenizi.net"},
		New:     func(g *Grabber) Site { return NewMangadenizi(g) }},
	{ID: "roliascan", Name: "RoliaScan", Ecosystem: "native", Mode: "http",
		Domains: []string{"roliascan.com"},
		New:     func(g *Grabber) Site { return NewRoliascan(g) }},
	{ID: "sacachispa", Name: "Sacachispa", Ecosystem: "native", Mode: "http",
		Domains: []string{"sacachispa.site"},
		New:     func(g *Grabber) Site { return NewSacachispa(g) }},
	{ID: "teamshadowi", Name: "Team Shadowi", Ecosystem: "native", Mode: "http",
		Domains: []string{"team-shadowi.com"},
		New:     func(g *Grabber) Site { return NewTeamshadowi(g) }},
	{ID: "taiyo", Name: "Taiyo", Ecosystem: "native", Mode: "http",
		Domains: []string{"taiyo.moe"},
		New:     func(g *Grabber) Site { return NewTaiyo(g) }},
	{ID: "stonescape", Name: "StoneScape", Ecosystem: "native", Mode: "http",
		Domains: []string{"stonescape.xyz"},
		New:     func(g *Grabber) Site { return NewStonescape(g) }},
	{ID: "utoon", Name: "Utoon", Ecosystem: "native", Mode: "http",
		Domains: []string{"utoon.us"},
		New:     func(g *Grabber) Site { return NewUtoon(g) }},
	{ID: "comix", Name: "Comix", Ecosystem: "native", Mode: "browser",
		Domains: []string{"comix.to"},
		New:     func(g *Grabber) Site { return NewComix(g) }},
	{ID: "mkissa", Name: "Mkissa", Ecosystem: "native", Mode: "browser",
		Domains: []string{"mkissa.to"},
		New:     func(g *Grabber) Site { return NewMkissa(g) }},
	{ID: "witchtoons", Name: "WitchToons", Ecosystem: "native", Mode: "http",
		Domains: []string{"witchscans.com"},
		New:     func(g *Grabber) Site { return NewWitchtoons(g) }},
	{ID: "mangahere", Name: "MangaHere", Ecosystem: "native", Mode: "http",
		Domains: []string{"mangahere.cc"},
		New:     func(g *Grabber) Site { return NewMangahere(g) }},
	{ID: "omegascans", Name: "Omega Scans", Ecosystem: "native", Mode: "http",
		Domains: []string{"omegascans.org"},
		New:     func(g *Grabber) Site { return NewOmegascans(g) }},
	{ID: "plain-html", Name: "PlainHTML (generic CSS selectors)", Ecosystem: "native", Mode: "generic",
		New: func(g *Grabber) Site { return NewPlainHTML(g) }},
	{ID: "inmanga", Name: "InManga", Ecosystem: "native", Mode: "api",
		Domains: []string{"inmanga.com"},
		New:     func(g *Grabber) Site { return NewInmanga(g) }},
	{ID: "mangadex", Name: "MangaDex", Ecosystem: "native", Mode: "api",
		Domains: []string{"mangadex.org"},
		New:     func(g *Grabber) Site { return NewMangadex(g) }},
	{ID: "mangafire", Name: "MangaFire", Ecosystem: "native", Mode: "browser",
		Domains: []string{"mangafire.to"},
		New:     func(g *Grabber) Site { return NewMangafire(g) }},
	{ID: "fanfox", Name: "FanFox", Ecosystem: "native", Mode: "http",
		Domains: []string{"fanfox.net", "mangafox.me"},
		New:     func(g *Grabber) Site { return NewFanfox(g) }},
	{ID: "flamecomics", Name: "FlameComics", Ecosystem: "native", Mode: "http",
		Domains: []string{"flamecomics.xyz"},
		New:     func(g *Grabber) Site { return NewFlamecomics(g) }},
	{ID: "qimanga", Name: "QiManga", Ecosystem: "native", Mode: "http",
		Domains: []string{"qimanga.com", "qimanhwa.com", "aurorascans.com"},
		New:     func(g *Grabber) Site { return NewQimanga(g) }},
	{ID: "bluesolo", Name: "Bluesolo", Ecosystem: "native", Mode: "api",
		Domains: []string{"bluesolo.org"},
		New:     func(g *Grabber) Site { return NewBluesolo(g) }},
	{ID: "luascans", Name: "Luascans", Ecosystem: "native", Mode: "http",
		Domains: []string{"luacomic.org"},
		New:     func(g *Grabber) Site { return NewLuascans(g) }},
	{ID: "projectsuki", Name: "ProjectSuki", Ecosystem: "native", Mode: "http",
		Domains: []string{"projectsuki.com"},
		New:     func(g *Grabber) Site { return NewProjectsuki(g) }},
	{ID: "tcb", Name: "TCB / Madara (domain-agnostic)", Ecosystem: "native", Mode: "http",
		New: func(g *Grabber) Site { return NewTcb(g) }},
	{ID: "jestful", Name: "Jestful", Ecosystem: "native", Mode: "http",
		Domains: []string{"jestful.net"},
		New:     func(g *Grabber) Site { return NewJestful(g) }},
	{ID: "kencomics", Name: "Kencomics theme", Ecosystem: "native", Mode: "http",
		Domains: kencomicsDomains,
		New:     func(g *Grabber) Site { return NewKencomics(g) }},
	{ID: "keyoapp", Name: "Keyoapp theme", Ecosystem: "native", Mode: "http",
		Domains: keyoappDomains,
		New:     func(g *Grabber) Site { return NewKeyoapp(g) }},
	{ID: "profile-madara", Name: "Generic Madara profile", Ecosystem: "profile", Mode: "declarative",
		New: func(g *Grabber) Site { return NewProfileAdapter(g, profile.FamilyMadara) }},
	{ID: "profile-mangareader", Name: "Generic MangaReader profile", Ecosystem: "profile", Mode: "declarative",
		New: func(g *Grabber) Site { return NewProfileAdapter(g, profile.FamilyMangaReader) }},
	{ID: "profile-mangathemesia", Name: "Generic MangaThemesia profile", Ecosystem: "profile", Mode: "declarative",
		New: func(g *Grabber) Site { return NewProfileAdapter(g, profile.FamilyMangaThemesia) }},
	{ID: "profile-foolslide", Name: "Generic FoolSlide profile", Ecosystem: "profile", Mode: "declarative",
		New: func(g *Grabber) Site { return NewProfileAdapter(g, profile.FamilyFoolSlide) }},
	{ID: "nextflight", Name: "Next.js Flight", Ecosystem: "native", Mode: "http",
		Domains: nextFlightDomains,
		New:     func(g *Grabber) Site { return NewNextFlight(g) }},
}

// Adapters returns a copy of the registry, in identification order.
func Adapters() []Adapter {
	out := make([]Adapter, len(adapters))
	copy(out, adapters)
	return out
}

// AdapterByID returns one registry entry.
func AdapterByID(id string) (Adapter, bool) {
	for _, a := range adapters {
		if a.ID == id {
			return a, true
		}
	}
	return Adapter{}, false
}
