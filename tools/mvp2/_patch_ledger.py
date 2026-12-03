#!/usr/bin/env python3
"""One-off: teach the ledger the Japanese public suffixes it needs."""
import pathlib

p = pathlib.Path(__file__).with_name("ledger.py")
s = p.read_text(encoding="utf-8")
old = '''SUFFIXES = {"co.uk", "org.uk", "com.tr", "com.ua", "my.id", "org.es", "co.id",
            "co.jp", "com.br", "com.au", "com.cn", "com.tw", "com.ar", "com.mx"}'''
new = '''# Multi-label public suffixes we have actually met. Without "ne.jp" a host
# such as dbook.docomo.ne.jp collapses to "ne.jp", which both merges unrelated
# hosts and leaves its queue row unmatched (the site then shows UNPROCESSED).
SUFFIXES = {"co.uk", "org.uk", "com.tr", "com.ua", "my.id", "org.es", "co.id",
            "co.jp", "com.br", "com.au", "com.cn", "com.tw", "com.ar", "com.mx",
            "ne.jp", "or.jp", "ac.jp", "go.jp", "ed.jp", "gr.jp", "lg.jp"}'''
assert old in s, "suffix block not found"
p.write_text(s.replace(old, new), encoding="utf-8")
print("patched")
