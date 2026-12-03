import re, sys
h = open(sys.argv[1], encoding="utf-8", errors="replace").read()
i = h.find('id="chapterList"')
print("chapterList at", i)
seg = h[i-300:i+1400]
print(seg)
print("=== classes seen in chapter boxes ===")
print(sorted(set(re.findall(r'class="([^"]*chapter[^"]*)"', h)))[:20])
print("=== lock/premium markers ===")
for w in ["premium", "kilit", "locked", "coin", "vip", "uye"]:
    print(w, h.lower().count(w))
print("=== tail of grid ===")
j = h.find('</div>', i)
print(repr(h[h.find('id="chapterList"')+20000: h.find('id="chapterList"')+20600]))
