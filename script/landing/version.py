# 给页面引用的文件加上版本号（?v=…，按 site/assets/ 的内容算，内容没变就不变）。build.sh 最后一步。
# 浏览器把这些文件缓存 4 小时：不加的话，上线后刚来过的访客会拿到新页面配旧脚本。
# app.js 自己取的文件（mark.bin、图标）照抄它自己地址上的版本号，见 src/main.js。
import hashlib, pathlib, re

SITE = pathlib.Path(__file__).resolve().parents[2] / "site"
page, css = SITE / "index.html", SITE / "assets/page.css"
OLD = r"(?:\?v=[0-9a-f]{8})?"

h = hashlib.sha256()
for p in sorted((SITE / "assets").rglob("*")):
    if p.is_file() and not p.name.startswith(".") and p.suffix != ".txt":
        data = p.read_bytes()
        if p == css:  # 它自己也写着版本号，算的时候去掉
            data = re.sub(rb"\?v=[0-9a-f]{8}", b"", data)
        h.update(p.relative_to(SITE).as_posix().encode() + b"\0" + data)
v = "?v=" + h.hexdigest()[:8]


def stamp(path, pattern):
    old = path.read_text(encoding="utf-8")
    new, n = re.subn(pattern, lambda m: m[1] + v + m[2], old)
    if new != old:
        path.write_text(new, encoding="utf-8")
    return n


n = stamp(css, r"(url\([^)?]+)" + OLD + r"(\))") + stamp(page, r'(<(?:link|script|img)\b[^>]*?\b(?:href|src)="assets/[^"?]+)' + OLD + '(")')
print(f"  版本号 {v[3:]}，{n} 处引用")
