#!/bin/bash
# 发版前查「最近几分钟有没有文件被改过」：同仓常有并行会话在写，这时发版会把对方写到一半的改动编进正式包。
# 查的是 Git 管的文件（已跟踪 + 未忽略的新文件），按修改时间。
#
# 用法: ./script/check-recent-edits.sh [分钟数，默认 5] [不算在内的文件…]   有最近改动退出 1
# release-native.sh 打包前会调用；确认是自己刚改的，用 ALLOW_RECENT_EDITS=1 放行。
set -euo pipefail
cd "$(dirname "$0")/.."

python3 -I - "${1:-5}" "${@:2}" <<'PY'
import os, subprocess, sys, time
minutes, ignore = float(sys.argv[1]), set(sys.argv[2:])
files = subprocess.run(["git", "ls-files", "-z", "-co", "--exclude-standard"], capture_output=True, check=True).stdout.decode().split("\0")
now, recent = time.time(), []
for f in files:
    if not f or f in ignore:
        continue
    try:
        age = now - os.stat(f).st_mtime
    except FileNotFoundError:  # 已跟踪但被删掉的
        continue
    if age < minutes * 60:
        recent.append((age, f))
if not recent:
    print(f"→ 最近 {minutes:g} 分钟没有文件被改动")
    sys.exit(0)
recent.sort()
print(f"✗ 最近 {minutes:g} 分钟有 {len(recent)} 个文件被改动，可能有别的会话正在写：")
for age, f in recent[:10]:
    print(f"   {f}（{int(age // 60)} 分 {int(age % 60)} 秒前）")
if len(recent) > 10:
    print(f"   …另有 {len(recent) - 10} 个")
sys.exit(1)
PY
