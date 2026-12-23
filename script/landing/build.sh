#!/bin/zsh
# 打包落地页脚本：src/ → site/assets/app.js
set -e
cd "$(dirname "$0")"
bun build src/main.js --minify --outfile ../../site/assets/app.js | tail -2
