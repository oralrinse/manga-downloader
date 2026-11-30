import base64
import os
import pathlib

root = pathlib.Path(r"H:\PersonalComputerSoftware\Code\repository\manga-downloader\tmp\p11e2e\site")
(root / "manga" / "one" / "1").mkdir(parents=True, exist_ok=True)
(root / "img").mkdir(parents=True, exist_ok=True)

(root / "manga" / "one" / "index.html").write_text(
    """<!doctype html><html><head><title>Fixture Manga</title></head><body>
<h1>Fixture Manga</h1>
<div id="chapters"><div data-filter-list><a href="/manga/one/1/">Chapter 1</a></div></div>
</body></html>""",
    encoding="utf-8",
)
(root / "manga" / "one" / "1" / "index.html").write_text(
    """<!doctype html><html><head><title>Fixture Manga 1</title></head><body>
<img class="js-page" src="/img/1.png"><img class="js-page" src="/img/2.png">
</body></html>""",
    encoding="utf-8",
)
png = base64.b64decode(
    "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="
)
for name in ("1.png", "2.png"):
    (root / "img" / name).write_bytes(png)
print("fixture written", root)
