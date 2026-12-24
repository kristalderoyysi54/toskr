#!/bin/bash
# 原生版测试：主包编译一次，按上次的耗时把用例分成几十组，每个核一个进程并行跑；
# 同时跑 go vet、产品代码单独编译（参数同打包，交付时直接用缓存）和其余包。
#   script/test-native.sh             全量
#   script/test-native.sh -run 正则   只跑主包里名字匹配的用例，写法同 go test -run；加 -v 看日志
#   script/test-native.sh -short      跳过把每个页面 / 宽度都画一遍的慢用例
#   script/test-native.sh -race       竞态检测
#   script/test-native.sh -stock      用原版 mygo 和默认编译参数，发版门禁用（别的模式打 script/mygo-test.patch）
# 失败的组会打印出来并以非零退出；少跑了用例也算失败。
set -euo pipefail
cd "$(dirname "$0")/../native"

RACE="" SHORT="" STOCK="" RUN="" VERBOSE=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    -race) RACE=-race ;;
    -short) SHORT=-short ;;
    -stock) STOCK=1 ;;
    -v) VERBOSE=1 ;;
    -run) RUN="${2:?-run 后面要写正则}"; shift ;;
    *) echo "用法：$0 [-run 正则] [-short] [-race] [-stock] [-v]"; exit 2 ;;
  esac
  shift
done

CACHE="$HOME/Library/Caches/toskr-dev"
PATCH=../script/mygo-test.patch
PROCS=$(sysctl -n hw.ncpu)
mkdir -p "$CACHE"
T=$(mktemp -d)
trap '{ jobs -p | xargs kill; wait; } 2>/dev/null || true; rm -rf "$T"' EXIT # 中途退出时后台检查可能还在跑
trap 'echo "✗ 脚本第 $LINENO 行出错"' ERR
export T SHORT GOGC=400 # 内存够用，少做几次垃圾回收；编译器和测试进程都认
now() { perl -MTime::HiRes=time -e 'printf "%.1f", time'; }
since() { echo "$(now) - $1" | bc | sed 's/^\./0./'; }

BUILD=()
if [[ -z "$STOCK" ]]; then
  if ../script/patched-mygo.sh "$PATCH" "$T"; then
    # 不内联、不带调试信息、不重复做 vet（全量时另跑完整的 go vet）：编译快三分之一，用例跑起来一样快
    BUILD=(-modfile="$T/go.mod" -vet=off -gcflags="github.com/toskr/native=-l -dwarf=false" -ldflags="-s -w")
  else
    echo "⚠ script/mygo-test.patch 打不上现在的 mygo（升级了？），改用原版，会慢一倍多"
  fi
fi

# 旁边同时跑的检查：日志记在 $T/side.<名字>.log，失败留下 .fail
side() {
  local name=$1; shift
  { "$@" > "$T/side.$name.log" 2>&1 || touch "$T/side.$name.fail"; } &
}
others() { go test $RACE $SHORT ${STOCK:+-count=1} $(go list ./... | tail -n +2); }
START=$(now)
if [[ -z "$RUN" ]]; then
  side vet go vet .
  side build env CGO_ENABLED=0 go list -export -f '{{.Name}}' -trimpath -tags mygo_nodownload,mygo_noinspector .
  side others others
fi

# 文件名固定叫 main.test：系统按可执行文件名缓存文字识别模型，换个名字要重新编译约 25 秒
go test $RACE ${BUILD[@]+"${BUILD[@]}"} -c -o "$T/main.test" .
COMPILED=$(since "$START")
"$T/main.test" -test.list '^(Test|Fuzz|Example)' | grep -E "${RUN%%/*}" > "$T/names" || true
[[ -s "$T/names" ]] || { echo "✗ 没有匹配的用例"; exit 1; }
export SUB=""
[[ "$RUN" == */* ]] && SUB="/${RUN#*/}"

# 分组：慢的先放，每次放进当前最短的一组。调用系统文字识别的几个放在同一组：
# 模型没缓存时（升级系统后第一次）几个进程同时加载会互相堵住，还会识别失败
VISION='^Test(OCRLinesFindsText|ImagePreflightScansEveryImage|ShotCmdEnterSends|LongEditorKeysAndVerifying)$'
touch "$CACHE/times"
awk -v vision="$VISION" '
  FILENAME == ARGV[1] { cost[$1] = $2; next }
  { c = ($1 in cost) ? cost[$1] : 0.04 }
  $1 ~ vision { v = v (v ? "|" : "") $1; vc += c; next }
  { print c, $1 }
  END { if (v) print vc, v }' "$CACHE/times" "$T/names" | sort -rn |
  awk -v n=$((PROCS * 4)) -v dir="$T" '
  { b = 1; for (i = 2; i <= n; i++) if (sum[i] < sum[b]) b = i
    sum[b] += $1 + 0.002; line[b] = line[b] (line[b] ? "|" : "") $2 }
  END { for (i = 1; i <= n; i++) if (line[i]) { f = sprintf("%s/g.%03d", dir, i); print line[i] > f } }'

group() {
  "$T/main.test" ${SHORT:+-test.short} -test.v -test.timeout "$LIMIT" -test.run "^($(cat "$1"))\$$SUB" > "$1.log" 2>&1 || touch "$1.fail"
}
export -f group
export LIMIT=5m GOMAXPROCS=2 # 进程数已经等于核数，每个进程不用再占满所有核
[[ -n "$RACE" ]] && LIMIT=25m
RAN=$(now)
find "$T" -name 'g.???' | sort | xargs -P "$PROCS" -I{} bash -c 'group {}'
RAN=$(since "$RAN")
wait
find "$T" -name 'g.???.log' -exec cat {} + > "$T/all"

WANT=$(wc -l < "$T/names" | tr -d ' ')
GOT=$(grep -cE '^--- (PASS|FAIL|SKIP): ' "$T/all" || true)
BAD=0
# 只留没通过的用例（含没跑完的）的输出
failures() {
  awk '
    /^=== RUN +[^\/]+$/ { if (bad) printf "%s", buf; buf = ""; bad = 1 }
    /^--- (PASS|SKIP): / { bad = 0 }
    !/^(=== |\[toskr-native\]| *--- (PASS|SKIP): )/ { buf = buf $0 "\n" }
    END { if (bad) printf "%s", buf }' "$1"
}
[[ -n "$VERBOSE" ]] && cat "$T/all"
for F in "$T"/g.*.fail; do
  [[ -e "$F" ]] || continue
  BAD=1
  failures "${F%.fail}.log" > "$T/out"
  [[ -s "$T/out" ]] || tail -n 50 "${F%.fail}.log" > "$T/out" # 用例都过了，是进程自己没正常退出
  head -n 200 "$T/out"
done
for F in "$T"/side.*.fail; do
  [[ -e "$F" ]] || continue
  BAD=1
  F=${F%.fail}
  echo "✗ ${F##*/side.} 没通过："
  grep -v 'no test files' "$F.log" | head -n 200
done
# 记下这次的耗时，下次按它分组（竞态检测和原版的耗时不一样，不记）
if [[ -z "$RACE$STOCK" ]]; then
  sed -nE 's/^--- (PASS|FAIL): ([^ ]+) \(([0-9.]+)s\)$/\2 \3/p' "$T/all" |
    awk 'NR == FNR { t[$1] = $2; next } { t[$1] = $2 } END { for (k in t) print k, t[k] }' "$CACHE/times" - > "$T/times"
  mv "$T/times" "$CACHE/times"
fi
echo "主包用例 ${GOT}/${WANT}，跳过 $(grep -cE '^--- SKIP: ' "$T/all" || true)（编译 ${COMPILED} 秒，运行 ${RAN} 秒，共 $(since "$START") 秒）"
if [[ "$GOT" != "$WANT" ]]; then
  echo "✗ 没跑完的用例："
  sed -nE 's/^--- (PASS|FAIL|SKIP): ([^ ]+) .*/\2/p' "$T/all" | grep -vxFf - "$T/names" | head -n 20 || true
fi
[[ "$GOT" == "$WANT" && "$BAD" == 0 ]] || { echo "✗ 有失败或没跑完的用例"; exit 1; }
echo "→ 全部通过"
