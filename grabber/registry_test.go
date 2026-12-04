package grabber

import (
	"reflect"
	"strings"
	"testing"
)

// wantAdapterOrder freezes the identification order captured in P00
// (backups/manga-downloader-p00/adapter-order.txt) and the concrete type each
// constructor returned before the registry refactor.
//
// This is a behaviour contract, not a preference: reordering changes which
// adapter wins when two Test() implementations accept the same page.
var wantAdapterOrder = []struct {
	id   string
	typ  string
	mode string
}{
	{"plain-html-browser", "*grabber.PlainHTMLBrowser", "browser"},
	{"baozimh", "*grabber.Baozimh", "http"},
	{"renrensm", "*grabber.Renrensm", "http"},
	{"mycomic", "*grabber.Mycomic", "http"},
	{"zaimanhua", "*grabber.Zaimanhua", "api"},
	{"jjmhw", "*grabber.Jjmhw", "http"},
	{"manwa", "*grabber.Manwa", "api"},
	{"webtoonoku", "*grabber.Webtoonoku", "http"},
	{"tonarinoyj", "*grabber.Tonarinoyj", "http"},
	{"readfairy", "*grabber.ReadFairy", "http"},
	{"weebcentral", "*grabber.WeebCentral", "http"},
	{"leercapitulo", "*grabber.LeerCapitulo", "browser"},
	{"mangak", "*grabber.Mangak", "http"},
	{"manganelo", "*grabber.Manganelo", "http"},
	{"mgeko", "*grabber.Mgeko", "http"},
	{"mangapark", "*grabber.Mangapark", "http"},
	{"guya", "*grabber.Guya", "http"},
	{"atsumaru", "*grabber.Atsumaru", "api"},
	{"vortexscans", "*grabber.Vortexscans", "http"},
	{"bigsolo", "*grabber.Bigsolo", "http"},
	{"drakecomic", "*grabber.Drakecomic", "http"},
	{"fmteam", "*grabber.Fmteam", "http"},
	{"genztoon", "*grabber.GenzToon", "http"},
	{"hivetoons", "*grabber.Hivetoons", "http"},
	{"kaynscan", "*grabber.Kaynscan", "http"},
	{"elftoon", "*grabber.Elftoon", "http"},
	{"readcomics", "*grabber.Readcomics", "http"},
	{"hijala", "*grabber.Hijala", "api"},
	{"mangaball", "*grabber.Mangaball", "api"},
	{"mangataro", "*grabber.Mangataro", "http"},
	{"mangitto", "*grabber.Mangitto", "http"},
	{"mangalib", "*grabber.Mangalib", "api"},
	{"mangadenizi", "*grabber.Mangadenizi", "http"},
	{"roliascan", "*grabber.Roliascan", "http"},
	{"sacachispa", "*grabber.Sacachispa", "http"},
	{"teamshadowi", "*grabber.Teamshadowi", "http"},
	{"taiyo", "*grabber.Taiyo", "http"},
	{"stonescape", "*grabber.Stonescape", "http"},
	{"utoon", "*grabber.Utoon", "http"},
	{"comix", "*grabber.Comix", "browser"},
	{"mkissa", "*grabber.Mkissa", "browser"},
	{"witchtoons", "*grabber.Witchtoons", "http"},
	{"mangahere", "*grabber.Mangahere", "http"},
	{"omegascans", "*grabber.Omegascans", "http"},
	{"plain-html", "*grabber.PlainHTML", "generic"},
	{"inmanga", "*grabber.Inmanga", "api"},
	{"mangadex", "*grabber.Mangadex", "api"},
	{"mangafire", "*grabber.Mangafire", "browser"},
	{"fanfox", "*grabber.Fanfox", "http"},
	{"flamecomics", "*grabber.Flamecomics", "http"},
	{"qimanga", "*grabber.Qimanga", "http"},
	{"bluesolo", "*grabber.Bluesolo", "api"},
	{"luascans", "*grabber.Luascans", "http"},
	{"projectsuki", "*grabber.Projectsuki", "http"},
	{"tcb", "*grabber.Tcb", "http"},
	{"jestful", "*grabber.Jestful", "http"},
	{"kencomics", "*grabber.Kencomics", "http"},
	{"keyoapp", "*grabber.Keyoapp", "http"},
	{"profile-madara", "*grabber.ProfileAdapter", "declarative"},
	{"profile-mangareader", "*grabber.ProfileAdapter", "declarative"},
	{"profile-mangathemesia", "*grabber.ProfileAdapter", "declarative"},
	{"profile-foolslide", "*grabber.ProfileAdapter", "declarative"},
	{"nextflight", "*grabber.NextFlight", "http"},
}

func TestAdapterRegistryGoldenOrder(t *testing.T) {
	got := Adapters()
	if len(got) != len(wantAdapterOrder) {
		t.Fatalf("adapter count = %d, want %d", len(got), len(wantAdapterOrder))
	}
	for i, want := range wantAdapterOrder {
		a := got[i]
		if a.ID != want.id {
			t.Fatalf("adapter #%d id = %q, want %q (order drift breaks identification)", i, a.ID, want.id)
		}
		if a.New == nil {
			t.Fatalf("adapter %s has nil constructor", a.ID)
		}
		typ := reflect.TypeOf(a.New(&Grabber{})).String()
		if typ != want.typ {
			t.Fatalf("adapter %s constructs %s, want %s", a.ID, typ, want.typ)
		}
		if a.Mode != want.mode {
			t.Fatalf("adapter %s mode = %q, want %q", a.ID, a.Mode, want.mode)
		}
		if a.Name == "" || a.Ecosystem == "" {
			t.Fatalf("adapter %s has empty metadata", a.ID)
		}
	}
}

func TestAdapterIDsUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, a := range Adapters() {
		if seen[a.ID] {
			t.Fatalf("duplicate adapter id %q", a.ID)
		}
		seen[a.ID] = true
		if _, ok := AdapterByID(a.ID); !ok {
			t.Fatalf("AdapterByID(%q) not found", a.ID)
		}
	}
	if _, ok := AdapterByID("does-not-exist"); ok {
		t.Fatal("unexpected adapter lookup hit")
	}
}

func TestAdaptersReturnsCopy(t *testing.T) {
	first := Adapters()
	first[0].ID = "mutated"
	if second := Adapters(); second[0].ID == "mutated" {
		t.Fatal("Adapters() returned the internal slice")
	}
}

// TestIdentifySiteTwoPassContract pins the split that fixes P13 D-46: pass 1 is
// the full registry order minus plain-html, and pass 2 is plain-html alone, so
// plain-html is the very last adapter ever tried and can no longer preempt a
// native, tcb or family adapter.
func TestIdentifySiteTwoPassContract(t *testing.T) {
	passes := adapterPasses("")

	var pass1IDs []string
	for _, a := range passes[0] {
		if a.ID == plainHTMLAdapterID {
			t.Fatalf("plain-html appears in pass 1; it would preempt the adapters after it")
		}
		pass1IDs = append(pass1IDs, a.ID)
	}
	if len(passes[1]) != 1 || passes[1][0].ID != plainHTMLAdapterID {
		t.Fatalf("pass 2 = %v, want exactly [%s] (plain-html is the last-resort fallback)", adapterIDs(passes[1]), plainHTMLAdapterID)
	}
	if len(passes[0]) != len(Adapters())-1 {
		t.Fatalf("pass 1 has %d adapters, want %d (registry minus plain-html)", len(passes[0]), len(Adapters())-1)
	}
	if passes[0][0].ID != "plain-html-browser" {
		t.Fatalf("pass 1 starts with %s, want plain-html-browser (the only adapter that can render challenge pages)", passes[0][0].ID)
	}

	// Flattened, the tried order must be the frozen registry order with
	// plain-html moved to the end.
	var want []string
	for _, a := range Adapters() {
		if a.ID != plainHTMLAdapterID {
			want = append(want, a.ID)
		}
	}
	want = append(want, plainHTMLAdapterID)
	got := append(append([]string{}, pass1IDs...), passes[1][0].ID)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("tried order drifted from registry order with plain-html last:\n got %v\nwant %v", got, want)
	}
	if got[len(got)-1] != plainHTMLAdapterID {
		t.Fatalf("last adapter tried = %s, want %s", got[len(got)-1], plainHTMLAdapterID)
	}
}

func adapterIDs(list []Adapter) []string {
	ids := make([]string, len(list))
	for i, a := range list {
		ids[i] = a.ID
	}
	return ids
}

// TestAdapterRegistryNoDuplicateDomains is a registry-wide contract: every
// declared domain must belong to exactly one adapter (case-insensitively),
// otherwise the later adapter can never be reached for that host. It covers
// every adapter, including plain-html-browser and the keyoapp domain list.
func TestAdapterRegistryNoDuplicateDomains(t *testing.T) {
	owners := map[string]string{}
	for _, a := range Adapters() {
		for _, d := range a.Domains {
			key := strings.ToLower(strings.TrimSpace(strings.TrimSuffix(d, ".")))
			if key == "" {
				continue
			}
			if prev, ok := owners[key]; ok {
				t.Errorf("domain %q is declared by both %s and %s; the later adapter is unreachable for that host", key, prev, a.ID)
				continue
			}
			owners[key] = a.ID
		}
	}
}
