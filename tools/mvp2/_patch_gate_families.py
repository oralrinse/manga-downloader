#!/usr/bin/env python3
"""Pin the two profile-family gate rows and extend the default set."""
import pathlib

p = pathlib.Path("tools/mvp2/regress.sh")
s = p.read_text(encoding="utf-8")

old = (
    'DEFAULT="manwauu.cc jjmhw.cc flash-manga.net inu-manga.net asuratoons.info \\\n'
    "readfairytail.com webtoonoku.org tonarinoyj.jp hentaimanga.me manhwabuddy.com \\\n"
    'mangadrama.com zazamanga.com"'
)
new = (
    'DEFAULT="manwauu.cc jjmhw.cc flash-manga.net inu-manga.net asuratoons.info \\\n'
    "readfairytail.com webtoonoku.org tonarinoyj.jp hentaimanga.me manhwabuddy.com \\\n"
    'mangadrama.com zazamanga.com komiku.org mangaread.org"'
)
assert old in s, "DEFAULT anchor missing"
s = s.replace(old, new, 1)

old_py = 'rows = {}\nfor path in sorted(glob.glob("docs/site-integration/raw/downloads-*.jsonl")):'
new_py = '''# Hosts whose ledger rows are ambiguous: several archived series under one host,
# or an older schema with no chapter field. Pinning them keeps the gate honest -
# the expected bytes belong to one named chapter instead of "whatever this host
# was archived with last".
PINNED = {
    # MangaReader declarative profile family. komiku.org has four archived
    # series, so newest-wins would pair one series URL with another's hash.
    "komiku.org": (
        "https://komiku.org/manga/kingdom/",
        "1",
        "f1c8e8198f9e7861",
        "profile-mangareader",
    ),
    # Declarative Madara profile family. The p14..p18 rows carry no chapter
    # field, so chapter 1 is pinned with the hash that archive produced.
    "mangaread.org": (
        "https://mangaread.org/manga/kukuku-he-is-the-weakest-of-the-four-heavenly-kings-",
        "1",
        "24343f730877aa2c",
        "profile-madara",
    ),
}

rows = {}
for path in sorted(glob.glob("docs/site-integration/raw/downloads-*.jsonl")):'''
assert old_py in s, "plan anchor missing"
s = s.replace(old_py, new_py, 1)

old_loop = "for host in sorted(want):\n    rec = rows.get(host)\n    if not rec:"
new_loop = '''for host in sorted(want):
    pin = PINNED.get(host)
    if pin:
        url, chapter, sha, adapter = pin
        if family and family not in adapter:
            print(f"{host}\\tFILTERED\\t\\t\\t\\t")
            continue
        print(f"{host}\\t{url}\\t{chapter}\\t{sha}\\t\\t{adapter}")
        continue
    rec = rows.get(host)
    if not rec:'''
assert old_loop in s, "loop anchor missing"
s = s.replace(old_loop, new_loop, 1)

p.write_text(s, encoding="utf-8")
print("patched tools/mvp2/regress.sh")
