#!/usr/bin/env python3
"""Point the README at the current release candidate."""
import pathlib
import sys

p = pathlib.Path(__file__).resolve().parents[2] / "docs/mvp2/README.md"
text = p.read_text(encoding="utf-8")
old = """- Release candidate `v1.9.4-mvp2` is built from `af36414` and documented in
  `install/`; the shipped tree `d7db486` differs from it only in documentation
  (`git diff --stat af36414 d7db486 -- '*.go'` is empty). Two independent builds
  produced identical hashes for all five artifacts."""
new = """- The current release candidate is `v1.9.6-mvp2`, built from `9e4a74a` and
  documented in section 15 of `install/install-verification.md`; it contains this
  round's Flight decoder, `nextflight` adapter and Madara chapter-API paging.
  Earlier candidates keep their own sections, so no published hash is replaced."""
if old not in text:
    sys.exit("README release-candidate paragraph has moved; refusing to guess")
p.write_text(text.replace(old, new), encoding="utf-8")
print("README release-candidate paragraph updated")
