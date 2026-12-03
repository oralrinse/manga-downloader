// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// Configuration precedence, from strongest to weakest:
//
//  1. an explicitly set CLI flag
//  2. an environment variable (MANGA_DOWNLOADER_<NAME>)
//  3. the config file (--config, MANGA_DOWNLOADER_CONFIG, or
//     <user-config-dir>/manga-downloader/config.json)
//  4. the flag default (the historical behaviour)
//
// The file is plain JSON and deliberately small: only the settings whose
// defaults are unhelpful for a long-lived install (output directory,
// concurrency, retries, timeout, proxy, BAC). Everything else keeps its flag.
//
// Credentials are never stored in it: a proxy URL carrying user:password is
// rejected with a pointer to the environment variable, and the BAC token is
// referenced by file path only (the same --bac-token-file the CLI takes).
const (
	configEnvVar   = "MANGA_DOWNLOADER_CONFIG"
	envPrefix      = "MANGA_DOWNLOADER_"
	configFilePerm = 0o600
)

// configFile describes the on-disk format. Pointers distinguish "absent" from
// "zero", so a config entry of 0 (retries: 0) is still applied.
type configFile struct {
	OutputDir        string         `json:"output_dir,omitempty"`
	Concurrency      *int           `json:"concurrency,omitempty"`
	ConcurrencyPages *int           `json:"concurrency_pages,omitempty"`
	Retries          *int           `json:"retries,omitempty"`
	Timeout          string         `json:"timeout,omitempty"`
	Proxy            string         `json:"proxy,omitempty"`
	BAC              *bacFileConfig `json:"bac,omitempty"`
}

type bacFileConfig struct {
	Enabled   *bool  `json:"enabled,omitempty"`
	URL       string `json:"url,omitempty"`
	TokenFile string `json:"token_file,omitempty"`
	Render    string `json:"render,omitempty"`
}

// configFileFlag is bound to --config.
var configFileFlag string

// explicitConfigPath reports the config path and whether the user named it
// (which turns "missing" into an error instead of a silent default).
func explicitConfigPath(cmd *cobra.Command) (path string, explicit bool) {
	if cmd != nil {
		if flag := cmd.Flag("config"); flag != nil && flag.Changed {
			return strings.TrimSpace(configFileFlag), true
		}
	}
	if v := strings.TrimSpace(configFileFlag); v != "" {
		return v, true
	}
	if v := strings.TrimSpace(os.Getenv(configEnvVar)); v != "" {
		return v, true
	}
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "manga-downloader", "config.json"), false
	}
	return "", false
}

// loadConfigFile reads path. A missing implicit file is "no config", not an
// error; a missing explicit file is an error so a typo is not ignored.
func loadConfigFile(path string, explicit bool) (*configFile, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		if explicit {
			return nil, fmt.Errorf("config file %q does not exist", path)
		}
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading config file %q: %w", path, err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return &configFile{}, nil
	}

	var cfg configFile
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("config file %q is not valid JSON: %w", path, err)
	}
	if dec.More() {
		return nil, fmt.Errorf("config file %q has trailing data after the JSON object", path)
	}
	if cfg.Proxy != "" {
		u, err := url.Parse(cfg.Proxy)
		if err != nil {
			return nil, fmt.Errorf("config file %q: invalid proxy %q: %w", path, cfg.Proxy, err)
		}
		if u.User != nil {
			return nil, fmt.Errorf("config file %q: the proxy URL contains credentials; storing them in plaintext is not allowed. Use --proxy or %sPROXY instead", path, envPrefix)
		}
	}
	if cfg.BAC != nil && cfg.BAC.TokenFile != "" {
		// Only the path is stored; reject a token accidentally pasted here.
		if looksLikeToken(cfg.BAC.TokenFile) {
			return nil, fmt.Errorf("config file %q: bac.token_file must be a path, not a token; point it at the daemon.json file", path)
		}
	}

	return &cfg, nil
}

// looksLikeToken catches the common "pasted a bearer token" mistake without
// guessing too hard: a path normally contains a separator, a token does not.
func looksLikeToken(value string) bool {
	if strings.ContainsAny(value, `/\`) {
		return false
	}
	return len(value) > 40
}

func envValue(name string) (string, bool) {
	value, ok := os.LookupEnv(envPrefix + name)
	if !ok {
		return "", false
	}
	value = strings.TrimSpace(value)
	return value, value != ""
}

func flagIsSet(cmd *cobra.Command, name string) bool {
	if cmd == nil {
		return false
	}
	if flag := cmd.Flag(name); flag != nil {
		return flag.Changed
	}
	return false
}

func envInt(name string, min, max int) (int, bool, error) {
	raw, ok := envValue(name)
	if !ok {
		return 0, false, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, true, fmt.Errorf("%s must be an integer, got %q", envPrefix+name, raw)
	}
	if value < min || value > max {
		return 0, true, fmt.Errorf("%s must be between %d and %d, got %d", envPrefix+name, min, max, value)
	}
	return value, true, nil
}

func configInt(name string, value *int, min, max int) (int, bool, error) {
	if value == nil {
		return 0, false, nil
	}
	if *value < min || *value > max {
		return 0, true, fmt.Errorf("config file: %s must be between %d and %d, got %d", name, min, max, *value)
	}
	return *value, true, nil
}

// applyConfig resolves every configurable setting and writes it into the
// package-level settings the download path already uses. It is the root
// command's PreRunE, so it runs after flag parsing and before any work.
func applyConfig(cmd *cobra.Command) error {
	path, explicit := explicitConfigPath(cmd)
	cfg, err := loadConfigFile(path, explicit)
	if err != nil {
		return err
	}

	// output directory
	if !flagIsSet(cmd, "output-dir") {
		if v, ok := envValue("OUTPUT_DIR"); ok {
			settings.OutputDir = v
		} else if cfg != nil && cfg.OutputDir != "" {
			settings.OutputDir = cfg.OutputDir
		}
	}

	// concurrency (chapters)
	if !flagIsSet(cmd, "concurrency") {
		if v, ok, err := envInt("CONCURRENCY", 1, 5); err != nil {
			return err
		} else if ok {
			settings.MaxConcurrency.Chapters = uint8(v)
		} else if v, ok, err := configInt("concurrency", cfg.concurrency(), 1, 5); err != nil {
			return err
		} else if ok {
			settings.MaxConcurrency.Chapters = uint8(v)
		}
	}

	// concurrency (pages)
	if !flagIsSet(cmd, "concurrency-pages") {
		if v, ok, err := envInt("CONCURRENCY_PAGES", 1, 10); err != nil {
			return err
		} else if ok {
			settings.MaxConcurrency.Pages = uint8(v)
		} else if v, ok, err := configInt("concurrency_pages", cfg.pages(), 1, 10); err != nil {
			return err
		} else if ok {
			settings.MaxConcurrency.Pages = uint8(v)
		}
	}

	// retries
	if !flagIsSet(cmd, "retry") {
		if v, ok, err := envInt("RETRIES", 0, 3); err != nil {
			return err
		} else if ok {
			settings.Retry = uint8(v)
		} else if v, ok, err := configInt("retries", cfg.retries(), 0, 3); err != nil {
			return err
		} else if ok {
			settings.Retry = uint8(v)
		}
	}

	// overall timeout
	if !flagIsSet(cmd, "timeout") {
		if raw, ok := envValue("TIMEOUT"); ok {
			d, err := parseConfigDuration(raw)
			if err != nil {
				return fmt.Errorf("%s must be a duration such as 90s or 2h, got %q", envPrefix+"TIMEOUT", raw)
			}
			overallTimeout = d
		} else if cfg != nil && cfg.Timeout != "" {
			d, err := parseConfigDuration(cfg.Timeout)
			if err != nil {
				return fmt.Errorf("config file: timeout must be a duration such as 90s or 2h, got %q", cfg.Timeout)
			}
			overallTimeout = d
		}
	}

	// proxy
	if !flagIsSet(cmd, "proxy") {
		if v, ok := envValue("PROXY"); ok {
			settings.Proxy = v
		} else if cfg != nil && cfg.Proxy != "" {
			settings.Proxy = cfg.Proxy
		}
	}

	// BAC rendering
	if !flagIsSet(cmd, "bac") {
		if raw, ok := envValue("BAC"); ok {
			enabled, err := strconv.ParseBool(raw)
			if err != nil {
				return fmt.Errorf("%s must be true or false, got %q", envPrefix+"BAC", raw)
			}
			bacEnabled = enabled
		} else if cfg != nil && cfg.BAC != nil && cfg.BAC.Enabled != nil {
			bacEnabled = *cfg.BAC.Enabled
		}
	}
	if !flagIsSet(cmd, "bac-url") {
		if v, ok := envValue("BAC_URL"); ok {
			bacURL = v
		} else if cfg != nil && cfg.BAC != nil && cfg.BAC.URL != "" {
			bacURL = cfg.BAC.URL
		}
	}
	if !flagIsSet(cmd, "bac-token-file") {
		if v, ok := envValue("BAC_TOKEN_FILE"); ok {
			bacTokenFile = v
		} else if cfg != nil && cfg.BAC != nil && cfg.BAC.TokenFile != "" {
			bacTokenFile = cfg.BAC.TokenFile
		}
	}
	if !flagIsSet(cmd, "bac-render") {
		if v, ok := envValue("BAC_RENDER"); ok {
			bacRender = v
		} else if cfg != nil && cfg.BAC != nil && cfg.BAC.Render != "" {
			bacRender = cfg.BAC.Render
		}
	}

	return nil
}

func (c *configFile) concurrency() *int {
	if c == nil {
		return nil
	}
	return c.Concurrency
}

func (c *configFile) pages() *int {
	if c == nil {
		return nil
	}
	return c.ConcurrencyPages
}

func (c *configFile) retries() *int {
	if c == nil {
		return nil
	}
	return c.Retries
}

func parseConfigDuration(raw string) (time.Duration, error) {
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, err
	}
	if d < 0 {
		return 0, fmt.Errorf("duration must not be negative")
	}
	return d, nil
}

// configPathForReport is used by the report/docs to name the default location
// without duplicating the platform logic.
func configPathForReport() string {
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "manga-downloader", "config.json")
	}
	return "manga-downloader.json"
}

// writeConfigFile is used by tests and by documentation examples; the CLI has
// no "config init" command (out of scope for this change).
func writeConfigFile(path string, cfg configFile) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), configFilePerm)
}
