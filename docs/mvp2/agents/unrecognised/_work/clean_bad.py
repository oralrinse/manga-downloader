#!/usr/bin/env python3
"""Recover the real series URL from sweep rows whose series_url contains a raw
`href="` fragment (sweep extractor bug: it urljoined the whole attribute)."""
import json, re, sys
from urllib.parse import urlparse

ROOT = "docs/mvp2/agents/unrecognised/_work"


def clean(u):
    u = u.strip().strip('"').strip("'")
    # origin + '/href="<rel>"'  ->  origin + rel
    m = re.match(r'^(https?://[^/]+)/href="(.*)$', u)
    if m:
        origin, rest = m.group(1), m.group(2).rstrip('"')
        if rest.startswith("https:/") and not rest.startswith("https://"):
            rest = "https://" + rest[len("https:/"):].lstrip("/")
        if rest.startswith("http:/") and not rest.startswith("http://"):
            rest = "http://" + rest[len("http:/"):].lstrip("/")
        if rest.startswith("http://") or rest.startswith("https://"):
            return rest
        return origin + ("/" + rest.lstrip("/"))
    # origin + '/https:/host/path' -> https://host/path
    m = re.match(r'^(https?://[^/]+)/(https?):/(.*)$', u)
    if m:
        return m.group(2) + "://" + m.group(3).lstrip("/")
    # leftover double slash after host: https://host//comic/x -> /comic/x
    m = re.match(r'^(https?://[^/]+)//(.*)$', u)
    if m:
        return m.group(1) + "/" + m.group(2)
    return u


def main():
    rows = [json.loads(l) for l in open(ROOT + "/targets.jsonl")]
    out = []
    for r in rows:
        u = r.get("series_url", "")
        if "href=" in u or '"' in u:
            c = clean(u)
            out.append({"domain": r["domain"], "series_url": c,
                        "orig": u, "home_status": r.get("home_status"),
                        "status": r.get("status")})
    with open(ROOT + "/targets2.jsonl", "w") as f:
        for r in out:
            f.write(json.dumps(r, ensure_ascii=False) + "\n")
    for r in out:
        print("%-30s %s" % (r["domain"], r["series_url"]))
    print("wrote", len(out), "-> targets2.jsonl")


if __name__ == "__main__":
    main()
