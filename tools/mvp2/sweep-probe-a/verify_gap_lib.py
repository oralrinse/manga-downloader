#!/usr/bin/env python3
"""Shared helpers for the three gap-verification scripts.

Writes fetched pages to docs/mvp2/agents/sweep-probe-a/fixtures/ so the
evidence survives outside /tmp. All requests go through the local proxy and
use a plain browser UA (public pages only).
"""

import hashlib
import json
import os
import re
import struct
import urllib.parse
import urllib.request

UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
PROXY = "http://127.0.0.1:10808"
REPO = "/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader"
FIX = os.path.join(REPO, "docs/mvp2/agents/sweep-probe-a/fixtures")


def fetch(url, referer=None, timeout=30):
    headers = {"User-Agent": UA, "Accept": "text/html,image/avif,image/webp,*/*;q=0.8"}
    if referer:
        headers["Referer"] = referer
    req = urllib.request.Request(url, headers=headers)
    op = urllib.request.build_opener(urllib.request.ProxyHandler({"http": PROXY, "https": PROXY}))
    with op.open(req, timeout=timeout) as r:
        body = r.read()
        return {"url": r.geturl(), "status": r.status,
                "ctype": r.headers.get("Content-Type", ""),
                "len": len(body), "body": body}


def get_html(url, referer=None):
    r = fetch(url, referer=referer)
    return r["status"], r["url"], r["body"].decode("utf-8", "replace")


def fetch_image(url, referer=None):
    r = fetch(url, referer=referer)
    return {"url": r["url"], "status": r["status"], "ctype": r["ctype"],
            "bytes": len(r["body"]), "sha256": hashlib.sha256(r["body"]).hexdigest(),
            "dims": image_dims(r["body"]), "head": r["body"][:12].hex()}


def image_dims(data):
    """Return (w, h) for JPEG/PNG/WebP/GIF without Pillow."""
    try:
        if data[:2] == b"\xff\xd8":  # JPEG
            i = 2
            while i < len(data) - 9:
                if data[i] != 0xFF:
                    i += 1
                    continue
                marker = data[i + 1]
                if marker in (0xC0, 0xC1, 0xC2, 0xC3, 0xC5, 0xC6, 0xC7, 0xC9, 0xCA, 0xCB):
                    h, w = struct.unpack(">HH", data[i + 5:i + 9])
                    return (w, h)
                seg = struct.unpack(">H", data[i + 2:i + 4])[0]
                i += 2 + seg
        elif data[:8] == b"\x89PNG\r\n\x1a\n":
            w, h = struct.unpack(">II", data[16:24])
            return (w, h)
        elif data[:4] == b"RIFF" and data[8:12] == b"WEBP":
            typ = data[12:16]
            if typ == b"VP8 ":
                w, h = struct.unpack("<HH", data[26:30])
                return (w & 0x3FFF, h & 0x3FFF)
            if typ == b"VP8L":
                b = data[21:25]
                bits = int.from_bytes(b, "little")
                return ((bits & 0x3FFF) + 1, ((bits >> 14) & 0x3FFF) + 1)
            if typ == b"VP8X":
                w = int.from_bytes(data[24:27], "little") + 1
                h = int.from_bytes(data[27:30], "little") + 1
                return (w, h)
        elif data[:6] in (b"GIF87a", b"GIF89a"):
            w, h = struct.unpack("<HH", data[6:10])
            return (w, h)
    except Exception:  # noqa: BLE001
        return None
    return None


def save_fixture(name, text):
    os.makedirs(FIX, exist_ok=True)
    path = os.path.join(FIX, name)
    with open(path, "w", encoding="utf-8") as fh:
        fh.write(text)
    return path


def snippet(html, start, end):
    return re.sub(r"\s+", " ", html[max(0, start - 200):end])[:1200]


def unique(seq):
    seen, out = set(), []
    for x in seq:
        if x not in seen:
            seen.add(x)
            out.append(x)
    return out


def norm(href, base):
    return urllib.parse.urljoin(base, href)


def emit(rows, path):
    with open(path, "w", encoding="utf-8") as fh:
        for row in rows:
            fh.write(json.dumps(row, ensure_ascii=False) + "\n")
    print("wrote", path, len(rows), "rows")
