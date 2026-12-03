#!/usr/bin/env python3
"""One-off: make sweep2 retry at the first chapter a series actually lists."""
import pathlib

p = pathlib.Path(__file__).with_name("sweep2.py")
s = p.read_text(encoding="utf-8")

old_sig = '''def run_cli(binary, url, out_dir, proxy, log_path, opts):
    os.makedirs(out_dir, exist_ok=True)
    cmd = [binary, url, "1", "-f", "cbz", "-o", out_dir, "-r", "1", "--timeout", "90s"]'''
new_sig = '''def run_cli(binary, url, out_dir, proxy, log_path, opts, chapter="1"):
    os.makedirs(out_dir, exist_ok=True)
    cmd = [binary, url, chapter, "-f", "cbz", "-o", out_dir, "-r", "1", "--timeout", "90s"]'''
assert old_sig in s, "signature block not found"
s = s.replace(old_sig, new_sig)

anchor = "def classify(exit_code, text):"
helper = '''LISTED_RE = re.compile(r"lists (\\d+) chapter\\(s\\), (\\d+)\\.\\.(\\d+)")


def first_listed_chapter(text):
    """Return the first chapter the site actually lists.

    A series whose archive starts later than chapter 1 (a licensed run that
    drops the opening volumes, a migrated site, a long weekly) answers
    'No chapters found for the specified ranges "1"' while being perfectly
    downloadable. Probing chapter 1 alone would record it as NO_CHAPTERS and
    blame the parser for a range mismatch, so the sweep retries at the first
    chapter the site reports.
    """
    match = LISTED_RE.search(text)
    if not match:
        return ""
    return match.group(2)


'''
assert anchor in s, "classify anchor not found"
s = s.replace(anchor, helper + anchor, 1)

old_call = '''    exit_code, text = run_cli(args.binary, row["series_url"], os.path.join(out_dir, "run1"), args.proxy, log_path, args.opts)
    row["exit_code"] = exit_code'''
new_call = '''    exit_code, text = run_cli(args.binary, row["series_url"], os.path.join(out_dir, "run1"), args.proxy, log_path, args.opts)
    retry_chapter = first_listed_chapter(text) if exit_code != 0 else ""
    if retry_chapter:
        # Retry at a chapter that exists before calling this a parser failure;
        # the evidence then describes the chapter actually fetched.
        exit_code, text = run_cli(
            args.binary, row["series_url"], os.path.join(out_dir, "run1"),
            args.proxy, log_path, args.opts, chapter=retry_chapter,
        )
        row["chapter_retry"] = "first listed chapter"
    row["chapter"] = retry_chapter or "1"
    row["exit_code"] = exit_code'''
assert old_call in s, "call block not found"
s = s.replace(old_call, new_call)

p.write_text(s, encoding="utf-8")
print("patched:", "first_listed_chapter" in s, "chapter_retry" in s)
