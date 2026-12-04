import pathlib
import sys

p = pathlib.Path("tools/mvp2/update_install.py")
t = p.read_text(encoding="utf-8")

old = """VERIFIERS = [
    ("verify-cbz Linux x86-64", "linux/amd64", "verify-cbz", "verify-cbz-linux-amd64"),
    ("verify-cbz Windows x86-64", "windows/amd64", "verify-cbz.exe", "verify-cbz-windows-amd64.exe"),
]"""
new = """# The verifier ships under its plain name on purpose: on Windows the user
# double-clicks `verify-cbz.exe`, and a `-windows-amd64` suffix only adds a
# rename step. The audit's docs pass caught an earlier table promising names the
# published directory did not contain.
VERIFIERS = [
    ("verify-cbz Linux x86-64", "linux/amd64", "verify-cbz", "verify-cbz"),
    ("verify-cbz Windows x86-64", "windows/amd64", "verify-cbz.exe", "verify-cbz.exe"),
]"""
if old not in t:
    sys.exit("VERIFIERS anchor missing")
t = t.replace(old, new, 1)
p.write_text(t, encoding="utf-8")
print("update_install.py: verifier names fixed")
