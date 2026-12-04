import pathlib
import sys

p = pathlib.Path("docs/mvp2/product-results.md")
t = p.read_text(encoding="utf-8")

anchor = "## 8. Site coverage added for real users"
if anchor not in t:
    sys.exit("anchor missing")

section = """### What the validator accepts and refuses

A page is refused as a site-side placeholder only when it cannot be a page:
a solid grey, coloured or black image, a fully transparent one, a
"placeholder-sized" one (an edge under 64 px), a banner-shaped strip spliced
into the page list, or an image whose bytes do not decode. A **plain white
page is a page** — real chapters contain empty pages between scenes, and
`readfairytail.com` chapter 1 was refused for exactly that reason before this
rule was separated out.

"""

t = t.replace(anchor, section + anchor, 1)
p.write_text(t, encoding="utf-8")
print("product-results.md updated")
