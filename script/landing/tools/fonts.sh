#!/bin/zsh
# 标题字体子集：把页面标题里用到的字从 Resource Han Rounded CN Heavy 里抽出来（SIL OFL 1.1）。
# 用法：tools/fonts.sh <ResourceHanRoundedCN-Heavy.ttf> <pyftsubset>
set -e
cd "$(dirname "$0")/.."
SRC=$1; SUB=${2:-pyftsubset}; OUT=../../site/assets
python3 - > /tmp/toskr-landing-chars.txt <<'PY'
import re
h = open('../../site/index.html', encoding='utf-8').read()
s = ''.join(re.findall(r'data-t[^>]*>(.*?)</h[12]>', h, re.S)) + ''.join(re.findall(r'data-d[^>]*>(.*?)</', h, re.S))
s = re.sub(r'<[^>]+>', '', s) + open('src/say.js', encoding='utf-8').read() + ''.join(map(chr, range(32, 127)))
print(''.join(sorted(set(s))))
PY
"$SUB" "$SRC" --text-file=/tmp/toskr-landing-chars.txt --flavor=woff2 --layout-features='*' --output-file=$OUT/rounded.woff2
rm /tmp/toskr-landing-chars.txt
ls -la $OUT/rounded.woff2
