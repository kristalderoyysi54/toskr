#!/bin/bash
# 发版核对：本地打包产物（native/build-release）与 GitHub Release 逐项比对。
#   草稿：附件清单（含更新清单列出的增量包）、每个附件的 sha256（GitHub 给的 digest，不下载大文件）、Release 指向的提交、更新清单引用的文件都在附件里
#   已发布：再不登录、走公开地址——latest 指向本版（匿名 API 按出口 IP 限 60 次 / 小时，被限流时改用 gh 登录查）；latest.json 与两份原生更新清单（latest 与本版两个地址）逐字节一致；
#           清单里的下载地址、两个 DMG 都能取到
#
# 用法: ./script/verify-release.sh 1.0.6      不一致退出 1；只是提醒（如 Release 多出本地没有的附件）打印 ⚠、退出 0
# release-native.sh 建完草稿会调用一次；发布后再手动跑一次。BUILD_OUT 可指定产物目录（默认 native/build-release）。
set -euo pipefail
cd "$(dirname "$0")/.."

VERSION="${1:?用法: ./script/verify-release.sh <version>}"
OUT="${BUILD_OUT:-native/build-release}"
REPO=$(python3 -I -c 'import json;print(json.load(open("native/mygo.json"))["updates"]["github"])')
RELEASES=$(gh api "repos/$REPO/releases?per_page=30" --jq "[.[] | select(.tag_name == \"v$VERSION\")]")   # 草稿只在登录后的列表里看得到

python3 -I - "$VERSION" "$OUT" "$REPO" "$RELEASES" <<'PY'
import hashlib, json, os, subprocess, sys, urllib.request
version, out, repo, releases = sys.argv[1], sys.argv[2], sys.argv[3], json.loads(sys.argv[4])
tag, errs, warns = f"v{version}", [], []
pub = f"https://github.com/{repo}/releases"

local = {}  # 附件名 → 本地路径（与 release-native.sh 上传的 10 个文件一致）
for arch in ("arm64", "amd64"):
    d = f"{out}/darwin-{arch}"
    for n in (f"toskr-{version}-{arch}.dmg", f"toskr-{version}-darwin-{arch}.tar.gz", f"update-darwin-{arch}.json"):
        local[n] = f"{d}/{n}"
for n in ("Toskr.app.tar.gz", "Toskr.app.tar.gz.sig", "latest.json", "release-evidence.json"):
    local[n] = f"{out}/legacy/{n}"
for arch in ("arm64", "amd64"):  # 更新清单列出的增量包同样要上传
    p = f"{out}/darwin-{arch}/update-darwin-{arch}.json"
    for d in (json.load(open(p)).get("deltas") or []) if os.path.isfile(p) else []:
        n = d["url"].rsplit("/", 1)[1]
        local[n] = f"{out}/darwin-{arch}/{n}"
missing = [p for p in local.values() if not os.path.isfile(p)]
if missing:
    sys.exit("✗ 本地缺少产物（重新打包后再核对）：\n" + "\n".join(f"   {p}" for p in missing))
sha = lambda p: hashlib.sha256(open(p, "rb").read()).hexdigest()
evidence = json.load(open(local["release-evidence.json"]))
if evidence.get("version") != version:
    sys.exit(f"✗ 本地产物是 v{evidence.get('version')}，不是 v{version}")

rel = next((r for r in releases if r["tag_name"] == tag), None)
if rel is None:
    sys.exit(f"✗ GitHub 上没有 {tag} 的 Release")
stage = "草稿" if rel["draft"] else "已发布"

# 1. 附件清单与 sha256
assets = {a["name"]: a for a in rel["assets"]}
for n in sorted(local.keys() - assets.keys()):
    errs.append(f"Release 缺附件 {n}")
for n in sorted(assets.keys() - local.keys()):
    warns.append(f"Release 多出本地没有的附件 {n}")
for n in sorted(local.keys() & assets.keys()):
    digest = (assets[n].get("digest") or "").removeprefix("sha256:")
    if not digest:
        warns.append(f"{n} 没有 digest，未比对内容")
    elif digest != sha(local[n]):
        errs.append(f"{n} 与本地不一致（Release {digest[:12]}… / 本地 {sha(local[n])[:12]}…）")
if rel["target_commitish"] != evidence["testedCommit"]:
    errs.append(f"Release 指向 {rel['target_commitish'][:12]}，测试通过的提交是 {evidence['testedCommit'][:12]}")

# 2. 更新清单引用的文件：完整包缺了更新必然失败；增量包缺了更新器会改下整包
refs = []  # (地址, 是否增量包)
for arch in ("arm64", "amd64"):
    m = json.load(open(local[f"update-darwin-{arch}.json"]))
    if m.get("version") != version:
        errs.append(f"update-darwin-{arch}.json 的 version 是 {m.get('version')}")
    refs.append((m["url"], False))
    refs += [(d["url"], True) for d in m.get("deltas") or []]
legacy = json.load(open(local["latest.json"]))
if legacy.get("version") != version:
    errs.append(f"latest.json 的 version 是 {legacy.get('version')}")
if legacy["platforms"]["darwin-aarch64"]["signature"] != open(local["Toskr.app.tar.gz.sig"]).read().strip():
    errs.append("latest.json 里的签名与 Toskr.app.tar.gz.sig 不一致")
refs.append((legacy["platforms"]["darwin-aarch64"]["url"], False))
for url, delta in refs:
    if not url.startswith(f"{pub}/download/{tag}/"):
        errs.append(f"更新清单里的地址不在 {tag} 下：{url}")
    elif url.rsplit("/", 1)[1] not in assets and url.rsplit("/", 1)[1] not in local:  # 在 local 里的上面已报缺附件
        errs.append(f"更新清单引用的 {url.rsplit('/', 1)[1]} 不在附件里" + ("（从旧版更新会先 404 再改下整包）" if delta else "（更新会失败）"))

# 3. 已发布：走公开地址（不带登录）
def fetch(url, first_byte=False):
    req = urllib.request.Request(url, headers={"User-Agent": "release-check"})
    if first_byte:
        req.add_header("Range", "bytes=0-0")
    try:
        with urllib.request.urlopen(req, timeout=60) as r:
            return r.status, r.read()
    except urllib.error.HTTPError as e:
        return e.code, b""
    except OSError as e:
        return str(e), b""

if not rel["draft"]:
    st, body = fetch(f"https://api.github.com/repos/{repo}/releases/latest")
    latest = json.loads(body).get("tag_name") if st == 200 else f"读取失败 {st}"
    if st in (403, 429):  # 匿名接口被限流：改用登录身份查同一个接口
        r = subprocess.run(["gh", "api", f"repos/{repo}/releases/latest", "--jq", ".tag_name"], capture_output=True, text=True)
        latest = r.stdout.strip() if r.returncode == 0 else f"读取失败 {st}，gh 也失败：{r.stderr.strip()[:80]}"
        print(f"→ 匿名 API 返回 {st}（按出口 IP 限流），latest 改用 gh 登录查询")
    if latest != tag:
        errs.append(f"latest 指向 {latest}，不是 {tag}（发布时漏了 --latest？）")
    for n in ("latest.json", "update-darwin-arm64.json", "update-darwin-amd64.json"):
        for url in (f"{pub}/latest/download/{n}", f"{pub}/download/{tag}/{n}"):
            st, body = fetch(url)
            if st != 200:
                errs.append(f"公开地址取不到 {url}（{st}）")
            elif body != open(local[n], "rb").read():
                errs.append(f"公开地址的 {url} 与本地不一致（刚发布可能是缓存，稍后重跑）")
    for url, delta in refs + [(f"{pub}/download/{tag}/toskr-{version}-{a}.dmg", False) for a in ("arm64", "amd64")]:
        if url.rsplit("/", 1)[1] not in assets:
            continue  # 上面已报
        st, _ = fetch(url, first_byte=True)
        if st not in (200, 206):
            (warns if delta else errs).append(f"公开地址取不到 {url}（{st}）")

for w in warns:
    print(f"⚠ {w}")
if errs:
    print(f"✗ {tag}（{stage}）核对不通过：")
    for e in errs:
        print(f"   - {e}")
    sys.exit(1)
if rel["draft"]:
    print(f"→ {tag}（草稿）核对通过：{len(local)} 个附件与本地一致，指向 {evidence['testedCommit'][:12]}；发布后再跑一次核对公开地址")
else:
    print(f"→ {tag}（已发布）核对通过：附件、latest 指向、公开的 latest.json 与更新清单、{len(refs) + 2} 个下载地址都对")
PY
