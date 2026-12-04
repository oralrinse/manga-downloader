#!/usr/bin/env python3
"""Note that the shipped binaries were built one commit before the tree head."""
import pathlib

p = pathlib.Path("docs/mvp2/install/install-verification.md")
s = p.read_text(encoding="utf-8")
assert "## 19." in s, "no section 19 to extend"

note = """
The section above was produced with the binaries of candidate `7b4c1fa`. The
commit after it (`b070f83`) changes documentation and gate tooling only; no Go
file differs, so the five artifacts and their hashes remain the shipped ones.
`git diff --name-only 7b4c1fa b070f83 -- '*.go' 'go.mod' 'go.sum'` is empty.
"""
s = s.rstrip("\n") + "\n" + note
p.write_text(s, encoding="utf-8")
print("appended provenance note")
