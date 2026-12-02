"""Make tools/p23/sweep.py honour a per-job chapter number.

A job file entry may carry "chapter"; it used to be ignored, so an explicit
number in the jobs file silently downloaded chapter 1 instead. An explicit
chapter must also win over the probe's first_num, which is what made a mirror
comparison against another host impossible.
"""

import re
import sys

PATH = "tools/p23/sweep.py"


def main() -> int:
    s = open(PATH, encoding="utf-8").read()

    def sub(old: str, new: str) -> None:
        nonlocal s
        if old not in s:
            raise SystemExit("pattern not found: " + old[:70])
        s = s.replace(old, new)

    sub(
        'def run_one(domain: str, args, ledger: Path, series_override: str = "") -> dict:',
        'def run_one(domain: str, args, ledger: Path, series_override: str = "", chapter_override: str = "") -> dict:',
    )

    sub(
        '    chapter = str(args.chapter)\n'
        '    if info.get("first_num") is not None:\n'
        '        chapter = fmt_num(info["first_num"])',
        '    # An explicit per-job chapter wins over the probe: the probe reports the\n'
        '    # first listed chapter, which is not always the one the caller wants to\n'
        '    # compare against another mirror.\n'
        '    chapter = str(chapter_override or args.chapter)\n'
        '    if not chapter_override and info.get("first_num") is not None:\n'
        '        chapter = fmt_num(info["first_num"])',
    )

    sub(
        '    jobs: list[tuple[str, str]] = []',
        '    jobs: list[tuple[str, str, str]] = []',
    )

    sub(
        '            jobs.append((j["site"], j.get("series_url", "")))',
        '            jobs.append((j["site"], j.get("series_url", ""), str(j.get("chapter", ""))))',
    )

    sub('    jobs += [(d, "") for d in domains]', '    jobs += [(d, "", "") for d in domains]')

    sub(
        '    for d, series in jobs:',
        '    for d, series, chapter in jobs:',
    )

    sub(
        '        rec = run_one(d, args, ledger, series)',
        '        rec = run_one(d, args, ledger, series, chapter)',
    )

    sub(
        'help=\'JSON list of {"site":..., "series_url":...}; skips home-page discovery\'',
        'help=\'JSON list of {"site":..., "series_url":..., "chapter":...}; skips home-page discovery\'',
    )

    open(PATH, "w", encoding="utf-8").write(s)
    print("patched", PATH)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
