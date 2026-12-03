#!/usr/bin/env python3
import json

for i in range(1, 5):
    d = json.load(open(f"/tmp/mw_src_{i}.json"))
    imgs = d["data"]["images"]
    print(f"--- src{i}: images={len(imgs)} first={imgs[0]['url']} last={imgs[-1]['url']}")
