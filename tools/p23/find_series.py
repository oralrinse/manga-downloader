#!/usr/bin/env python3
"""Print the anchor shapes a site's homepage actually uses.

`discover_series()` in sweep.py only recognises a fixed set of path prefixes,
so a site whose catalogue links look like `/comics/x` or `/title/x` comes back
as NO_SERIES_LINK even though it is perfectly plain HTML. This prints the real
shapes (first path segment -> count, plus examples) so the series URL can be
picked by hand and fed to sweep.py --jobs-file.

Usage: find_series.py <url> [<url> ...] [--proxy URL]
"""
import collections
import re
import subprocess
import sys
import urllib.parse

UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
ANCHOR = re.compile(r'<a\b[^>]*\bhref="([^"]+)"', re.I)


def fetch(url, proxy):
    cmd = ["curl", "-sSL", "-m", "40", "-A", UA, "-w", "\n@@HTTP@@%{http_code}"]
    if proxy:
        cmd += ["-x", proxy]
    cmd.append(url)
    out = subprocess.run(cmd, capture_output=True, text=True, errors="replace").stdout
    body, _, code = out.rpartition("\n@@HTTP@@")
    return code.strip(), body


def shapes(base, html):
    """Group relative anchors by their first path segment, ignoring assets."""
    host = urllib.parse.urlsplit(base).netloc
    skip = ("#", "javascript:", "mailto:", "tel:")
    asset = re.compile(r"\.(css|js|png|jpe?g|webp|avif|svg|ico|gif|woff2?|json|xml|txt)$", re.I)
    groups = collections.defaultdict(list)
    for href in ANCHOR.findall(html):
        href = href.strip()
        if href.startswith(skip) or asset.search(href):
            continue
        full = urllib.parse.urljoin(base, href)
        parts = urllib.parse.urlsplit(full)
        if parts.netloc and parts.netloc != host:
            continue
        segs = [s for s in parts.path.split("/") if s]
        if not segs:
            continue
        key = "/" + segs[0] + "/"
        if len(segs) == 1 and not parts.path.endswith("/"):
            key = "/" + segs[0]
        groups[key].append(parts.path)
    return groups


def main(argv):
    proxy = None
    if "--proxy" in argv:
        i = argv.index("--proxy")
        proxy = argv[i + 1]
        argv = argv[:i] + argv[i + 2:]
    if not argv:
        print(__doc__)
        return 2
    for url in argv:
        code, html = fetch(url, proxy)
        print(f"== {url} http={code} bytes={len(html)}")
        if code != "200" or not html:
            continue
        groups = shapes(url, html)
        for key, paths in sorted(groups.items(), key=lambda kv: -len(kv[1]))[:8]:
            uniq = list(dict.fromkeys(paths))[:3]
            print(f"  {len(paths):4d} {key:16s} e.g. {' | '.join(uniq)}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
