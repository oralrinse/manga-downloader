"""Keep the squad's overlay snapshots out of the Go build.

`docs/mvp2/agents/madara2/patched*/tcb.go` are partial copies used only as
`go build -overlay` inputs. Because they live inside the module, `go build ./...`
and `go test ./...` tried to compile them as packages and failed with
`undefined: Grabber`. Go ignores directories whose name starts with `_`, so the
snapshots move there and every reference is updated.
"""
import io
import os
import sys

REPO = os.path.abspath(os.getcwd())
RENAMES = [
    ("docs/mvp2/agents/madara2/patched", "docs/mvp2/agents/madara2/_patched"),
    ("docs/mvp2/agents/madara2/patched-b", "docs/mvp2/agents/madara2/_patched-b"),
]

for src, dst in RENAMES:
    if os.path.isdir(src):
        if os.path.isdir(dst):
            sys.exit("target exists: %s" % dst)
        os.rename(src, dst)
        print("moved", src, "->", dst)
    elif os.path.isdir(dst):
        print("already moved", dst)
    else:
        sys.exit("missing %s" % src)

TEXT_SUFFIXES = (".md", ".sh", ".py", ".jsonl", ".csv", ".txt")
rewritten = 0
for root, dirs, files in os.walk(os.path.join(REPO, "docs/mvp2/agents/madara2")):
    for name in files:
        if not name.endswith(TEXT_SUFFIXES):
            continue
        path = os.path.join(root, name)
        try:
            src_text = io.open(path, encoding="utf-8").read()
        except UnicodeDecodeError:
            continue
        new_text = (
            src_text.replace("madara2/patched-b", "madara2/_patched-b")
            .replace("madara2/patched", "madara2/_patched")
            .replace("-overlay=patched-b/", "-overlay=_patched-b/")
            .replace("-overlay=patched/", "-overlay=_patched/")
        )
        if new_text != src_text:
            io.open(path, "w", encoding="utf-8", newline="").write(new_text)
            rewritten += 1
            print("rewrote", os.path.relpath(path, REPO))

print("rewritten files:", rewritten)
