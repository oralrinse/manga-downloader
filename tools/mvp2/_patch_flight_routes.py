#!/usr/bin/env python3
"""One-off: add the reader routes and image keys the Flight diagnosis found.

Evidence: docs/mvp2/agents/flight2/{diag.md,table.csv}.
  revivalscans.com  entries carry only id+number; the reader lives at
                    /read/<series-slug>/<number>, outside /series/<slug>/.
  punkrecordz.com   entries carry slug(=number); the reader drops /manga:
                    /<series-slug>/<number>.
  yurinekoz.com     entries carry a c-prefixed chapter slug; the reader is
                    /manga/<series-slug>/<chapter-slug>.
All three return the page list under `pages`, not `images`.
"""
import pathlib

p = pathlib.Path("grabber/nextflight.go")
s = p.read_text(encoding="utf-8")

old_cases = """\tcase "toongrab.com":
\t\treturn seriesPath + "/chapter-" + url.PathEscape(entry.Number)
\t}"""
new_cases = """\tcase "toongrab.com":
\t\treturn seriesPath + "/chapter-" + url.PathEscape(entry.Number)
\tcase "revivalscans.com":
\t\t// The reader is not under /series/<slug>/: the payload carries only
\t\t// id+number and the site serves /read/<series-slug>/<number>.
\t\tif entry.Number != "" {
\t\t\treturn "/read/" + path.Base(seriesPath) + "/" + url.PathEscape(entry.Number)
\t\t}
\tcase "punkrecordz.com":
\t\t// The series page lives under /manga/<slug>/ but the reader drops the
\t\t// /manga prefix; the payload's slug is the chapter number.
\t\tif entry.slug != "" {
\t\t\treturn "/" + path.Base(seriesPath) + "/" + url.PathEscape(entry.slug)
\t\t}
\tcase "yurinekoz.com":
\t\t// Chapter slugs are c-prefixed (cbonus-58-f78ce), so the anchor scan
\t\t// cannot derive the reader URL and the payload is the only source.
\t\tif entry.slug != "" {
\t\t\treturn seriesPath + "/" + url.PathEscape(entry.slug)
\t\t}
\t}"""
assert old_cases in s, "reader-path anchor missing"
s = s.replace(old_cases, new_cases, 1)

old_key = """\tswitch host {
\tcase "mangamori.dev", "silentquill.net":
\t\tkey = "pages"
\tcase "toon-hub.com":
\t\tkey = "panels"
\t}"""
new_key = """\tswitch host {
\tcase "mangamori.dev", "silentquill.net", "revivalscans.com", "punkrecordz.com", "yurinekoz.com":
\t\tkey = "pages"
\tcase "toon-hub.com":
\t\tkey = "panels"
\t}"""
assert old_key in s, "image-key anchor missing"
s = s.replace(old_key, new_key, 1)

p.write_text(s, encoding="utf-8")
print("patched grabber/nextflight.go")
