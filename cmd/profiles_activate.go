// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/elboletaire/manga-downloader/http"
	"github.com/elboletaire/manga-downloader/profile"
	"github.com/spf13/cobra"
)

var (
	activateID         string
	activateURL        string
	activateAuth       string
	activateChapters   int
	activateImages     int
	activateFixture    bool
	activateEvidence   string
	activateVerifyEvid string
	activateNote       string
	activateDryRun     bool
	activateProxy      string
	activateAllowAdult bool
)

var profilesActivateCmd = &cobra.Command{
	Use:   "activate --id <profile_id> --url <series_url> --authorization <state>",
	Short: "Verify one profile and enable it from the evidence of that same run",
	Long: `Run the real fetch chain for one profile (identify, title, chapter list, one
chapter's images downloaded and validated) and, only if every step passes, record
the verification and authorization evidence and enable that single profile in the
local store. This is the deliberate way out of the initial deadlock where every
profile ships disabled and cannot be verified because it is disabled.

Live evidence is recorded as live-verified and only for a public host covered by
the profile domains. A loopback/private target is recorded as fixture evidence
and requires --authorization test-fixture; it never claims to be a live site.
--authorization documented requires a human-written --evidence document;
--authorization not-required generates an anonymous-access record from the run
itself. Nothing is enabled when verification fails.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if activateID == "" {
			return errors.New("--id is required")
		}
		switch activateAuth {
		case profile.AuthDocumented, profile.AuthNotRequired, profile.AuthTestFixture:
		default:
			return errors.New("--authorization must be documented, not-required or test-fixture")
		}
		if activateChapters < 1 || activateChapters > 3 {
			return errors.New("--chapters must be between 1 and 3")
		}
		if activateImages < 1 || activateImages > 5 {
			return errors.New("--images must be between 1 and 5")
		}
		base, err := loadProfileBase()
		if err != nil {
			return err
		}
		p, ok := base.Find(activateID)
		if !ok {
			return fmt.Errorf("profile %q not found", activateID)
		}
		seriesURL := strings.TrimSpace(activateURL)
		if seriesURL == "" {
			seriesURL = p.BaseURL
		}
		parsed, err := url.Parse(seriesURL)
		if err != nil || parsed.Hostname() == "" {
			return fmt.Errorf("invalid --url %q", seriesURL)
		}
		host := parsed.Hostname()
		if !p.MatchesHost(host) {
			return fmt.Errorf("url host %q is not covered by profile domains %v", host, p.Domains)
		}
		fixture := activateFixture || isPrivateHost(host)
		if fixture && activateAuth != profile.AuthTestFixture {
			return fmt.Errorf("loopback/fixture target %q requires --authorization test-fixture (got %q)", host, activateAuth)
		}
		if !fixture && activateAuth == profile.AuthTestFixture {
			return fmt.Errorf("--authorization test-fixture needs a loopback or private --url; %q is public", host)
		}
		if p.Metadata.Adult() && !activateAllowAdult {
			return fmt.Errorf("profile %q is classified ADULT; pass --allow-adult once you are authorized to use adult content on this machine", activateID)
		}
		// "documented" means a human wrote down why this site may be used
		// (robots.txt, terms). That document cannot be generated from a fetch,
		// so refuse before spending any request on verification.
		if activateAuth == profile.AuthDocumented && activateEvidence == "" {
			return errors.New("--authorization documented requires a human-written --evidence document")
		}

		target := p
		if fixture {
			// This copy is used for the fetch chain only. The stored decision
			// never gains allow_private_hosts from activation.
			target.Limits.AllowPrivateHosts = true
		}
		if activateProxy != "" {
			// Same escape hatch as "profiles verify": sites that refuse this
			// machine's egress IP outright (a plain 403 on the series page, not
			// a captcha or a login wall) can only be verified through the
			// proxy the user already uses for downloads. The proxy is a
			// transport, never an authorization: it does not bypass a captcha,
			// a login wall, an age gate or a paywall, and the fetch chain that
			// must pass is exactly the anonymous one.
			if err := http.SetProxy(activateProxy); err != nil {
				return err
			}
		}
		ev, err := verifyProfile(target, seriesURL, activateChapters, activateImages, fixture)
		if err != nil {
			return fmt.Errorf("verification failed, profile left disabled: %w", err)
		}
		verification := profile.VerifyFixture
		if ev.Kind == "live" {
			verification = profile.VerifyLive
		}
		if verification != profile.VerifyLive && activateAuth != profile.AuthTestFixture {
			return fmt.Errorf("evidence kind %q cannot enable a profile as %s", ev.Kind, verification)
		}

		evidenceDir := filepath.Join(filepath.Dir(profile.StorePath()), "evidence")
		verifyPath := activateVerifyEvid
		if verifyPath == "" {
			verifyPath = filepath.Join(evidenceDir, p.ID+".json")
		}
		if err := writeEvidence(verifyPath, ev); err != nil {
			return err
		}
		verifySum, err := fileSHA256(verifyPath)
		if err != nil {
			return err
		}

		authPath := activateEvidence
		if authPath == "" {
			switch activateAuth {
			case profile.AuthDocumented:
				return errors.New("--authorization documented requires a human-written --evidence document")
			case profile.AuthNotRequired:
				authPath = filepath.Join(evidenceDir, p.ID+".authorization.json")
				rec := map[string]any{
					"profile_id":    p.ID,
					"authorization": profile.AuthNotRequired,
					"basis":         "anonymous-public-access",
					"kind":          ev.Kind,
					"url":           seriesURL,
					"checked_at":    time.Now().UTC().Format(time.RFC3339),
					"note":          "Fetch chain completed anonymously over public HTTP: no login, paywall or captcha was used. Recorded automatically by profiles activate.",
				}
				if err := writeJSONFile(authPath, rec); err != nil {
					return err
				}
			case profile.AuthTestFixture:
				authPath = filepath.Join(evidenceDir, p.ID+".authorization.json")
				rec := map[string]any{
					"profile_id":    p.ID,
					"authorization": profile.AuthTestFixture,
					"basis":         "local-test-fixture",
					"kind":          ev.Kind,
					"url":           seriesURL,
					"checked_at":    time.Now().UTC().Format(time.RFC3339),
					"note":          "Loopback/private fixture server used for tests. This is not a live site.",
				}
				if err := writeJSONFile(authPath, rec); err != nil {
					return err
				}
			}
		}
		authSum, err := evidenceFileHash(authPath)
		if err != nil {
			return fmt.Errorf("authorization evidence: %w", err)
		}

		path := profile.StorePath()
		ov, err := profile.LoadOverlay(path)
		if err != nil {
			return err
		}
		d := decisionFor(ov, p.ID)
		d.Authorization = activateAuth
		d.Verification = verification
		d.Enabled = boolPtr(true)
		d.Evidence = absPath(authPath)
		d.EvidenceSHA256 = authSum
		d.VerificationEvidence = absPath(verifyPath)
		d.VerificationSHA256 = verifySum
		d.Note = activateNote
		d.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		if err := ov.Set(p.ID, d); err != nil {
			return err
		}
		// Validate the whole resulting bundle before touching disk: a store
		// that would enable an unverified profile must fail here.
		if _, err := ov.Apply(base, path); err != nil {
			return err
		}
		if activateDryRun {
			if profilesJSON {
				return json.NewEncoder(os.Stdout).Encode(map[string]any{"dry_run": true, "evidence": ev, "decision": d})
			}
			fmt.Printf("dry-run: would enable %s (%s, %s)\n", p.ID, activateAuth, verification)
			return nil
		}
		if err := ov.Save(path); err != nil {
			return err
		}
		if profilesJSON {
			return json.NewEncoder(os.Stdout).Encode(map[string]any{
				"enabled":                p.ID,
				"authorization":          activateAuth,
				"verification":           verification,
				"evidence":               ev,
				"verification_evidence":  absPath(verifyPath),
				"authorization_evidence": absPath(authPath),
				"store":                  path,
			})
		}
		fmt.Printf("activated %s (%s, %s)\n", p.ID, activateAuth, verification)
		fmt.Printf("verification %s\n", cleanText(ev.Title))
		fmt.Printf("chapters     %d, pages %d, images_ok %d\n", ev.Chapters, ev.Pages, ev.ImagesOK)
		fmt.Printf("evidence     %s\n", absPath(verifyPath))
		fmt.Printf("authorization %s\n", absPath(authPath))
		fmt.Printf("store        %s\n", path)
		return nil
	},
}

// loadProfileBase returns the bundle without the local overlay applied: the
// activation path needs the pristine profiles to hand to Overlay.Apply, and it
// must honour --file for tests and bundle validation.
func loadProfileBase() (*profile.Set, error) {
	if profilesFile != "" {
		return profile.LoadFile(profilesFile)
	}
	return profile.Embedded()
}

// writeJSONFile writes indented JSON atomically enough for an evidence artifact.
func writeJSONFile(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, raw, 0o644)
}

func init() {
	profilesActivateCmd.Flags().StringVar(&activateID, "id", "", "profile_id to activate")
	profilesActivateCmd.Flags().StringVar(&activateURL, "url", "", "series URL to verify (default: profile base_url)")
	profilesActivateCmd.Flags().StringVar(&activateAuth, "authorization", "", "documented, not-required or test-fixture")
	profilesActivateCmd.Flags().IntVar(&activateChapters, "chapters", 1, "number of chapters to try (1-3)")
	profilesActivateCmd.Flags().IntVar(&activateImages, "images", 2, "number of images to download (1-5)")
	profilesActivateCmd.Flags().BoolVar(&activateFixture, "fixture", false, "mark the run as offline fixture evidence (required for private hosts)")
	profilesActivateCmd.Flags().StringVar(&activateEvidence, "evidence", "", "authorization evidence file (required for documented)")
	profilesActivateCmd.Flags().StringVar(&activateVerifyEvid, "verification-evidence", "", "verification evidence output path")
	profilesActivateCmd.Flags().StringVar(&activateNote, "note", "", "free-form note kept with the decision")
	profilesActivateCmd.Flags().BoolVar(&activateDryRun, "dry-run", false, "validate without writing the store")
	profilesActivateCmd.Flags().StringVar(&activateProxy, "proxy", "", "route every verification request through this proxy (http, https, socks5 or socks5h)")
	profilesActivateCmd.Flags().BoolVar(&activateAllowAdult, "allow-adult", false,
		"acknowledge that you are authorized to use adult content (required for ADULT-rated profiles)")
	profilesCmd.AddCommand(profilesActivateCmd)
}
