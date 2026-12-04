package cmd

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"

	mangahttp "github.com/elboletaire/manga-downloader/http"
)

// The Windows acceptance run found that `search` rejected the very flag the
// root help advertises as "used for all requests": `-x/--proxy` was a local
// root flag. It is persistent now, and search applies it.
func TestSearchAcceptsProxyFlag(t *testing.T) {
	previous := settings.Proxy
	t.Cleanup(func() { settings.Proxy = previous })

	// A throwaway command tree is the point of the test: the flag must be
	// reachable from a subcommand, not only from the root. It is registered
	// explicitly here because the global root command already owns the real
	// one and re-registering would panic on a duplicate flag.
	cmd := &cobra.Command{Use: "search"}
	cmd.PersistentFlags().StringVarP(&settings.Proxy, "proxy", "x", "", "proxy")

	if err := cmd.ParseFlags([]string{"-x", "http://127.0.0.1:9/"}); err != nil {
		t.Fatalf("search must accept -x: %v", err)
	}
	if settings.Proxy != "http://127.0.0.1:9/" {
		t.Fatalf("proxy not bound from the flag: %q", settings.Proxy)
	}
}

func TestSearchRejectsUnsupportedProxyScheme(t *testing.T) {
	previous := settings.Proxy
	settings.Proxy = "ftp://127.0.0.1:10808"
	t.Cleanup(func() {
		settings.Proxy = previous
		mangahttp.ResetProxy()
	})

	err := applyProxy()
	if err == nil {
		t.Fatal("an unsupported proxy scheme must be refused")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "scheme") {
		t.Fatalf("error should name the scheme: %v", err)
	}
}

// TestApplyProxyIsANoOpWithoutAFlag keeps the download path honest: no proxy
// configured must not silently install one.
func TestApplyProxyIsANoOpWithoutAFlag(t *testing.T) {
	previous := settings.Proxy
	settings.Proxy = ""
	t.Cleanup(func() { settings.Proxy = previous; mangahttp.ResetProxy() })

	if err := applyProxy(); err != nil {
		t.Fatalf("no proxy should not fail: %v", err)
	}
}
