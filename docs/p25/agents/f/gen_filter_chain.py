#!/usr/bin/env python3
"""Agent F: build docs/p25/agents/f/filter-chain.csv from the current working tree.

Scans every .go and .py file in the repo (excluding this audit directory) for
nsfw/adult mentions and classifies each hit as removed | active | display-only.

Classification is by explicit rule table keyed on (relative path, line) so the
CSV does not silently drift from the audit narrative; a path default covers the
bulk (tests, classification code, census/statistics scripts).
"""
import os
import re
import csv

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "..", "..", ".."))
OUT = os.path.join(ROOT, "docs", "p25", "agents", "f", "filter-chain.csv")
PAT = re.compile(r"nsfw|adult", re.I)

# (relative path, line) -> (classification, note)
EXPLICIT = {
    # ---- still-active capability exclusions -------------------------------
    ("tools/p23/mk_round.py", 5): ("active", "module docstring: 'adult sites are dropped'"),
    ("tools/p23/mk_round.py", 33): ("active", "ADULT_WORDS keyword list used as a semantic filter"),
    ("tools/p23/mk_round.py", 72): ("active", "is_adult() definition"),
    ("tools/p23/mk_round.py", 74): ("active", "substring match on host; yurionair.top escapes it"),
    ("tools/p23/mk_round.py", 125): ("active", "load_live drops the record before archiving"),
    ("tools/p23/mk_round.py", 155): ("active", "--exclude help advertises adult exclusion (manual deny list)"),
    ("tools/p23/mk_round.py", 170): ("active", "prints 'live (non-adult) sites'"),
    ("tools/p23/mk_round.py", 163): ("active", "excluded_by_flag() applies the manual deny list"),
    ("tools/p23/mk_round.py", 169): ("active", "record skipped when host is in --exclude"),
    ("tools/p23/collect_live.py", 13): ("active", "ADULT_WORDS keyword list"),
    ("tools/p23/collect_live.py", 17): ("active", "is_adult() definition"),
    ("tools/p23/collect_live.py", 19): ("active", "substring match on host"),
    ("tools/p23/collect_live.py", 63): ("active", "records adult flag"),
    ("tools/p23/collect_live.py", 91): ("active", "L8 job selection excludes adult records"),
    ("tools/p23/frontier.py", 1): ("active", "frontier is 'alive, non-adult sites'"),
    ("tools/p23/frontier.py", 27): ("active", "query keeps only nsfw==no"),
    ("tools/p23/build_queues.py", 33): ("active", "non-adult subset computed"),
    ("tools/p23/build_queues.py", 46): ("active", "queue builder drops nsfw==yes"),
    ("tools/p23/split_profiles.py", 6): ("active", "ADULT token list"),
    ("tools/p23/split_profiles.py", 18): ("active", "candidate dropped on token match"),
    ("tools/p23/split_profiles.py", 29): ("active", "prints dropped_adult"),
    ("tools/p23/mk_family_jobs.py", 21): ("active", "ADULT token list"),
    ("tools/p23/mk_family_jobs.py", 55): ("active", "family job dropped on token match"),
    ("tools/p23/analyze_inventory.py", 108): ("active", "candidate set requires nsfw != true"),
    ("tools/p23/sweep_size.py", 41): ("active", "non-adult + ok sizing subset"),
    ("tools/site-audit/build_stats.py", 50): ("active", "inv_eligible requires nsfw=='no'; report-only"),
    ("tools/site-audit/probe_family.py", 26): ("active", "probe candidates filtered with not rows[d]['nsfw']"),
    ("tools/site-audit/probe_madara.py", 24): ("active", "probe candidates filtered with not rows[d]['nsfw']"),
    ("tools/p25/profiles/build_profiles_adult.py", 180): ("active", "--allow-adult defaults off: adult profiles omitted from stock bundle"),
    ("tools/p25/profiles/build_profiles_adult.py", 225): ("active", "without the flag nsfw=1 sites are excluded from generation"),
    ("tools/p25/profiles/build_profiles_adult.py", 226): ("active", "counts excluded_nsfw"),
    ("tools/p25/profiles/build_profiles_adult.py", 244): ("active", "continue skips every nsfw site unless --allow-adult"),
    ("tools/p25/profiles/build_profiles_adult.py", 270): ("active", "nsfw metadata only set when --allow-adult"),
    ("grabber/mkissa.go", 101): ("active", "search body hard-codes allowAdult:false (capability limit)"),
    # ---- authorization-only gates (permission, not capability) ------------
    ("cmd/profiles_activate.go", 93): ("active", "authorization gate: ADULT profile needs --allow-adult"),
    ("cmd/profiles_activate.go", 94): ("active", "error text says 'authorized', not 'unsupported'"),
    ("cmd/profiles_activate.go", 277): ("active", "--allow-adult flag (acknowledgement)"),
    ("cmd/profiles_activate.go", 278): ("active", "flag help: 'authorized to use adult content'"),
    ("cmd/profiles_store.go", 258): ("active", "authorization gate: ADULT profile needs --allow-adult"),
    ("cmd/profiles_store.go", 259): ("active", "error text says 'authorized', not 'unsupported'"),
    ("cmd/profiles_store.go", 674): ("active", "--allow-adult flag (acknowledgement)"),
    ("cmd/profiles_store.go", 675): ("active", "flag help: 'authorized to use adult content'"),
    ("cmd/profiles_store.go", 42): ("display-only", "flag variable for the authorization gate"),
    ("cmd/profiles_activate.go", 32): ("display-only", "flag variable for the authorization gate"),
    # ---- removed by this round -------------------------------------------
    ("catalog/query.go", 24): ("removed", "IncludeNSFW retained but documented as doing nothing"),
    ("catalog/query.go", 26): ("removed", "comment: adult sites are included by default now"),
    ("catalog/query.go", 19): ("removed", "comment: no pre-filtered feed"),
    ("catalog/schema.go", 423): ("removed", "comment: the old NSFW-last sort encoded the removed filter"),
    ("catalog/schema.go", 424): ("removed", "comment: old 'NSFW last' rule removed"),
    ("grabber/generic.go", 178): ("removed", "comment documenting removal of the NSFW short-circuit"),
    ("grabber/generic.go", 179): ("removed", "comment: adult label used to short-circuit"),
    ("tools/site-audit/pick_candidates.py", 30): ("removed", "comment: content classification is not a candidate filter"),
    ("tools/site-audit/pick_candidates.py", 31): ("removed", "comment: adult site as probe-worthy as any other"),
    ("tools/site-audit/pick_candidates.py", 32): ("removed", "comment: authorization decided at download time"),
    ("docs/p25/ledger/inputs/build_inventory-HEAD.py", 443): ("removed", "HEAD behaviour: excluded_reason=nsfw"),
    ("docs/p25/ledger/inputs/build_inventory-HEAD.py", 444): ("removed", "HEAD behaviour: `excluded = 'nsfw'`"),
    ("docs/p25/ledger/inputs/build_inventory-HEAD.py", 505): ("removed", "HEAD eligibility required nsfw=='no'"),
}


# Lines deleted by the P25.1 commit fcfd221, recovered from `git show fcfd221 -U0`.
# file is prefixed HEAD^: because the line number is the parent-side number and no
# longer exists in the current tree.
STATIC_REMOVED = [
    ("HEAD^:catalog/query.go", 41, "go", 'if s.NSFW && !f.IncludeNSFW {',
     "deleted by fcfd221: catalog search dropped NSFW sites by default"),
    ("HEAD^:catalog/schema.go", 361, "go", 'if sites[i].NSFW != sites[j].NSFW {',
     "deleted by fcfd221: SortSites pushed NSFW sites last"),
    ("HEAD^:catalog/schema.go", 362, "go", 'return !sites[i].NSFW',
     "deleted by fcfd221: NSFW-last ordering key"),
    ("HEAD^:cmd/profiles_activate.go", 92, "go", 'if p.Metadata.NSFW && activateAuth != profile.AuthTestFixture {',
     "deleted by fcfd221: NSFW profile could not be activated live"),
    ("HEAD^:cmd/profiles_activate.go", 93, "go", 'return fmt.Errorf("profile %q is NSFW and cannot be activated live", activateID)',
     "deleted by fcfd221: the 'technically unusable' error removed"),
    ("HEAD^:cmd/profiles_store.go", 257, "go", 'if p.Metadata.NSFW && enableAuth != profile.AuthTestFixture {',
     "deleted by fcfd221: NSFW profile could not be enabled"),
    ("HEAD^:cmd/profiles_store.go", 258, "go", 'return fmt.Errorf("profile %q is NSFW and cannot be enabled", enableID)',
     "deleted by fcfd221: the 'technically unusable' error removed"),
    ("HEAD^:grabber/generic.go", 178, "go", 'if p.Metadata.NSFW {',
     "deleted by fcfd221: adapter refused to identify an adult profile"),
    ("HEAD^:grabber/generic_test.go", 200, "go", 'func TestProfileAdapterRejectsNSFW(t *testing.T) {',
     "deleted by fcfd221: test that pinned the adult rejection"),
    ("HEAD^:catalog/catalog_test.go", 155, "go", 'if s.NSFW {',
     "deleted by fcfd221: test asserted an NSFW site must not leak into search"),
    ("HEAD^:catalog/catalog_test.go", 159, "go", 'got = c.Search(Filter{IncludeNSFW: true})',
     "deleted by fcfd221: test that pinned the IncludeNSFW opt-in"),
]

# Pre-P25.1 inventory builder (snapshot kept for the ledger); these are the same
# three lines now present as HEAD^ behaviour in build_inventory.py.
STATIC_REMOVED += [
    ("HEAD^:tools/site-audit/build_inventory.py", 443, "python", 'if nsfw:',
     "deleted by fcfd221: nsfw forced excluded_reason=nsfw"),
    ("HEAD^:tools/site-audit/build_inventory.py", 444, "python", 'excluded = "nsfw"',
     "deleted by fcfd221: content label used as exclusion reason"),
    ("HEAD^:tools/site-audit/build_inventory.py", 505, "python",
     'eligible = [r for r in rows if r["excluded_reason"] == "" and r["nsfw"] == "no"]',
     "deleted by fcfd221: test-eligible required nsfw=no"),
]


def classify(rel, line, text):
    key = (rel, line)
    if key in EXPLICIT:
        return EXPLICIT[key]
    low = rel.lower()
    if low.endswith("_test.go") or low.endswith("_test.py") or "\\testdata\\" in low or "/testdata/" in low:
        return ("display-only", "test pin/fixture")
    if low.startswith("content/") or low.startswith("catalog/") or low.startswith("profile/"):
        return ("display-only", "classification data/accessor; no exclusion")
    if low == "cmd/catalog.go":
        return ("display-only", "CLI display and opt-in --rating/--nsfw flags")
    if low.startswith("grabber/fanfox.go") or low.startswith("grabber/mangahere"):
        return ("display-only", "age-consent cookie enables access; not an exclusion")
    if low.startswith("grabber/generic.go"):
        return ("removed", "comment/documentation of the removed rule")
    if low.startswith("tools/p11/"):
        return ("display-only", "historical analysis/report script")
    if low.startswith("tools/p25/profiles/"):
        return ("display-only", "adult census/probe reporting")
    if low.startswith("tools/p25/ledger/"):
        return ("display-only", "ledger derives rating from DB flag; no exclusion")
    if low.startswith("tools/site-audit/build_inventory.py"):
        return ("display-only", "classifies from nsfw/hostname/override; never excludes on content")
    if low.startswith("tools/site-audit/"):
        return ("display-only", "report/probe bookkeeping")
    if low.startswith("tools/p23/"):
        return ("display-only", "statistics/print")
    if low.startswith("docs/"):
        return ("display-only", "audit/ledger artifact (not product code)")
    return ("display-only", "mention only; no exclusion")


def main():
    rows = []
    for dirpath, dirnames, filenames in os.walk(ROOT):
        dirnames[:] = [d for d in dirnames if d not in (".git", "artifacts", "node_modules")
                       and not os.path.join(dirpath, d).startswith(os.path.join(ROOT, "docs", "p25", "agents"))]
        for fn in filenames:
            if not fn.endswith((".go", ".py")):
                continue
            full = os.path.join(dirpath, fn)
            rel = os.path.relpath(full, ROOT).replace("\\", "/")
            if rel.startswith("docs/p25/agents/"):
                continue
            try:
                with open(full, encoding="utf-8", errors="replace") as fh:
                    lines = fh.readlines()
            except OSError:
                continue
            for i, line in enumerate(lines, 1):
                if PAT.search(line):
                    cls, note = classify(rel, i, line)
                    rows.append([rel, str(i), "go" if fn.endswith(".go") else "python",
                                 line.strip()[:180], cls, note])
    order = {"active": 0, "removed": 1, "display-only": 2}
    rows.extend([[f, str(l), lang, pat, "removed", note] for f, l, lang, pat, note in STATIC_REMOVED])
    rows.sort(key=lambda r: (order.get(r[4], 3), r[0], int(r[1])))
    with open(OUT, "w", newline="", encoding="utf-8") as fh:
        w = csv.writer(fh)
        w.writerow(["file", "line", "language", "pattern", "classification", "note"])
        w.writerows(rows)
    from collections import Counter
    print("rows", len(rows), Counter(r[4] for r in rows))
    print("active files", sorted({r[0] for r in rows if r[4] == "active"}))


if __name__ == "__main__":
    main()
