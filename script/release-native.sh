#!/bin/bash
# 原生版正式发布（接替旧版）：同一份 native/ 源码，以正式身份（Toskr / com.toskr.app）打包，
# 同时产出两套更新物料——旧版更新器认的 Toskr.app.tar.gz(.sig) + latest.json，与原生版自己的更新清单。
# 旧版用户点「更新」后装上的就是这个包：数据静默接续、钥匙串不弹框（包内是旧版原样的密钥辅助程序）。
#
# 用法: ./script/release-native.sh 1.0.0 ["更新说明"]
#   Release 页面的说明取 docs/releases/v<版本>.md（必须有，格式由 script/check-release-notes.sh 把关：应用内更新弹窗按它显示）；
#   第二个参数只写进旧版更新器的 latest.json
#   DRY_RUN=1     只打包 + 门禁 + 生成物料到 native/build-release，不要求工作区干净、不建 Release（样机 / 自检用）
#   SKIP_TESTS=1  跳过 go test（仅 DRY_RUN 下允许）
#   ALLOW_RECENT_EDITS=1  最近 5 分钟有文件被改过也照常发版（确认是自己改的；默认拦下，防并行会话的半成品进包）
# 正式运行建的是 **草稿** Release：实机走完「旧版点更新 → 原生版」后再手动发布（末尾会打印命令）。
# 迭代期的预发布不走这里：native/ 下 `../script/mygo.sh build -upload`（tagPrefix=native-v，不占 latest）。
set -euo pipefail
cd "$(dirname "$0")/.."

VERSION="${1:?用法: ./script/release-native.sh <version> [notes]}"
NOTES_FILE="docs/releases/v$VERSION.md"   # Release 说明 = 应用内更新弹窗的内容；旧版更新气泡里只放一句（$2）
NOTES="${2:-Toskr v$VERSION}"
DRY="${DRY_RUN:-0}"
REPO="kristalderoyysi54/toskr"
LEGACY_KEY="$HOME/.tauri/toskr-updater.key"          # 旧版更新私钥：公钥已烧进存量旧版
NATIVE_KEY="$HOME/.toskr-native-keys/mygo-update.key" # 原生版更新私钥
HELPER_SRC=helpers/keychain-helper/artifacts/toskr-keychain-helper
HELPER_RES=native/resources/darwin/com.toskr.keychain-helper.bin
OUT=native/build-release
APP="$OUT/darwin-arm64/Toskr.app"

[[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "版本号须为 x.y.z"; exit 1; }
./script/check-release-notes.sh "$VERSION"   # 门禁 0：发版说明格式（打包前先查，免得打完包才发现）
# 门禁 0b：最近 5 分钟有文件被改过 = 可能有并行会话在写，打包会编进对方写到一半的改动（发版说明本身不算）
if ! ./script/check-recent-edits.sh 5 "$NOTES_FILE"; then
  if [[ "${ALLOW_RECENT_EDITS:-0}" == 1 ]]; then echo "⚠ ALLOW_RECENT_EDITS=1：照常发版"
  elif [[ "$DRY" == 1 ]]; then echo "⚠ 试运行照常打包"
  else echo "确认都是自己刚改的，用 ALLOW_RECENT_EDITS=1 重跑"; exit 1; fi
fi
[[ -f "$LEGACY_KEY" && -f "$NATIVE_KEY" ]] || { echo "缺少更新私钥（$LEGACY_KEY / $NATIVE_KEY）"; exit 1; }
[[ "$REPO" == "$(python3 -I -c 'import json;print(json.load(open("native/mygo.json"))["updates"]["github"])')" ]] || { echo "REPO 与 native/mygo.json updates.github 不一致"; exit 1; }
if [[ "$DRY" != 1 ]]; then
  [[ -z "$(git status --porcelain --untracked-files=all)" ]] || { echo "存在未提交改动，请先提交再发版"; exit 1; }
  [[ "${SKIP_TESTS:-0}" != 1 ]] || { echo "正式发布不能跳过测试"; exit 1; }
fi
TESTED_COMMIT=$(git rev-parse HEAD)

# 门禁 1：包里的旧版密钥辅助程序必须就是旧版的原样产物（钥匙串授权绑在它的指纹上）
cmp -s "$HELPER_SRC" "$HELPER_RES" || { echo "$HELPER_RES 与旧版辅助程序产物不一致"; exit 1; }
python3 script/keychain-helper.py check >/dev/null || { echo "旧版辅助程序产物校验失败"; exit 1; }
WANT_ARM=$(python3 -I -c 'import json;print(json.load(open("helpers/keychain-helper/manifest.json"))["cdhash"]["arm64"])')
WANT_X86=$(python3 -I -c 'import json;print(json.load(open("helpers/keychain-helper/manifest.json"))["cdhash"]["x86_64"])')
grep -q "cdhash: \"$WANT_ARM\", cdhashX86: \"$WANT_X86\"" native/identity.go || { echo "native/identity.go 锁定的辅助程序指纹与清单不一致"; exit 1; }

# 门禁 2：go vet、产品代码编译、全部用例。-stock = 原版 mygo，不打测试提速补丁
if [[ "${SKIP_TESTS:-0}" != 1 ]]; then
  ./script/test-native.sh -stock
fi

# 1. 临时把 mygo.json 换成正式身份（结束时无论成败都还原；版本号不入库，以本次参数为准）
cp native/mygo.json "$TMPDIR/mygo.json.$$"
MODDIR=$(mktemp -d)
trap 'cp "$TMPDIR/mygo.json.$$" native/mygo.json; rm -rf "$TMPDIR/mygo.json.$$" "$MODDIR"; jobs -p | xargs kill 2>/dev/null || true' EXIT   # 中途退出时 Intel 那份可能还在后台打
python3 -I - "$VERSION" <<'PY'
import json, sys
p = "native/mygo.json"
d = json.load(open(p))
d["name"], d["identifier"], d["version"] = "Toskr", "com.toskr.app", sys.argv[1]
d["updates"]["tagPrefix"] = "v"   # 与旧版同一条发布线：latest 即最新
d["urlSchemes"] = ["toskr"]   # 迭代期声明的是 toskr-native：两个都装着时，点提醒里的地址不会互相抢（native/links.go）
d["macos"]["infoPlist"] = {k: (v.replace("Toskr Native", "Toskr") if isinstance(v, str) else v) for k, v in d["macos"]["infoPlist"].items()}
open(p, "w").write(json.dumps(d, ensure_ascii=False, indent=2) + "\n")
PY

# 2. 打包（.app + dmg + 原生更新包与清单）：Apple Silicon 与 Intel 各一份。
#    旧版只发过 Apple Silicon，所以旧版更新物料（latest.json）只需要 arm64；Intel 包给新装用户，之后走原生更新。
#    做增量包要用前两版的更新包（每个约 15MB）：先从本机缓存取，签名和公开的更新清单对得上才用，否则照常下载。
ARCHIVES="$HOME/Library/Caches/toskr-dev/archives"; mkdir -p "$ARCHIVES"
for F in "$OUT"/darwin-*/toskr-*-darwin-*.tar.gz; do [[ -f "$F" ]] && cp "$F" "$ARCHIVES/"; done   # 上一版就是本机打的
if (cd native && ../script/patched-mygo.sh ../script/mygo-release.patch "$MODDIR"); then
  export MYGO_MODFILE="$MODDIR/go.mod" TOSKR_ARCHIVE_CACHE="$ARCHIVES"
else
  echo "⚠ script/mygo-release.patch 打不上现在的 mygo（升级了？），改用原版，旧版更新包重新下载"
fi
rm -rf "$OUT/darwin-arm64" "$OUT/darwin-amd64" "$OUT"/.staging-*   # .staging-*：上次打包中断留下的
#    两种架构各一个进程同时打：时间主要花在算增量包和压 DMG，都是本机计算。Intel 的输出先存着，免得两边混在一起
(cd native && exec ../script/mygo.sh build -platform darwin/amd64 -o build-release) > "$MODDIR/amd64.log" 2>&1 &
AMD_PID=$! ARM_OK=1 AMD_OK=1
(cd native && ../script/mygo.sh build -platform darwin/arm64 -o build-release) || ARM_OK=0
wait "$AMD_PID" || AMD_OK=0
cat "$MODDIR/amd64.log"
[[ "$ARM_OK$AMD_OK" == 11 ]] || { echo "✗ 打包失败（arm64=${ARM_OK}，amd64=${AMD_OK}；1 为成功）"; exit 1; }
rm -f "$OUT/SHA256SUMS"   # 两个进程各写各的、互相覆盖，只剩一半；没有别处用它
(cd "$ARCHIVES" && ls -t | tail -n +9 | xargs rm -f)   # 只留最近 4 版、两种架构
[[ -d "$APP" && -d "$OUT/darwin-amd64/Toskr.app" ]] || { echo "缺少 $APP 或 Intel 包"; exit 1; }

# 门禁 3：包身份、签名、辅助程序指纹（两种架构逐个过）
for APP in "$OUT/darwin-amd64/Toskr.app" "$OUT/darwin-arm64/Toskr.app"; do
ARCH=$([[ "$APP" == *amd64* ]] && echo x86_64 || echo arm64)
plist() { /usr/libexec/PlistBuddy -c "Print :$1" "$APP/Contents/Info.plist"; }
[[ "$(plist CFBundleIdentifier)" == com.toskr.app && "$(plist CFBundleShortVersionString)" == "$VERSION" ]] || { echo "包标识或版本不对"; exit 1; }
[[ "$(plist CFBundleURLTypes:0:CFBundleURLSchemes | tr -d ' \n')" == "Array{toskr}" ]] || { echo "包里声明的链接地址不是 toskr（点「提醒事项」里的任务会打不开，或者抢了迭代版的）"; exit 1; }
EXE="$APP/Contents/MacOS/$(plist CFBundleExecutable)"
[[ -x "$EXE" ]] || { echo "CFBundleExecutable 指向的文件不存在"; exit 1; }
codesign --verify --deep --strict "$APP" || { echo "codesign 校验失败"; exit 1; }
SIGINFO=$(codesign -d --verbose=4 "$APP" 2>&1)   # 先收进变量：grep -q 提前退出会让管道前段收到 SIGPIPE，pipefail 下误判失败
grep -q 'flags=0x10000(runtime)' <<<"$SIGINFO" || { echo "主程序缺 hardened runtime（旧版辅助程序会拒绝）"; exit 1; }
grep -q '^Authority=Toskr Dev Signing$' <<<"$SIGINFO" || { echo "签名证书不是 Toskr Dev Signing（授权会全部失效）"; exit 1; }
cdhash() { codesign -d --verbose=4 -a "$1" "$APP/Contents/Resources/com.toskr.keychain-helper.bin" 2>&1 | sed -n 's/^CDHash=//p'; }
[[ "$(cdhash arm64)" == "$WANT_ARM" && "$(cdhash x86_64)" == "$WANT_X86" ]] \
  || { echo "包内旧版辅助程序的指纹变了（$(cdhash arm64)）：存量用户会被要求重新授权钥匙串，拒绝发布"; exit 1; }
HELPINFO=$(codesign -d --verbose=4 "$APP/Contents/Resources/com.toskr.keychain-helper.bin" 2>&1)
grep -q '^Identifier=com.toskr.keychain-helper$' <<<"$HELPINFO" || { echo "辅助程序标识不对"; exit 1; }
[[ "$(lipo -archs "$EXE")" == "$ARCH" ]] || { echo "$EXE 的架构不是 $ARCH"; exit 1; }
echo "→ 包校验通过（${ARCH}）：com.toskr.app v${VERSION}，辅助程序指纹 $WANT_ARM / $WANT_X86"
done

# 3. 旧版更新器的物料：顶层目录名随意（更新器解包时跳过第一级），装到原 Toskr.app 的位置
LEGACY="$OUT/legacy"; rm -rf "$LEGACY"; mkdir -p "$LEGACY"
COPYFILE_DISABLE=1 tar -czf "$LEGACY/Toskr.app.tar.gz" -C "$OUT/darwin-arm64" Toskr.app
# 旧版更新签名（script/legacy-sign，替代 tauri signer）：签前核对私钥与旧版锁定的公钥配对，签后自验
if ! SIGN_OUT=$(go -C script/legacy-sign run . -key "$LEGACY_KEY" "$PWD/$LEGACY/Toskr.app.tar.gz" 2>&1); then
  echo "✗ 旧版更新签名失败："; echo "$SIGN_OUT"; exit 1
fi
[[ -s "$LEGACY/Toskr.app.tar.gz.sig" ]] || { echo "✗ 旧版更新签名失败：没有生成 .sig"; echo "$SIGN_OUT"; exit 1; }
python3 -I - "$VERSION" "$NOTES" "$(cat "$LEGACY/Toskr.app.tar.gz.sig")" "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$REPO" <<'PY' > "$LEGACY/latest.json"
import json, sys
v, notes, sig, date, repo = sys.argv[1:6]
print(json.dumps({"version": v, "notes": notes, "pub_date": date, "platforms": {"darwin-aarch64": {
    "signature": sig, "url": f"https://github.com/{repo}/releases/download/v{v}/Toskr.app.tar.gz"}}}, ensure_ascii=False, indent=2))
PY

# 门禁 4：照旧版更新器的装法解一遍（跳过第一级目录、落到名为 Toskr.app 的目录），装出来的包仍然有效
SIM=$(mktemp -d); mkdir "$SIM/Toskr.app"
tar -xzf "$LEGACY/Toskr.app.tar.gz" -C "$SIM/Toskr.app" --strip-components 1
codesign --verify --deep --strict "$SIM/Toskr.app" || { echo "按旧版更新器解包后签名失效"; exit 1; }
[[ -x "$SIM/Toskr.app/Contents/MacOS/$(/usr/libexec/PlistBuddy -c 'Print :CFBundleExecutable' "$SIM/Toskr.app/Contents/Info.plist")" ]] || { echo "解包后找不到可执行文件"; exit 1; }
rm -rf "$SIM"
echo "→ 旧版更新物料已生成并通过解包校验"

# 4. 原生版自己的更新物料
NATIVE_TGZ=$(find "$OUT/darwin-arm64" -maxdepth 1 -name "toskr-$VERSION-darwin-arm64.tar.gz" -print -quit)
NATIVE_DMG=$(find "$OUT/darwin-arm64" -maxdepth 1 -name "toskr-$VERSION-arm64.dmg" -print -quit)
MANIFEST="$OUT/darwin-arm64/update-darwin-arm64.json"
[[ -f "$NATIVE_TGZ" && -f "$NATIVE_DMG" && -f "$MANIFEST" ]] || { echo "缺少原生更新包 / DMG / 清单"; exit 1; }
grep -q "releases/download/v$VERSION/" "$MANIFEST" || { echo "原生更新清单的下载地址不是 v${VERSION}"; exit 1; }
hdiutil verify "$NATIVE_DMG" >/dev/null
python3 -I - "$TESTED_COMMIT" "$VERSION" "$LEGACY/release-evidence.json" "$NATIVE_DMG" "$NATIVE_TGZ" "$MANIFEST" "$LEGACY/Toskr.app.tar.gz" "$LEGACY/Toskr.app.tar.gz.sig" "$LEGACY/latest.json" <<'PY'
import hashlib, json, pathlib, sys
commit, version, out, *paths = sys.argv[1:]
sha = lambda p: hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()
pathlib.Path(out).write_text(json.dumps({"testedCommit": commit, "version": version, "flavor": "native",
    "sha256": {pathlib.Path(p).name: sha(p) for p in paths}}, indent=2) + "\n")
PY
X86_TGZ="$OUT/darwin-amd64/toskr-$VERSION-darwin-amd64.tar.gz"; X86_DMG="$OUT/darwin-amd64/toskr-$VERSION-amd64.dmg"; X86_MANIFEST="$OUT/darwin-amd64/update-darwin-amd64.json"
[[ -f "$X86_TGZ" && -f "$X86_DMG" && -f "$X86_MANIFEST" ]] || { echo "缺少 Intel 的更新包 / DMG / 清单"; exit 1; }
grep -q "releases/download/v$VERSION/" "$X86_MANIFEST" || { echo "Intel 更新清单的下载地址不是 v${VERSION}"; exit 1; }
hdiutil verify "$X86_DMG" >/dev/null
FILES=("$X86_DMG" "$X86_TGZ" "$X86_MANIFEST" "$NATIVE_DMG" "$NATIVE_TGZ" "$MANIFEST" "$LEGACY/Toskr.app.tar.gz" "$LEGACY/Toskr.app.tar.gz.sig" "$LEGACY/latest.json" "$LEGACY/release-evidence.json")
# 增量包：更新清单按旧版本列出（toskr-<旧>-to-<新>-darwin-<架构>.delta），不上传的话更新器每次先 404 再改下整包
for D in "$OUT"/darwin-{arm64,amd64}/toskr-*-to-"$VERSION"-darwin-*.delta; do [[ -f "$D" ]] && FILES+=("$D"); done

if [[ "$DRY" == 1 ]]; then
  echo "✅ 试运行完成（未建 Release）。物料："; printf '   %s\n' "${FILES[@]}"
  exit 0
fi
[[ "$(git rev-parse HEAD)" == "$TESTED_COMMIT" ]] || { echo "打包期间提交发生变化，拒绝发布"; exit 1; }
CHANGED=$(git status --porcelain --untracked-files=all | grep -v ' native/mygo.json$' || true)   # mygo.json 是本脚本临时改的
[[ -z "$CHANGED" ]] || { echo "打包期间工作区被改动（可能有并行会话在写），包里可能编进了半成品，拒绝发布："; echo "$CHANGED"; exit 1; }
NOTE_ARGS=(--notes "$NOTES"); [[ -f "$NOTES_FILE" ]] && NOTE_ARGS=(--notes-file "$NOTES_FILE")
gh release create "v$VERSION" --repo "$REPO" --draft --target "$TESTED_COMMIT" --title "Toskr v$VERSION" "${NOTE_ARGS[@]}" "${FILES[@]}"
./script/verify-release.sh "$VERSION"   # 草稿附件与本地逐个比对
echo "✅ 草稿 Release v${VERSION} 已建。实机验证「旧版点更新 → 打开即原生版、数据都在、无授权框」后发布，再核对公开地址："
echo "   gh release edit v$VERSION --repo $REPO --draft=false --latest && ./script/verify-release.sh $VERSION"
echo "   此后每个正式版都必须带 latest.json（照顾还没升级的旧版用户）。"
