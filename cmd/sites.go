// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"regexp"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/elboletaire/manga-downloader/catalog"
	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/spf13/cobra"
)

// Verification states used by the site directory. They are deliberately a
// small, fixed vocabulary: the point of the directory is to let a user see at
// a glance whether "the binary knows this site" (identified) or "a download
// was actually proven" (verified), instead of treating every adapter in the
// registry as equally usable.
const (
	ratingGeneral = "GENERAL"
	ratingTeen    = "TEEN"
	ratingAdult   = "ADULT"
	ratingUnknown = "UNKNOWN"

	siteStateVerified   = "verified"
	siteStateHistorical = "historical"
	siteStateIdentified = "identified"
	siteStateBlocked    = "blocked"
	siteStateUnreach    = "unreachable"
	siteStateAlias      = "alias"
)

// defaultSiteMatrix is the evidence file maintained by the site-integration
// work. It is read at runtime, relative to the working directory, because the
// binary may be run from a checkout; a missing file is not an error (the
// directory then shows adapter/catalog data only).
const (
	defaultSiteMatrix = "docs/site-integration/inventory/site-test-matrix.csv"
	siteMatrixEnv     = "MANGA_DOWNLOADER_SITE_MATRIX"
)

var (
	sitesJSON        bool
	sitesStatus      []string
	sitesAdapter     string
	sitesLanguages   []string
	sitesRatings     []string
	sitesEvidenceCSV string
)

// siteDirectoryRow is one canonical site: what the CLI can do with it and what
// evidence exists that the capability was exercised.
type siteDirectoryRow struct {
	Domain        string   `json:"domain"`
	Aliases       []string `json:"aliases,omitempty"`
	AdapterID     string   `json:"adapter_id,omitempty"`
	Adapter       string   `json:"adapter,omitempty"`
	Mode          string   `json:"adapter_mode,omitempty"`
	ContentRating string   `json:"content_rating"`
	Language      string   `json:"language"`
	Search        string   `json:"search"`
	Download      string   `json:"download"`
	Verification  string   `json:"verification"`
	EvidenceDate  string   `json:"evidence_date,omitempty"`
	EvidenceLevel string   `json:"evidence_level,omitempty"`
	Notes         string   `json:"notes,omitempty"`
}

// siteEvidence is the parsed site-test matrix: per-domain outcome plus the
// explicit alias mapping (matrix rows with status ALIAS).
type siteEvidence struct {
	Rows map[string]evidenceRow
	// Aliases maps an alias domain to the canonical domain it resolves to.
	Aliases map[string]string
}

type evidenceRow struct {
	Domain        string
	ContentRating string
	Adapter       string
	Status        string
	EvidenceLevel string
	EvidenceDate  string
	Notes         string
}

var aliasOfPattern = regexp.MustCompile(`(?i)alias of ([a-z0-9][a-z0-9.\-]*)`)

// readSiteMatrix parses path. A missing file returns (nil, fs.ErrNotExist) so
// callers can degrade without treating "the docs are not installed" as a
// failure; malformed CSV is a real error.
func readSiteMatrix(path string) (*siteEvidence, error) {
	if path == "" {
		return nil, fs.ErrNotExist
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	r.LazyQuotes = true

	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("reading header: %w", err)
	}
	index := map[string]int{}
	for i, name := range header {
		name = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(name, "\ufeff")))
		index[name] = i
	}
	for _, required := range []string{"domain", "status"} {
		if _, ok := index[required]; !ok {
			return nil, fmt.Errorf("%s is missing the %q column", path, required)
		}
	}

	ev := &siteEvidence{
		Rows:    map[string]evidenceRow{},
		Aliases: map[string]string{},
	}
	field := func(rec []string, name string) string {
		i, ok := index[name]
		if !ok || i >= len(rec) {
			return ""
		}
		return strings.TrimSpace(rec[i])
	}

	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		domain := strings.ToLower(field(rec, "domain"))
		if domain == "" {
			continue
		}

		status := strings.ToUpper(field(rec, "status"))
		if status == "" {
			status = strings.ToUpper(field(rec, "baseline_status"))
		}
		row := evidenceRow{
			Domain:        domain,
			ContentRating: normalizeContentRating(field(rec, "content_rating")),
			Adapter:       field(rec, "adapter"),
			Status:        status,
			EvidenceLevel: field(rec, "evidence_level"),
			EvidenceDate:  field(rec, "evidence_date"),
			Notes:         field(rec, "notes"),
		}
		// evidence_level records how far the download got (7 = verified chapter),
		// while l8 records whether two independent runs produced the same archive.
		// A site that passed both is L8 evidence; showing "L7" for it understates
		// what was proved and makes the directory disagree with the reports.
		if csvYes(field(rec, "l8")) && row.EvidenceLevel == "7" {
			row.EvidenceLevel = "8"
		}
		ev.Rows[domain] = row
		if status == "ALIAS" {
			if m := aliasOfPattern.FindStringSubmatch(row.Notes); len(m) == 2 {
				ev.Aliases[domain] = strings.ToLower(m[1])
			}
		}
	}

	return ev, nil
}

func normalizeContentRating(value string) string {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "GENERAL":
		return ratingGeneral
	case "TEEN":
		return ratingTeen
	case "ADULT":
		return ratingAdult
	default:
		return ratingUnknown
	}
}

// verificationFor maps a matrix status to the directory vocabulary.
func verificationFor(status string) string {
	status = strings.ToUpper(status)
	switch {
	case status == "":
		return siteStateIdentified
	case strings.HasPrefix(status, "LIVE_DOWNLOAD_VERIFIED"):
		return siteStateVerified
	case strings.HasPrefix(status, "LIVE_HISTORICAL"):
		return siteStateHistorical
	case status == "BLOCKED":
		return siteStateBlocked
	case status == "UNREACHABLE":
		return siteStateUnreach
	case status == "ALIAS":
		return siteStateAlias
	default:
		return siteStateIdentified
	}
}

// csvYes reports whether a CSV column holds an affirmative value. The matrix
// writes "yes"/"no" for l7/l8, but older rows and hand-edited files use the
// usual spellings, so all of them are accepted.
func csvYes(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "yes", "true", "1", "y":
		return true
	default:
		return false
	}
}

// downloadFor derives "can a direct URL download be expected to work" from the
// verification state. It is deliberately conservative: an adapter existing is
// not evidence that a site still serves pages.
func downloadFor(state string) string {
	switch state {
	case siteStateVerified, siteStateHistorical:
		return "yes"
	case siteStateBlocked, siteStateUnreach, siteStateAlias:
		return "no"
	default:
		return "unknown"
	}
}

// adapterSupportsSearch reports whether the adapter implements the optional
// Searcher capability. Adapters are constructed defensively: a constructor
// panic must not take the directory down.
func adapterSupportsSearch(a grabber.Adapter) (supported bool) {
	if a.New == nil {
		return false
	}
	defer func() {
		if recover() != nil {
			supported = false
		}
	}()

	s := a.New(&grabber.Grabber{Settings: &grabber.Settings{}})
	_, supported = s.(grabber.Searcher)

	return supported
}

// matchAdapter resolves the free-text adapter column of the matrix (e.g.
// "Mangapark", "plain-html (theme family)", "native (baozimh)") to a registry
// adapter. Unknown labels are kept as display text, never invented into IDs.
func matchAdapter(label string, adapters []grabber.Adapter) *grabber.Adapter {
	label = strings.TrimSpace(label)
	if label == "" {
		return nil
	}

	lower := strings.ToLower(label)
	base := lower
	if i := strings.IndexByte(base, '('); i >= 0 {
		base = strings.TrimSpace(base[:i])
	}

	// Exact ID/name first, including the text before a parenthetical note.
	for i := range adapters {
		if base == strings.ToLower(adapters[i].ID) || base == strings.ToLower(adapters[i].Name) {
			return &adapters[i]
		}
	}

	// Then a whole-token match anywhere in the label ("grabber/mycomic.go",
	// "native (baozimh)").
	tokens := strings.FieldsFunc(lower, func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9')
	})
	for i := range adapters {
		id := strings.ToLower(adapters[i].ID)
		for _, token := range tokens {
			if token == id {
				return &adapters[i]
			}
		}
	}

	return nil
}

// buildSiteDirectory merges the adapter registry (what the binary can talk
// to), the embedded catalog (language/rating metadata) and the site-test
// matrix (proof that a download happened). Evidence wins over metadata: a
// site the matrix says is BLOCKED is not advertised as verified only because
// an adapter exists for it.
func buildSiteDirectory(cat *catalog.Catalog, adapters []grabber.Adapter, ev *siteEvidence) []siteDirectoryRow {
	rows := map[string]*siteDirectoryRow{}
	adapterByDomain := map[string]*grabber.Adapter{}

	getRow := func(domain string) *siteDirectoryRow {
		if r, ok := rows[domain]; ok {
			return r
		}
		r := &siteDirectoryRow{
			Domain:        domain,
			ContentRating: ratingUnknown,
			Language:      "unknown",
			Search:        "unknown",
			Download:      "unknown",
			Verification:  siteStateIdentified,
		}
		rows[domain] = r
		return r
	}

	searchSupport := map[string]bool{}
	for i := range adapters {
		a := &adapters[i]
		searchSupport[a.ID] = adapterSupportsSearch(*a)
		for _, raw := range a.Domains {
			domain := strings.ToLower(strings.TrimSpace(raw))
			if domain == "" {
				continue
			}
			if _, taken := adapterByDomain[domain]; !taken {
				adapterByDomain[domain] = a
			}
		}
	}

	// Registry domains are the baseline: every domain the binary recognises
	// is a row even when no download was ever recorded for it.
	for i := range adapters {
		a := &adapters[i]
		for _, raw := range a.Domains {
			domain := strings.ToLower(strings.TrimSpace(raw))
			if domain == "" {
				continue
			}
			row := getRow(domain)
			if row.AdapterID != "" {
				continue // a higher-priority adapter already claims it
			}
			if adapterByDomain[domain] != a {
				continue
			}
			row.AdapterID = a.ID
			row.Adapter = a.Name
			row.Mode = a.Mode
			if searchSupport[a.ID] {
				row.Search = "yes"
			} else {
				row.Search = "no"
			}
		}
	}

	// Matrix rows add evidence and, for domains no native adapter claims,
	// the adapter family that was actually exercised.
	if ev != nil {
		for domain, evidence := range ev.Rows {
			row := getRow(domain)
			row.Verification = verificationFor(evidence.Status)
			row.Download = downloadFor(row.Verification)
			row.EvidenceDate = evidence.EvidenceDate
			row.EvidenceLevel = evidence.EvidenceLevel
			if evidence.Notes != "" {
				row.Notes = evidence.Notes
			}
			if evidence.ContentRating != ratingUnknown {
				row.ContentRating = evidence.ContentRating
			}

			adapter := adapterByDomain[domain]
			if adapter == nil {
				adapter = matchAdapter(evidence.Adapter, adapters)
			}
			if adapter != nil {
				row.AdapterID = adapter.ID
				row.Adapter = adapter.Name
				row.Mode = adapter.Mode
				if searchSupport[adapter.ID] {
					row.Search = "yes"
				} else {
					row.Search = "no"
				}
			} else if row.Adapter == "" && evidence.Adapter != "" {
				// Keep the label the matrix used, but do not pretend it is a
				// registry ID: the binary reaches these through the generic
				// plain-html fallback.
				row.Adapter = evidence.Adapter
			}
		}

		// Fold explicit aliases into their canonical row. A canonical domain
		// that has no row of its own still gets one, marked as the alias
		// target, so the directory never loses a domain silently.
		for alias, canonical := range ev.Aliases {
			if alias == canonical {
				continue
			}
			aliasRow, ok := rows[alias]
			if !ok {
				continue
			}
			canonicalRow, ok := rows[canonical]
			if !ok {
				canonicalRow = getRow(canonical)
				canonicalRow.AdapterID = aliasRow.AdapterID
				canonicalRow.Adapter = aliasRow.Adapter
				canonicalRow.Mode = aliasRow.Mode
				canonicalRow.Search = aliasRow.Search
				canonicalRow.ContentRating = aliasRow.ContentRating
				canonicalRow.Verification = siteStateAlias
				canonicalRow.Download = downloadFor(siteStateAlias)
			}
			canonicalRow.Aliases = append(canonicalRow.Aliases, alias)
			delete(rows, alias)
		}
	}

	// Catalog enrichment: language and a rating fallback. A catalog entry is
	// metadata from an external index, not download evidence, so it never
	// changes the verification state.
	byDomain := map[string]catalog.Site{}
	if cat != nil {
		for _, site := range cat.Sites {
			domain := strings.ToLower(strings.TrimSpace(site.Domain))
			if domain == "" {
				continue
			}
			if existing, ok := byDomain[domain]; ok && existing.Language != "" {
				continue
			}
			byDomain[domain] = site
		}
	}

	out := make([]siteDirectoryRow, 0, len(rows))
	for _, row := range rows {
		if site, ok := byDomain[row.Domain]; ok {
			if site.Language != "" {
				row.Language = site.Language
			} else if len(site.Languages) > 0 && site.Languages[0] != "" {
				row.Language = site.Languages[0]
			}
			if row.ContentRating == ratingUnknown {
				if rating := normalizeContentRating(site.ContentRating); rating != ratingUnknown {
					row.ContentRating = rating
				}
			}
		}
		sort.Strings(row.Aliases)
		row.Aliases = uniqueStrings(row.Aliases)
		out = append(out, *row)
	}

	sort.Slice(out, func(i, j int) bool {
		if stateRank(out[i].Verification) != stateRank(out[j].Verification) {
			return stateRank(out[i].Verification) < stateRank(out[j].Verification)
		}
		return out[i].Domain < out[j].Domain
	})

	return out
}

func stateRank(state string) int {
	switch state {
	case siteStateVerified:
		return 0
	case siteStateHistorical:
		return 1
	case siteStateIdentified:
		return 2
	case siteStateBlocked:
		return 3
	case siteStateUnreach:
		return 4
	case siteStateAlias:
		return 5
	default:
		return 6
	}
}

func uniqueStrings(values []string) []string {
	if len(values) < 2 {
		return values
	}
	out := values[:1]
	for _, v := range values[1:] {
		if v != out[len(out)-1] {
			out = append(out, v)
		}
	}
	return out
}

// siteDirectoryFilter mirrors the flags of the sites command.
type siteDirectoryFilter struct {
	statuses  []string
	adapter   string
	languages []string
	ratings   []string
}

func (f siteDirectoryFilter) apply(rows []siteDirectoryRow) ([]siteDirectoryRow, error) {
	validStates := map[string]bool{
		siteStateVerified: true, siteStateHistorical: true, siteStateIdentified: true,
		siteStateBlocked: true, siteStateUnreach: true, siteStateAlias: true,
	}
	for _, state := range f.statuses {
		if !validStates[strings.ToLower(state)] {
			return nil, fmt.Errorf("unknown --status %q (valid: verified, historical, identified, blocked, unreachable, alias)", state)
		}
	}
	for _, rating := range f.ratings {
		// "all" is the documented way to say "do not filter by content class":
		// the whole point of the classification work is that a user can ask for
		// the complete directory without knowing the enum values.
		if strings.EqualFold(rating, "all") {
			continue
		}
		if normalizeContentRating(rating) == ratingUnknown && !strings.EqualFold(rating, "UNKNOWN") {
			return nil, fmt.Errorf("unknown --content-rating %q (valid: GENERAL, TEEN, ADULT, UNKNOWN, all)", rating)
		}
	}

	matches := func(values []string, want string) bool {
		for _, v := range values {
			if strings.EqualFold(strings.TrimSpace(v), want) {
				return true
			}
		}
		return false
	}

	out := make([]siteDirectoryRow, 0, len(rows))
	for _, row := range rows {
		if len(f.statuses) > 0 && !matches(f.statuses, row.Verification) {
			continue
		}
		if len(f.languages) > 0 && !matches(f.languages, row.Language) {
			continue
		}
		if len(f.ratings) > 0 && !matches(f.ratings, row.ContentRating) && !matches(f.ratings, "all") {
			continue
		}
		if f.adapter != "" {
			needle := strings.ToLower(f.adapter)
			if !strings.Contains(strings.ToLower(row.AdapterID), needle) &&
				!strings.Contains(strings.ToLower(row.Adapter), needle) {
				continue
			}
		}
		out = append(out, row)
	}

	return out, nil
}

func shortAliases(aliases []string) string {
	const shown = 3
	if len(aliases) == 0 {
		return "-"
	}
	if len(aliases) <= shown {
		return strings.Join(aliases, ",")
	}
	return fmt.Sprintf("%s +%d", strings.Join(aliases[:shown], ","), len(aliases)-shown)
}

func adapterDisplay(row siteDirectoryRow) string {
	switch {
	case row.Adapter != "":
		return row.Adapter
	case row.AdapterID != "":
		return row.AdapterID
	default:
		return "-"
	}
}

func evidenceDisplay(row siteDirectoryRow) string {
	switch {
	case row.EvidenceLevel == "" && row.EvidenceDate == "":
		return "-"
	case row.EvidenceDate == "":
		return "L" + row.EvidenceLevel
	case row.EvidenceLevel == "":
		return row.EvidenceDate
	default:
		return fmt.Sprintf("L%s %s", row.EvidenceLevel, row.EvidenceDate)
	}
}

// printSiteDirectory writes the human table plus a per-state summary.
func printSiteDirectory(w io.Writer, rows []siteDirectoryRow, source string) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "DOMAIN\tALIASES\tADAPTER\tRATING\tLANG\tSEARCH\tDOWNLOAD\tSTATE\tEVIDENCE")
	for _, row := range rows {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			row.Domain,
			shortAliases(row.Aliases),
			adapterDisplay(row),
			row.ContentRating,
			row.Language,
			row.Search,
			row.Download,
			row.Verification,
			evidenceDisplay(row),
		)
	}
	tw.Flush()

	counts := map[string]int{}
	for _, row := range rows {
		counts[row.Verification]++
	}
	summary := fmt.Sprintf("\n%d site(s)", len(rows))
	for _, state := range []string{siteStateVerified, siteStateHistorical, siteStateIdentified, siteStateBlocked, siteStateUnreach, siteStateAlias} {
		if counts[state] > 0 {
			summary += fmt.Sprintf(" · %s %d", state, counts[state])
		}
	}
	fmt.Fprintln(w, summary)
	if source != "" {
		fmt.Fprintf(w, "evidence: %s\n", source)
	}
	fmt.Fprintln(w, "download=yes means a live download was recorded, not that the site is reachable right now; use --json for machine-readable output")
}

// siteDirectoryJSON is the --json shape of the sites command.
type siteDirectoryJSON struct {
	GeneratedFrom struct {
		CatalogDigest string `json:"catalog_digest,omitempty"`
		EvidenceCSV   string `json:"evidence_csv,omitempty"`
		AdapterCount  int    `json:"adapter_count"`
	} `json:"generated_from"`
	Count int                `json:"count"`
	Sites []siteDirectoryRow `json:"sites"`
}

func resolveSiteEvidencePath() (path string, explicit bool) {
	if strings.TrimSpace(sitesEvidenceCSV) != "" {
		return sitesEvidenceCSV, true
	}
	if env := strings.TrimSpace(os.Getenv(siteMatrixEnv)); env != "" {
		return env, true
	}
	return defaultSiteMatrix, false
}

var sitesCmd = &cobra.Command{
	Use:   "sites",
	Short: "List supported sites with their last verification evidence",
	Long: `List the sites this binary knows how to download from, one row per
canonical domain, merged from three sources:

  - the adapter registry: what the binary can actually talk to;
  - the embedded catalog: language and content-rating metadata;
  - docs/site-integration/inventory/site-test-matrix.csv: the last recorded
    download/blocked/unreachable evidence (override with --evidence-csv).

The evidence file is optional: when it is missing the command still runs and
shows adapter/catalog data, with verification state "identified".`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		path, explicit := resolveSiteEvidencePath()
		ev, err := readSiteMatrix(path)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				if explicit {
					warnf("Evidence file %q not found; showing adapter/catalog data only", path)
				}
				ev = nil
			} else {
				return fmt.Errorf("reading site evidence %q: %w", path, err)
			}
		}

		cat, err := loadCatalog()
		if err != nil {
			return err
		}

		adapters := grabber.Adapters()
		rows := buildSiteDirectory(cat, adapters, ev)

		filtered, err := siteDirectoryFilter{
			statuses:  sitesStatus,
			adapter:   sitesAdapter,
			languages: sitesLanguages,
			ratings:   sitesRatings,
		}.apply(rows)
		if err != nil {
			return err
		}

		source := ""
		if ev != nil {
			source = path
		}
		if sitesJSON {
			out := siteDirectoryJSON{Count: len(filtered), Sites: filtered}
			out.GeneratedFrom.AdapterCount = len(adapters)
			out.GeneratedFrom.EvidenceCSV = source
			if cat != nil {
				out.GeneratedFrom.CatalogDigest = cat.Digest
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(out)
		}

		printSiteDirectory(os.Stdout, filtered, source)
		return nil
	},
}

func init() {
	sitesCmd.Flags().BoolVar(&sitesJSON, "json", false, "output JSON")
	sitesCmd.Flags().StringSliceVar(&sitesStatus, "status", nil, "only show sites in this verification state (verified, historical, identified, blocked, unreachable, alias); repeatable")
	sitesCmd.Flags().StringVar(&sitesAdapter, "adapter", "", "only show sites whose adapter ID or name contains this text")
	sitesCmd.Flags().StringSliceVar(&sitesLanguages, "language", nil, "only show sites in this catalog language code (e.g. en, es, zh-Hans); repeatable")
	sitesCmd.Flags().StringSliceVar(&sitesRatings, "content-rating", nil, "only show sites with this content rating (GENERAL, TEEN, ADULT, UNKNOWN); repeatable")
	sitesCmd.Flags().StringVar(&sitesEvidenceCSV, "evidence-csv", "", "site-test matrix CSV to read (default: "+defaultSiteMatrix+")")
	rootCmd.AddCommand(sitesCmd)
}
