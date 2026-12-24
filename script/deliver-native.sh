#!/bin/bash
# 每轮改动的交付：打包迭代期 Toskr Native → 校验 → 重启 → 核对新进程确实跑的是本轮新包。
# 输出三行「→ 已构建 / 已校验签名 / 已启动 pid」即验收通过；出现 ✗ 或非零退出须排查。
# 只动迭代期身份（com.toskr.native），不碰 /Applications/Toskr.app（正式版）。
# 并行会话检查不在脚本里：跑之前先看 git status 与他人改动的 mtime（见 CLAUDE.md「改动交付约定」）。
set -euo pipefail
cd "$(dirname "$0")/../native"

ID=$(python3 -c 'import json; print(json.load(open("mygo.json"))["identifier"])')
VERSION=$(python3 -c 'import json; print(json.load(open("mygo.json"))["version"])')
[[ "$ID" == com.toskr.native ]] \
  || { echo "✗ mygo.json 身份是 ${ID}（release-native.sh 中断残留？），先 git checkout -- native/mygo.json"; exit 1; }

APP="$PWD/build/darwin-arm64/Toskr Native.app"
BIN="$APP/Contents/MacOS/Toskr Native"
LOG="$HOME/Library/Application Support/com.toskr.native/toskr-diag.log"
STAMP=$(mktemp)
trap 'rm -f "$STAMP"' EXIT

# 只要 .app：用一份临时工程配置打包，去掉更新私钥（不做更新包和增量包，也就不联网查历史版本），不打 DMG。
# 源码、资源、签名参数和平时一样，打出来的 .app 也一样。要 DMG / 更新包就跑完整的 `../script/mygo.sh build`
ITER=build/iter
rm -rf "$ITER"; mkdir -p "$ITER"
cp -cR resources "$ITER/resources"
python3 -I - "$PWD" "$ITER/mygo.json" <<'PY'
import json, sys
root, out = sys.argv[1:]
d = json.load(open(root + "/mygo.json"))
d["main"], d["out"] = "github.com/toskr/native", root + "/build"
d["macos"]["entitlements"] = root + "/" + d["macos"]["entitlements"]
del d["updates"]["privateKey"]
json.dump(d, open(out, "w"), ensure_ascii=False, indent=2)
PY
# 构建失败直接退出（set -e），不会走到重启：正在跑的旧实例保持不动
../script/mygo.sh build -skip-dmg "$ITER"
[[ "$BIN" -nt "$STAMP" ]] \
  || { echo "✗ 二进制没有更新（$(stat -f '%Sm' "$BIN")），未重启"; exit 1; }
echo "→ 已构建 v${VERSION}（二进制 $(stat -f '%Sm' "$BIN")）"

codesign --verify --deep --strict "$APP" \
  || { echo "✗ 签名校验失败，未重启"; exit 1; }
# 包内密钥辅助程序的指纹必须是 identity.go 锁定的那几个，否则应用一启动就打不开数据
for H in com.toskr.native.keychain-helper com.toskr.keychain-helper.bin; do
  for A in arm64 x86_64; do
    GOT=$(codesign -dvvv -a "$A" "$APP/Contents/Resources/$H" 2>&1 | sed -n 's/^CDHash=//p')
    [[ -n "$GOT" ]] && grep -F "file: \"$H\"" identity.go | grep -qF "\"$GOT\"" \
      || { echo "✗ 密钥辅助程序 ${H}（${A}）指纹是 ${GOT}，与 identity.go 锁定的不符，未重启"; exit 1; }
  done
done
echo "→ 已校验签名"

# open 不会重启已在运行的应用：先杀旧进程并等它退出
pkill -x "Toskr Native" || true
for _ in {1..100}; do pgrep -x "Toskr Native" >/dev/null || break; sleep 0.05; done

# 刚退出时 LaunchServices 可能还没放手：open 报 -600，或者返回成功却没有新进程。几秒没见到启动日志就再开一次
PID=""
for _ in 1 2 3 4 5; do
  open "$APP" || { sleep 0.3; continue; }
  for _ in {1..40}; do
    PID=$(pgrep -x "Toskr Native" | head -n 1 || true)
    [[ -n "$PID" ]] && grep -aqF "启动 v$VERSION pid=$PID" "$LOG" 2>/dev/null && break 2
    sleep 0.05
  done
done
[[ -n "$PID" ]] || { echo "✗ 没有拉起 Toskr Native，手动打开 ${APP}"; exit 1; }
EXE=$(ps -o comm= -p "$PID")
[[ "$EXE" == "$BIN" ]] \
  || { echo "✗ 运行中的是 ${EXE}，不是本轮构建"; exit 1; }
grep -aqF "启动 v$VERSION pid=$PID" "$LOG" \
  || { echo "✗ 诊断日志没有「启动 v${VERSION} pid=${PID}」"; exit 1; }
# 「启动」一行写在读密钥之前：必须等到数据载入才算真的打开了
LOADED=""
for _ in {1..100}; do
  LOADED=$(awk -v m="启动 v$VERSION pid=$PID" 'index($0, m) {on=1} on && /数据水合完成/ {print "1"; exit}' "$LOG")
  [[ -n "$LOADED" ]] && break
  sleep 0.1
done
[[ -n "$LOADED" ]] \
  || { echo "✗ 启动后 10 秒内没有载入数据（诊断日志缺「数据水合完成」），看屏幕上有没有报错或钥匙串授权弹窗"; exit 1; }
echo "→ 已启动 pid=${PID}，诊断日志自报 v${VERSION}，数据已载入"
