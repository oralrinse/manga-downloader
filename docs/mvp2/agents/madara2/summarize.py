#!/usr/bin/env python3
"""Print a compact table of evidence.jsonl (human-readable, not a classifier)."""
import json, os
HERE = os.path.dirname(os.path.abspath(__file__))
for line in open(os.path.join(HERE, "evidence.jsonl"), encoding="utf-8"):
    r = json.loads(line)
    p = r["page"]; a = r["ajax"]
    print("%-24s gate=%d st=%s bytes=%s theme=%s wpmanga=%d li=%d chapID=%d wrap=%d title=%d adminajax=%d ajaxP=%s/%s ajaxG=%s/%s err=%s" % (
        r["domain"], int(r["tcb_url_gate_match"]), p.get("http_status"), p.get("bytes"), p.get("theme"),
        int(p.get("has_wp_manga", 0)), p.get("li_wp_manga_chapter_count", 0),
        int(p.get("has_chapterlist_id", 0)), int(p.get("has_listing_chapters_wrapper", 0)),
        int(p.get("has_manga_title", 0)), int(p.get("has_admin_ajax", 0)),
        a.get("post_status"), a.get("post_rows"), a.get("get_status"), a.get("get_rows"),
        str(p.get("error"))[:60]))
