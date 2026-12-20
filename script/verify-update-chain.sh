#!/bin/bash
# 实机走两跳应用内更新，不发布：起点应用 → X+1 → X+2（X 为起点版本，后两个用当前 native/ 工作区源码打包）。
# 第一跳验「起点版本的更新器能装上新包」，第二跳验「新包自己的更新器 + 重启」。升级 mygo、改更新器后跑一遍。
#
# 用法: ./script/verify-update-chain.sh [起点 .app，默认 native/build/darwin-arm64/Toskr Native.app]
#   KEEP=1                 跑完保留工作目录（失败时总会保留）
#   ALLOW_RECENT_EDITS=1   最近 5 分钟有文件改动也照跑（默认拦下：脚本会杀掉正在跑的 Toskr Native）
#
# 做法：源码复制到临时目录改版本号打包（主仓库 mygo.json 不动）；起点应用复制到临时目录运行，
# TOSKR_UPDATE_DIR 指向本地更新源；「更新」胶囊用 System Events 点（运行脚本的终端要有辅助功能授权）。
# 只动迭代期身份 com.toskr.native；用的是它的数据目录。结束时重新打开 native/build 下的迭代包。
# 输出以「→」逐项报告，出现 ✗ 或非零退出即未通过。
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT/native"

FROM="${1:-$ROOT/native/build/darwin-arm64/Toskr Native.app}"
DEV_APP="$ROOT/native/build/darwin-arm64/Toskr Native.app"
LOG="$HOME/Library/Application Support/com.toskr.native/toskr-diag.log"
NAME="Toskr Native"

[[ -d "$FROM" ]] || { echo "✗ 起点应用不存在：$FROM"; exit 1; }
ID=$(python3 -I -c 'import json; print(json.load(open("mygo.json"))["identifier"])')
[[ "$ID" == com.toskr.native ]] || { echo "✗ mygo.json 身份是 ${ID}，先 git checkout -- native/mygo.json"; exit 1; }
[[ "$(defaults read "$FROM/Contents/Info.plist" CFBundleIdentifier)" == com.toskr.native ]] \
  || { echo "✗ 起点应用不是迭代期身份 com.toskr.native"; exit 1; }
if [[ "${ALLOW_RECENT_EDITS:-}" != 1 ]]; then
  "$ROOT/script/check-recent-edits.sh" 5 || { echo "  确认是自己的改动：ALLOW_RECENT_EDITS=1 重跑"; exit 1; }
fi

V0=$(defaults read "$FROM/Contents/Info.plist" CFBundleShortVersionString)
read -r V1 V2 < <(python3 -I -c 'import sys; a,b,c=map(int,sys.argv[1].split(".")[:3]); print(f"{a}.{b}.{c+1} {a}.{b}.{c+2}")' "$V0")
WORK=$(cd "$(mktemp -d -t toskr-update-chain)" && pwd -P)   # 真实路径：/var 是 /private/var 的链接，进程路径比对与 pkill -f 都按真实路径
OK=0
cleanup() {
  local rc=$?
  pkill -f "$WORK/run/" 2>/dev/null || true
  for _ in {1..20}; do pgrep -f "$WORK/run/" >/dev/null || break; sleep 0.25; done
  if [[ -d "$DEV_APP" ]] && ! pgrep -x "$NAME" >/dev/null; then
    sleep 1; open "$DEV_APP" 2>/dev/null || true   # 迭代包重新跑起来（版本记录 toskr-seen-version.txt 随之回到它的版本）
  fi
  if [[ $OK == 1 && "${KEEP:-}" != 1 ]]; then rm -rf "$WORK"; else echo "  工作目录留着：$WORK"; fi
  exit $rc
}
trap cleanup EXIT
echo "→ 起点 v${V0}，打包 v$V1 / v${V2}（当前工作区源码），工作目录 $WORK"

# ── 打包两个版本 ──
rsync -a --exclude build --exclude build-release --exclude .mygo ./ "$WORK/src/"
build() { # 版本 输出目录
  python3 -I - "$WORK/src/mygo.json" "$1" <<'PY'
import json, sys
p, v = sys.argv[1], sys.argv[2]
c = json.load(open(p)); c["version"] = v
json.dump(c, open(p, "w"), indent=2, ensure_ascii=False)
PY
  (cd "$WORK/src" && "$ROOT/script/mygo.sh" build -o "$2" >"$WORK/build-$1.log" 2>&1) \
    || { echo "✗ 打包 v$1 失败："; tail -20 "$WORK/build-$1.log"; exit 1; }
}
build "$V1" "$WORK/b1"
build "$V2" "$WORK/b2"

HELPERS=(com.toskr.native.keychain-helper com.toskr.keychain-helper.bin)   # 迭代期身份用第一份，正式版用第二份，包里都有
cdhash() { codesign -dvvv --arch "$2" "$1/Contents/Resources/$3" 2>&1 | sed -n 's/^CDHash=//p'; }
for B in "$WORK/b1" "$WORK/b2"; do
  A="$B/darwin-arm64/$NAME.app"
  codesign --verify --deep --strict "$A" || { echo "✗ $A 签名校验失败"; exit 1; }
  for h in "${HELPERS[@]}"; do for arch in arm64 x86_64; do
    want=$(cdhash "$FROM" $arch "$h")
    [[ -n "$want" && "$(cdhash "$A" $arch "$h")" == "$want" ]] \
      || { echo "✗ $h 的 $arch 指纹与起点不同（老用户会被要求重新授权钥匙串）"; exit 1; }
  done; done
done
echo "→ 已打包并校验签名；密钥辅助程序 arm64 $(cdhash "$FROM" arm64 "${HELPERS[0]}" | cut -c1-8)… / x86_64 $(cdhash "$FROM" x86_64 "${HELPERS[0]}" | cut -c1-8)… 等两份与起点一致"

# 本地更新源：清单 + 清单里指向的安装包
source_dir() { # 构建目录 源目录
  local J="$1/darwin-arm64/update-darwin-arm64.json"
  mkdir -p "$2"
  cp "$J" "$1/darwin-arm64/$(python3 -I -c 'import json,sys,posixpath; print(posixpath.basename(json.load(open(sys.argv[1]))["url"]))' "$J")" "$2/"
}
source_dir "$WORK/b1" "$WORK/upd1"
source_dir "$WORK/b2" "$WORK/upd2"
mkdir -p "$WORK/run"
ditto "$FROM" "$WORK/run/$NAME.app"
EXE="$WORK/run/$NAME.app/Contents/MacOS/$NAME"

# ── 一跳：用 源目录 启动当前版本 → 等发现新版 → 点「更新」→ 等新版本启动 ──
since() { tail -n +"$((MARK + 1))" "$LOG" 2>/dev/null; }
wait_log() { # 模式 秒数
  for _ in $(seq 1 $(($2 * 2))); do since | grep -aqE "$1" && return 0; sleep 0.5; done
  return 1
}
hop() { # 源目录 当前版本 目标版本
  local dir=$1 cur=$2 next=$3
  pkill -x "$NAME" 2>/dev/null || true
  for _ in {1..20}; do pgrep -x "$NAME" >/dev/null || break; sleep 0.25; done
  MARK=$(wc -l <"$LOG" 2>/dev/null || echo 0)
  TOSKR_UPDATE_DIR="$dir" TOSKR_NO_EDGEHIDE=1 nohup "$EXE" >"$WORK/run-$next.out" 2>&1 &
  disown
  wait_log "启动 v$cur pid=" 30 || { echo "✗ v$cur 没有启动（$WORK/run-$next.out）"; exit 1; }
  wait_log "更新: 发现 v$next" 60 || { echo "✗ v$cur 没发现 v${next}："; since | grep -a '更新:' | tail -3; exit 1; }
  local out=""
  for _ in {1..10}; do
    since | grep -aqE "v$next 已就绪|安装失败" && break
    out=$(osascript -e "tell application \"System Events\" to tell process \"$NAME\" to click (first UI element of window 1 whose name is \"更新\")" 2>&1 || true)
    if [[ "$out" == *"辅助"* || "$out" == *"assistive"* || "$out" == *"-25211"* ]]; then
      echo "✗ 运行脚本的终端没有辅助功能授权，点不了「更新」：$out"; exit 1
    fi
    sleep 1   # 点中后胶囊消失，osascript 会报 -1719，以日志为准
  done
  since | grep -aq "安装失败" && { echo "✗ v$cur 装 v$next 失败："; since | grep -a '安装失败' | tail -1; exit 1; }
  wait_log "v$next 已就绪" 60 || { echo "✗ 点了「更新」但没装好：$out"; exit 1; }
  wait_log "启动 v$next pid=" 30 || { echo "✗ v$next 装好后没有重启起来"; exit 1; }
  local line pid t0 t1 ppid
  line=$(since | grep -a "启动 v$next pid=" | tail -1)
  pid=${line##*pid=}
  t0=$(since | grep -a "v$next 已就绪" | tail -1 | cut -d' ' -f1)
  t1=${line%% *}
  ppid=$(ps -o ppid= -p "$pid" | tr -d ' ' || true)
  [[ "$(ps -o comm= -p "$pid")" == "$EXE" ]] || { echo "✗ 重启起来的不是装好的应用：$(ps -o comm= -p "$pid")"; exit 1; }
  local how="父进程 $ppid"
  [[ "$ppid" == 1 ]] && how="经 Launch Services"
  echo "→ v$cur → v${next}：安装后 $(python3 -I -c "print(f'{($t1-$t0)/1000:.1f}')") 秒重启，pid=${pid}（${how}）"
}
hop "$WORK/upd1" "$V0" "$V1"
hop "$WORK/upd2" "$V1" "$V2"

[[ "$(defaults read "$WORK/run/$NAME.app/Contents/Info.plist" CFBundleShortVersionString)" == "$V2" ]] \
  || { echo "✗ 装好的应用 Info.plist 版本不是 v$V2"; exit 1; }
codesign --verify --deep --strict "$WORK/run/$NAME.app" || { echo "✗ 装好的应用签名校验失败"; exit 1; }
echo "→ 两跳都通过：装好的应用是 v${V2}，签名有效"
OK=1
