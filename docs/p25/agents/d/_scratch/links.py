import re, os, collections
HTMLDIR = r"\\wsl.localhost\Ubuntu\tmp\p25-d\html"
JOBS = ["toonlook.com","manwadz.cc","hanman18.com","h-comic.com","boylove.cc","jjmhw.cc",
        "cloudwn.shop","2cycomic.com","cartoon18.com","nnhanman.xyz","manwari.cc","rouman5.com",
        "311s.com","m.hipmh.com","cin.blue","yaoi.me","manhuagui.com","tuku.cc","8comic.com",
        "k886.net","m.manhuatai.com","manhuaren.com","xmanhua.com","92mh.com","toon.space"]
for d in JOBS:
    fn = re.sub(r'[^a-z0-9._-]', '_', d.lower()) + ".html"
    p = os.path.join(HTMLDIR, fn)
    if not os.path.exists(p): continue
    h = open(p, encoding="utf-8", errors="ignore").read()
    links = re.findall(r'href=["\']([^"\']+)["\']', h)
    pats = collections.Counter()
    samples = {}
    for l in links:
        if l.startswith(("javascript:", "#", "mailto:")): continue
        path = re.sub(r'https?://[^/]+', '', l)
        seg = path.strip("/").split("/")[0] if path.strip("/") else ""
        key = "/" + seg
        if len(seg) > 24 or not seg: continue
        pats[key] += 1
        samples.setdefault(key, l)
    print(f"## {d}")
    for k, n in pats.most_common(10):
        print(f"   {n:4d} {k:24s} e.g. {samples[k][:90]}")
