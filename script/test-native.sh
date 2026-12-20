#!/bin/bash
# 原生版测试：主包编译一次，每 40 个用例一个进程、4 个进程并行；其余包照常 go test。
#   script/test-native.sh           全量
#   script/test-native.sh -short    日常：跳过把每个页面 / 宽度都画一遍的慢用例
#   script/test-native.sh -race     竞态检测（单进程跑要 40 分钟以上）
# 失败的组会打印出来并以非零退出；少跑了用例也算失败。
set -euo pipefail
cd "$(dirname "$0")/../native"

FLAG=${1:-}
case "$FLAG" in
  "" | -short) ;;
  -race) export GOMAXPROCS=2 ;; # 竞态检测下每个进程会占满所有核
  *) echo "用法：$0 [-short | -race]"; exit 2 ;;
esac

T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
export T FLAG
go test $FLAG -c -o "$T/main.test" .
"$T/main.test" -test.list '^(Test|Fuzz|Example)' > "$T/names"
split -l 40 -a 3 "$T/names" "$T/g."

group() {
  local short=()
  [[ "$FLAG" == -short ]] && short=(-test.short)
  "$T/main.test" ${short[@]+"${short[@]}"} -test.v -test.timeout 25m \
    -test.run "^($(paste -sd'|' - < "$1"))\$" > "$1.log" 2>&1 || touch "$1.fail"
}
export -f group
find "$T" -name 'g.???' | sort | xargs -P 4 -I{} bash -c 'group {}'

WANT=$(wc -l < "$T/names" | tr -d ' ')
GOT=$(cat "$T"/g.*.log | grep -cE '^--- (PASS|FAIL|SKIP): ' || true)
BAD=0
for F in "$T"/g.*.fail; do
  [[ -e "$F" ]] || continue
  BAD=1
  grep -vE '^(=== |--- (PASS|SKIP)|\[toskr-native\])' "${F%.fail}.log" | head -n 200
done
go test $FLAG $(go list ./... | tail -n +2) | grep -v 'no test files' || BAD=1
echo "主包用例 ${GOT}/${WANT}，跳过 $(cat "$T"/g.*.log | grep -cE '^--- SKIP: ' || true)"
[[ "$GOT" == "$WANT" && "$BAD" == 0 ]] || { echo "✗ 有失败或没跑完的用例"; exit 1; }
echo "→ 全部通过"
