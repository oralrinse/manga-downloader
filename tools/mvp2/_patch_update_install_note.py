import pathlib
import sys

p = pathlib.Path("tools/mvp2/update_install.py")
t = p.read_text(encoding="utf-8")

old = '''    ver_hashes = {ship: h for _, _, _, ship, h, _ in rows}
    install = re.sub(
        r"Archive verification tool built from the same commit:\\n`verify-cbz-linux-amd64` \\(`[0-9a-f]{64}`\\)\\nand `verify-cbz-windows-amd64\\.exe` \\(`[0-9a-f]{64}`\\)\\.",
        "Archive verification tool built from the same commit:\\n"
        f"`verify-cbz-linux-amd64` (`{ver_hashes['verify-cbz-linux-amd64']}`)\\n"
        f"and `verify-cbz-windows-amd64.exe` (`{ver_hashes['verify-cbz-windows-amd64.exe']}`).",
        install,
    )'''
new = '''    ver_hashes = {ship: h for _, _, _, ship, h, _ in rows}
    # The verifier is documented by the name it ships under, so the note is
    # rendered from VERIFIERS instead of hard-coding an older file name.
    ver_note = "Archive verification tool built from the same commit:\\n%s." % "\\nand ".join(
        "`%s` (`%s`)" % (ship, ver_hashes[ship]) for _, _, _, ship, _, _ in rows[-2:]
    )
    install = re.sub(
        r"Archive verification tool built from the same commit:\\n`[^`]+` \\(`[0-9a-f]{64}`\\)\\nand `[^`]+` \\(`[0-9a-f]{64}`\\)\\.",
        ver_note,
        install,
    )'''
if old not in t:
    sys.exit("provenance anchor missing")
t = t.replace(old, new, 1)
p.write_text(t, encoding="utf-8")
print("update_install.py: verifier note derived from VERIFIERS")
