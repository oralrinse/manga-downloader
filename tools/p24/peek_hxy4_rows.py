import subprocess

UA = (
    "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
    "(KHTML, like Gecko) Chrome/126.0 Safari/537.36"
)
PROXY = "http://127.0.0.1:10808"


def get(url: str) -> str:
    out = subprocess.run(
        ["curl", "-sS", "-x", PROXY, "--compressed", "-A", UA, "-L",
         "--max-time", "60", url],
        capture_output=True,
    )
    return (out.stdout or b"").decode("utf-8", "replace")


html = get("https://hxy4.com/manhua/125930")
i = html.find("detail-list-select")
print(html[i - 120:i + 1200].replace("\n", " "))
