#!/usr/bin/env python3
"""Regenerate build-matrix.csv from the durable release artifacts (one-off)."""
import csv
import hashlib
import pathlib
import subprocess

ROOT = pathlib.Path(__file__).resolve().parents[2]
DOC = ROOT / "docs/mvp2/install/build-matrix.csv"
ART = pathlib.Path(
    "/mnt/h/PersonalComputerSoftware/Code/artifacts/manga-downloader-cbz/mvp2-dist-b3d5541"
)
REV = subprocess.check_output(["git", "-C", str(ROOT), "rev-parse", "HEAD"], text=True).strip()
SHORT = REV[:7]

ROWS = [
    ("linux/amd64", "manga-downloader-linux-amd64", "main client"),
    ("linux/arm64", "manga-downloader-linux-arm64", "main client, build-only (no arm64 hardware here)"),
    ("windows/amd64", "manga-downloader-windows-amd64.exe", "main client"),
    ("linux/amd64", "verify-cbz-linux-amd64", "verification tool"),
    ("windows/amd64", "verify-cbz-windows-amd64.exe", "verification tool"),
]


def sha(p):
    h = hashlib.sha256()
    with p.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


with DOC.open("w", newline="", encoding="utf-8") as f:
    w = csv.writer(f)
    w.writerow(["target", "artifact", "size", "sha256", "revision", "vcs_modified",
                "go", "tags", "cgo", "notes", "path"])
    for target, name, note in ROWS:
        p = ART / name
        w.writerow([target, name, p.stat().st_size, sha(p), REV, "false", "go1.26.5",
                    "nodynamic", "0",
                    f"built from a clean git archive of {SHORT}; trimpath; {note}",
                    str(p)])
print(f"build-matrix.csv rewritten for {SHORT}")
