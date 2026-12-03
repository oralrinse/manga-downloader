import sqlite3, re, sys
from collections import defaultdict

db = r'H:\PersonalComputerSoftware\Code\MangaResources\database\manga.db'
c = sqlite3.connect('file:' + db + '?mode=ro', uri=True)
cur = c.cursor()

print("=== table counts ===")
for t in ['websites', 'source_rules', 'website_sources']:
    print(t, cur.execute('select count(*) from ' + t).fetchone()[0])

print("=== nsfw ===")
print('split', cur.execute('select nsfw,count(*) from websites group by nsfw order by nsfw').fetchall())
print('null', cur.execute('select count(*) from websites where nsfw is null').fetchone()[0])
print('non01', cur.execute('select count(*) from websites where nsfw not in (0,1)').fetchone()[0])
print('typ', cur.execute('select typeof(nsfw),count(*) from websites group by typeof(nsfw)').fetchall())

rows = cur.execute('select website_id,name,domain,nsfw,url,aliases from websites').fetchall()


def norm(u):
    if not u:
        return ''
    d = u.strip().lower()
    d = re.sub(r'^https?://', '', d)
    d = re.sub(r'^www\.', '', d)
    d = d.split('/')[0].split(':')[0]
    return d


print("=== duplicate domain (verbatim) ===")
m = defaultdict(list)
for r in rows:
    m[norm(r[2])].append(r)
dups = {k: v for k, v in m.items() if len(v) > 1}
print('groups', len(dups))
for k, v in list(dups.items())[:20]:
    print('DUP', k, [(x[0], x[1], x[3]) for x in v])

print("=== same normalized domain from url too ===")
mu = defaultdict(list)
for r in rows:
    mu[norm(r[4])].append(r)
dupu = {k: v for k, v in mu.items() if len(v) > 1}
print('url-norm groups', len(dupu))
for k, v in list(dupu.items())[:20]:
    print('DUPURL', k, [(x[0], x[1], x[3]) for x in v])

print("=== three adult sites ===")
for d in ['hentai1.io', 'nhentaiyaoi.com', 'yurionair.top']:
    r = cur.execute('select website_id,name,domain,nsfw,url,category from websites where lower(domain)=? or lower(domain)=? or lower(url) like ?', (d, 'www.' + d, '%' + d + '%')).fetchall()
    print(d, r)
r = cur.execute("select website_id,name,domain,nsfw from websites where domain like '%hentai1%' or domain like '%nhentaiyaoi%' or domain like '%yurionair%'").fetchall()
print('substr', r)

print("=== websites columns sample ===")
print([x[1] for x in cur.execute('pragma table_info(websites)')])
