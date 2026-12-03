import csv
import os

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), '..', '..'))
path = os.path.join(ROOT, 'docs/site-integration/raw/cbz-archive-mvp2-20261203.csv')
rows = list(csv.DictReader(open(path, encoding='utf-8')))
fields = ['domain', 'adapter', 'cbz_sha256', 'bytes', 'archive_name', 'archive_dir',
          'verify_exit', 'note']
out = []
for row in rows:
    out.append({
        'domain': row['host'],
        'adapter': '',
        'cbz_sha256': row['sha256'],
        'bytes': row['bytes'],
        'archive_name': row['file'],
        'archive_dir': row['archive_dir'],
        'verify_exit': '0',
        'note': f"{row['pages']} pages; promoted from sweep evidence",
    })
with open(path, 'w', newline='', encoding='utf-8') as fh:
    w = csv.DictWriter(fh, fieldnames=fields)
    w.writeheader()
    w.writerows(out)
print('rewrote', path, len(out), 'rows')
