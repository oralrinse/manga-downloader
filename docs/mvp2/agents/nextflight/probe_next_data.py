#!/usr/bin/env python3
"""Pages-router Next.js probe: __NEXT_DATA__ contents + /_next/data/<buildId>/<path>.json.

Only for hosts where the HTML has no self.__next_f pushes but does carry
__NEXT_DATA__ (hyakuro.net, keikomik.net, to-corona-ex.com).  No JS is run.
"""
import gzip
import json
import os
import sys
import time

import requests
from requests.adapters import HTTPAdapter
from urllib3.util.retry import Retry

sys.stdout.reconfigure(encoding="utf-8", errors="replace")

HERE = os.path.dirname(os.path.abspath(__file__))
PROXY = {"http": "http://127.0.0.1:10808", "https": "http://127.0.0.1:10808"}
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")

HOSTS = {
    "hyakuro.net": "https://hyakuro.net/manga/my-stepmother-s-love-isn-t-going-how-i-thought/",
    "keikomik.net": "https://keikomik.net/series/eleceed",
    "to-corona-ex.com": "https://to-corona-ex.com/comics/283437641040139",
}

CHAP_RE = __import__("re").compile(r"chapter|episode|bolum|capitulo|issue", __import__("re").I)


def session():
    s = requests.Session()
    s.headers.update({"User-Agent": UA, "Accept-Language": "en-US,en;q=0.9"})
    s.proxies.update(PROXY)
    s.mount("https://", HTTPAdapter(max_retries=Retry(total=1, status_forcelist=[429, 500, 502, 503, 504])))
    return s


def walk(node, path="$", out=None, depth=0):
    """Collect (path, key, sample, length) for dict-lists whose key looks chapter-ish."""
    if out is None:
        out = []
    if depth > 40:
        return out
    if isinstance(node, dict):
        for k, v in node.items():
            p = f"{path}.{k}"
            if isinstance(v, list) and v and all(isinstance(x, dict) for x in v):
                if CHAP_RE.search(k):
                    out.append((p, k, len(v), v[0]))
            walk(v, p, out, depth + 1)
    elif isinstance(node, list):
        for i, v in enumerate(node[:200]):
            walk(v, f"{path}[{i}]", out, depth + 1)
    return out


def extract_next_data(html):
    marker = '<script id="__NEXT_DATA__" type="application/json">'
    i = html.find(marker)
    if i < 0:
        return None
    i += len(marker)
    j = html.find("</script>", i)
    try:
        return json.loads(html[i:j])
    except json.JSONDecodeError:
        return None


def main():
    s = session()
    evidence = []
    for domain, url in HOSTS.items():
        row = {"domain": domain, "series_url": url}
        snap = os.path.join(HERE, "pages", domain + ".html.gz")
        html = gzip.open(snap, "rb").read().decode("utf-8", "replace") if os.path.exists(snap) else ""
        nd = extract_next_data(html) if html else None
        row["next_data_ok"] = nd is not None
        if nd:
            row["build_id"] = nd.get("buildId")
            row["page"] = nd.get("page")
            row["query"] = nd.get("query")
            hits = walk(nd, out=[])
            row["chapter_arrays"] = [
                {"path": p, "key": k, "n": n, "sample": json.dumps(v, ensure_ascii=False)[:300]}
                for p, k, n, v in hits
            ]
            row["page_props_keys"] = sorted((nd.get("props") or {}).get("pageProps", {}).keys())[:40]
            print(f"\n=== {domain} page={row['page']} buildId={row['build_id']} "
                  f"pageProps={row['page_props_keys']}")
            for h in row["chapter_arrays"][:6]:
                print(f"  * {h['path']} n={h['n']} sample={h['sample']}")
            if not row["chapter_arrays"]:
                print("  (no chapter-named arrays in __NEXT_DATA__)")
        # /_next/data probe
        if nd and nd.get("buildId"):
            path = __import__("urllib.parse", fromlist=["urlparse"]).urlparse(url).path
            data_url = (f"https://{domain}/_next/data/{nd['buildId']}"
                        f"{path.rstrip('/')}.json")
            try:
                r = s.get(data_url, timeout=30)
                row["next_data_json"] = {"url": data_url, "status": r.status_code,
                                         "bytes": len(r.content)}
                body = None
                try:
                    body = r.json()
                except ValueError:
                    pass
                if body is not None:
                    hits = walk(body, out=[])
                    row["next_data_json"]["chapter_arrays"] = [
                        {"path": p, "key": k, "n": n, "sample": json.dumps(v, ensure_ascii=False)[:200]}
                        for p, k, n, v in hits
                    ]
                    row["next_data_json"]["top_keys"] = list(body.keys())[:10]
                    print(f"  /_next/data -> {r.status_code} {len(r.content)}B "
                          f"chapter_arrays={len(row['next_data_json']['chapter_arrays'])}")
                    for h in row["next_data_json"]["chapter_arrays"][:4]:
                        print(f"      {h['path']} n={h['n']} sample={h['sample']}")
                else:
                    print(f"  /_next/data -> {r.status_code} {len(r.content)}B (not json)")
            except requests.RequestException as exc:
                row["next_data_json"] = {"url": data_url, "error": str(exc)[:200]}
                print(f"  /_next/data ERROR {exc}")
        evidence.append(row)
        time.sleep(1)
    with open(os.path.join(HERE, "nextdata.jsonl"), "w", encoding="utf-8") as fh:
        for r in evidence:
            fh.write(json.dumps(r, ensure_ascii=False) + "\n")


if __name__ == "__main__":
    main()
