"""Final recovery-round README consistency pass (round list and the 36 count)."""
import io
import sys

path = "docs/mvp2/README.md"
src = io.open(path, encoding="utf-8").read()

EDITS = [
    (
        "split (`p18 … p25`, `mvp`, `mvp2`, `mvp2b`) so an older download can never be",
        "split (`p18 … p25`, `mvp`, `mvp2`, `mvp2b`, `mvp2c`) so an older download can never be",
    ),
    (
        "This task contributed 34 of them.",
        "This task contributed 36 of them.",
    ),
]

for old, new in EDITS:
    if old not in src:
        sys.exit("anchor not found: %r" % old[:60])
    src = src.replace(old, new, 1)

io.open(path, "w", encoding="utf-8", newline="").write(src)
print("patched", path)
