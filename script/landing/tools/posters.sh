#!/bin/zsh
# 从页面自己的 3D 画面截静图：加载时垫底、没有 WebGL 时代替画面，再加一张分享封面。
# 用法：先在 site/ 下起一个本地服务（python3 -m http.server 8791），再运行 tools/posters.sh <ego-browser 任务空间名>
set -e
cd "$(dirname "$0")/../../../site"
{ print -r -- "const SPACE = '$1', OUT = '$PWD';"; cat <<'JS'; } | ego-browser nodejs
const fs = await import("node:fs/promises");
const task = await useTaskSpace(SPACE), page = (await task.pages()).at(-1);
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const view = async (w, h, d, q) => {
  await page.cdp("Emulation.setDeviceMetricsOverride", { width: w, height: h, deviceScaleFactor: 1, mobile: false });
  await page.goto(`http://localhost:8791/?debug&dpr=${d}${q}`);
  await page.waitForFunction(() => window.__ready, undefined, { timeout: 25000 });
};
const at = (i, p) => page.evaluate(({ i, p }) => { const s = document.querySelectorAll(".ch")[i]; scrollTo({ top: s.offsetTop + p * (s.offsetHeight - innerHeight), behavior: "instant" }); }, { i, p });
// 画完一帧马上取，画布内容还在
const grab = async (name, q) => {
  const url = await page.evaluate((q) => { __t.frame(performance.now()); return document.querySelector("#gl").toDataURL("image/webp", q); }, q);
  await fs.writeFile(`${OUT}/assets/p/${name}.webp`, Buffer.from(url.split(",")[1], "base64"));
};
const NAMES = ["hero", "collect", "arrange", "check", "send", "fusion", "more", "download"], P = [0, 0.02, 0.8, 0.62, 0.02, 0.02, 0.02, 0.6];
for (const [w, h, d, tail, q] of [[1600, 1000, 1, "", 0.8], [390, 844, 2, "-tall", 0.76]]) {
  await view(w, h, d, "&plain");
  for (const [i, n] of NAMES.entries()) { await at(i, P[i]); await sleep(i === 7 ? 4200 : 3200); await grab(n + tail, q); }
}
// 分享封面
await view(1200, 630, 1, "");
await page.evaluate(() => {
  document.querySelector(".top nav").style.display = "none";
  document.querySelector("#hero .card").innerHTML = '<p style="font-size:25px;line-height:1.55;font-weight:600">AI 消息中转站：收进来，排好，换掉隐私，再一次粘贴过去。</p>';
  const c = document.createElement("style"); c.textContent = "#hero .card{width:480px;padding:20px 26px} html{scrollbar-width:none} html>:not(head,body){display:none!important}"; // 最后一条：藏掉浏览器扩展插进来的东西
  document.head.append(c);
  __t.size();
});
await sleep(2800);
await page.evaluate(() => (__t.hold = 1));
await page.screenshot({ path: `${OUT}/og.png` });
await page.cdp("Emulation.clearDeviceMetricsOverride");
console.log(await page.evaluate(() => JSON.stringify(window.__log)));
JS
sips -s format jpeg -s formatOptions 86 -z 630 1200 og.png --out og.jpg >/dev/null
mv og.png "${TMPDIR:-/tmp}/toskr-og.png"
ls -l assets/p og.jpg | awk '{print $5, $9}'
