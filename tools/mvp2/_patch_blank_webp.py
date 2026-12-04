#!/usr/bin/env python3
"""One-off: accept a lossy-WebP white page as blank paper.

Run from the repo root with python3, then delete nothing (the file is kept as a
record, like the other tools/mvp2/_*.py patch scripts).
"""
import pathlib

p = pathlib.Path("downloader/validate.go")
s = p.read_text(encoding="utf-8")

old_const = "\tblankPaperColour = 240\n"
new_const = """\tblankPaperColour = 240

\t// blankPaperFloorWebP is the floor for lossy WebP. golang.org/x/image/webp
\t// converts YUV with the JPEG formula but does not expand the video range
\t// (16..235), so a page that libwebp renders as pure white decodes as 235
\t// here. Measured on silentquill.net page 3: Pillow reports (255,255,255),
\t// this decoder reports (235,235,235). Keeping the 240 floor would refuse
\t// every legitimate white page on every lossy-WebP site, so WebP gets the
\t// video-range top instead, plus a neutrality check so a tinted card is
\t// still refused.
\tblankPaperFloorWebP = 232

\t// blankPaperNeutral is how far the three channels may differ on a WebP
\t// blank page. Only a page with no ink in any channel is legitimately empty.
\tblankPaperNeutral = 8
"""
assert old_const in s, "constant anchor missing"
s = s.replace(old_const, new_const, 1)

old_call = "\t\t\tif !blankPaper(img) {"
new_call = "\t\t\tif !blankPaper(img, format) {"
assert old_call in s, "call anchor missing"
s = s.replace(old_call, new_call, 1)

old_fn = """func blankPaper(img image.Image) bool {
\tb := img.Bounds()
\tif b.Dx() <= 0 || b.Dy() <= 0 {
\t\treturn false
\t}
\tfor i := 0; i < blankSampleGrid; i++ {
\t\tx := b.Min.X + (2*i+1)*b.Dx()/(2*blankSampleGrid)
\t\tfor j := 0; j < blankSampleGrid; j++ {
\t\t\ty := b.Min.Y + (2*j+1)*b.Dy()/(2*blankSampleGrid)
\t\t\tpr, pg, pb, pa := img.At(x, y).RGBA()
\t\t\tif pa < 0xffff {
\t\t\t\treturn false
\t\t\t}
\t\t\tif pr>>8 < blankPaperColour || pg>>8 < blankPaperColour || pb>>8 < blankPaperColour {
\t\t\t\treturn false
\t\t\t}
\t\t}
\t}
\treturn true
}"""
new_fn = """func blankPaper(img image.Image, format string) bool {
\tb := img.Bounds()
\tif b.Dx() <= 0 || b.Dy() <= 0 {
\t\treturn false
\t}
\tfloor := blankPaperColour
\tneutral := format == "webp"
\tif neutral {
\t\tfloor = blankPaperFloorWebP
\t}
\tfor i := 0; i < blankSampleGrid; i++ {
\t\tx := b.Min.X + (2*i+1)*b.Dx()/(2*blankSampleGrid)
\t\tfor j := 0; j < blankSampleGrid; j++ {
\t\t\ty := b.Min.Y + (2*j+1)*b.Dy()/(2*blankSampleGrid)
\t\t\tpr, pg, pb, pa := img.At(x, y).RGBA()
\t\t\tif pa < 0xffff {
\t\t\t\treturn false
\t\t\t}
\t\t\tr8, g8, b8 := int(pr>>8), int(pg>>8), int(pb>>8)
\t\t\tif r8 < floor || g8 < floor || b8 < floor {
\t\t\t\treturn false
\t\t\t}
\t\t\tif neutral {
\t\t\t\tlo, hi := r8, r8
\t\t\t\tfor _, v := range []int{g8, b8} {
\t\t\t\t\tif v < lo {
\t\t\t\t\t\tlo = v
\t\t\t\t\t}
\t\t\t\t\tif v > hi {
\t\t\t\t\t\thi = v
\t\t\t\t\t}
\t\t\t\t}
\t\t\t\tif hi-lo > blankPaperNeutral {
\t\t\t\t\treturn false
\t\t\t\t}
\t\t\t}
\t\t}
\t}
\treturn true
}"""
assert old_fn in s, "function anchor missing"
s = s.replace(old_fn, new_fn, 1)

p.write_text(s, encoding="utf-8")
print("patched downloader/validate.go")
