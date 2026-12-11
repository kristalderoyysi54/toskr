#!/bin/bash
# 打包一律经这里，不直接跑 `go tool mygo build`：mygo 会重签包内密钥辅助程序，签名参数必须固定，
# 否则指纹与 native/identity.go 锁定的不符，应用启动即报「辅助程序身份校验失败」（见 codesign-shim/codesign）。
# 用法：cd native && ../script/mygo.sh build …
set -euo pipefail
SHIM="$(cd "$(dirname "$0")/codesign-shim" && pwd)"
PATH="$SHIM:$PATH" exec go tool mygo "$@"
