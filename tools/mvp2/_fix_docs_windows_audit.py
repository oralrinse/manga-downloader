import pathlib
import sys

ROOT = pathlib.Path(".")


def patch(rel, pairs):
    p = ROOT / rel
    t = p.read_text(encoding="utf-8")
    for old, new in pairs:
        if old not in t:
            sys.exit("anchor missing in %s: %r" % (rel, old[:90]))
        t = t.replace(old, new, 1)
    p.write_text(t, encoding="utf-8")
    print("patched", rel)


patch(
    "docs/mvp2/install/install.md",
    [
        (
            "$d   = 'H:\\PersonalComputerSoftware\\Code\\artifacts\\manga-downloader-cbz\\mvp2-dist'",
            "$d   = $PWD  # the folder holding the two downloaded executables",
        ),
        (
            "& $exe sites             # 57 site adapters compiled into this build",
            "& $exe sites             # supported-site rows this build can describe",
        ),
        (
            "static index of 3627 known sites, while `sites` lists the 62 adapters this\nbinary can actually drive.",
            "static index of 3627 known sites, while `sites` lists catalog rows and\n`status` names the 63 adapters this binary carries (59 native plus four\ndeclarative profile families). Without the evidence matrix, the rows are\nidentified rather than verified.",
        ),
        (
            "$v   = Join-Path $d 'verify-cbz-windows-amd64.exe'",
            "$v   = Join-Path $d 'verify-cbz.exe'",
        ),
        (
            "$out = Join-Path $d 'clean-run\\out'",
            "$out = Join-Path $env:TEMP 'mvp2-out'",
        ),
    ],
)

patch(
    "README.md",
    [
        ("62 adapters", "63 adapters"),
    ],
)

patch(
    "docs/mvp2/product-results.md",
    [
        (
            "echo $?",
            "$LASTEXITCODE   # PowerShell; echo $? is the POSIX shell equivalent",
        ),
    ],
)
print("done")
