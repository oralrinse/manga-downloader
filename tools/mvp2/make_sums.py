#!/usr/bin/env python3
"""Write docs/mvp2/SHA256SUMS.txt for everything this round hands over.

The list is derived, never hand-maintained: documents, tools, the raw evidence
ledgers for the two MVP rounds, the canonical matrix, and every CBZ this round
archived. Paths are written relative to the repository root where the file lives
inside the repo, and as absolute WSL paths for the archive directory (which lives
outside the repo on purpose).
"""
import argparse
import hashlib
import os
import pathlib

REPO = pathlib.Path(__file__).resolve().parents[2]
DOCS = REPO / "docs/mvp2"
TOOLS = REPO / "tools/mvp2"
RAW = REPO / "docs/site-integration/raw"
MATRIX = REPO / "docs/site-integration/inventory"
ARCHIVE = pathlib.PurePosixPath(
    "/mnt/h/PersonalComputerSoftware/Code/artifacts/manga-downloader-cbz"
)
ROUNDS = ("mvp-20261203", "mvp2-20261203", "mvp2d-20261204")
OUT = DOCS / "SHA256SUMS.txt"


def sha256(path: pathlib.Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def local_path(name: str) -> pathlib.Path:
    if os.name == "nt" and name.startswith("/mnt/h/"):
        return pathlib.Path("H:/" + name.removeprefix("/mnt/h/"))
    return REPO / name


def collect() -> list[tuple[str, pathlib.Path]]:
    entries: list[tuple[str, pathlib.Path]] = []

    for path in sorted(DOCS.rglob("*")):
        if not path.is_file() or path == OUT:
            continue
        entries.append((path.relative_to(REPO).as_posix(), path))

    for path in sorted(TOOLS.rglob("*")):
        if path.is_file() and "__pycache__" not in path.parts:
            entries.append((path.relative_to(REPO).as_posix(), path))

    for name in (
        "site-test-matrix.csv",
        "matrix-summary.txt",
        "site-inventory.csv",
        "content-overrides.csv",
        "inventory-notes.md",
    ):
        path = MATRIX / name
        if path.is_file():
            entries.append((path.relative_to(REPO).as_posix(), path))

    for round_name in ROUNDS:
        for name in (
            f"downloads-{round_name}.jsonl",
            f"regression-{round_name}.jsonl",
            f"cbz-archive-{round_name}.csv",
        ):
            path = RAW / name
            if path.is_file():
                entries.append((path.relative_to(REPO).as_posix(), path))

    for round_name in ROUNDS:
        root = local_path(str(ARCHIVE / round_name))
        if not root.is_dir():
            continue
        for path in sorted(root.rglob("*.cbz")):
            entries.append((str(ARCHIVE / round_name / path.relative_to(root).as_posix()), path))

    return entries


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--check", action="store_true", help="verify instead of write")
    args = ap.parse_args()

    if args.check:
        bad = 0
        for line in OUT.read_text(encoding="utf-8").splitlines():
            digest, _, rel = line.partition("  ")
            path = local_path(rel)
            if not path.is_file():
                print(f"MISSING {rel}")
                bad += 1
                continue
            if sha256(path) != digest:
                print(f"CHANGED {rel}")
                bad += 1
        print(f"checked {len(OUT.read_text(encoding='utf-8').splitlines())} entries, {bad} problem(s)")
        return 1 if bad else 0

    lines = [f"{sha256(p)}  {rel}" for rel, p in collect()]
    OUT.write_text("\n".join(lines) + "\n", encoding="utf-8", newline="\n")
    print(f"wrote {len(lines)} entries to {OUT.relative_to(REPO)}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
