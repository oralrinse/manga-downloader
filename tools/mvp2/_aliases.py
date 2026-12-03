import json
import glob

for path in sorted(glob.glob('docs/mvp2/agents/*/results.jsonl')):
    for line in open(path, encoding='utf-8'):
        rec = json.loads(line)
        dom = rec.get('domain', '')
        if dom in ('mangafox.fun', 'speed-manga.net', 'komikindo.cam'):
            print(dom, '->', rec.get('series_url'), rec.get('pages'), rec.get('cbz_sha256'))
