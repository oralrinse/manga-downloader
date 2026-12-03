#!/usr/bin/env python3
"""Save one suspicious small page (readkingdom ch64 p2, 507 B at 1500x2250) so
the uniform-colour question can be answered with a real decoder."""

import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from verify_gap_lib import FIX, fetch

url = ("https://cdn.readkingdom.com/file/mangap/2026/24/9992/10064000/"
       "019eac4b-e6e5-7aed-87f8-d14b7e784b94/2.png")
ref = "https://ww6.readkingdom.com/chapter/kingdom-official-japanese-version-chapter-64/"
r = fetch(url, referer=ref)
os.makedirs(FIX, exist_ok=True)
path = os.path.join(FIX, "readkingdom-chapter-64-page2.png")
with open(path, "wb") as fh:
    fh.write(r["body"])
print(r["status"], r["ctype"], len(r["body"]), path)
