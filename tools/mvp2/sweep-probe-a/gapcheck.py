#!/usr/bin/env python3
"""Run the pinned binary on the *homepage* of the single-series sites (their real
series page) to separate "wrong input URL" from "no template at all"."""
import subprocess

BIN = "/tmp/md-mvp2"
PROXY = "http://127.0.0.1:10808"
OUT = "/tmp/mvp2/sweep-probe-a/gapcheck"

cases = [
    ("w85.thetowerofgod.com", "https://w85.thetowerofgod.com/"),
    ("w14.maid-sama.com", "https://w14.maid-sama.com/"),
    ("ww9.readfairytail.com", "https://ww9.readfairytail.com/manga/edens-zero/"),
    ("ragnarscans2.com", "https://ragnarscans2.com/manga/yuce-savas-dunyasi-tek-basina-uc-bin-imparatoru-silip-supurmek/"),
]

for name, url in cases:
    cmd = [BIN, url, "1", "-f", "cbz", "-o", f"{OUT}/{name}", "-c", "5", "-C", "10",
           "-r", "1", "--timeout", "45s", "-x", PROXY]
    try:
        p = subprocess.run(cmd, capture_output=True, text=True, timeout=120)
        tail = (p.stderr or p.stdout).strip().splitlines()[-4:]
        print(f"=== {name} exit={p.returncode} url={url}")
        for ln in tail:
            print("   ", ln[:220])
    except subprocess.TimeoutExpired:
        print(f"=== {name} TIMEOUT")
