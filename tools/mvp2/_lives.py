import json
import glob

for path in sorted(glob.glob('docs/mvp2/agents/*/results.jsonl')):
    for line in open(path, encoding='utf-8'):
        rec = json.loads(line)
        if rec.get('status') != 'LIVE':
            continue
        dom = rec.get('domain', '')
        pages = rec.get('pages', '')
        l8 = rec.get('l8')
        sha = str(rec.get('cbz_sha256', ''))[:16]
        url = str(rec.get('series_url', ''))[:64]
        adapter = rec.get('adapter_observed') or rec.get('adapter') or ''
        print(f'{dom:30} {pages:>4}p l8={l8} {sha:16} {adapter:22} {url}')
