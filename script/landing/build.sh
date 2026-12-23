#!/bin/zsh
# 打包落地页脚本：src/ → site/assets/app.js，再给页面引用的文件加版本号。改了 site/ 里任何文件，上线前都要跑一次。
set -e
cd "$(dirname "$0")"
# three.js 是 MIT 许可：版权声明和许可原文要跟着代码走，压缩时会被去掉，所以放在文件开头
bun build src/main.js --minify --banner "/*! three.js
$(<node_modules/three/LICENSE)
*/" --outfile ../../site/assets/app.js | tail -2
python3 -I version.py
