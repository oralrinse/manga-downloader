import pathlib
import sys


def append(path, text):
    p = pathlib.Path(path)
    t = p.read_text(encoding="utf-8")
    if not t.endswith("\n"):
        t += "\n"
    p.write_text(t + text, encoding="utf-8")
    print("appended to", path)


append(
    "docs/mvp2/engineering.md",
    """
## 12. A legitimate blank page was being refused (`18b`, in this tree)

`downloader/validate.go` classifies a solid-colour image as a site-side
placeholder. Until now every portrait solid was fatal, which is correct for a
grey "not available" card but wrong for a page that is simply empty: Fairy Tail
chapter 1 on `readfairytail.com` contains one plain white page in the middle of
46 real ones, and the chapter was refused whole — the page-2 rejection was
recorded in the recovery round as an external quirk and left there.

The Windows edge-case audit surfaced it again (a white page in a Guya chapter),
so the rule now separates the two cases: `blankPaper` samples the same 12x12
grid and treats a fully opaque solid whose every channel is at or above
`blankPaperColour = 240` as a legitimate blank page; grey, saturated, black and
any transparent solid stay hard failures. The card and strip rules are
untouched, so `nyxscans.com` cards and `renrensm.com` strips behave as before.

Verified end to end: `readfairytail.com/manga/fairy-tail` chapter 1 now saves a
CBZ of 83 entries, `verify-cbz OK`, and two independent runs produce the same
whole-archive sha256 `d15a6fed932a75a709ccf7ebc61cf5ec3454dd57741e55ddaac1ff0e652f1186`.
Tests: new `downloader/validate_blankpage_test.go` (white and near-white
accepted, light grey still fatal, transparent refused) and
`downloader/validate_test.go` updated — its old "solid white page is a
placeholder" expectation was the behaviour being corrected.
""",
)

append(
    "docs/mvp2/remaining-issues.md",
    """
24. **A white empty page was treated as a placeholder** (fixed in this tree).
    `readfairytail.com` chapter 1 carries one plain white page; the validator
    called it a placeholder and the chapter was refused. A fully opaque solid at
    or above 240 in every channel is now accepted as a blank page; grey,
    saturated, black and transparent solids are still refused. Re-run
    `downloader/validate_blankpage_test.go` if the rule changes again.
""",
)
