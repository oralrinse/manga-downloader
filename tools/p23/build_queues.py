"""P23-A: turn the classification into ordered, deduplicated work queues."""
import csv
from collections import Counter, defaultdict
from pathlib import Path

ROOT = Path(r"H:\PersonalComputerSoftware\Code\repository\manga-downloader")
CLS = ROOT / "docs" / "p23" / "classified-unknown.csv"
OUT = ROOT / "docs" / "p23" / "queues.csv"

# families this project can serve today (C0) or with a new declarative profile family
DECLARATIVE = {"Madara", "MadaraParser", "MangaThemesia", "MangaReader",
               "MangaReaderParser", "FoolSlide", "FoolSlideParser"}
NATIVE_THEME = {"Keyoapp", "MangaHub", "MangaStream", "MangaStreamTheme"}
OTHER_KNOWN = {"ZeistManga", "GenKan", "MangaCatalog", "WPComics", "PizzaReader",
               "GigaViewer", "ComiciViewer", "Iken", "Yiimanga", "GalleryAdults"}


def main():
    with open(CLS, encoding="utf-8", newline="") as f:
        rows = list(csv.DictReader(f))

    # only class-based evidence is trustworthy; token fallback is a hint at best
    strong = [r for r in rows if r["evidence"].startswith("class:")]
    print("rows:", len(rows), "class-evidence:", len(strong))

    reachable = {"ok", "captcha", "http_403", "login"}  # captcha/403 still may be readable via proxy
    byfam = defaultdict(list)
    for r in strong:
        byfam[r["family_hint"]].append(r)

    for fam, rs in sorted(byfam.items(), key=lambda kv: -len(kv[1])):
        ok = [r for r in rs if r["check_status"] == "ok"]
        non = [r for r in rs if r["nsfw"] != "yes"]
        print(f"  {fam:20s} all={len(rs):4d} ok={len(ok):4d} non-nsfw={len(non):4d} "
              f"ok&non-nsfw={len([r for r in ok if r['nsfw']!='yes']):4d}")

    # build the queue with a coarse priority
    def score(r):
        s = 0
        if r["check_status"] == "ok":
            s += 40
        elif r["check_status"] in ("captcha", "http_403", "login"):
            s += 15
        elif r["check_status"] in ("http_404", "parked", "error"):
            s -= 20
        if r["nsfw"] == "yes":
            s -= 100
        if r["broken"] == "yes":
            s -= 40
        fam = r["family_hint"]
        if fam in DECLARATIVE:
            s += 50
        elif fam in NATIVE_THEME:
            s += 40
        elif fam in OTHER_KNOWN:
            s += 25
        elif fam in ("venera", "aidoku"):
            s += 10
        elif fam == "legado":
            s += 8
        return s

    for r in strong:
        r["score"] = score(r)
    strong.sort(key=lambda r: (-int(r["score"]), r["family_hint"], r["domain"]))

    with open(OUT, "w", encoding="utf-8", newline="") as f:
        fields = ["score", "domain", "name", "family_hint", "evidence", "check_status",
                  "http_status", "final_url", "nsfw", "broken", "ecosystems", "rule_files",
                  "source_repos", "notes"]
        w = csv.DictWriter(f, fieldnames=fields, extrasaction="ignore")
        w.writeheader()
        w.writerows(strong)
    print("wrote", OUT)

    top = [r for r in strong if r["score"] >= 80]
    print("\ntop queue (score>=80):", len(top))
    for r in top[:60]:
        print(f"  {r['score']:4d} {r['domain']:32s} {r['family_hint']:16s} {r['check_status']:10s} {r['final_url'][:40]}")


if __name__ == "__main__":
    main()
