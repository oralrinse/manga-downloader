import json

d = json.load(open("docs/mvp2/agents/sweep-probe-a/probe-summary.json", encoding="utf-8"))
for k, v in d.items():
    if k in ("live_hosts", "live_by_marker"):
        continue
    print(k, "=", v)
print("live_by_marker", json.dumps(d["live_by_marker"], ensure_ascii=False))
