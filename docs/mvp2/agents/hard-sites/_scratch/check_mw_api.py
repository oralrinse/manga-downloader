#!/usr/bin/env python3
import json

d = json.load(open("/tmp/mw_api_img.json"))
data = d["data"]
print("keys:", list(data.keys()))
print("images:", len(data["images"]))
print("pagination:", data.get("pagination"))
print("first:", data["images"][0])
print("last:", data["images"][-1])
c = json.load(open("/tmp/mw_api_list.json"))
lst = c["data"]["list"]
print("chapters:", len(lst), "vip:", sum(1 for x in lst if x.get("isVip")), "coin>0:", sum(1 for x in lst if x.get("coin")))
print("max picCount:", max(x["picCount"] for x in lst))
