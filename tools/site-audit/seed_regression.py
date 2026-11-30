import json

NEW = [
    ("www.mangaread.org", "https://www.mangaread.org/manga/kukuku-he-is-the-weakest-of-the-four-heavenly-kings-i-was-dismissed-from-my-job-but-somehow-i-became-the-master-of-a-hero-and-a-holy-maiden/", "1", 19232957, 33, "24343f730877aa2c6d90ab4e93ae3e80eaf3ee5272f4bf24bc3969557c57a0d3"),
    ("rokaricomics.com", "https://rokaricomics.com/manga/ugly-wife/", "1", 31172792, 8, "461f44402a5e74454a7577a3c583e883667eb7100a55001cdd2e3be5b7641b9c"),
    ("en-hijala.com", "https://en-hijala.com/series/fog-land", "66", 10071749, 36, "0a207579c57029b467a2f1f555496e221be5002c8749f0f6cd47d2afa2604146"),
    ("sacachispa.site", "https://sacachispa.site/manga/ae6ecebb-6d0b-442b-9ffa-0713a15b2264/boku-no-seito-wa-otona-gal", "29", 3631801, 23, "591be3958c2cb73f0d54e2c86a8995f9d3c377265a96e44de3ced3abf7938ba2"),
    ("ezmanga.org", "https://ezmanga.org/series/a-despicable-marriage", "71", 3663040, 6, "e1ae510cdecea6659144e7bd559ef03446421d7fb6ea8b9348bd6dd84c5dd786"),
    ("luacomic.org", "https://luacomic.org/series/behind-his-kind-mask", "103", 14185987, 13, "5e71839df11ce31e68343d0e3ffc7e5079dc375adbbb61f70bc64471f4c4256e"),
    ("www.utoon.us", "https://www.utoon.us/en/manga/baby-tyrant.html", "100", 10436206, 10, "83bd46b33250e4787af9683c3bea24a82abd3f2ca53f8ab1878a70062a559f4c"),
    ("manhua.zaimanhua.com", "https://manhua.zaimanhua.com/details/81759", "1", 6646956, 15, "101620e13fa8635e4debd4928aa2355c5d87abfaf8936dff1a52e4804fb20a06"),
]

path = "docs/site-integration/raw/regression.jsonl"
rows = [json.loads(line) for line in open(path)]
have = {(r["domain"], r["chapter"]) for r in rows}
added = 0
for domain, url, chapter, size, entries, sha in NEW:
    if (domain, chapter) in have:
        continue
    rows.append({
        "domain": domain, "url": url, "chapter": chapter,
        "exit": 0, "verify_exit": 0,
        "sha256": sha, "bytes": size, "entries": entries,
    })
    added += 1
open(path, "w", encoding="utf-8").write("".join(json.dumps(r, ensure_ascii=False) + "\n" for r in rows))
print("added", added, "total", len(rows))
