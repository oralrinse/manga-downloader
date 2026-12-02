import csv

path = "docs/p22/fingerprints.csv"
rows = list(csv.reader(open(path, encoding="utf-8")))
hdr = rows[0]
new = [
    ["cn.bzmanga.com / cn.webmota.com / cn.dinnerku.com / cn.kukuc.co",
     "baozimh cms simplified-chinese mirror of www.twmanga.com (ALIAS, not a new source)",
     "h1 (brand; real title in .comics-detail__title)",
     ".comics-chapters__item (a[href*=/user/page_direct])", "the item itself", "the item itself",
     "img in the reader page container", "src", "one chapter per page_direct fetch", "none", "http",
     "native baozimh (grabber/baozimh.go Test whitelist + registry Domains)",
     "", "2026-12-03",
     "L7 alias proof: cn.bzmanga.com/comic/dingjiqiyunqiaoqiaoxiulianqiannian-yuewenmanhua ch1 and "
     "www.twmanga.com same slug ch1 both give 34 pages / 4,353,385 B / sha256 684e8893ca00967e"],
]
w = csv.writer(open(path, "w", encoding="utf-8", newline=""))
w.writerow(hdr)
for r in rows[1:]:
    w.writerow(r)
for r in new:
    w.writerow(r)
print("appended", len(new), "rows; total", len(rows) - 1 + len(new))
