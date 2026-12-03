import csv
import json
import os
import shutil

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), '..', '..'))
RAW = os.path.join(ROOT, 'docs/site-integration/raw')
ROUND = 'mvp2-20261203'
ARCH = '/mnt/h/PersonalComputerSoftware/Code/artifacts/manga-downloader-cbz/' + ROUND
DROP = {'natsu.id', 'hentai20.ink'}

for name in (f'downloads-{ROUND}.jsonl', f'regression-{ROUND}.jsonl'):
    path = os.path.join(RAW, name)
    kept, dropped = [], []
    for line in open(path, encoding='utf-8'):
        line = line.strip()
        if not line:
            continue
        rec = json.loads(line)
        (dropped if rec.get('host') in DROP else kept).append(rec)
    with open(path, 'w', encoding='utf-8') as fh:
        for rec in kept:
            fh.write(json.dumps(rec, ensure_ascii=False) + '\n')
    print(name, 'kept', len(kept), 'dropped', [r['host'] for r in dropped])

path = os.path.join(RAW, f'cbz-archive-{ROUND}.csv')
rows = list(csv.DictReader(open(path, encoding='utf-8')))
kept = [r for r in rows if r['host'] not in DROP]
with open(path, 'w', newline='', encoding='utf-8') as fh:
    w = csv.DictWriter(fh, fieldnames=list(rows[0].keys()))
    w.writeheader()
    w.writerows(kept)
print('archive csv kept', len(kept), 'of', len(rows))

os.makedirs(os.path.join(ARCH, 'mirrors'), exist_ok=True)
for entry in os.listdir(ARCH):
    for drop in DROP:
        if entry.startswith(drop + '-'):
            shutil.move(os.path.join(ARCH, entry), os.path.join(ARCH, 'mirrors', entry))
            print('moved to mirrors/', entry)
