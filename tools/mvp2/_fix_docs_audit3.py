#!/usr/bin/env python3
"""Third pass of MVP-2 audit corrections (one-off): provenance wording, a line
count, and an explicit note on how the independent-source count is derived."""
import pathlib
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]


def patch(rel, subs):
    p = ROOT / rel
    t = p.read_text(encoding="utf-8")
    for old, new in subs:
        if old not in t:
            sys.exit(f"{rel}: anchor not found: {old!r}")
        t = t.replace(old, new, 1)
    p.write_text(t, encoding="utf-8")
    print(f"patched {rel}")


patch("docs/mvp2/engineering.md", [
    ("(`cmd/sites.go`, 747 lines)", "(`cmd/sites.go`, 745 lines)"),
])

patch("docs/mvp2/agents/sweep-family/report.md", [
    (
        "`docs/site-integration/inventory/site-test-matrix.csv` already lists `108read.com`, `inu-manga.net`,\n"
        "`natsu.one`, `speed-manga.com` as `LIVE_DOWNLOAD_VERIFIED` — with the same sha256 this sweep got for\n"
        "chapter 1 (an independent confirmation of those rows), and `hentai20.io` as LIVE, which makes\n"
        "`hentai20.ink` a TLD mirror of an already-verified brand. Those five are **not** new.",
        "`docs/site-integration/inventory/site-test-matrix.csv` lists `108read.com`, `inu-manga.net`,\n"
        "`natsu.one`, `speed-manga.com` as `LIVE_DOWNLOAD_VERIFIED` — with the same sha256 this sweep got for\n"
        "chapter 1, and `hentai20.io` as LIVE, which makes `hentai20.ink` a TLD mirror of an already-verified\n"
        "brand. Those five are **not** new. Correction after the MVP-2 audit (AUD-011): the 233-row matrix\n"
        "that existed at the start of the round contained none of them — they entered it *during* this round\n"
        "(108read was this sweep's own first live result, promoted as `mvp2-20261203`). So they are\n"
        "independent confirmations of this round's evidence, not pre-existing rows, and the two genuinely\n"
        "new sources below are still the correct count for this agent.",
    ),
])

patch("docs/mvp2/site-results.md", [
    (
        "Where the adapter column reads `–`, the host stopped answering between the",
        "How the 27 is counted, so a reader can re-derive it: `tools/mvp2/report_numbers.py`\n"
        "takes the `kind=download` rows of `downloads-mvp2-20261203.jsonl`, drops the hosts\n"
        "listed in `docs/mvp2/identity-manual.csv` whose canonical host also has a row of\n"
        "its own (the 久久 and baozimh mirrors), and reports the remainder. It is ledger\n"
        "arithmetic, not a semantic proof: `tools/mvp2/dedupe.py` independently flags\n"
        "sha-collisions and cross-host aliases, but its clean set is not identical to the\n"
        "27 because it also sees pre-round rows. A stricter independence proof would need\n"
        "full-image comparison across rounds, which only 145 of 203 archives still allow.\n"
        "See `docs/mvp2/audit/final-audit.md` (UNVERIFIABLE 4) for that limit.\n"
        "\n"
        "Where the adapter column reads `–`, the host stopped answering between the",
    ),
])

print("done")
