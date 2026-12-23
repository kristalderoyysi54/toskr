#!/bin/bash
# 发版说明格式检查：docs/releases/v<版本>.md 既是 GitHub Release 正文，也是应用内更新弹窗的时间线内容
# （native/update_notes.go 读 Release、去掉开头标题与「### 下载」段后按 Markdown 显示）。格式不对弹窗就会走样。
# 中文写完（含「### 下载」）后另起一行「## English」写英文，英文界面的弹窗显示这一部分；样例见 docs/releases/v1.0.9.md。
#
# 用法: ./script/check-release-notes.sh 1.0.6      不合格退出 1；只是建议（如没有「修复」段）打印提醒、退出 0
# release-native.sh 打包前会调用。
set -euo pipefail
cd "$(dirname "$0")/.."

VERSION="${1:?用法: ./script/check-release-notes.sh <version>}"
FILE="docs/releases/v$VERSION.md"
[[ -f "$FILE" ]] || { echo "✗ 缺少发版说明 ${FILE}（应用内更新弹窗靠它显示本版内容）"; exit 1; }

python3 -I - "$VERSION" "$FILE" <<'PY'
import re, sys
version, path = sys.argv[1:3]
lines = open(path, encoding="utf-8").read().splitlines()
errs, warns = [], []

if not lines or not re.match(rf"^## Toskr {re.escape(version)}(?:[：:\s]|$)", lines[0]):
    errs.append(f"第 1 行应为「## Toskr {version}」（可在后面加「：副标题」），现在是「{lines[0] if lines else ''}」")

EN = "## English"
marks = [i for i, ln in enumerate(lines) if ln.strip() == EN]
split = marks[0] if marks else len(lines)

# 中文在前、英文在后，各自一组「### 小节」加一段下载。英文必须排在中文「### 下载」之后：1.0.9 及更早的应用读到下载段就停
def scan(start, end, name, dl):
    sections, cur, download = [], None, None   # [(标题, 行号, 要点数, 内容行数)]
    for i, ln in enumerate(lines[start:end], start=start + 1):
        if ln.startswith("## "):
            errs.append(f"第 {i} 行：正文里不要再用「## 」二级标题，小节用「### 」（英文部分的起始行固定写「{EN}」，只写一次）")
        elif ln.startswith("#### ") or ln.startswith("# "):
            errs.append(f"第 {i} 行：只用「### 」一级小节，弹窗里别的层级会显示得很突兀")
        elif download is not None:
            continue
        elif ln.startswith("### "):
            title = ln[4:].strip()
            if re.match(r"^(下载|Download)", title):
                download = i
                continue
            cur = [title, i, 0, 0]
            sections.append(cur)
        elif ln.strip() and cur is not None:  # 第一个小节前的导语段照常显示，不算错
            cur[3] += 1
            cur[2] += bool(re.match(r"^\s*[-*] ", ln))
    if not sections:
        errs.append(f"{name}至少要有一个「### 小节」，弹窗按小节分组显示")
    for title, i, n, body_lines in sections:
        if body_lines == 0:
            errs.append(f"第 {i} 行「### {title}」下是空的")
    if download is None:
        errs.append(f"{name}缺少「### {dl}」段（机型表 + 安装说明；应用内弹窗会把它去掉）")
    else:
        for arch in ("arm64", "amd64"):
            if f"toskr-{version}-{arch}.dmg" not in "\n".join(lines[download:end]):
                errs.append(f"「### {dl}」里没有 toskr-{version}-{arch}.dmg")
    return sections

sections = scan(1, split, "中文部分", "下载")
has_fix = any(s[0] == "修复" for s in sections)
if sections and not has_fix:
    warns.append("没有「### 修复」小节：这版确实没修 bug 就忽略")
elif has_fix and sections[-1][0] != "修复":
    warns.append("「### 修复」建议放在最后一个小节")

if not marks:
    errs.append(f"缺少英文部分：在中文「### 下载」段之后加一行「{EN}」，下面写对应的英文小节和「### Download」（英文界面的更新弹窗显示它）")
else:
    english = scan(split + 1, len(lines), "英文部分", "Download")
    for i, ln in enumerate(lines[split + 1:], start=split + 2):
        if re.search(r"[\u3400-\u9fff，。；：（）「」！？、]", ln):
            errs.append(f"第 {i} 行：英文部分里有中文或全角标点")
    zh_n, en_n = [s[2] for s in sections], [s[2] for s in english]
    if zh_n != en_n:
        warns.append(f"中英文各小节的要点数不一致（中文 {zh_n}，英文 {en_n}），确认没有漏译")

body = "\n".join(lines)
stale = sorted({v for v in re.findall(r"toskr-(\d+\.\d+\.\d+)-", body) if v != version})
if stale:
    errs.append(f"文件名里出现了别的版本号 {', '.join(stale)}（从上一版复制过来没改？）")

if re.search(r"首次打开请右键|right-click the app and choose Open, then", body):
    errs.append("安装说明还是旧的「右键 → 打开」，macOS 15 起不管用：改成「双击一次点完成，再到 系统设置 → 隐私与安全性 点仍要打开」，写法见 README「安装」")

for w in warns:
    print(f"⚠ {path}：{w}")
if errs:
    print(f"✗ {path} 格式不合格：")
    for e in errs:
        print(f"   - {e}")
    sys.exit(1)
print(f"→ 发版说明格式通过：{path}（{len(sections)} 个小节，{sum(s[2] for s in sections)} 条要点）")
PY
