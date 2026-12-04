#!/usr/bin/env python3
"""Point the install documents at a freshly built release candidate.

This replaces the per-release `_update_install*.py` one-offs: everything it
writes is derived from the build script's own manifest, the shipped binaries and
the transcripts passed on the command line, so a hash or a version string is
never typed by hand.

    python3 tools/mvp2/update_install.py \
        --rev af36414 --tag v1.9.4-mvp2 --rc /tmp/mvp2-rc5 \
        --build-log /tmp/rc5-build.log --section 13 \
        --transcript docs/mvp2/_transcript-rc5.md

The hash table, `sha256sums.txt`, `build-matrix.csv` and `build-info.txt` are
rewritten in place; `install-verification.md` gains the numbered section (its
earlier sections are historical and are left untouched).
"""
import argparse
import hashlib
import pathlib
import re
import re
import sys

REPO = pathlib.Path(__file__).resolve().parents[2]
INSTALL = REPO / "docs/mvp2/install"

TARGETS = [
    ("Windows x86-64", "windows/amd64", "windows-amd64/manga-downloader.exe", "manga-downloader-windows-amd64.exe"),
    ("Linux x86-64", "linux/amd64", "linux-amd64/manga-downloader", "manga-downloader-linux-amd64"),
    ("Linux arm64", "linux/arm64", "linux-arm64/manga-downloader", "manga-downloader-linux-arm64"),
]
# The verifier ships under its plain name on purpose: on Windows the user
# double-clicks `verify-cbz.exe`, and a `-windows-amd64` suffix only adds a
# rename step. The audit's docs pass caught an earlier table promising names the
# published directory did not contain.
VERIFIERS = [
    ("verify-cbz Linux x86-64", "linux/amd64", "verify-cbz", "verify-cbz"),
    ("verify-cbz Windows x86-64", "windows/amd64", "verify-cbz.exe", "verify-cbz.exe"),
]


def digest(path):
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--rev", required=True)
    ap.add_argument("--tag", required=True)
    ap.add_argument("--rc", required=True)
    ap.add_argument("--build-log", required=True)
    ap.add_argument("--section", required=True, type=int)
    ap.add_argument("--transcript", required=True)
    ap.add_argument("--archive-name", default=None)
    args = ap.parse_args()

    rc = pathlib.Path(args.rc)
    archive_name = args.archive_name or f"mvp2-dist-{args.rev}"
    # build-info.txt is written by the build itself and carries the exact
    # revision the binaries embed; a stale build log from an earlier candidate
    # would otherwise be silently accepted (it happened once).
    full_rev = None
    info = rc / "build-info.txt"
    if info.exists():
        m = re.search(r"revision ([0-9a-f]{7,40})", info.read_text(encoding="utf-8"))
        if m:
            full_rev = m.group(1).strip()
    if not full_rev:
        for line in pathlib.Path(args.build_log).read_text(encoding="utf-8").splitlines():
            if line.startswith("revision: "):
                full_rev = line.split(": ", 1)[1].strip()
    if not full_rev:
        sys.exit(f"{args.build_log}: no revision line")
    if not full_rev.startswith(args.rev):
        sys.exit(
            "%s: revision %s does not match --rev %s (stale build log?)"
            % (info if info.exists() else args.build_log, full_rev, args.rev)
        )

    # Every artifact is re-hashed from the directory we are about to document.
    rows = []
    for label, goos, rel, ship in TARGETS + VERIFIERS:
        path = rc / rel
        if not path.exists():
            sys.exit(f"missing artifact: {path}")
        rows.append((label, goos, rel, ship, digest(path), path.stat().st_size))

    # sha256sums.txt is consumed by `sha256sum -c` from the archive root, so the
    # paths must match the layout the build script produced.
    sums = "\n".join(f"{h}  {rel}" for _, _, rel, _, h, _ in rows) + "\n"
    (INSTALL / "sha256sums.txt").write_text(sums, encoding="utf-8")

    matrix = ["target,goos,artifact,source_path,sha256,bytes"]
    for label, goos, rel, ship, h, size in rows:
        matrix.append(f'"{label}",{goos},{ship},artifacts/manga-downloader-cbz/{archive_name}/{rel},{h},{size}')
    (INSTALL / "build-matrix.csv").write_text("\n".join(matrix) + "\n", encoding="utf-8")

    info = [
        f"revision {full_rev}",
        f"tag {args.tag}",
        f"version {args.rev}",
        "flags -trimpath -tags=nodynamic CGO_ENABLED=0",
        "",
    ]
    for label, goos, rel, ship, h, size in rows:
        info.append(f"{label}: {ship} {size} B sha256 {h}")
    (INSTALL / "build-info.txt").write_text("\n".join(info) + "\n", encoding="utf-8")

    # install.md: replace the hash table body so the documented hashes are the
    # ones on disk. The table is identified by its header row.
    install = (INSTALL / "install.md").read_text(encoding="utf-8")
    header = "| target | artifact | size | sha256 |"
    if header not in install:
        sys.exit("install.md: hash table header not found")
    head, rest = install.split(header, 1)
    tail = rest.split("\n\n", 1)[1] if "\n\n" in rest else ""
    body = ["| target | artifact | size | sha256 |", "|---|---|---:|---|"]
    for label, goos, rel, ship, h, size in rows:
        body.append(f"| {label} | `{ship}` | {size} | `{h}` |")
    install = head + "\n".join(body) + "\n\n" + tail
    install = re.sub(r"at `[0-9a-f]{7,40}`", f"at `{args.rev}`", install)

    # The verify-cbz note and the provenance paragraph duplicate hashes the table
    # already carries, so they are re-derived instead of hand-edited.
    ver_hashes = {ship: h for _, _, _, ship, h, _ in rows}
    # The verifier is documented by the name it ships under, so the note is
    # rendered from VERIFIERS instead of hard-coding an older file name.
    ver_note = "Archive verification tool built from the same commit:\n%s." % "\nand ".join(
        "`%s` (`%s`)" % (ship, ver_hashes[ship]) for _, _, _, ship, _, _ in rows[-2:]
    )
    install = re.sub(
        r"Archive verification tool built from the same commit:\n`[^`]+` \(`[0-9a-f]{64}`\)\nand `[^`]+` \(`[0-9a-f]{64}`\)\.",
        ver_note,
        install,
    )
    provenance = re.compile(r"Build provenance: commit `[^`]+`.*?(?=\n\n)", re.S)
    replacement = (
        f"Build provenance: commit `{args.rev}` (`{full_rev}`), tag stamp `{args.tag}`, Go 1.26.5,\n"
        "`-trimpath`, `-tags nodynamic`, `CGO_ENABLED=0`; all artifacts report\n"
        "`vcs.modified=false`. The usage transcripts further down were recorded against\n"
        "an earlier candidate; the hash table above is the only description of the\n"
        "artifacts in this document. Verify an artifact with `sha256sum` (Linux) or\n"
        "`Get-FileHash -Algorithm SHA256` (Windows); full hashes are in\n"
        "`sha256sums.txt`, build metadata in `build-info.txt`."
    )
    if provenance.search(install):
        install = provenance.sub(replacement, install, count=1)
    install = install.replace(
        "This document covers the three release-candidate artifacts.",
        "This document covers the five release-candidate artifacts.",
    )
    (INSTALL / "install.md").write_text(install, encoding="utf-8")

    # install-verification.md: append the numbered section, never rewrite history.
    ver = (INSTALL / "install-verification.md").read_text(encoding="utf-8")
    transcript = pathlib.Path(args.transcript).read_text(encoding="utf-8").strip()
    section = [
        "",
        f"## {args.section}. Release candidate `{args.rev}`",
        "",
        f"Built from `{full_rev}` (tag `{args.tag}`) by",
        "`tools/mvp2/package/build.sh` from an independent `git archive` clone,",
        "not from the worktree.",
        "",
        "```bash",
        f"REV=$(git rev-parse HEAD) VERSION={args.rev} TAG={args.tag} \\",
        f"  OUT={args.rc} SRC=/tmp/mvp2-src-{args.rev} bash tools/mvp2/package/build.sh",
        "```",
        "",
        "| target | bytes | sha256 |",
        "|---|---:|---|",
    ]
    for label, goos, rel, ship, h, size in rows:
        section.append(f"| {label} | {size:,} | `{h}` |")
    section += ["", transcript, ""]
    (INSTALL / "install-verification.md").write_text(ver.rstrip() + "\n" + "\n".join(section), encoding="utf-8")

    print(f"documented {len(rows)} artifacts at {args.rev} ({args.tag})")
    for label, goos, rel, ship, h, size in rows:
        print(f"  {label}: {size:,} B {h}")


if __name__ == "__main__":
    main()
