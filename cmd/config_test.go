// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/elboletaire/manga-downloader/bac"
)

// resetConfigFlags puts every configurable flag back to its default and clears
// Changed, so one test's CLI flags cannot leak into the next one.
func resetConfigFlags() {
	for _, name := range []string{
		"config", "output-dir", "concurrency", "concurrency-pages",
		"retry", "timeout", "proxy", "bac", "bac-url", "bac-token-file", "bac-render",
	} {
		flag := rootCmd.Flag(name)
		if flag == nil {
			continue
		}
		_ = flag.Value.Set(flag.DefValue)
		flag.Changed = false
	}
	overallTimeout = 0
	bacEnabled = false
	bacURL = bac.DefaultURL
	bacTokenFile = ""
	bacRender = ""
}

// clearConfigEnvironment unsets every MANGA_DOWNLOADER_* variable applyConfig
// reads, so the developer's shell cannot make these tests flaky.
func clearConfigEnvironment(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"CONFIG", "OUTPUT_DIR", "CONCURRENCY", "CONCURRENCY_PAGES", "RETRIES",
		"TIMEOUT", "PROXY", "BAC", "BAC_URL", "BAC_TOKEN_FILE", "BAC_RENDER",
	} {
		t.Setenv(envPrefix+name, "")
	}
}

func setupConfigTest(t *testing.T) {
	t.Helper()
	resetConfigFlags()
	t.Cleanup(resetConfigFlags)
	clearConfigEnvironment(t)
}

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("writing test config: %s", err)
	}
	return path
}

func useConfig(t *testing.T, path string) {
	t.Helper()
	if err := rootCmd.PersistentFlags().Set("config", path); err != nil {
		t.Fatalf("setting --config: %s", err)
	}
}

func setRootFlag(t *testing.T, name, value string) {
	t.Helper()
	if rootCmd.Flags().Lookup(name) != nil {
		if err := rootCmd.Flags().Set(name, value); err != nil {
			t.Fatalf("setting --%s: %s", name, err)
		}
		return
	}
	if err := rootCmd.PersistentFlags().Set(name, value); err != nil {
		t.Fatalf("setting --%s: %s", name, err)
	}
}

func TestApplyConfigFileValues(t *testing.T) {
	setupConfigTest(t)
	useConfig(t, writeConfig(t, `{
		"output_dir": "/tmp/from-config",
		"concurrency": 2,
		"concurrency_pages": 4,
		"retries": 3,
		"timeout": "90s",
		"proxy": "socks5h://127.0.0.1:10808",
		"bac": {"enabled": true, "url": "http://127.0.0.1:9999", "token_file": "/tmp/daemon.json", "render": "https://example.com/"}
	}`))

	if err := applyConfig(rootCmd); err != nil {
		t.Fatalf("applyConfig: %s", err)
	}

	if settings.OutputDir != "/tmp/from-config" {
		t.Errorf("OutputDir = %q, want /tmp/from-config", settings.OutputDir)
	}
	if settings.MaxConcurrency.Chapters != 2 {
		t.Errorf("MaxConcurrency.Chapters = %d, want 2", settings.MaxConcurrency.Chapters)
	}
	if settings.MaxConcurrency.Pages != 4 {
		t.Errorf("MaxConcurrency.Pages = %d, want 4", settings.MaxConcurrency.Pages)
	}
	if settings.Retry != 3 {
		t.Errorf("Retry = %d, want 3", settings.Retry)
	}
	if overallTimeout.String() != "1m30s" {
		t.Errorf("overallTimeout = %s, want 1m30s", overallTimeout)
	}
	if settings.Proxy != "socks5h://127.0.0.1:10808" {
		t.Errorf("Proxy = %q", settings.Proxy)
	}
	if !bacEnabled || bacURL != "http://127.0.0.1:9999" || bacTokenFile != "/tmp/daemon.json" || bacRender != "https://example.com/" {
		t.Errorf("BAC = enabled=%t url=%q token=%q render=%q", bacEnabled, bacURL, bacTokenFile, bacRender)
	}
}

func TestApplyConfigEnvironmentBeatsFile(t *testing.T) {
	setupConfigTest(t)
	useConfig(t, writeConfig(t, `{
		"output_dir": "/tmp/from-config",
		"concurrency": 2,
		"concurrency_pages": 4,
		"retries": 3,
		"timeout": "90s",
		"proxy": "socks5h://127.0.0.1:10808",
		"bac": {"enabled": true, "url": "http://127.0.0.1:9999", "token_file": "/tmp/daemon.json", "render": "https://config.example/"}
	}`))

	t.Setenv("MANGA_DOWNLOADER_OUTPUT_DIR", "/tmp/from-env")
	t.Setenv("MANGA_DOWNLOADER_CONCURRENCY", "3")
	t.Setenv("MANGA_DOWNLOADER_CONCURRENCY_PAGES", "6")
	t.Setenv("MANGA_DOWNLOADER_RETRIES", "1")
	t.Setenv("MANGA_DOWNLOADER_TIMEOUT", "45s")
	t.Setenv("MANGA_DOWNLOADER_PROXY", "http://127.0.0.1:8080")
	t.Setenv("MANGA_DOWNLOADER_BAC", "false")
	t.Setenv("MANGA_DOWNLOADER_BAC_URL", "http://127.0.0.1:7777")
	t.Setenv("MANGA_DOWNLOADER_BAC_TOKEN_FILE", "/tmp/env-daemon.json")
	t.Setenv("MANGA_DOWNLOADER_BAC_RENDER", "https://env.example/")

	if err := applyConfig(rootCmd); err != nil {
		t.Fatalf("applyConfig: %s", err)
	}

	if settings.OutputDir != "/tmp/from-env" {
		t.Errorf("OutputDir = %q, want /tmp/from-env", settings.OutputDir)
	}
	if settings.MaxConcurrency.Chapters != 3 {
		t.Errorf("MaxConcurrency.Chapters = %d, want 3", settings.MaxConcurrency.Chapters)
	}
	if settings.MaxConcurrency.Pages != 6 {
		t.Errorf("MaxConcurrency.Pages = %d, want 6", settings.MaxConcurrency.Pages)
	}
	if settings.Retry != 1 {
		t.Errorf("Retry = %d, want 1", settings.Retry)
	}
	if overallTimeout.String() != "45s" {
		t.Errorf("overallTimeout = %s, want 45s", overallTimeout)
	}
	if settings.Proxy != "http://127.0.0.1:8080" {
		t.Errorf("Proxy = %q", settings.Proxy)
	}
	if bacEnabled {
		t.Error("bacEnabled = true, the environment said false")
	}
	if bacURL != "http://127.0.0.1:7777" || bacTokenFile != "/tmp/env-daemon.json" || bacRender != "https://env.example/" {
		t.Errorf("BAC = url=%q token=%q render=%q", bacURL, bacTokenFile, bacRender)
	}
}

func TestApplyConfigCLIBeatsEnvironment(t *testing.T) {
	setupConfigTest(t)
	useConfig(t, writeConfig(t, `{"output_dir": "/tmp/from-config"}`))
	t.Setenv("MANGA_DOWNLOADER_OUTPUT_DIR", "/tmp/from-env")
	t.Setenv("MANGA_DOWNLOADER_CONCURRENCY", "3")
	t.Setenv("MANGA_DOWNLOADER_RETRIES", "3")

	setRootFlag(t, "output-dir", "/tmp/from-flag")
	setRootFlag(t, "concurrency", "4")
	setRootFlag(t, "retry", "0")

	if err := applyConfig(rootCmd); err != nil {
		t.Fatalf("applyConfig: %s", err)
	}

	if settings.OutputDir != "/tmp/from-flag" {
		t.Errorf("OutputDir = %q, want /tmp/from-flag", settings.OutputDir)
	}
	if settings.MaxConcurrency.Chapters != 4 {
		t.Errorf("MaxConcurrency.Chapters = %d, want 4", settings.MaxConcurrency.Chapters)
	}
	if settings.Retry != 0 {
		t.Errorf("Retry = %d, want 0 (explicitly set on the CLI)", settings.Retry)
	}
}

func TestApplyConfigExplicitMissingFileFails(t *testing.T) {
	setupConfigTest(t)
	useConfig(t, filepath.Join(t.TempDir(), "absent.json"))

	err := applyConfig(rootCmd)
	if err == nil {
		t.Fatal("applyConfig succeeded with a missing --config file")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Errorf("error = %q, want it to mention \"does not exist\"", err)
	}
}

func TestApplyConfigInvalidJSONFails(t *testing.T) {
	setupConfigTest(t)
	useConfig(t, writeConfig(t, `{not json`))

	err := applyConfig(rootCmd)
	if err == nil {
		t.Fatal("applyConfig succeeded with invalid JSON")
	}
	if !strings.Contains(err.Error(), "not valid JSON") {
		t.Errorf("error = %q, want the invalid-JSON message", err)
	}
}

func TestApplyConfigUnknownFieldFails(t *testing.T) {
	setupConfigTest(t)
	useConfig(t, writeConfig(t, `{"output_dir": "/tmp/x", "bogus": 1}`))

	err := applyConfig(rootCmd)
	if err == nil {
		t.Fatal("applyConfig accepted an unknown config key")
	}
	if !strings.Contains(err.Error(), "unknown field") {
		t.Errorf("error = %q, want it to name the unknown field", err)
	}
}

func TestApplyConfigRejectsProxyCredentials(t *testing.T) {
	setupConfigTest(t)
	useConfig(t, writeConfig(t, `{"proxy": "http://user:secret@127.0.0.1:8080"}`))

	err := applyConfig(rootCmd)
	if err == nil {
		t.Fatal("applyConfig accepted a proxy URL with embedded credentials")
	}
	if !strings.Contains(err.Error(), "credentials") {
		t.Errorf("error = %q, want it to refuse plaintext credentials", err)
	}
	if settings.Proxy != "" {
		t.Errorf("Proxy = %q, want it to stay unset on rejection", settings.Proxy)
	}
}

func TestApplyConfigRejectsPastedToken(t *testing.T) {
	setupConfigTest(t)
	useConfig(t, writeConfig(t, `{"bac": {"token_file": "abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG"}}`))

	err := applyConfig(rootCmd)
	if err == nil {
		t.Fatal("applyConfig accepted a token in bac.token_file")
	}
	if !strings.Contains(err.Error(), "path, not a token") {
		t.Errorf("error = %q, want it to demand a file path", err)
	}
}

func TestApplyConfigValidatesRanges(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{"concurrency too high", `{"concurrency": 99}`, "between 1 and 5"},
		{"pages too high", `{"concurrency_pages": 99}`, "between 1 and 10"},
		{"retries too high", `{"retries": 9}`, "between 0 and 3"},
		{"bad timeout", `{"timeout": "soon"}`, "duration"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setupConfigTest(t)
			useConfig(t, writeConfig(t, tc.body))
			err := applyConfig(rootCmd)
			if err == nil {
				t.Fatalf("applyConfig accepted %s", tc.body)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestApplyConfigBadEnvironmentReportsVariable(t *testing.T) {
	setupConfigTest(t)
	useConfig(t, writeConfig(t, `{}`))
	t.Setenv("MANGA_DOWNLOADER_CONCURRENCY", "many")

	err := applyConfig(rootCmd)
	if err == nil {
		t.Fatal("applyConfig accepted a non-numeric concurrency")
	}
	if !strings.Contains(err.Error(), "MANGA_DOWNLOADER_CONCURRENCY") {
		t.Errorf("error = %q, want it to name the environment variable", err)
	}
}

func TestApplyConfigEmptyFileKeepsDefaults(t *testing.T) {
	setupConfigTest(t)
	useConfig(t, writeConfig(t, ""))

	if err := applyConfig(rootCmd); err != nil {
		t.Fatalf("applyConfig: %s", err)
	}
	if settings.OutputDir != "./" {
		t.Errorf("OutputDir = %q, want the flag default ./", settings.OutputDir)
	}
	if settings.MaxConcurrency.Chapters != 5 || settings.MaxConcurrency.Pages != 10 {
		t.Errorf("concurrency = %d/%d, want 5/10", settings.MaxConcurrency.Chapters, settings.MaxConcurrency.Pages)
	}
	if settings.Retry != 1 || overallTimeout != 0 {
		t.Errorf("retry/timeout = %d/%s, want 1/0", settings.Retry, overallTimeout)
	}
	if settings.Proxy != "" || bacEnabled {
		t.Errorf("proxy/bac = %q/%t, want unset", settings.Proxy, bacEnabled)
	}
}

func TestExplicitConfigPathFromEnvironment(t *testing.T) {
	setupConfigTest(t)
	path := writeConfig(t, "{}")
	t.Setenv(envPrefix+"CONFIG", path)

	got, explicit := explicitConfigPath(rootCmd)
	if !explicit || got != path {
		t.Errorf("explicitConfigPath = (%q, %t), want (%q, true)", got, explicit, path)
	}
}

func TestLooksLikeToken(t *testing.T) {
	cases := map[string]bool{
		"/home/user/.config/bac/daemon.json":          false,
		`C:\Users\user\daemon.json`:                   false,
		"short":                                       false,
		"abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG": true,
	}
	for value, want := range cases {
		if got := looksLikeToken(value); got != want {
			t.Errorf("looksLikeToken(%q) = %t, want %t", value, got, want)
		}
	}
}
