// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/elboletaire/manga-downloader/http"
	"github.com/elboletaire/manga-downloader/profile"
	"github.com/spf13/cobra"
)

var (
	verifyID         string
	verifyURL        string
	verifyChapters   int
	verifyImages     int
	verifyFixture    bool
	verifyEvidence   string
	verifyRecord     bool
	verifyProxy      string
	enableID         string
	enableAuth       string
	enableVerify     string
	enableEvidence   string
	enableVerifyEvid string
	enableNote       string
	enableDryRun     bool
	enableAllowAdult bool
	disableID        string
	disableNote      string
	storeRestore     bool
)

var profilesStoreCmd = &cobra.Command{
	Use:   "store",
	Short: "Inspect or roll back the local profile decision store",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		path := profile.StorePath()
		if storeRestore {
			if err := restoreStoreBackup(path); err != nil {
				return err
			}
		}
		ov, err := profile.LoadOverlay(path)
		if err != nil {
			return err
		}
		base, err := profile.Embedded()
		if err != nil {
			return err
		}
		set, err := ov.Apply(base, path)
		if err != nil {
			return err
		}
		if profilesJSON {
			return json.NewEncoder(os.Stdout).Encode(map[string]any{
				"path":           path,
				"exists":         storeExists(path),
				"schema_version": ov.SchemaVersion,
				"updated_at":     ov.UpdatedAt,
				"decisions":      len(ov.Profiles),
				"overlay_digest": set.OverlayDigest,
				"enabled":        len(set.Enabled()),
				"profiles":       ov.Profiles,
			})
		}
		fmt.Printf("store        %s\n", path)
		fmt.Printf("exists       %t\n", storeExists(path))
		fmt.Printf("schema       v%d\n", ov.SchemaVersion)
		fmt.Printf("updated      %s\n", cleanText(ov.UpdatedAt))
		fmt.Printf("decisions    %d\n", len(ov.Profiles))
		fmt.Printf("enabled      %d\n", len(set.Enabled()))
		if set.OverlayDigest != "" {
			fmt.Printf("digest       %s\n", set.OverlayDigest)
		}
		for _, id := range sortedDecisionIDs(ov) {
			d := ov.Profiles[id]
			enabled := false
			if d.Enabled != nil {
				enabled = *d.Enabled
			}
			fmt.Printf("  %-40s enabled=%-5t auth=%-13s verify=%-16s note=%s\n",
				id, enabled, d.Authorization, d.Verification, cleanText(d.Note))
		}
		return nil
	},
}

var profilesVerifyCmd = &cobra.Command{
	Use:   "verify --id <profile_id> --url <series_url>",
	Short: "Run the full fetch chain for one profile and write machine-readable evidence",
	Long: `Fetch a series, its chapter list and one chapter's pages through the profile's
generic adapter, download real images and write an evidence JSON file. A private
or loopback URL is recorded as fixture evidence; anything else is live evidence.
Verification never enables the profile and never fabricates a result.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if verifyID == "" {
			return errors.New("--id is required")
		}
		set, err := loadProfiles()
		if err != nil {
			return err
		}
		p, ok := set.Find(verifyID)
		if !ok {
			return fmt.Errorf("profile %q not found", verifyID)
		}
		seriesURL := strings.TrimSpace(verifyURL)
		if seriesURL == "" {
			seriesURL = p.BaseURL
		}
		parsed, err := url.Parse(seriesURL)
		if err != nil || parsed.Hostname() == "" {
			return fmt.Errorf("invalid --url %q", seriesURL)
		}
		if !p.MatchesHost(parsed.Hostname()) {
			return fmt.Errorf("url host %q is not covered by profile domains %v", parsed.Hostname(), p.Domains)
		}
		fixture := verifyFixture || isPrivateHost(parsed.Hostname())
		if verifyChapters < 1 || verifyChapters > 3 {
			return errors.New("--chapters must be between 1 and 3")
		}
		if verifyImages < 1 || verifyImages > 5 {
			return errors.New("--images must be between 1 and 5")
		}
		target := p
		if fixture {
			// A fixture run is the only case where a loopback/private target is
			// legitimate. This copy is used for the fetch chain only; the stored
			// decision never gains allow_private_hosts from verification.
			target.Limits.AllowPrivateHosts = true
		}
		if verifyProxy != "" {
			if err := http.SetProxy(verifyProxy); err != nil {
				return err
			}
		}
		ev, err := verifyProfile(target, seriesURL, verifyChapters, verifyImages, fixture)
		if err != nil {
			return err
		}
		evPath := verifyEvidence
		if evPath == "" {
			evPath = filepath.Join(filepath.Dir(profile.StorePath()), "evidence", p.ID+".json")
		}
		if err := writeEvidence(evPath, ev); err != nil {
			return err
		}
		evSum, err := fileSHA256(evPath)
		if err != nil {
			return err
		}
		if verifyRecord {
			path := profile.StorePath()
			ov, err := profile.LoadOverlay(path)
			if err != nil {
				return err
			}
			d := decisionFor(ov, p.ID)
			d.Verification = profile.VerifyFixture
			if ev.Kind == "live" {
				d.Verification = profile.VerifyLive
			}
			d.VerificationEvidence = evPath
			d.VerificationSHA256 = evSum
			if err := ov.Set(p.ID, d); err != nil {
				return err
			}
			if err := ov.Save(path); err != nil {
				return err
			}
		}
		if profilesJSON {
			return json.NewEncoder(os.Stdout).Encode(map[string]any{
				"evidence": ev,
				"path":     evPath,
				"sha256":   evSum,
				"recorded": verifyRecord,
				"store":    profile.StorePath(),
			})
		}
		fmt.Printf("profile      %s\n", ev.ProfileID)
		fmt.Printf("kind         %s\n", ev.Kind)
		fmt.Printf("title        %s\n", cleanText(ev.Title))
		fmt.Printf("chapters     %d\n", ev.Chapters)
		fmt.Printf("chapter      %s\n", cleanText(ev.Chapter))
		fmt.Printf("pages        %d\n", ev.Pages)
		fmt.Printf("images_ok    %d\n", ev.ImagesOK)
		fmt.Printf("images_digest %s\n", ev.ImagesSHA256)
		fmt.Printf("evidence     %s\n", evPath)
		if verifyRecord {
			fmt.Printf("recorded     %s (enabled remains false)\n", dVerification(ev.Kind))
		}
		return nil
	},
}

var profilesEnableCmd = &cobra.Command{
	Use:   "enable --id <profile_id> --authorization <state> --verification <state> --evidence <file>",
	Short: "Enable a profile after authorization and verification evidence is recorded",
	Long: `Enable one profile in the local store. Authorization and verification must be
declared, and both must carry evidence: a human-readable authorization document
and a verification JSON produced by "profiles verify" (or previously recorded
with "profiles verify --record"). The command refuses unknown profiles, missing
evidence, mismatched evidence and unverified states. It never guesses.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if enableID == "" {
			return errors.New("--id is required")
		}
		switch enableAuth {
		case profile.AuthDocumented, profile.AuthNotRequired, profile.AuthTestFixture:
		default:
			return fmt.Errorf("--authorization must be documented, not-required or test-fixture")
		}
		switch enableVerify {
		case profile.VerifyFixture, profile.VerifyLive:
		default:
			return fmt.Errorf("--verification must be fixture-verified or live-verified")
		}
		if enableEvidence == "" {
			return errors.New("--evidence is required")
		}
		authSum, err := evidenceFileHash(enableEvidence)
		if err != nil {
			return fmt.Errorf("authorization evidence: %w", err)
		}
		base, err := profile.Embedded()
		if err != nil {
			return err
		}
		path := profile.StorePath()
		ov, err := profile.LoadOverlay(path)
		if err != nil {
			return err
		}
		p, ok := base.Find(enableID)
		if !ok {
			return fmt.Errorf("profile %q not found", enableID)
		}
		if p.Metadata.Adult() && !enableAllowAdult {
			return fmt.Errorf("profile %q is classified ADULT; pass --allow-adult once you are authorized to use adult content on this machine", enableID)
		}
		d := decisionFor(ov, enableID)
		verifyPath := enableVerifyEvid
		if verifyPath == "" {
			verifyPath = d.VerificationEvidence
		}
		if verifyPath == "" {
			return errors.New("--verification-evidence is required (run profiles verify first)")
		}
		verifySum, err := evidenceFileHash(verifyPath)
		if err != nil {
			return fmt.Errorf("verification evidence: %w", err)
		}
		raw, err := os.ReadFile(verifyPath)
		if err != nil {
			return err
		}
		ev, err := profile.ParseEvidence(raw)
		if err != nil {
			return err
		}
		if ev.ProfileID != enableID {
			return fmt.Errorf("verification evidence belongs to profile %q, not %q", ev.ProfileID, enableID)
		}
		wantKind := "fixture"
		if enableVerify == profile.VerifyLive {
			wantKind = "live"
		}
		if ev.Kind != wantKind {
			return fmt.Errorf("verification evidence kind %q does not match %s", ev.Kind, enableVerify)
		}
		if ev.Family != "" && ev.Family != p.Family {
			return fmt.Errorf("verification evidence family %q does not match %q", ev.Family, p.Family)
		}
		if ev.Kind == "live" {
			evURL, err := url.Parse(ev.URL)
			if err != nil || evURL.Hostname() == "" {
				return fmt.Errorf("verification evidence has invalid URL %q", ev.URL)
			}
			if !p.MatchesHost(evURL.Hostname()) {
				return fmt.Errorf("verification evidence URL host %q is not covered by profile domains %v", evURL.Hostname(), p.Domains)
			}
		}
		d.Authorization = enableAuth
		d.Verification = enableVerify
		d.Enabled = boolPtr(true)
		d.Evidence = absPath(enableEvidence)
		d.EvidenceSHA256 = authSum
		d.VerificationEvidence = absPath(verifyPath)
		d.VerificationSHA256 = verifySum
		d.Note = enableNote
		d.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		if err := ov.Set(enableID, d); err != nil {
			return err
		}
		// Validate the resulting bundle before touching disk: a store that
		// would enable an unverified profile must fail here, not at next run.
		if _, err := ov.Apply(base, path); err != nil {
			return err
		}
		if enableDryRun {
			if profilesJSON {
				return json.NewEncoder(os.Stdout).Encode(map[string]any{"dry_run": true, "decision": d})
			}
			fmt.Printf("dry-run: would enable %s (%s, %s)\n", enableID, enableAuth, enableVerify)
			return nil
		}
		if err := ov.Save(path); err != nil {
			return err
		}
		if profilesJSON {
			return json.NewEncoder(os.Stdout).Encode(map[string]any{"enabled": enableID, "store": path, "decision": d})
		}
		fmt.Printf("enabled %s (%s, %s)\nstore: %s\n", enableID, enableAuth, enableVerify, path)
		return nil
	},
}

var profilesDisableCmd = &cobra.Command{
	Use:   "disable --id <profile_id>",
	Short: "Disable one profile in the local store without touching the embedded bundle",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if disableID == "" {
			return errors.New("--id is required")
		}
		path := profile.StorePath()
		ov, err := profile.LoadOverlay(path)
		if err != nil {
			return err
		}
		base, err := profile.Embedded()
		if err != nil {
			return err
		}
		if _, ok := base.Find(disableID); !ok {
			return fmt.Errorf("profile %q not found", disableID)
		}
		d := decisionFor(ov, disableID)
		d.Enabled = boolPtr(false)
		if disableNote != "" {
			d.Note = disableNote
		}
		d.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		if err := ov.Set(disableID, d); err != nil {
			return err
		}
		if _, err := ov.Apply(base, path); err != nil {
			return err
		}
		if err := ov.Save(path); err != nil {
			return err
		}
		if profilesJSON {
			return json.NewEncoder(os.Stdout).Encode(map[string]any{"disabled": disableID, "store": path})
		}
		fmt.Printf("disabled %s\nstore: %s\n", disableID, path)
		return nil
	},
}

func decisionFor(ov *profile.Overlay, id string) profile.Decision {
	if d, ok := ov.Profiles[id]; ok && d != nil {
		return *d
	}
	return profile.Decision{}
}

func boolPtr(v bool) *bool { return &v }

func dVerification(kind string) string {
	if kind == "live" {
		return profile.VerifyLive
	}
	return profile.VerifyFixture
}

func restoreStoreBackup(path string) error {
	backup := path + ".bak"
	ov, err := profile.LoadOverlay(backup)
	if err != nil {
		return fmt.Errorf("refusing to restore invalid backup: %w", err)
	}
	base, err := profile.Embedded()
	if err != nil {
		return err
	}
	if _, err := ov.Apply(base, backup); err != nil {
		return fmt.Errorf("refusing to restore backup: %w", err)
	}
	if err := copyFileAtomic(backup, path); err != nil {
		return err
	}
	fmt.Printf("restored %s from %s\n", path, backup)
	return nil
}

func copyFileAtomic(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".restore-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, dst)
}

func storeExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func sortedDecisionIDs(ov *profile.Overlay) []string {
	ids := make([]string, 0, len(ov.Profiles))
	for id := range ov.Profiles {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func absPath(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return abs
}

func fileSHA256(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func evidenceFileHash(path string) (string, error) {
	st, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !st.Mode().IsRegular() {
		return "", errors.New("not a regular file")
	}
	if st.Size() == 0 || st.Size() > 4<<20 {
		return "", errors.New("evidence file is empty or too large")
	}
	return fileSHA256(path)
}

func writeEvidence(path string, ev *profile.Evidence) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(ev, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0600)
}

func isPrivateHost(host string) bool {
	h := strings.ToLower(host)
	if h == "localhost" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") {
		return true
	}
	if ip := net.ParseIP(h); ip != nil {
		return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified()
	}
	return false
}

func verifyProfile(p profile.Profile, seriesURL string, chaptersToCheck, imagesToCheck int, fixture bool) (*profile.Evidence, error) {
	g := &grabber.Grabber{
		URL: seriesURL,
		Settings: &grabber.Settings{
			MaxConcurrency: grabber.MaxConcurrency{Chapters: 1, Pages: 4},
			Retry:          2,
			Format:         "raw",
			ConvertImages:  "none",
		},
	}
	a := grabber.NewProfileAdapterForProfile(g, p)
	ok, err := a.Test()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("profile %s: URL did not identify as this profile", p.ID)
	}
	title, err := a.FetchTitle()
	if err != nil {
		return nil, err
	}
	chapters, errs := a.FetchChapters()
	if len(errs) > 0 {
		return nil, fmt.Errorf("chapter list: %w", errs[0])
	}
	if len(chapters) == 0 {
		return nil, errors.New("no chapters found")
	}
	chapters.SortByNumber()
	ev := &profile.Evidence{
		ProfileID: p.ID,
		Family:    p.Family,
		Kind:      "live",
		Result:    "pass",
		URL:       seriesURL,
		Title:     title,
		Chapters:  len(chapters),
		CheckedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if fixture {
		ev.Kind = "fixture"
	}
	var chosen *grabber.Chapter
	var chapterTitle string
	var imageErr error
	limit := chaptersToCheck
	if limit > len(chapters) {
		limit = len(chapters)
	}
	for _, f := range chapters[:limit] {
		ch, err := a.FetchChapter(f)
		if err != nil {
			imageErr = err
			continue
		}
		if len(ch.Pages) == 0 {
			imageErr = fmt.Errorf("chapter %q has no pages", ch.Title)
			continue
		}
		chosen = ch
		chapterTitle = ch.Title
		break
	}
	if chosen == nil {
		if imageErr != nil {
			return nil, imageErr
		}
		return nil, errors.New("no chapter could be fetched")
	}
	ev.Chapter = chapterTitle
	ev.Pages = len(chosen.Pages)
	hash := sha256.New()
	downloaded := 0
	for i, page := range chosen.Pages {
		if i >= imagesToCheck {
			break
		}
		data, err := http.GetBytes(http.RequestParams{
			URL:          page.URL,
			Referer:      p.BaseURL,
			Timeout:      time.Duration(p.Limits.TimeoutSeconds) * time.Second,
			MaxRedirects: p.Limits.MaxRedirects,
			// Fixture runs fetch loopback image hosts on purpose. This opt-in
			// follows the validated profile flag (test fixtures only); live
			// profiles never set it.
			AllowPrivateHosts: p.Limits.AllowPrivateHosts,
			ValidateRedirect: func(u *url.URL) error {
				return grabber.ValidateURL(u, p.Limits.AllowPrivateHosts)
			},
		}, 16<<20)
		if err != nil {
			imageErr = fmt.Errorf("page %d: %w", page.Number, err)
			continue
		}
		if format := sniffImage(data); format == "" {
			imageErr = fmt.Errorf("page %d: response is not a supported image (%d bytes)", page.Number, len(data))
			continue
		}
		hash.Write(data)
		downloaded++
	}
	if downloaded == 0 {
		return nil, fmt.Errorf("no page image downloaded: %w", imageErr)
	}
	ev.ImagesOK = downloaded
	sum := hash.Sum(nil)
	ev.ImagesSHA256 = hex.EncodeToString(sum)

	// Repeat-run check with a fresh adapter: title and chapter count must be
	// stable, which also proves the adapter does not leak state between runs.
	a2 := grabber.NewProfileAdapterForProfile(g, p)
	title2, err := a2.FetchTitle()
	if err != nil || title2 != title {
		return nil, fmt.Errorf("repeat title fetch changed (%q -> %q): %v", title, title2, err)
	}
	chapters2, errs2 := a2.FetchChapters()
	if len(errs2) > 0 {
		return nil, fmt.Errorf("repeat chapter fetch: %w", errs2[0])
	}
	if len(chapters2) != len(chapters) {
		return nil, fmt.Errorf("repeat chapter count changed (%d -> %d)", len(chapters), len(chapters2))
	}
	return ev, nil
}

func sniffImage(data []byte) string {
	if len(data) < 12 {
		return ""
	}
	switch {
	case bytes.HasPrefix(data, []byte{0xff, 0xd8, 0xff}):
		return "jpeg"
	case bytes.HasPrefix(data, []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}):
		return "png"
	case bytes.HasPrefix(data, []byte("GIF87a")), bytes.HasPrefix(data, []byte("GIF89a")):
		return "gif"
	case bytes.HasPrefix(data, []byte("RIFF")) && string(data[8:12]) == "WEBP":
		return "webp"
	case string(data[4:8]) == "ftyp":
		return "avif/heif"
	}
	return ""
}

func init() {
	profilesVerifyCmd.Flags().StringVar(&verifyID, "id", "", "profile_id to verify")
	profilesVerifyCmd.Flags().StringVar(&verifyURL, "url", "", "series URL to verify (default: profile base_url)")
	profilesVerifyCmd.Flags().IntVar(&verifyChapters, "chapters", 1, "number of chapters to try (1-3)")
	profilesVerifyCmd.Flags().IntVar(&verifyImages, "images", 2, "number of images to download (1-5)")
	profilesVerifyCmd.Flags().BoolVar(&verifyFixture, "fixture", false, "mark the evidence as offline fixture (required for private hosts)")
	profilesVerifyCmd.Flags().StringVar(&verifyEvidence, "evidence", "", "evidence output path")
	profilesVerifyCmd.Flags().BoolVar(&verifyRecord, "record", false, "record verification in the local store (never enables)")
	profilesVerifyCmd.Flags().StringVar(&verifyProxy, "proxy", "", "route every request through this proxy (http, https, socks5 or socks5h)")
	profilesEnableCmd.Flags().StringVar(&enableID, "id", "", "profile_id to enable")
	profilesEnableCmd.Flags().StringVar(&enableAuth, "authorization", "", "documented, not-required or test-fixture")
	profilesEnableCmd.Flags().StringVar(&enableVerify, "verification", "", "fixture-verified or live-verified")
	profilesEnableCmd.Flags().StringVar(&enableEvidence, "evidence", "", "authorization evidence file")
	profilesEnableCmd.Flags().StringVar(&enableVerifyEvid, "verification-evidence", "", "verification JSON from profiles verify")
	profilesEnableCmd.Flags().StringVar(&enableNote, "note", "", "free-form note kept with the decision")
	profilesEnableCmd.Flags().BoolVar(&enableDryRun, "dry-run", false, "validate without writing the store")
	profilesEnableCmd.Flags().BoolVar(&enableAllowAdult, "allow-adult", false,
		"acknowledge that you are authorized to use adult content (required for ADULT-rated profiles)")
	profilesDisableCmd.Flags().StringVar(&disableID, "id", "", "profile_id to disable")
	profilesDisableCmd.Flags().StringVar(&disableNote, "note", "", "reason for disabling")
	profilesStoreCmd.Flags().BoolVar(&storeRestore, "restore-backup", false, "restore profiles.json from profiles.json.bak")
	profilesCmd.AddCommand(profilesVerifyCmd, profilesEnableCmd, profilesDisableCmd, profilesStoreCmd)
}
