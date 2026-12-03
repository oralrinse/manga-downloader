package catalog

import (
	"net/url"
	"sort"
	"strings"
)

// Filter selects sites for offline browsing.
type Filter struct {
	Query     string
	Language  string
	Ecosystem string
	Status    string

	// ContentRatings narrows the directory to one or more classifications
	// (GENERAL, TEEN, ADULT, UNKNOWN). Empty, or containing "all", means
	// every classification: the catalog is a complete directory, not a
	// pre-filtered feed, so adult sites are listed like any other.
	ContentRatings []string
	// IncludeUnknown keeps UNKNOWN-classified sites when ContentRatings
	// names concrete classes. It has no effect on an unfiltered search.
	IncludeUnknown bool
	// IncludeNSFW is the pre-classification switch. It is retained so old
	// callers keep compiling and keep working, but it can no longer drop
	// anything: adult sites are included by default now.
	IncludeNSFW bool
	Limit       int
}

// matchRating reports whether a site classification passes the filter. A bare
// "ALL" (or an empty entry) disables the rating filter entirely.
func (f Filter) matchRating(rating string) bool {
	if len(f.ContentRatings) == 0 {
		return true
	}
	for _, want := range f.ContentRatings {
		w := strings.ToUpper(strings.TrimSpace(want))
		if w == "" || w == "ALL" {
			return true
		}
		if w == rating {
			return true
		}
		if rating == ContentUnknown && f.IncludeUnknown {
			return true
		}
	}
	return false
}

const (
	defaultLimit = 20
	maxLimit     = 200
)

// Search returns matching sites sorted by usability and name. The result is
// always a copy; callers cannot mutate the catalog.
func (c *Catalog) Search(f Filter) []Site {
	q := strings.ToLower(strings.TrimSpace(f.Query))
	lang := strings.ToLower(strings.TrimSpace(f.Language))
	eco := strings.ToLower(strings.TrimSpace(f.Ecosystem))
	status := strings.ToLower(strings.TrimSpace(f.Status))
	limit := f.Limit
	if limit <= 0 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}

	out := make([]Site, 0, limit)
	for _, s := range c.Sites {
		if !f.matchRating(s.ContentRating) {
			continue
		}
		if status != "" && s.Status != status {
			continue
		}
		if lang != "" && !hasLangFold(s.Languages, lang) && !matchLang(s.Language, lang) {
			continue
		}
		if eco != "" && strings.ToLower(s.PrimaryEcosystem) != eco && !hasFold(s.Ecosystems, eco) {
			continue
		}
		if q != "" && !matchesQuery(s, q) {
			continue
		}
		out = append(out, s)
	}
	SortSites(out)
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

func hasLangFold(list []string, want string) bool {
	for _, item := range list {
		if matchLang(item, want) {
			return true
		}
	}
	return false
}

// matchLang treats a bare primary tag as a prefix: "zh" matches "zh-Hans".
func matchLang(tag, want string) bool {
	tag = strings.ToLower(strings.TrimSpace(tag))
	return tag == want || strings.HasPrefix(tag, want+"-")
}

func hasFold(list []string, want string) bool {
	for _, item := range list {
		if strings.ToLower(item) == want {
			return true
		}
	}
	return false
}

func matchesQuery(s Site, q string) bool {
	for _, field := range []string{s.Name, s.Domain, s.URL, s.Category, s.Region} {
		if strings.Contains(strings.ToLower(field), q) {
			return true
		}
	}
	for _, field := range s.Languages {
		if strings.Contains(strings.ToLower(field), q) {
			return true
		}
	}
	return false
}

// ByID looks up a site by its catalog id (for example "w00042").
func (c *Catalog) ByID(id string) (Site, bool) {
	id = strings.ToLower(strings.TrimSpace(id))
	for _, s := range c.Sites {
		if strings.ToLower(s.ID) == id {
			return s, true
		}
	}
	return Site{}, false
}

// ByDomain returns every site recorded for a domain (host, base domain, or a
// full URL). Duplicate domains are possible across ecosystems; callers get all
// of them so provenance is not lost.
func (c *Catalog) ByDomain(input string) []Site {
	host := normalizeHost(input)
	if host == "" {
		return nil
	}
	var out []Site
	for _, s := range c.Sites {
		if strings.EqualFold(s.Domain, host) || strings.EqualFold(s.BaseDomain, host) {
			out = append(out, s)
		}
	}
	SortSites(out)
	return out
}

func normalizeHost(input string) string {
	input = strings.TrimSpace(strings.ToLower(input))
	if input == "" {
		return ""
	}
	if strings.Contains(input, "://") {
		if u, err := url.Parse(input); err == nil {
			input = u.Hostname()
		}
	}
	if i := strings.IndexAny(input, "/?#"); i >= 0 {
		input = input[:i]
	}
	input = strings.TrimPrefix(input, "www.")
	return strings.TrimSuffix(input, ".")
}

// Stats is a small, display-friendly summary of the snapshot.
type Stats struct {
	SchemaVersion int            `json:"schema_version"`
	GeneratedAt   string         `json:"generated_at"`
	Digest        string         `json:"digest"`
	Sites         int            `json:"sites"`
	Rules         int            `json:"rules"`
	Repos         int            `json:"repos"`
	NSFW          int            `json:"nsfw"`
	ByContent     map[string]int `json:"by_content_rating"`
	ByAccess      map[string]int `json:"by_access_status"`
	ByAgeGate     map[string]int `json:"by_age_gate"`
	ByStatus      map[string]int `json:"by_status"`
	ByEcosystem   map[string]int `json:"by_ecosystem"`
	ByLanguage    map[string]int `json:"by_language"`
	ByRuleEco     map[string]int `json:"by_rule_ecosystem"`
	ByRuleFormat  map[string]int `json:"by_rule_format"`
}

// Stats computes aggregate counts once per call. The snapshot is small enough
// that caching is not worth the invalidation complexity.
func (c *Catalog) Stats() Stats {
	st := Stats{
		SchemaVersion: c.SchemaVersion,
		GeneratedAt:   c.GeneratedAt,
		Digest:        c.Digest,
		Sites:         len(c.Sites),
		Rules:         len(c.Rules),
		Repos:         len(c.Repos),
		ByContent:     make(map[string]int),
		ByAccess:      make(map[string]int),
		ByAgeGate:     make(map[string]int),
		ByStatus:      make(map[string]int),
		ByEcosystem:   make(map[string]int),
		ByLanguage:    make(map[string]int),
		ByRuleEco:     make(map[string]int),
		ByRuleFormat:  make(map[string]int),
	}
	for _, s := range c.Sites {
		st.ByStatus[s.Status]++
		st.ByLanguage[s.Language]++
		st.ByContent[s.ContentRating]++
		st.ByAccess[s.AccessStatus]++
		st.ByAgeGate[s.AgeGate]++
		if s.NSFW {
			st.NSFW++
		}
		st.ByEcosystem[s.PrimaryEcosystem]++
	}
	for _, r := range c.Rules {
		st.ByRuleEco[r.Ecosystem]++
		st.ByRuleFormat[r.Format]++
	}
	return st
}

// RulesByEcosystem returns rule metadata for one ecosystem, sorted by repo and
// path. It does not read the referenced files.
func (c *Catalog) RulesByEcosystem(ecosystem string) []Rule {
	want := strings.ToLower(strings.TrimSpace(ecosystem))
	var out []Rule
	for _, r := range c.Rules {
		if strings.ToLower(r.Ecosystem) == want {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Repo != out[j].Repo {
			return out[i].Repo < out[j].Repo
		}
		return out[i].Path < out[j].Path
	})
	return out
}

// RulesForRepo returns rule metadata archived from one repository.
func (c *Catalog) RulesForRepo(repo string) []Rule {
	repo = strings.TrimSpace(repo)
	var out []Rule
	for _, r := range c.Rules {
		if r.Repo == repo {
			out = append(out, r)
		}
	}
	return out
}
