#!/bin/bash
# 打包一律经这里，不直接跑 `go tool mygo build`：mygo 会重签包内密钥辅助程序，签名参数必须固定，
# 否则指纹与 native/identity.go 锁定的不符，应用启动即报「辅助程序身份校验失败」（见 codesign-shim/codesign）。
# 用法：cd native && ../script/mygo.sh build …
set -euo pipefail
SHIM="$(cd "$(dirname "$0")/codesign-shim" && pwd)"
# mygo 打包时会经 GitHub API 列历史版本（做增量包）。不登录时按出口 IP 每小时 60 次、与同一出口的其他人共用，
# 用完就 403；带上 gh 的登录令牌改走账号额度（mygo 只把它发给 api.github.com）。
if [ -z "${GH_TOKEN:-}${GITHUB_TOKEN:-}" ] && command -v gh >/dev/null 2>&1; then
  if token=$(gh auth token 2>/dev/null) && [ -n "$token" ]; then
    export GH_TOKEN="$token"
  fi
fi
# MYGO_MODFILE：release-native.sh 用打了补丁的打包工具时设
PATH="$SHIM:$PATH" exec go tool ${MYGO_MODFILE:+-modfile="$MYGO_MODFILE"} mygo "$@"
