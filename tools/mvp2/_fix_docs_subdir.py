import pathlib

e = pathlib.Path("docs/mvp2/engineering.md")
t = e.read_text(encoding="utf-8")
anchor = "The third FAIL was input drift in the acceptance brief"
add = """A second run (`docs/mvp2/agents/codex/win2/`, 23 PASS / 1 FAIL / 0 NOT-TESTED)
re-checked both fixes on `43417d4` and closed the one item the first run could
not test: exit code 3 was verified on a real public series (`mundomanhwa.com`,
range `1-2`: two chapters saved, one failed, exit 3). Its single FAIL exposed
the last piece: `-t '{{.Series}}/{{.Number}}'` produced a path whose parent
directory was never created. Both packers now `MkdirAll` it
(`packer/cbz.go`, `packer/raw.go`), covered by `packer/subdir_test.go`, and
`../../` in a template is proven to stay inside the output directory.

"""
assert anchor in t, "engineering anchor missing"
e.write_text(t.replace(anchor, add + anchor, 1), encoding="utf-8")

p = pathlib.Path("docs/mvp2/product-results.md")
u = p.read_text(encoding="utf-8")
old = """  Windows-native acceptance run found that only the substituted parts used to be
  sanitised, so a literal in the template could reach the filesystem and leave a
  zero-byte residue; the rendered path is now sanitised segment by segment, with
  `..` refused so a template cannot escape the output directory."""
new = old + """ A template may name a subdirectory
  (`-t '{{.Series}}/{{.Number}}'`); the packer now creates it, and a template
  containing `..` is contained inside the output directory."""
assert old in u, "product-results anchor missing"
p.write_text(u.replace(old, new, 1), encoding="utf-8")
print("docs updated")
