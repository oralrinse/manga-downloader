import csv
from collections import Counter

p = 'docs/site-integration/inventory/site-test-matrix.csv'
rows = list(csv.DictReader(open(p, encoding='utf-8')))
print('total rows', len(rows))
print('header', list(rows[0].keys()))
print('status', Counter(r['status'] for r in rows))
print('l7 yes', sum(1 for r in rows if r['l7'] == 'yes'))
print('l8 yes', sum(1 for r in rows if r['l8'] == 'yes'))
print('distinct cbz_sha256', len({r['cbz_sha256'] for r in rows if r['cbz_sha256']}))
print('distinct verify_exit==0', len({r['cbz_sha256'] for r in rows if r['cbz_sha256'] and r['verify_exit'] == '0'}))
print('adult names present', [r['domain'] for r in rows if any(d in r['domain'] for d in ['hentai1.io', 'nhentaiyaoi.com', 'yurionair.top'])])
print('rounds', Counter(r['round'] for r in rows).most_common())
print('evidence_level', Counter(r['evidence_level'] for r in rows))
print('cbz_on_disk', Counter(r['cbz_on_disk'] for r in rows))
# duplicates
print('dup domains', [d for d, n in Counter(r['domain'] for r in rows).items() if n > 1])
# status by nsfw indicator? no nsfw column
# LIVE rows missing hash
live = [r for r in rows if r['status'] == 'LIVE_DOWNLOAD_VERIFIED']
print('live count', len(live), 'live without hash', sum(1 for r in live if not r['cbz_sha256']))
print('live rows l8=no', sum(1 for r in live if r['l8'] != 'yes'))
print('live distinct hashes', len({r['cbz_sha256'] for r in live if r['cbz_sha256']}))
print('live dup hash groups', [(h, c) for h, c in Counter(r['cbz_sha256'] for r in live if r['cbz_sha256']).items() if c > 1])
