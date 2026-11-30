// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"os"
	"testing"

	"github.com/elboletaire/manga-downloader/http"
)

// TestMain opts every fixture server in this package into the net-guard dialer's
// loopback exception. Almost every grabber test serves its pages from
// httptest.NewServer (127.0.0.1), which the shared dialer refuses by default
// because a public page must never be able to reach the LAN. The exception is
// exactly what http.SetAllowPrivateHosts documents for test fixtures; it is
// process-wide but scoped to this test binary, so production behavior is
// unchanged and grabber's own URL policy (checkAllowedURL) still rejects
// private targets for non-fixture profiles.
func TestMain(m *testing.M) {
	http.SetAllowPrivateHosts(true)
	os.Exit(m.Run())
}
