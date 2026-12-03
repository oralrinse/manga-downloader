#!/usr/bin/env python3
"""Static decoder for Next.js App Router flight payloads found in pages/.

Reproduces grabber/flight.go's nextFlightStream + extractBalancedJSON in plain
Python (regex + json only, no JS evaluation) and looks for chapter-list arrays.
"""
import gzip
import json
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
PAGES = os.path.join(HERE, "pages")

PUSH_RE = re.compile(r'self\.__next_f\.push\(\[1,"(.*?)"\]\)', re.S)
# key: [ ... ]  (RSC rows look like  a:["..."]  or "initialChapters":[{...}])
ARRAY_KEY_RE = re.compile(r'"([A-Za-z0-9_$]+)"\s*:\s*\[')
ROW_KEY_RE = re.compile(r'(?m)^([0-9a-zA-Z]+):\[')

CHAPTER_KEY_RE = re.compile(r'(?i)(chapter|chapters|episode|episodes|bolum|bölüm|'
                            r'chap|tome|kapitel|part|serie|volume)')
CH_FIELDS = ("chapterNumber", "chapter_number", "number", "chapter", "slug",
             "episode", "episodeNumber", "chap", "name", "title")


def balanced(s, start):
    """Return the JSON object/array starting at/after start, or None."""
    while start < len(s) and s[start] not in "{[":
        start += 1
    if start >= len(s):
        return None
    opener = s[start]
    closer = "}" if opener == "{" else "]"
    depth = 0
    in_str = False
    esc = False
    for i in range(start, len(s)):
        c = s[i]
        if in_str:
            if esc:
                esc = False
            elif c == "\\":
                esc = True
            elif c == '"':
                in_str = False
            continue
        if c == '"':
            in_str = True
        elif c == opener:
            depth += 1
        elif c == closer:
            depth -= 1
            if depth == 0:
                return s[start:i + 1]
    return None


def flight_stream(html):
    chunks = PUSH_RE.findall(html)
    out = []
    bad = 0
    for c in chunks:
        try:
            out.append(json.loads('"' + c + '"'))
        except json.JSONDecodeError:
            bad += 1
    return "".join(out), len(chunks), bad


def chapter_score(key, arr):
    """How chapter-list-like is this decoded array? Returns (score, info)."""
    if not isinstance(arr, list) or not arr:
        return 0, {}
    objs = [e for e in arr if isinstance(e, dict)]
    if len(objs) < max(1, len(arr) // 2):
        return 0, {}
    fields = set()
    for e in objs:
        fields.update(e.keys())
    ch_entries = 0
    url_entries = 0
    for e in objs:
        slug = e.get("slug") or e.get("url") or e.get("href") or e.get("link") or ""
        num = e.get("chapterNumber", e.get("chapter_number", e.get("number",
                    e.get("chapter", e.get("episodeNumber", None)))))
        if num is not None or (slug and isinstance(slug, str) and
                               re.search(r"(?i)(chapter|bolum|episode|/ch[-/]|/read/)", slug)):
            ch_entries += 1
        if isinstance(slug, str) and slug:
            url_entries += 1
    key_hit = bool(CHAPTER_KEY_RE.search(key))
    frac = ch_entries / len(objs)
    score = 0
    if key_hit:
        score += 3
    score += int(frac * 4)
    if url_entries:
        score += 1
    if len(objs) >= 2:
        score += 1
    return score, {"entries": len(arr), "dict_entries": len(objs),
                   "chapter_like": ch_entries, "with_url": url_entries,
                   "fields": sorted(fields)[:18]}


def chapter_url(base, entry, chapter_path=""):
    """Best-effort chapter URL from an entry; never invents a slug."""
    for k in ("url", "href", "link", "path", "slug"):
        v = entry.get(k)
        if isinstance(v, str) and v:
            if v.startswith("http"):
                return v
            if v.startswith("/"):
                return base.rstrip("/") + v
            return base.rstrip("/") + (chapter_path or "/") + v
    return ""


def analyze(domain, html):
    stream, pushes, bad = flight_stream(html)
    res = {"domain": domain, "next_f_pushes": pushes, "decode_errors": bad,
           "stream_bytes": len(stream), "keys": {}, "best": None}
    if not stream:
        return res
    seen = set()
    candidates = []
    for m in ARRAY_KEY_RE.finditer(stream):
        key = m.group(1)
        if key in seen:
            continue
        idx = m.end() - 1
        raw = balanced(stream, idx)
        if raw is None:
            continue
        try:
            arr = json.loads(raw)
        except json.JSONDecodeError:
            continue
        seen.add(key)
        if not isinstance(arr, list) or not arr:
            continue
        if not all(isinstance(e, dict) for e in arr):
            continue
        score, info = chapter_score(key, arr)
        info["score"] = score
        if score >= 5:
            candidates.append((score, key, arr, info))
        if key.lower() in ("initialchapters", "chapters", "chapterlist", "episodes",
                           "episodelist", "chapterdata", "volumes", "items",
                           "chaptersdata", "series", "manga"):
            res["keys"][key] = {"len": len(arr), **info}
    # RSC unquoted rows: 2b:[...]
    for m in ROW_KEY_RE.finditer(stream):
        key = "row:" + m.group(1)
        raw = balanced(stream, m.end() - 1)
        if raw is None:
            continue
        try:
            arr = json.loads(raw)
        except json.JSONDecodeError:
            continue
        if isinstance(arr, list) and arr and all(isinstance(e, dict) for e in arr):
            score, info = chapter_score(key, arr)
            info["score"] = score
            if score >= 5:
                candidates.append((score, key, arr, info))
            res["keys"].setdefault(key, {"len": len(arr), **info})

    if candidates:
        candidates.sort(key=lambda c: (-c[0], -c[3]["entries"]))
        score, key, arr, info = candidates[0]
        fields = info["fields"]
        num_field = next((f for f in ("chapterNumber", "chapter_number", "number",
                                      "chapter", "episodeNumber") if f in fields), "")
        slug_field = next((f for f in ("slug", "url", "href", "link", "path")
                           if f in fields), "")
        res["best"] = {
            "key": key,
            "score": score,
            "decoded_chapters": info["entries"],
            "number_field": num_field,
            "url_field": slug_field,
            "sample": {k: arr[0][k] for k in list(arr[0])[:12]},
            "sample_urls": [chapter_url("https://" + domain, e) for e in arr[:3]],
            "all_candidates": [{"key": k, "entries": i["entries"], "score": s}
                               for s, k, _, i in candidates[:8]],
        }
    return res


def main():
    rows = []
    only = set(sys.argv[1:])
    with open(os.path.join(HERE, "evidence.jsonl"), encoding="utf-8") as fh:
        ev = {json.loads(l)["domain"]: json.loads(l) for l in fh if l.strip()}
    for domain, e in ev.items():
        if only and domain not in only:
            continue
        snap = e.get("page_snapshot") or ""
        if not snap:
            rows.append({"domain": domain, "error": "no snapshot", "next_f_pushes": 0,
                         "stream_bytes": 0, "keys": {}, "best": None})
            continue
        with gzip.open(os.path.join(HERE, snap), "rb") as fh:
            html = fh.read().decode("utf-8", "replace")
        res = analyze(domain, html)
        res["http_status"] = e.get("http_status")
        rows.append(res)
    with open(os.path.join(HERE, "flight.jsonl"), "w", encoding="utf-8") as out:
        for r in rows:
            out.write(json.dumps(r, ensure_ascii=False) + "\n")
    for r in rows:
        b = r.get("best")
        print(f"{r['domain']:<28} pushes={r.get('next_f_pushes'):>3} "
              f"stream={r.get('stream_bytes', 0):>7} "
              + (f"BEST key={b['key']!r} n={b['decoded_chapters']} "
                 f"num={b['number_field']!r} url={b['url_field']!r}" if b else "no chapter array"))


if __name__ == "__main__":
    main()
