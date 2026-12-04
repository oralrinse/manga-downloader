#!/usr/bin/env python3
"""Give every gate row the same per-page retry budget.

A gate that fails because a CDN dropped one page teaches nothing: the comparison
is on the whole-archive hash, so retries cannot hide a real regression. Without
them, a slow host turns the gate red at random (flash-manga.net timed out on
pages 5 and 10 while the other 13 rows passed).
"""
import pathlib

p = pathlib.Path("tools/mvp2/regress.sh")
s = p.read_text(encoding="utf-8")

old = '''    extra = " -r 2 --timeout 60s" if host in ("manwauu.cc", "mangarama.com.ua") else ""'''
new = '''    # Every row gets the same retry budget: a dropped page is a network fact,
    # and the comparison is on the archive hash, so retrying cannot hide a real
    # regression. manwauu.cc needs a longer timeout on top of that.
    extra = " -r 3 --timeout 3m"
    if host in ("manwauu.cc", "mangarama.com.ua"):
        extra = " -r 2 --timeout 60s"'''
assert old in s, "extra anchor missing"
s = s.replace(old, new, 1)
p.write_text(s, encoding="utf-8")
print("patched tools/mvp2/regress.sh retry budget")
