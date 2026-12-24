#!/bin/bash
# 给 mygo 打补丁，但不动仓库里的 go.mod：把 mygo 克隆到缓存目录打好补丁，再写一份指向它的临时 go.mod。
# 用法（在 native/ 下）：../script/patched-mygo.sh <补丁> <目录>，之后 go 命令加 -modfile=<目录>/go.mod
# 补丁打不上（多半是升级了 mygo）退出 1，由调用方决定用不用原版。
set -euo pipefail
PATCH=$1 DIR=$2
CACHE="$HOME/Library/Caches/toskr-dev"
mkdir -p "$CACHE"
read -r SRC VER < <(go list -m -f '{{.Dir}} {{.Version}}' github.com/egoist/mygo)
DST="$CACHE/mygo-$VER-$(shasum "$PATCH" | cut -c1-8)"
if [[ ! -d "$DST" ]]; then
  TMP=$(mktemp -d "$CACHE/.mygo-XXXXXX")
  trap 'rm -rf "$TMP"' EXIT
  cp -cR "$SRC" "$TMP/mygo"
  chmod -R u+w "$TMP/mygo"
  patch -p1 -s -f -d "$TMP/mygo" < "$PATCH"
  [[ -d "$DST" ]] || mv "$TMP/mygo" "$DST"
fi
cp go.mod go.sum "$DIR/"
echo "replace github.com/egoist/mygo => $DST" >> "$DIR/go.mod"
