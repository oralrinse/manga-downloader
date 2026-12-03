import json, collections
rows = [json.loads(l) for l in open('docs/mvp2/agents/unrecognised/_work/targets.jsonl')]
bad = [r for r in rows if 'href=' in r.get('series_url', '') or '"' in r.get('series_url', '') or not r.get('series_url', '').startswith('http')]
print('total', len(rows), 'bad', len(bad))
for r in bad:
    print('%-30s %-3s %s' % (r['domain'], r.get('home_status'), r['series_url'][:130]))
