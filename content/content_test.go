package content

import "testing"

func TestRating(t *testing.T) {
	cases := []struct {
		explicit string
		nsfw     bool
		want     string
	}{
		{"", false, General},
		{"", true, Adult},
		{"adult", false, Adult},
		{" general ", true, General},
		{"TEEN", true, Teen},
		{"bogus", true, Adult},    // unrecognised explicit value is ignored
		{"bogus", false, General}, // ... so the upstream label still decides
	}
	for _, c := range cases {
		if got := Rating(c.explicit, c.nsfw); got != c.want {
			t.Errorf("Rating(%q,%v) = %q, want %q", c.explicit, c.nsfw, got, c.want)
		}
	}
}

func TestAgeGateAndAccessNormalise(t *testing.T) {
	if got := AgeGate(" self_attest "); got != AgeSelfAttest {
		t.Errorf("AgeGate = %q", got)
	}
	if got := AgeGate("nonsense"); got != AgeUnknown {
		t.Errorf("AgeGate nonsense = %q", got)
	}
	if got := Access("waf_blocked"); got != AccessWAF {
		t.Errorf("Access = %q", got)
	}
	if got := Access(""); got != AccessUnknown {
		t.Errorf("Access empty = %q", got)
	}
}

func TestAccessFromCheck(t *testing.T) {
	code := func(n int) *int { return &n }
	cases := []struct {
		status string
		code   *int
		want   string
	}{
		{"ok", code(200), AccessPublic},
		{"ok", nil, AccessPublic},
		{"parked", code(200), AccessDead},
		{"login", code(200), AccessLogin},
		{"captcha", code(200), AccessCaptcha},
		{"error", nil, AccessUnknown},
		{"", code(403), AccessWAF},
		{"", code(451), AccessWAF},
		{"", code(402), AccessPaywall},
		{"", code(404), AccessDead},
		{"", code(429), AccessCaptcha},
		{"", code(503), AccessUnknown},
		{"", code(204), AccessPublic},
		{"", nil, AccessUnknown},
	}
	for _, c := range cases {
		if got := AccessFromCheck(c.status, c.code); got != c.want {
			t.Errorf("AccessFromCheck(%q,%v) = %q, want %q", c.status, c.code, got, c.want)
		}
	}
}

func TestIsAdult(t *testing.T) {
	if !IsAdult(Adult) || !IsAdult("adult") {
		t.Fatal("adult rating not detected")
	}
	for _, r := range []string{General, Teen, Unknown, ""} {
		if IsAdult(r) {
			t.Fatalf("%q treated as adult", r)
		}
	}
}
