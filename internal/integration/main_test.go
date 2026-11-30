// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package integration

import (
	"os"
	"testing"

	mangahttp "github.com/elboletaire/manga-downloader/http"
)

// TestMain opts this package into loopback HTTP. Every test here serves its
// pages from a 127.0.0.1 httptest server, and the production dialer
// deliberately refuses non-public targets (P13-M1 D-01). The opt-in is applied
// once for the binary: this package never contacts a real host, so there is no
// window in which the relaxation could reach a public site.
func TestMain(m *testing.M) {
	mangahttp.SetAllowPrivateHosts(true)

	os.Exit(m.Run())
}
