"""P23-A: crosstab of the un-mined frontier by rule ecosystem and reachability."""
import csv
from collections import Counter, defaultdict
from pathlib import Path

ROOT = Path(r"H:\PersonalComputerSoftware\Code\repository\manga-downloader")
CLS = ROOT / "docs" / "p23" / "classified-unknown.csv"


def main():
    with open(CLS, encoding="utf-8", newline="") as f:
        rows = list(csv.DictReader(f))

    def eco(r):
        e = r["ecosystems"]
        if not e:
            return "(none)"
        return "+".join(sorted(e.split(";")))

    ct = Counter((eco(r), r["family_hint"] or "(none)") for r in rows)
    print("ecosystem x family_hint:")
    for (e, f), n in sorted(ct.items(), key=lambda kv: -kv[1])[:40]:
        print(f"  {n:5d}  {e:38s} {f}")

    print("\nby ecosystem (all):")
    for e, n in Counter(eco(r) for r in rows).most_common(30):
        print(f"  {n:5d}  {e}")

    print("\nreachable (ok/captcha/login) x ecosystem:")
    for e in Counter(eco(r) for r in rows).most_common(15):
        name = e[0]
        sub = [r for r in rows if eco(r) == name]
        st = Counter(r["check_status"] for r in sub)
        print(f"  {name:40s} n={len(sub):5d} ok={st['ok']:4d} captcha={st['captcha']:4d} "
              f"403={st['http_403']:4d} err={st['error']:4d} parked={st['parked']:3d} login={st['login']:3d}")

    print("\nnon-nsfw, ok, with a rule file count>0:")
    n = [r for r in rows if r["nsfw"] != "yes" and r["check_status"] == "ok" and int(r["n_files"]) > 0]
    print("  ", len(n))
    print("\nnative-theme candidates from inventory notes/names (keyoapp/genkan/zeist):")
    for kw in ("keyoapp", "genkan", "zeist", "mangathemesia", "madara", "mangareader"):
        hits = [r for r in rows if kw in (r["notes"] + r["rule_files"] + r["source_repos"]).lower()]
        print(f"  {kw:14s} {len(hits)}")

    # domain suffix / language heuristics for the Chinese push
    zh_tld = [r for r in rows if r["domain"].endswith((".cn", ".tw", ".hk", ".cc", ".me"))]
    print("\nrows with zh-ish tld:", len(zh_tld), "of which legado:",
          len([r for r in zh_tld if r["family_hint"] == "legado"]))


if __name__ == "__main__":
    main()
