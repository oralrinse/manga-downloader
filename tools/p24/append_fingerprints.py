import csv

path = "docs/p22/fingerprints.csv"
rows = list(csv.reader(open(path, encoding="utf-8")))
hdr = rows[0]
new = [
    ["elftoon.net", "nextjs app router (RSC flight, per-page imageUrl)", "h1.font-bold",
     'a[data-prefetch-policy="intent"][href*="/chapter/"]', "the anchor itself (absolute on .net)",
     'n/a (DOM carries only a subset of <img alt="Page N">)',
     'flight: "pages":[{"pageNumber":N,"kind":"CONTENT","isRedacted":false,"imageUrl":"/uploads/..."}]',
     "src relative to the site root", "full list server-rendered", "none", "http",
     "native-flight (grabber/elftoon.go reuses rscComic + rscComicDownloadablePages)",
     "grabber/testdata/elftoon/", "2026-12-03", "L8"],
    ["mangastep.com", "wordpress manga themesia", "h1", "#chapterlist li", "a", "(ts_reader / #readerarea)",
     "manifest in ts_reader when the DOM has no <img>", "n/a", "full list in DOM", "n/a", "http",
     "profile-mangathemesia (needs an enabled profile; a plain-html holder must NOT claim it)",
     "", "2026-12-03", "L8"],
    ["amangaplanet.com.tr", "wordpress madara (turkish)", "h1", "li.wp-manga-chapter", "a", "a",
     "div.reading-content img", "src", "ajax /ajax/chapters", "none", "http",
     "profile-madara (ajax fallback in grabber/generic.go)", "", "2026-12-03", "L8"],
    ["mangatop.org", "wordpress madara", "h1", "li.wp-manga-chapter", "a", "a",
     "div.reading-content img", "src", "ajax /ajax/chapters", "none", "http",
     "profile-madara (ajax fallback)", "", "2026-12-03", "L8"],
    ["nabicix.com", "wordpress manga themesia", "h1", "#chapterlist li", "a", "(ts_reader)",
     "#readerarea img / ts_reader manifest", "src", "full list in DOM", "n/a", "http",
     "profile-mangathemesia", "", "2026-12-03", "L8"],
    ["marmota.me", "wordpress madara (comic/)", "h1", "li.wp-manga-chapter", "a", "a",
     "div.reading-content img", "src", "ajax /ajax/chapters at <path>/ajax/chapters", "none", "http",
     "profile-madara + plain-html", "", "2026-12-03", "L8"],
    ["borutoexplorer.com.br", "wordpress madara behind a reader subdomain (leitor.*)", "h1",
     "li.wp-manga-chapter", "a", "a", "div.reading-content img", "src", "ajax /ajax/chapters", "none", "http",
     "native tcb (domain-agnostic; a profile domain list cannot cover leitor.*)", "", "2026-12-03", "L8"],
    ["kamisama.com.br", "wordpress madara behind a reader subdomain (leitor.*)", "h1",
     "li.wp-manga-chapter", "a", "a", "div.reading-content img", "src",
     "ajax /ajax/chapters returns 4 rows for dragon-ball-af", "none", "http", "native tcb", "",
     "2026-12-03", "L8"],
]
w = csv.writer(open(path, "w", encoding="utf-8", newline=""))
w.writerow(hdr)
for r in rows[1:]:
    w.writerow(r)
for r in new:
    w.writerow(r)
print("appended", len(new), "rows; total", len(rows) - 1 + len(new))
