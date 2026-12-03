"""Point the matrix generator at the recovery round.

Kept as a file rather than an inline heredoc: a multi-line python program passed
through `wsl bash -lc '...'` loses its quotes.
"""
import io
import re
import sys

path = "tools/site-matrix/gen_matrix.py"
src = io.open(path, encoding="utf-8").read()

round_id = "mvp2c-20261203"
updated = re.sub(r'CURRENT_ROUND = "[^"]+"', 'CURRENT_ROUND = "%s"' % round_id, src, count=1)
if round_id not in updated:
    anchor = '"mvp2b-20261203",'
    if anchor not in updated:
        sys.exit("anchor %s not found" % anchor)
    updated = updated.replace(anchor, anchor + '\n    "%s",' % round_id, 1)
io.open(path, "w", encoding="utf-8", newline="").write(updated)
print("CURRENT_ROUND:", re.search(r'CURRENT_ROUND = "([^"]+)"', updated).group(1))
