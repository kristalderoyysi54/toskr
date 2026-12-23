# 官网落地页

页面在 `site/`（`index.html` + `assets/`），这里放 3D 画面的源码和素材工具。部署时上传整个 `site/` 目录；页面用到的文件都在里面，不依赖外部 CDN。

## 改画面

```bash
cd script/landing
bun install          # 第一次
./build.sh           # src/ → site/assets/app.js
cd ../../site && python3 -m http.server 8791   # 打开 http://localhost:8791
```

改了 `site/` 里任何文件（页面、样式、静图、字体），上线前最后再跑一次 `./build.sh`：它按内容给页面引用的文件换版本号，刚来过的访客才不会拿到缓存里的旧文件。

不能直接双击 `index.html`：浏览器不允许本地文件加载脚本模块。

没有 WebGL、显卡中途掉线、没有 JS，或窗口小到放不下（矮于 320px；窄于 560px 且矮于 520px）时，显示普通网页版：同样的文字，每章配一张静图。

地址参数：`?flat` 看普通网页版，`?debug` 把场景挂到 `window.__t` 上方便调试，`?dpr=1` 固定清晰度。

## 每一章在哪

| 内容 | 文件 |
|---|---|
| 滚动、鼠标、键盘、主循环 | `src/main.js` |
| 每章的机位和光线 | `src/director.js`（`POSES`、`LOOKS`） |
| 松鼠（从应用图标原图算出的浮雕） | `src/mark.js`，数据由 `tools/mark.py` 生成 |
| 键盘 / 卡片群 / 立体标题 | `src/keys.js` / `src/flock.js` / `src/letters.js` |
| 收、排、查、送 | `src/story.js` |
| 融合 | `src/fusion.js` |
| 八个功能的演示卡 | `src/pad.js`、`src/feats.js` |
| 光照材质 / 后期 | `src/env.js` / `src/post.js` |
| 跑不动时自动降清晰度 | `src/pace.js` |

页面文字在 `site/index.html`，松鼠说的话在 `src/say.js`。

## 改完要重做的素材

- **改了标题（`h1`–`h3`、带 `data-d` 的字）或松鼠的话**：重做字体子集，否则新字显示成系统字体。`tools/fonts.sh <ResourceHanRoundedCN-Heavy.ttf> <pyftsubset>`，字体从 [Resource Han Rounded](https://github.com/CyanoHao/Resource-Han-Rounded) 下载。
- **改了画面**：重截静图和分享封面（`site/assets/p/`、`site/og.jpg`）。先起本地服务，再运行 `tools/posters.sh <ego-browser 任务空间名>`。
- **页尾三张真实界面**（`site/assets/ui/`）：来自 `script/readme-showcase/panels/{clip,notes,today}-light.png`，缩到 760×1520 转成 webp。
