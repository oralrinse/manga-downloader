// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	mangahttp "github.com/elboletaire/manga-downloader/http"
	"github.com/elboletaire/manga-downloader/profile"
)

// onePixelPNG is a valid 1x1 PNG: the activation path only records images whose
// magic bytes sniff as a real image format.
const onePixelPNG = "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89\x00\x00\x00\rIDATx\xdac\xfc\xcf\xc0\x50\x0f\x00\x04\x86\x01\x80\x84\xa9\x8c!\x00\x00\x00\x00IEND\xaeB`\x82"

// fixtureMadaraServer serves a minimal but real Madara-shaped series: an <h1>,
// li.wp-manga-chapter entries, and a reading-content chapter with two images.
func fixtureMadaraServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/activated/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><h1>Activation Fixture</h1><ul>
<li class="wp-manga-chapter"><a href="/manga/activated/1/">Chapter 1</a></li>
<li class="wp-manga-chapter"><a href="/manga/activated/2/">Chapter 2</a></li>
</ul></body></html>`))
	})
	mux.HandleFunc("/manga/activated/1/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><div class="reading-content">
<div class="page-break no-gaps"><img data-src="/img/1.png"></div>
<div class="page-break no-gaps"><img data-src="/img/2.png"></div>
</div></body></html>`))
	})
	mux.HandleFunc("/manga/activated/2/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><div class="reading-content"><img src="/img/3.png"></div></body></html>`))
	})
	mux.HandleFunc("/img/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte(onePixelPNG))
	})
	return httptest.NewServer(mux)
}

func writeActivationBundle(t *testing.T, dir, baseURL string) string {
	t.Helper()
	return writeActivationBundleProfile(t, dir, profile.Profile{
		SchemaVersion:       profile.SchemaVersion,
		ID:                  "fixture-activation",
		Family:              profile.FamilyMadara,
		Domains:             []string{"127.0.0.1"},
		BaseURL:             baseURL,
		Metadata:            profile.Metadata{Name: "Activation Fixture", Language: "en"},
		License:             "test-fixture",
		AuthorizationStatus: profile.AuthUnknown,
		VerificationStatus:  profile.VerifyUnverified,
	})
}

func writeActivationBundleProfile(t *testing.T, dir string, p profile.Profile) string {
	t.Helper()
	b := profile.Bundle{SchemaVersion: profile.SchemaVersion, GeneratedAt: time.Now().UTC().Format(time.RFC3339), Profiles: []profile.Profile{p}}
	raw, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "bundle.json")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func resetActivateGlobals(t *testing.T) {
	t.Helper()
	saved := []any{
		activateID, activateURL, activateAuth, activateChapters, activateImages,
		activateFixture, activateEvidence, activateVerifyEvid, activateNote, activateDryRun,
		activateProxy, profilesFile, profilesJSON,
	}
	t.Cleanup(func() {
		activateID = saved[0].(string)
		activateURL = saved[1].(string)
		activateAuth = saved[2].(string)
		activateChapters = saved[3].(int)
		activateImages = saved[4].(int)
		activateFixture = saved[5].(bool)
		activateEvidence = saved[6].(string)
		activateVerifyEvid = saved[7].(string)
		activateNote = saved[8].(string)
		activateDryRun = saved[9].(bool)
		activateProxy = saved[10].(string)
		profilesFile = saved[11].(string)
		profilesJSON = saved[12].(bool)
		// The activation path mutates the process-wide HTTP session when it is
		// given a proxy, so a case that set one must not leak it forward.
		mangahttp.ResetProxy()
	})
	activateID, activateURL, activateAuth = "", "", ""
	activateChapters, activateImages = 1, 2
	activateFixture, activateDryRun = false, false
	activateEvidence, activateVerifyEvid, activateNote = "", "", ""
	activateProxy = ""
	profilesFile, profilesJSON = "", false
}

func TestProfilesActivateFixtureEnablesProfile(t *testing.T) {
	resetActivateGlobals(t)
	srv := fixtureMadaraServer(t)
	defer srv.Close()
	dir := t.TempDir()
	t.Setenv("MANGA_DOWNLOADER_PROFILE_STORE", filepath.Join(dir, "store", "profiles.json"))
	profilesFile = writeActivationBundle(t, dir, srv.URL)

	activateID = "fixture-activation"
	activateURL = srv.URL + "/manga/activated/"
	activateAuth = profile.AuthTestFixture
	activateNote = "fixture activation test"
	if err := profilesActivateCmd.RunE(profilesActivateCmd, nil); err != nil {
		t.Fatalf("activate: %v", err)
	}

	path := profile.StorePath()
	ov, err := profile.LoadOverlay(path)
	if err != nil {
		t.Fatal(err)
	}
	d, ok := ov.Profiles["fixture-activation"]
	if !ok || d == nil {
		t.Fatalf("no decision recorded in %s", path)
	}
	if d.Enabled == nil || !*d.Enabled {
		t.Fatal("decision is not enabled")
	}
	if d.Authorization != profile.AuthTestFixture {
		t.Fatalf("authorization = %q, want test-fixture (never live)", d.Authorization)
	}
	if d.Verification != profile.VerifyFixture {
		t.Fatalf("verification = %q, want fixture-verified (never live)", d.Verification)
	}
	if d.Note != "fixture activation test" {
		t.Fatalf("note = %q", d.Note)
	}
	for _, p := range []struct{ path, sum string }{
		{d.Evidence, d.EvidenceSHA256},
		{d.VerificationEvidence, d.VerificationSHA256},
	} {
		if p.path == "" || p.sum == "" {
			t.Fatalf("evidence path/sha missing: %+v", p)
		}
		got, err := fileSHA256(p.path)
		if err != nil {
			t.Fatalf("evidence %s: %v", p.path, err)
		}
		if got != p.sum {
			t.Fatalf("evidence hash mismatch for %s", p.path)
		}
	}

	rawAuth, err := os.ReadFile(d.Evidence)
	if err != nil {
		t.Fatal(err)
	}
	var authRec map[string]any
	if err := json.Unmarshal(rawAuth, &authRec); err != nil {
		t.Fatal(err)
	}
	if authRec["authorization"] != profile.AuthTestFixture || authRec["basis"] != "local-test-fixture" {
		t.Fatalf("authorization record does not describe a fixture: %v", authRec)
	}
	if authRec["kind"] != "fixture" {
		t.Fatalf("authorization record kind = %v, want fixture", authRec["kind"])
	}

	rawEv, err := os.ReadFile(d.VerificationEvidence)
	if err != nil {
		t.Fatal(err)
	}
	ev, err := profile.ParseEvidence(rawEv)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Kind != "fixture" || ev.ProfileID != "fixture-activation" || ev.ImagesOK != 2 || ev.Pages != 2 {
		t.Fatalf("unexpected evidence: %+v", ev)
	}

	// The store must reconstruct a bundle where exactly this profile is usable.
	base, err := loadProfileBase()
	if err != nil {
		t.Fatal(err)
	}
	set, err := ov.Apply(base, path)
	if err != nil {
		t.Fatalf("store does not validate: %v", err)
	}
	enabled := set.Enabled()
	if len(enabled) != 1 || enabled[0].ID != "fixture-activation" {
		t.Fatalf("enabled profiles = %+v", enabled)
	}
	if enabled[0].VerificationStatus != profile.VerifyFixture || enabled[0].AuthorizationStatus != profile.AuthTestFixture {
		t.Fatalf("enabled profile statuses not applied: %+v", enabled[0])
	}
}

func TestProfilesActivateRejectsLiveAuthorizationOnLoopback(t *testing.T) {
	resetActivateGlobals(t)
	srv := fixtureMadaraServer(t)
	defer srv.Close()
	dir := t.TempDir()
	store := filepath.Join(dir, "profiles.json")
	t.Setenv("MANGA_DOWNLOADER_PROFILE_STORE", store)
	profilesFile = writeActivationBundle(t, dir, srv.URL)

	activateID = "fixture-activation"
	activateURL = srv.URL + "/manga/activated/"
	activateAuth = profile.AuthNotRequired
	err := profilesActivateCmd.RunE(profilesActivateCmd, nil)
	if err == nil || !strings.Contains(err.Error(), "requires --authorization test-fixture") {
		t.Fatalf("loopback with live authorization accepted: %v", err)
	}
	if _, statErr := os.Stat(store); !os.IsNotExist(statErr) {
		t.Fatalf("failed activation wrote a store: %v", statErr)
	}
}

func TestProfilesActivateLeavesProfileDisabledWhenVerificationFails(t *testing.T) {
	resetActivateGlobals(t)
	// No chapter images at all: the fetch chain must fail.
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/broken/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<h1>Broken</h1><li class="wp-manga-chapter"><a href="/manga/broken/1/">Chapter 1</a></li>`))
	})
	mux.HandleFunc("/manga/broken/1/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<div class="reading-content"></div>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	dir := t.TempDir()
	store := filepath.Join(dir, "profiles.json")
	t.Setenv("MANGA_DOWNLOADER_PROFILE_STORE", store)
	profilesFile = writeActivationBundle(t, dir, srv.URL)

	activateID = "fixture-activation"
	activateURL = srv.URL + "/manga/broken/"
	activateAuth = profile.AuthTestFixture
	err := profilesActivateCmd.RunE(profilesActivateCmd, nil)
	if err == nil || !strings.Contains(err.Error(), "profile left disabled") {
		t.Fatalf("failed verification did not abort activation: %v", err)
	}
	if _, statErr := os.Stat(store); !os.IsNotExist(statErr) {
		t.Fatalf("failed activation wrote a store: %v", statErr)
	}
}

func TestProfilesActivateDryRunWritesNoStore(t *testing.T) {
	resetActivateGlobals(t)
	srv := fixtureMadaraServer(t)
	defer srv.Close()
	dir := t.TempDir()
	store := filepath.Join(dir, "profiles.json")
	t.Setenv("MANGA_DOWNLOADER_PROFILE_STORE", store)
	profilesFile = writeActivationBundle(t, dir, srv.URL)

	activateID = "fixture-activation"
	activateURL = srv.URL + "/manga/activated/"
	activateAuth = profile.AuthTestFixture
	activateDryRun = true
	if err := profilesActivateCmd.RunE(profilesActivateCmd, nil); err != nil {
		t.Fatalf("dry-run: %v", err)
	}
	if _, statErr := os.Stat(store); !os.IsNotExist(statErr) {
		t.Fatalf("dry-run wrote the store: %v", statErr)
	}
}

func TestProfilesActivateRejectsFixtureAuthorizationOnPublicHost(t *testing.T) {
	resetActivateGlobals(t)
	dir := t.TempDir()
	t.Setenv("MANGA_DOWNLOADER_PROFILE_STORE", filepath.Join(dir, "profiles.json"))
	profilesFile = writeActivationBundleProfile(t, dir, profile.Profile{
		SchemaVersion:       profile.SchemaVersion,
		ID:                  "fixture-public",
		Family:              profile.FamilyMadara,
		Domains:             []string{"example.com"},
		BaseURL:             "https://example.com",
		Metadata:            profile.Metadata{Name: "Public Fiction", Language: "en"},
		License:             "test-fixture",
		AuthorizationStatus: profile.AuthUnknown,
		VerificationStatus:  profile.VerifyUnverified,
	})

	activateID = "fixture-public"
	activateURL = "https://example.com/manga/x/"
	activateAuth = profile.AuthTestFixture
	err := profilesActivateCmd.RunE(profilesActivateCmd, nil)
	if err == nil || !strings.Contains(err.Error(), "needs a loopback or private --url") {
		t.Fatalf("fixture authorization accepted for a public host: %v", err)
	}
}

func TestProfilesActivateDocumentedRequiresEvidence(t *testing.T) {
	resetActivateGlobals(t)
	dir := t.TempDir()
	t.Setenv("MANGA_DOWNLOADER_PROFILE_STORE", filepath.Join(dir, "profiles.json"))
	profilesFile = writeActivationBundleProfile(t, dir, profile.Profile{
		SchemaVersion:       profile.SchemaVersion,
		ID:                  "fixture-public",
		Family:              profile.FamilyMadara,
		Domains:             []string{"example.com"},
		BaseURL:             "https://example.com",
		Metadata:            profile.Metadata{Name: "Public Fiction", Language: "en"},
		License:             "test-fixture",
		AuthorizationStatus: profile.AuthUnknown,
		VerificationStatus:  profile.VerifyUnverified,
	})

	activateID = "fixture-public"
	activateURL = "https://example.com/manga/x/"
	activateAuth = profile.AuthDocumented
	activateEvidence = ""
	err := profilesActivateCmd.RunE(profilesActivateCmd, nil)
	if err == nil || !strings.Contains(err.Error(), "human-written --evidence") {
		t.Fatalf("documented authorization without evidence accepted: %v", err)
	}
}

// TestProfilesActivateRejectsInvalidProxy pins the validation that runs before
// any request: a malformed --proxy must fail the command, not silently verify
// over a direct connection that the site would refuse.
func TestProfilesActivateRejectsInvalidProxy(t *testing.T) {
	resetActivateGlobals(t)
	srv := fixtureMadaraServer(t)
	defer srv.Close()
	dir := t.TempDir()
	t.Setenv("MANGA_DOWNLOADER_PROFILE_STORE", filepath.Join(dir, "store", "profiles.json"))
	profilesFile = writeActivationBundle(t, dir, srv.URL)

	activateID = "fixture-activation"
	activateURL = srv.URL + "/manga/activated/"
	activateAuth = profile.AuthTestFixture
	activateProxy = "socks4://127.0.0.1:1080"
	err := profilesActivateCmd.RunE(profilesActivateCmd, nil)
	if err == nil || !strings.Contains(err.Error(), "unsupported proxy scheme") {
		t.Fatalf("bad proxy accepted: %v", err)
	}
	if _, statErr := os.Stat(profile.StorePath()); statErr == nil {
		t.Fatal("store written despite a rejected proxy")
	}
}

// TestProfilesActivateRoutesThroughProxy proves --proxy is actually used: a
// forward proxy counts the requests, and the fixture chain still passes through
// it. Without routing, the counter stays at zero.
func TestProfilesActivateRoutesThroughProxy(t *testing.T) {
	resetActivateGlobals(t)
	srv := fixtureMadaraServer(t)
	defer srv.Close()

	var seen int32
	proxySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&seen, 1)
		// A proxy receives an absolute-form request URI; RoundTrip expects
		// exactly that, so hand the request straight back to the transport.
		// RequestURI must be cleared: the client transport rejects it.
		out := r.Clone(r.Context())
		out.RequestURI = ""
		resp, err := http.DefaultTransport.RoundTrip(out)
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		for k, vs := range resp.Header {
			for _, v := range vs {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	}))
	defer proxySrv.Close()

	dir := t.TempDir()
	t.Setenv("MANGA_DOWNLOADER_PROFILE_STORE", filepath.Join(dir, "store", "profiles.json"))
	profilesFile = writeActivationBundle(t, dir, srv.URL)

	activateID = "fixture-activation"
	activateURL = srv.URL + "/manga/activated/"
	activateAuth = profile.AuthTestFixture
	activateProxy = proxySrv.URL
	if err := profilesActivateCmd.RunE(profilesActivateCmd, nil); err != nil {
		t.Fatalf("activate through proxy: %v", err)
	}
	if got := atomic.LoadInt32(&seen); got == 0 {
		t.Fatal("proxy saw no request: the fetch chain went direct")
	}

	ov, err := profile.LoadOverlay(profile.StorePath())
	if err != nil {
		t.Fatal(err)
	}
	d, ok := ov.Profiles["fixture-activation"]
	if !ok || d == nil || d.Enabled == nil || !*d.Enabled {
		t.Fatal("profile not enabled through the proxy path")
	}
}
