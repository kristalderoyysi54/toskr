#!/bin/bash
# 发版说明格式检查：docs/releases/v<版本>.md 既是 GitHub Release 正文，也是应用内更新弹窗的时间线内容
# （native/update_notes.go 读 Release、去掉开头标题与「### 下载」段后按 Markdown 显示）。格式不对弹窗就会走样。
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

sections, cur, download = [], None, None   # [(标题, 行号, 要点数, 内容行数)]
for i, ln in enumerate(lines[1:], start=2):
    if ln.startswith("## "):
        errs.append(f"第 {i} 行：正文里不要再用「## 」二级标题，小节用「### 」")
    elif ln.startswith("#### ") or ln.startswith("# "):
        errs.append(f"第 {i} 行：只用「### 」一级小节，弹窗里别的层级会显示得很突兀")
    elif ln.startswith("### "):
        title = ln[4:].strip()
        if re.match(r"^(下载|Download)", title):
            download = i
            break
        cur = [title, i, 0, 0]
        sections.append(cur)
    elif ln.strip() and cur is not None:  # 第一个小节前的导语段照常显示，不算错
        cur[3] += 1
        cur[2] += bool(re.match(r"^\s*[-*] ", ln))

if not sections:
    errs.append("至少要有一个「### 小节」，弹窗按小节分组显示")
for title, i, n, body_lines in sections:
    if body_lines == 0:
        errs.append(f"第 {i} 行「### {title}」下是空的")
has_fix = any(s[0] == "修复" for s in sections)
if sections and not has_fix:
    warns.append("没有「### 修复」小节：这版确实没修 bug 就忽略")
elif has_fix and sections[-1][0] != "修复":
    warns.append("「### 修复」建议放在最后一个小节")

body = "\n".join(lines)
if download is None:
    errs.append("缺少「### 下载」段（机型表 + 安装说明；应用内弹窗会把它去掉）")
else:
    for arch in ("arm64", "amd64"):
        if f"toskr-{version}-{arch}.dmg" not in body:
            errs.append(f"「### 下载」里没有 toskr-{version}-{arch}.dmg")
stale = sorted({v for v in re.findall(r"toskr-(\d+\.\d+\.\d+)-", body) if v != version})
if stale:
    errs.append(f"文件名里出现了别的版本号 {', '.join(stale)}（从上一版复制过来没改？）")

for w in warns:
    print(f"⚠ {path}：{w}")
if errs:
    print(f"✗ {path} 格式不合格：")
    for e in errs:
        print(f"   - {e}")
    sys.exit(1)
print(f"→ 发版说明格式通过：{path}（{len(sections)} 个小节，{sum(s[2] for s in sections)} 条要点）")
PY
