import json

rows = [json.loads(l) for l in open("docs/mvp2/agents/sweep-probe-a/results.jsonl", encoding="utf-8")]
for r in rows:
    if r["status"] in ("BLOCKED", "TIMEOUT", "SHORT_CHAPTER", "CHAPTER_FAIL", "NO_CHAPTERS"):
        print(f"{r['domain']:26s} {r['status']:14s} exit={r.get('exit_code')} pages={r.get('pages')} "
              f"v={r.get('verify_exit')} archive_ok={r.get('archive_ok')}")
        print("    ", (r.get("notes") or "").replace("\n", " ")[:400])
