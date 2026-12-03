// Package content holds the content-classification vocabulary shared by the
// offline catalog and the declarative profile system.
//
// The point of this package is separation of concerns. Three independent
// questions used to be collapsed into one boolean (`nsfw`):
//
//   - what does the site publish?          -> ContentRating
//   - what does it demand from a visitor?  -> AgeGate
//   - does it answer at all, and how?      -> AccessStatus
//
// Keeping them apart is what lets an ADULT site with PUBLIC access be treated
// as a technically usable resource, and a GENERAL site behind a login be
// treated as unusable, without either label implying the other. Nothing here
// performs I/O, reads configuration, or decides whether a download is allowed:
// classification is metadata, authorization is a separate, explicit decision.
package content

import (
	"fmt"
	"strings"
)

// ContentRating describes what a site publishes. GENERAL is the upstream
// "not labelled NSFW" value, not a content inspection, and UNKNOWN means the
// source said nothing at all — it is never a synonym for ADULT.
const (
	General = "GENERAL"
	Teen    = "TEEN"
	Adult   = "ADULT"
	Unknown = "UNKNOWN"
)

// AgeGate describes what the site asks of a visitor before showing content.
const (
	AgeNone       = "NONE"
	AgeSelfAttest = "SELF_ATTEST"
	AgeVerified   = "VERIFIED_AGE"
	AgeLogin      = "LOGIN_REQUIRED"
	AgeUnknown    = "UNKNOWN"
)

// AccessStatus describes reachability only.
const (
	AccessPublic  = "PUBLIC"
	AccessConsent = "CONSENT_REQUIRED"
	AccessLogin   = "LOGIN_REQUIRED"
	AccessPaywall = "PAYWALL"
	AccessCaptcha = "CAPTCHA"
	AccessWAF     = "WAF_BLOCKED"
	AccessDead    = "DEAD"
	AccessUnknown = "UNKNOWN"
)

var ratingSet = map[string]string{
	General: General, Teen: Teen, Adult: Adult, Unknown: Unknown,
}

var ageGateSet = map[string]string{
	AgeNone: AgeNone, AgeSelfAttest: AgeSelfAttest, AgeVerified: AgeVerified,
	AgeLogin: AgeLogin, AgeUnknown: AgeUnknown,
}

var accessSet = map[string]string{
	AccessPublic: AccessPublic, AccessConsent: AccessConsent, AccessLogin: AccessLogin,
	AccessPaywall: AccessPaywall, AccessCaptcha: AccessCaptcha, AccessWAF: AccessWAF,
	AccessDead: AccessDead, AccessUnknown: AccessUnknown,
}

// Rating resolves a content classification. An explicit, recognised value
// wins; otherwise the upstream boolean label decides. An unrecognised explicit
// value is ignored rather than honoured, so a typo in an old snapshot cannot
// silently reclassify a site.
func Rating(explicit string, nsfw bool) string {
	if v, ok := ratingSet[normalize(explicit)]; ok {
		return v
	}
	if nsfw {
		return Adult
	}
	return General
}

// AgeGate normalises an age-gate posture, defaulting to UNKNOWN: an absence of
// evidence is not evidence of absence.
func AgeGate(v string) string {
	if got, ok := ageGateSet[normalize(v)]; ok {
		return got
	}
	return AgeUnknown
}

// Access normalises an access posture, defaulting to UNKNOWN.
func Access(v string) string {
	if got, ok := accessSet[normalize(v)]; ok {
		return got
	}
	return AccessUnknown
}

// AccessFromCheck derives an access posture from an archived check result: the
// status string used by the catalog ("ok", "login", "captcha", "parked",
// "error", "http_<code>") plus the HTTP code when one was recorded. It never
// invents a posture it cannot justify; anything unexplained stays UNKNOWN.
func AccessFromCheck(status string, code *int) string {
	switch normalize(status) {
	case "OK":
		return AccessPublic
	case "PARKED":
		return AccessDead
	case "LOGIN":
		return AccessLogin
	case "CAPTCHA":
		return AccessCaptcha
	case "ERROR":
		return AccessUnknown
	}
	if code == nil && strings.HasPrefix(strings.ToLower(status), "http_") {
		var n int
		if _, err := fmt.Sscanf(strings.ToLower(status), "http_%d", &n); err == nil {
			code = &n
		}
	}
	if code == nil {
		return AccessUnknown
	}
	switch c := *code; {
	case c == 401 || c == 403 || c == 451:
		return AccessWAF
	case c == 402:
		return AccessPaywall
	case c == 404 || c == 410:
		return AccessDead
	case c == 429:
		return AccessCaptcha
	case c >= 500:
		return AccessUnknown
	case c >= 200 && c < 300:
		return AccessPublic
	}
	return AccessUnknown
}

// IsAdult reports whether a classification is the adult one. Callers must use
// it for labelling and consent, never as a stand-in for "cannot be fetched".
func IsAdult(rating string) bool { return normalize(rating) == Adult }

func normalize(v string) string { return strings.ToUpper(strings.TrimSpace(v)) }
