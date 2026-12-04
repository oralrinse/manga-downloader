#!/usr/bin/env python3
"""Add the profile-backed-site note to the install page's first-download section."""
import pathlib

p = pathlib.Path("docs/mvp2/install/install.md")
s = p.read_text(encoding="utf-8")

anchor = """- The run writes nothing to `%AppData%`; a freshly bootstrapped profile tree
  stays empty for plain downloads.
"""
assert anchor in s, "first-download anchor missing"

note = """- The run writes nothing to `%AppData%`; a freshly bootstrapped profile tree
  stays empty for plain downloads.

**Sites served by a bundled profile need one extra step.** `status` prints
`profiles 682 total, 1 verified, 1 enabled`: the 682 profiles ship disabled, so a
fresh install can download from the native adapters and the curated directory
entries but not from a profile-backed site. Asking for one fails honestly:

```powershell
& $exe 'https://komiku.org/manga/kingdom/' 1 -o $out
# Error: site not recognised: no adapter matches "https://komiku.org/manga/kingdom/"
# Run `manga-downloader sites` to see the recognised domains.
```

- Check what serves the domain: `& $exe sites | Select-String komiku`.
- Enable the profile it names, then retry: `& $exe profiles enable <id>`.
- This is a deliberate default, not a defect: an enabled profile is code-like
  configuration the user chose, and a fresh binary should not silently run 682 of
  them.
"""

s = s.replace(anchor, note, 1)
p.write_text(s, encoding="utf-8")
print("patched docs/mvp2/install/install.md")
