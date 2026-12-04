import pathlib
import sys

p = pathlib.Path("downloader/validate.go")
t = p.read_text(encoding="utf-8")

old_const = """	// blankSampleGrid is the number of sample points per axis used by the
	// uniform-colour check (12x12 = 144 samples, cheap on every page).
	blankSampleGrid = 12
"""
new_const = """	// blankSampleGrid is the number of sample points per axis used by the
	// uniform-colour check (12x12 = 144 samples, cheap on every page).
	blankSampleGrid = 12

	// blankPaperColour is the channel floor for a page that is legitimately
	// empty: a scanned white page samples as ~255 in every channel, while the
	// colours sites use for "not available" cards are grey, saturated or
	// black. Anything below this floor is still a placeholder.
	blankPaperColour = 240
"""
if old_const not in t:
    sys.exit("const anchor missing")
t = t.replace(old_const, new_const, 1)

old_branch = """		// A solid-colour *card* is a third case: nyxscans.com and the Baozimh
		// family embed one landscape placeholder in an otherwise complete
		// chapter. Manga pages are always portrait, so a non-portrait solid
		// image cannot be a blank page and is skippable; a page-shaped blank
		// (white spread, black page) stays fatal and keeps the old behaviour.
		if problem := uniformImageProblem(img); problem != "" {
			if cfg.Width <= adStripEdge || cfg.Height <= adStripEdge {
				return failStrip(problem + " shaped like an inline ad banner")
			}
			if float64(cfg.Height) <= placeholderAspect*float64(cfg.Width) {
				return failPlaceholder(fmt.Sprintf("%s in a %dx%d non-portrait frame, i.e. a site placeholder card", problem, cfg.Width, cfg.Height))
			}
			return fail(problem, false)
		}"""
new_branch = """		// A solid-colour *card* is a third case: nyxscans.com and the Baozimh
		// family embed one landscape placeholder in an otherwise complete
		// chapter. Manga pages are always portrait, so a non-portrait solid
		// image cannot be a blank page and is skippable.
		//
		// The fourth case is a page that really is empty. Readfairytail.com
		// serves chapter 1 of Fairy Tail with a plain white page in the middle,
		// and refusing the chapter loses the other 46 real pages with it. A
		// near-white solid is therefore kept as a legitimate blank page; every
		// other solid colour (grey, saturated, black, transparent) stays a hard
		// failure, because those are what sites substitute for pages they
		// cannot serve.
		if problem := uniformImageProblem(img); problem != "" {
			if cfg.Width <= adStripEdge || cfg.Height <= adStripEdge {
				return failStrip(problem + " shaped like an inline ad banner")
			}
			if float64(cfg.Height) <= placeholderAspect*float64(cfg.Width) {
				return failPlaceholder(fmt.Sprintf("%s in a %dx%d non-portrait frame, i.e. a site placeholder card", problem, cfg.Width, cfg.Height))
			}
			if !blankPaper(img) {
				return fail(problem, false)
			}
		}"""
if old_branch not in t:
    sys.exit("branch anchor missing")
t = t.replace(old_branch, new_branch, 1)

helper = """// blankPaper reports whether a uniform image is a plain white page. A scanned
// empty page is white in every sampled channel, while placeholder cards are
// grey, coloured or black; transparency never counts as paper.
func blankPaper(img image.Image) bool {
	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return false
	}
	for i := 0; i < blankSampleGrid; i++ {
		x := b.Min.X + (2*i+1)*b.Dx()/(2*blankSampleGrid)
		for j := 0; j < blankSampleGrid; j++ {
			y := b.Min.Y + (2*j+1)*b.Dy()/(2*blankSampleGrid)
			pr, pg, pb, pa := img.At(x, y).RGBA()
			if pa < 0xffff {
				return false
			}
			if pr>>8 < blankPaperColour || pg>>8 < blankPaperColour || pb>>8 < blankPaperColour {
				return false
			}
		}
	}
	return true
}

func absInt(v int) int {"""
if "func absInt(v int) int {" not in t:
    sys.exit("absInt anchor missing")
t = t.replace("func absInt(v int) int {", helper, 1)

p.write_text(t, encoding="utf-8")
print("validate.go patched")
