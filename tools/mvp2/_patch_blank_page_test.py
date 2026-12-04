import pathlib
import sys

p = pathlib.Path("downloader/validate_test.go")
t = p.read_text(encoding="utf-8")

old = """	transparent := image.NewNRGBA(image.Rect(0, 0, testPageW, testPageH))
"""
new = """	// A grey solid is the placeholder shape; a white one is a real empty page
	// (readfairytail.com serves those), so the two are separated here.
	grey := image.NewNRGBA(image.Rect(0, 0, testPageW, testPageH))
	for y := 0; y < testPageH; y++ {
		for x := 0; x < testPageW; x++ {
			grey.SetNRGBA(x, y, color.NRGBA{R: 0xd0, G: 0xd0, B: 0xd0, A: 0xff})
		}
	}

	transparent := image.NewNRGBA(image.Rect(0, 0, testPageW, testPageH))
"""
if old not in t:
    sys.exit("transparent anchor missing")
t = t.replace(old, new, 1)

old_case = '		{"solid white page", encodePNG(t, solid), "uniform-colour placeholder"},\n'
new_case = '		{"solid grey page", encodePNG(t, grey), "uniform-colour placeholder"},\n'
if old_case not in t:
    sys.exit("case anchor missing")
t = t.replace(old_case, new_case, 1)

# After the table loop, assert the white page is now accepted.
anchor = """	// The checks must not become a size floor that rejects real pages: a
	// mostly-white credits page with a single black strip is legitimate."""
add = """	// A pure white page is a legitimate empty page, not a placeholder: the
	// site cannot be blamed for a chapter that contains one (see
	// TestValidateImageKeepsBlankWhitePage for the full rule).
	if err := ValidateImage(encodePNG(t, solid), "image/png"); err != nil {
		t.Fatalf("a solid white page must be accepted, got %v", err)
	}

""" + anchor
if anchor not in t:
    sys.exit("credits anchor missing")
t = t.replace(anchor, add, 1)

p.write_text(t, encoding="utf-8")
print("validate_test.go updated")
