import csv

rows = [r for r in csv.DictReader(open("docs/site-integration/inventory/site-test-matrix.csv"))
        if r["status"] == "LIVE_DOWNLOAD_VERIFIED"]
rows.sort(key=lambda r: -int(r["cbz_bytes"] or 0))
print(len(rows))
for r in rows:
    size = format(int(r["cbz_bytes"] or 0), ",")
    print("| {} | {} | {} / {} | {} | `{}` |".format(
        r["domain"], r["adapter"] or "-", r["chapters"] or "?", r["pages"] or "?",
        size, (r["sha256"] or "")[:12]))
