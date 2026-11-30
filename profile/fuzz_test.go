// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package profile

import (
	"encoding/json"
	"testing"
)

// FuzzParse ensures untrusted profile bundles never panic the loader.
func FuzzParse(f *testing.F) {
	valid, err := json.Marshal(Bundle{SchemaVersion: 1, Profiles: []Profile{sample()}})
	if err != nil {
		f.Fatal(err)
	}
	f.Add(valid)
	f.Add([]byte("{}"))
	f.Add([]byte("not gzip"))
	f.Add([]byte(`{"schema_version":1}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		set, err := Parse(data)
		if err != nil {
			return
		}
		if set == nil {
			t.Fatal("nil set without an error")
		}
		for _, p := range set.Profiles {
			if p.Enabled && (p.VerificationStatus == VerifyUnverified || p.AuthorizationStatus == AuthUnknown) {
				t.Fatalf("enabled without authorization: %s", p.ID)
			}
		}
	})
}
