"""P23 batch family probe: sig.py over many series URLs, one compact line each.

Reads series URLs from the command line (or stdin when no argument is given) and
prints the few signature fields that decide whether an existing declarative
family can take the site at all.
"""
import json
import subprocess
import sys

KEYS = ("status", "madara_chapter_li", "mangareader_chapter_li",
        "mangathemesia_chapter_li", "ts_reader", "var_pages", "nextjs",
        "wp_manga_theme", "cloudflare")


def main():
    urls = sys.argv[1:] or [l.strip() for l in sys.stdin if l.strip()]
    for u in urls:
        p = subprocess.run([sys.executable, "tools/p23/sig.py", u],
                           capture_output=True, text=True)
        try:
            d = json.loads(p.stdout)
        except Exception:
            print(u, "PARSE_FAIL", p.stdout[:80], p.stderr[:80])
            continue
        compact = " ".join(f"{k}={d[k]}" for k in KEYS)
        print(f"{u}\n  {compact}  prefixes={d.get('top_prefixes')}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
