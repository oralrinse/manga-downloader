#!/usr/bin/env python3
"""Static recon for manhuagui chapter pages: extract the packed reader payload."""
import re
import sys


def base36(c: int) -> str:
    return str(c) if c < 10 else chr(ord("a") + c - 10)


def enc(c: int, a: int = 62) -> str:
    # mirrors the packer's e(): recursive base-a, with c > 35 as chars
    if c < a:
        return ""
    return enc(c // a, a) + (chr(c % a + 29) if c % a > 35 else base36(c % a))


def unpack(p: str, a: int, c: int, k: list[str]) -> str:
    # same loop as the packer: replace tokens from the highest index down
    for i in range(c - 1, -1, -1):
        token = enc(i, a)
        if not token:
            continue
        repl = k[i] if i < len(k) and k[i] else token
        p = re.sub(r"\b" + re.escape(token) + r"\b", repl, p)
    return p


def main(path: str) -> None:
    html = open(path, encoding="utf-8", errors="replace").read()
    m = re.search(r"window\[\"\\x65\\x76\\x61\\x6c\"\]\((.*?)\)\s*</script>", html, re.S)
    if not m:
        print("no packed script found")
        return
    call = m.group(1)
    print("CALL LEN", len(call))
    print(call[:600])
    print("...")
    # parse the immediate-invocation trailer: ('payload',a,c,'dict'['split']('|'),0,{})
    t = re.search(r"\}\((.*)\)$", call, re.S)
    if not t:
        print("no invocation args")
        return
    args = t.group(1)
    # payload is the first quoted string, dict is the quoted string just before
    # the ['split'] marker
    pm = re.match(r"'((?:[^'\\]|\\.)*)'\s*,", args)
    dm = re.search(r",\s*'((?:[^'\\]|\\.)*)'\s*\[\s*'\\x73\\x70\\x6c\\x69\\x63'\s*\]", args)
    if not pm or not dm:
        print("could not parse args")
        print(args[:300])
        return
    payload = pm.group(1)
    dictionary = dm.group(1)
    print("PAYLOAD", payload[:300])
    print("DICT LEN", len(dictionary), "pipes", dictionary.count("|"))
    print("DICT", dictionary[:120])
    out = unpack(payload, 62, 62, dictionary.split("|"))
    print("UNPACKED:")
    print(out)


if __name__ == "__main__":
    main(sys.argv[1] if len(sys.argv) > 1 else "/tmp/mhg_ch.html")
