import csv, re, json, os, sys, time, hashlib, threading
from concurrent.futures import ThreadPoolExecutor
import requests

UNI = r"H:\PersonalComputerSoftware\Code\repository\manga-downloader\docs\p25\agents\d\_scratch\universe.csv"
OUTDIR = r"\\wsl.localhost\Ubuntu\tmp\p25-d"
HTMLDIR = os.path.join(OUTDIR, "html")
PROXY = "http://127.0.0.1:10808"
UA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

rows = list(csv.DictReader(open(UNI, encoding="utf-8-sig")))
adult_kw = re.compile(r'漫|畫|画|韓|韩|腐|耽|成人|绅士|紳士|色|涩|黃|黄|H漫|18|福利|本子|同人|BL|yaoi|百合|エロ|禁|妻|偷|诱惑')
known_adult = re.compile(r'18comic|jmcomic|wn07|wn01|cloudwn|xchina|manwa|manwang|hipmh|bika|mxs12|mxshm|kalamhw|jjmhw|hanman|uuhanman|nnhanman|mhhanman|ikanhm|hanmandq|boylove|yidan|mybl|toonlook|xiutaku|rouman|liumhua|liumhua|cin\.blue|h-comic|bakamh|2cycomic|311s|18mh|long52|x18\.cn|copy3000|copymanga|baozimh|yemancomic|177pica|51manga|manhua|manhuabika')

def want(r):
    if r["nsfw_raw"] == "1":
        return True
    if r["check_status"] != "ok":
        return False
    blob = r["domain"] + " " + (r["name"] or "")
    if known_adult.search(r["domain"]):
        return True
    return bool(adult_kw.search(r["name"] or ""))

sel = [r for r in rows if want(r)]
# dedupe by domain
seen = set(); sel2 = []
for r in sel:
    d = r["domain"].lower()
    if d in seen: continue
    seen.add(d); sel2.append(r)
sel = sel2
print("probe set:", len(sel), flush=True)

def fetch(url, proxy=None, timeout=12):
    s = requests.Session()
    s.headers.update({"User-Agent": UA, "Accept-Language": "zh-CN,zh;q=0.9,en;q=0.8"})
    p = proxy
    last = ""
    try:
        r = s.get(url, timeout=timeout, allow_redirects=True, proxies=({"http": p, "https": p} if p else None), verify=False)
        return r.status_code, r.url, r.content, p or "direct", ""
    except Exception as e:
        return 0, url, b"", p or "direct", type(e).__name__ + ":" + str(e)[:120]

def classify(html, final):
    h = html.decode("utf-8", "ignore")
    low = h.lower()
    sig = []
    gen = ""
    m = re.search(r'<meta[^>]+name=["\']generator["\'][^>]+content=["\']([^"\']+)', h, re.I)
    if m: gen = m.group(1)
    for k, pat in [
        ("madara", r'wp-content/themes/madara|wp-manga|admin-ajax\.php'),
        ("themesia", r'chapter-grid|list-chapters|ts_reader|mangathemesia|themesia'),
        ("mangareader", r'mangareader|manga-reader'),
        ("wordpress", r'wp-content/themes/'),
        ("nextjs", r'__NEXT_DATA__|_next/static'),
        ("nuxt", r'__NUXT__|_nuxt/'),
        ("rsc", r'self\.__next_f|__RSC'),
        ("cf", r'just a moment|cf-chl|challenge-platform|cf_chl_opt'),
        ("gatekeeper", r'正在验证浏览器|challenge_required|gatekeeper'),
        ("alpine", r'x-data|x-for'),
        ("vue", r'vue(\.min)?\.js|data-v-'),
        ("jquery", r'jquery'),
    ]:
        if re.search(pat, low):
            sig.append(k)
    # reader-ish links
    links = re.findall(r'href=["\']([^"\']{0,120})["\']', h)
    readerish = [l for l in links if re.search(r'/manga/|/comic/|/manhua/|/chapter|/read', l)][:8]
    return gen, sig, readerish

results = []
lock = threading.Lock()
def work(r):
    dom = r["domain"]
    url = "https://" + dom + "/"
    t0 = time.time()
    code, final, body, via, err = fetch(url)
    used = "direct"
    if code == 0 or code in (403, 503, 521, 522, 523, 525, 526) or len(body) < 800:
        code2, final2, body2, via2, err2 = fetch(url, proxy=PROXY, timeout=15)
        if code2 != 0 and (code == 0 or len(body2) > len(body) or code2 == 200):
            code, final, body, used, err = code2, final2, body2, "proxy", err2
    gen, sig, reader = classify(body, final)
    rec = dict(domain=dom, db_website_id=r["db_website_id"], name=r["name"], nsfw=r["nsfw_raw"],
               language=r["language"], check_status_db=r["check_status"], http_code=code,
               final_url=final, via=used, err=err, bytes=len(body), generator=gen,
               signals="|".join(sig), reader_links=";".join(reader[:6]))
    fn = re.sub(r'[^a-z0-9._-]', '_', dom.lower())
    if body:
        open(os.path.join(HTMLDIR, fn + ".html"), "wb").write(body[:3_000_000])
    with lock:
        results.append(rec)
        print(f'{code:3d} {used:6s} {dom:34s} {gen[:30]:32s} {"|".join(sig)[:60]}', flush=True)
    return rec

with ThreadPoolExecutor(max_workers=12) as ex:
    list(ex.map(work, sel))

json.dump(results, open(os.path.join(OUTDIR, "probe_home.json"), "w", encoding="utf-8"), ensure_ascii=False, indent=1)
print("done", len(results))
