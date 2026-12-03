import csv, re
from collections import Counter, defaultdict

LED = r'docs\p25\ledger\resource-ledger.csv'
rows = list(csv.DictReader(open(LED, encoding='utf-8')))
print('ledger rows', len(rows))
print('header', list(rows[0].keys()))


def norm(d):
    d = (d or '').strip().lower()
    d = re.sub(r'^https?://', '', d)
    d = re.sub(r'^www\.', '', d)
    return d.split('/')[0].split(':')[0].rstrip('.')


print('\n== (a) duplicate domains ==')
canon = Counter(norm(r['canonical_domain']) for r in rows)
print('duplicate canonical_domain', [(d, n) for d, n in canon.items() if n > 1])
alias_owner = defaultdict(list)
for r in rows:
    for a in (r['alias_domains'] or '').split(';'):
        a = norm(a)
        if a:
            alias_owner[a].append(r['website_id'])
collide = {a: v for a, v in alias_owner.items() if len(v) > 1}
print('alias in >1 row', len(collide), list(collide.items())[:10])
both = {a: (v, canon.get(a)) for a, v in alias_owner.items() if canon.get(a)}
print('alias also canonical elsewhere', len(both), list(both.items())[:10])

print('\n== (b) mirror clusters ==')
names = Counter((r['name'] or '').strip().lower() for r in rows)
dupn = [(n, c) for n, c in names.items() if c > 1 and n]
print('duplicate names', len(dupn), sorted(dupn, key=lambda x: -x[1])[:15])
print('rows with mirror_of set', sum(1 for r in rows if r['mirror_of'].strip()))
print('rows with alias_domains set', sum(1 for r in rows if r['alias_domains'].strip()))

print('\n== (c) UNKNOWN vs ADULT ==')
print('content_rating', Counter(r['content_rating'] for r in rows))
print('category', Counter(r['category'] for r in rows).most_common(10))
print('nsfw_raw', Counter(r['nsfw_raw'] for r in rows))
adult_raw0 = [r for r in rows if r['content_rating'] == 'ADULT' and r['nsfw_raw'] in ('0', 'false', 'False', '')]
print('ADULT with nsfw_raw=0/false:', len(adult_raw0))
for r in adult_raw0[:20]:
    print('  ', r['website_id'], r['canonical_domain'], r['name'], r['nsfw_raw'], r['content_rating'], r['category'])
gen_raw1 = [r for r in rows if r['content_rating'] == 'GENERAL' and r['nsfw_raw'] in ('1', 'true', 'True')]
print('GENERAL with nsfw_raw=1:', len(gen_raw1))
for r in gen_raw1[:20]:
    print('  ', r['website_id'], r['canonical_domain'], r['nsfw_raw'], r['content_rating'])
unk_adult = [r for r in rows if r['category'] == 'unknown' and r['content_rating'] == 'ADULT']
print('category unknown + ADULT:', len(unk_adult))
for r in unk_adult[:20]:
    print('  ', r['website_id'], r['canonical_domain'], r['name'], r['nsfw_raw'])

print('\n== the three ==')
for d in ['hentai1.io', 'nhentaiyaoi.com', 'yurionair.top']:
    print([r for r in rows if norm(r['canonical_domain']) == d])

print('\n== excluded_reason counts ==')
print(Counter(r['excluded_reason'] for r in rows))
print('adult-rated with excluded_reason nonempty:', sum(1 for r in rows if r['content_rating'] == 'ADULT' and r['excluded_reason'].strip()))
print('what reasons:', Counter(r['excluded_reason'] for r in rows if r['content_rating'] == 'ADULT'))
