#!/usr/bin/env python3
"""Rewrite install-verification.md §12 for the final release candidate (one-off).

The section is regenerated from the durable artifacts and the run that was
actually executed, so no hash is copied by hand.
"""
import hashlib
import pathlib
import subprocess

ROOT = pathlib.Path(__file__).resolve().parents[2]
DOC = ROOT / "docs/mvp2/install/install-verification.md"
ART = pathlib.Path(
    "/mnt/h/PersonalComputerSoftware/Code/artifacts/manga-downloader-cbz/mvp2-dist-b3d5541"
)
REV = subprocess.check_output(["git", "-C", str(ROOT), "rev-parse", "HEAD"], text=True).strip()
SHORT = REV[:7]
TAG = "v1.9.3-mvp2"

NAMES = {
    "manga-downloader-linux-amd64": "Linux x86-64",
    "manga-downloader-linux-arm64": "Linux arm64",
    "manga-downloader-windows-amd64.exe": "Windows x86-64",
}


def sha(p):
    h = hashlib.sha256()
    with p.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


rows = ""
for name, label in NAMES.items():
    p = ART / name
    rows += f"| {label} | {p.stat().st_size:,} | `{sha(p)}` |\n"
verifiers = ""
for name, label in [("verify-cbz-linux-amd64", "linux"), ("verify-cbz-windows-amd64.exe", "windows")]:
    p = ART / name
    verifiers += f"\n`{name}` ({label}): {p.stat().st_size:,} B, `{sha(p)}`"

section = f"""## 12. Final release candidate — `{SHORT}`

`{SHORT}` is the audit-closure commit. It adds two reader guards found by the
independent auditor (a Tcb pager that parsed to nothing must not become a
one-page archive, and a manhva API response whose declared total disagrees with
the URLs returned must not be archived), so unlike the earlier candidate it does
change behaviour — which is why it was rebuilt, re-accepted here and
re-regressed against the archived evidence rather than assumed equivalent.

| target | size (bytes) | sha256 |
|---|---:|---|
{rows}{verifiers}

Build command (independent clone, never the worktree):

```sh
REV=$(git rev-parse HEAD) VERSION={SHORT} TAG={TAG} \\
  OUT=/tmp/mvp2-rc5 SRC=/tmp/mvp2-src-rc5 bash tools/mvp2/package/build.sh
```

Clean environment — empty `HOME=/tmp/cleanhome5`, `env -i`, only
`PATH=/usr/local/bin:/usr/bin:/bin`, cwd `/tmp/clean5`:

| step | command | outcome |
|---|---|---|
| version | `manga-downloader --version` | exit 0, `Version: {SHORT} ({TAG})` |
| site directory | `manga-downloader sites` | exit 0, table printed (105 identified sites without the matrix) |
| download | `manga-downloader "https://manwauu.cc/comic/94789" 1 -f cbz -o out -x proxy -r 2 --timeout 60s` | exit 0, 25 chapters listed, `Selected 1 of 25 listed chapter(s): 1`, one CBZ |
| verify | `verify-cbz out/*.cbz` | exit 0, `OK` |
| hash | `sha256sum out/*.cbz` | `73bb582783d22e6f…` — identical to the certified ledger archive |
| isolation | `ls -A $HOME` | empty (0 entries); no config written |

Regression with this exact binary (`tools/mvp2/regress.sh`) reproduced seven
archived sources byte for byte: 108read.com `b90468e0dc1cb17c`, arbxcomix.com
`51f4108313bfae12`, flash-manga.net `b302db802826ede3`, hentai1.io
`429eee21862b5c15`, jjmhw.cc `0c0f369b28845361`, mangadrama.com
`087a79c1c0a2d882`, manwauu.cc `73bb582783d22e6f` — 7 checked, 0 failures. Earlier
in the same round the same guards were re-tested against eight Tcb archives and
mangarama's manhva path (`ac3dbe7a10e53c92`) with no differences.

Unchanged caveats: the arm64 binary is **build-only** (no arm64 hardware or
emulator here), and exit codes 3/130 are read from `cmd/root.go` rather than
observed.
"""

text = DOC.read_text(encoding="utf-8")
start = text.index("## 12. Final release candidate")
DOC.write_text(text[:start] + section, encoding="utf-8")
print(f"§12 rewritten for {SHORT}")
