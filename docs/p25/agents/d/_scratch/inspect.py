import re, os, json, collections
HTMLDIR = r"\\wsl.localhost\Ubuntu\tmp\p25-d\html"
JOBS = ["manhuabika.com","manwa.me","manwadz.cc","manwali.cc","mwuu.cc","boylove.cc","boylove4.xyz",
        "hanman18.com","jjmhw.cc","jjmhw2.top","mxs12.cc","mxshm.top","nnhanman.xyz","manwari.cc",
        "cloudwn.shop","wn07.cfd","wn01.cfd","wn01.link","toonlook.com","h-comic.com","2cycomic.com",
        "311s.com","92mh.com","xmanhua.com","yemancomic.com","18mh.org","xgmn8.vip","tuku.cc",
        "m.hipmh.com","cartoon18.com","cin.blue","yaoi.me","18comic.vip","kalamhw.com","bakamh.com",
        "manhuagui.com","tw.manhuagui.com","8comic.com","jjmhw","ikanhm.top","toon.space","rouman5.com"]
for d in JOBS:
    fn = re.sub(r'[^a-z0-9._-]', '_', d.lower()) + ".html"
    p = os.path.join(HTMLDIR, fn)
    if not os.path.exists(p):
        print(f"## {d:26s} NO FILE"); continue
    b = open(p, "rb").read()
    for enc in ("utf-8", "gb18030", "big5"):
        try:
            h = b.decode(enc); used = enc; break
        except Exception:
            continue
    else:
        h = b.decode("utf-8", "ignore"); used = "ignore"
    t = re.search(r"<title[^>]*>(.*?)</title>", h, re.S | re.I)
    title = re.sub(r"\s+", " ", t.group(1)).strip()[:70] if t else ""
    desc = re.search(r'<meta[^>]+name=["\']description["\'][^>]+content=["\']([^"\']{0,100})', h, re.I)
    print(f"## {d:26s} {len(b):8d}B enc={used:8s} title={title!r}")
    if desc: print("    desc:", desc.group(1)[:100])
    # engine markers
    marks = []
    for k, pat in [("madara", r"wp-manga|themes/madara|admin-ajax"), ("wp", r"wp-content"),
                   ("themesia", r"ts_reader|chapter-grid|list-chapters"), ("next", r"__NEXT_DATA__"),
                   ("nuxt", r"__NUXT__"), ("vue", r"data-v-|vue\.min"), ("react", r"react"),
                   ("pica", r"pica|bika"), ("manwa", r"manwa"), ("jm", r"18comic|jmcomic|jmapinode"),
                   ("gallery", r"MeiuPic|gallery"), ("api", r"/api/")]:
        if re.search(pat, h, re.I): marks.append(k)
    print("    marks:", ",".join(marks))
    imgs = re.findall(r'<img[^>]+src=["\']([^"\']{0,90})', h)[:6]
    print("    imgs:", " | ".join(imgs))
    txt = re.sub(r"<script.*?</script>|<style.*?</style>", " ", h, flags=re.S | re.I)
    txt = re.sub(r"<[^>]+>", " ", txt)
    txt = re.sub(r"\s+", " ", txt).strip()
    print("    text:", txt[:180])
