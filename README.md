<div align="center">

<img src="native/resources/icon.png" alt="Toskr" width="128" height="128" />

# Toskr

**AI 消息中转站**

把各个应用里的文字和图片收进来，整理、组合并检查隐私，再粘贴到当前 AI 输入框。

[官网](https://toskr.kaibin.me/) · [下载最新版](https://github.com/kristalderoyysi54/toskr/releases/latest) · 简体中文 · [English](README.en.md)

<img src="https://img.shields.io/badge/macOS-13%2B-000000?logo=apple&logoColor=white" alt="macOS 13+" />
<img src="https://img.shields.io/badge/Apple%20Silicon-Intel-555555" alt="Apple Silicon · Intel" />

</div>

> **来源应用里的文字和图片** → **Toskr 收集、整理和隐私检查** → **当前 AI 输入框**

> 应用界面支持简体中文与英文，默认跟随 macOS 系统语言，可在 设置 → 窗口与外观 → 语言 切换。

可为每个目标应用自定义自动提交——`⌘ Enter` 粘贴即送达。

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/readme/toskr-flow-light.webp" />
    <img src="docs/assets/readme/toskr-flow.webp" alt="来源应用里的内容经 Toskr 排序并检查隐私后，一次送达 ChatGPT、Claude、DeepSeek 等 AI 应用" width="100%" />
  </picture>
</p>

## 三步上手

1. **收进来** 选中文字后双击 `⇧ Shift`。复制过的文字和图片也会进入剪贴板历史。
2. **整理好** 选择一张或多张卡片，调整顺序，组成这次要用的一组内容。需要时先处理文字或图片里的隐私。
3. **粘贴过去** 先点进目标应用的输入框，再打开 Toskr 按 `⌘ Enter`。Toskr 会切回该应用并粘贴；开启自动提交的应用，回车也一并完成。

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/readme/toskr-showcase-light.webp" />
    <img src="docs/assets/readme/toskr-showcase.webp" alt="Toskr 的剪贴板历史、笔记多选发送与今天页时间轴" width="100%" />
  </picture>
</p>

<p align="center"><sub>剪贴板历史 · 卡片整理 · 任务提醒</sub></p>

## 核心能力

- **跨应用收集** 捕获任意应用中选中的文字，也能取回剪贴板历史里的文字和图片
- **多项内容一起准备** 选择多张文字或图片卡片，按当前顺序组成一次投递
- **粘贴前检查文字隐私** 在本机识别邮箱、IP、手机号、密钥等支持的敏感文字，需要时替换后再粘贴
- **处理图片中的敏感文字** 使用本地 OCR 找出支持识别的区域，并在发送副本上遮挡，原图保持不变
- **发送前对比** 左「原文」右「将发送」逐行对照，替换掉的内容逐字标出，可在窗口里直接还原或保留
- **本机加密存储** 笔记、图片与消息记录以 AES-256-GCM 加密落盘，密钥存放在 macOS 登录钥匙串，其他应用无法读取或篡改

## 顺手能力

- **剪贴板历史** 默认保留 30 天，可随时暂停；图片里的文字可以搜索，含 API Key、令牌的条目默认 10 分钟后删除，可在设置里改
- **粘贴为…** 在剪贴条目上按 `⌥ Enter`，换成代码块、引用 + 出处、纯文本等格式再发送或复制，原条目不变
- **区域截图** `⌃ ⌥ A` 截图并标注，支持长截屏、钉在屏幕上、识别文字、一键给敏感文字打码；macOS 15 起可本机中英互译
- **笔记和任务** 分组存放 Prompt、资料和待办，Toskr 运行时会提醒到期任务；可与「提醒事项」双向同步，并在今天页显示日历日程
- **提示词模板** 选好卡片后「用模板发送」，按当前目标应用推荐常用模板
- **命令面板** `⌘ K` 执行动作，或搜索卡片与任务
- **面板停靠** 可固定在屏幕右侧或下方，也可开启左右伴随模式
- **按需扩展** 消息工作台、秘文、订阅提醒和 AI 助手默认关闭，需要时再开启

## 融合

把正在用的几个 AI 客户端、终端和编辑器窗口放进同一个外框。点主面板目标行右侧的融合图标开始。

- **切换** 点左栏图标，或长按 `⌘` 看序号、按 `⌘ 1-9`；窗口总览一次看全部，最多放 16 个窗口
- **横排与焦点模式** 最多 5 个窗口左右排开；焦点模式里主窗口占大部分，其余排成缩略图
- **任务状态** 左栏图标显示 Claude、Codex、Alma、Antigravity 和终端是运行中还是已完成
- **窗口组合** 把当前这组窗口起名存下，之后一步打开或切换
- **笔记同屏** 笔记可以停进来和窗口横排，也能从右栏直接发送
- **区域提醒** 框选一块区域持续查看，文字满足条件时粘贴笔记、按键或推送到手机

退出融合后，各窗口回到原来的位置和大小。

## 使用边界

- Toskr 识别的是目标应用，不是具体聊天、窗口或浏览器标签页；只有在融合里会指定到当前那扇窗口。粘贴前请确认当前输入框。
- 图片 OCR 只处理支持识别的敏感文字，不识别人脸、二维码或所有视觉隐私。
- 核心记录与隐私处理默认在本机，无账号、无遥测。可选 AI、远程图片、链接摘要、汇率和更新检查等功能可能联网。
- 剪贴板捕获和任务提醒只在 Toskr 运行时工作。
- 加密存储防的是其他应用离线读取或篡改数据文件，不防已解锁本机上的内存级取证。导出的备份是加密的：设了备份密码的可以在别的电脑打开，也能在钥匙串密钥丢失后恢复；没设密码的只能在原来那台电脑打开。备份密码忘了无法找回。

## 安装

需要 **macOS 13 或更高版本**，支持 Apple Silicon 与 Intel。

1. 从 [最新 Releases](https://github.com/kristalderoyysi54/toskr/releases/latest) 下载 `.dmg`，拖入 `Applications`。
2. 第一次打开要手动放行（Toskr 是自签名应用，macOS 会先拦下）：
   - 双击打开一次，看到提示后点「完成」
   - 打开「系统设置 → 隐私与安全性」，向下滚动到「安全性」
   - 点「仍要打开」，按提示输入登录密码
   - macOS 13、14 也可以直接右键 →「打开」
3. 按引导在「系统设置 → 隐私与安全性」中授予两项权限。
   - **辅助功能** 用于读取所选文字、切回目标应用并执行粘贴
   - **输入监控** 用于识别全局双击 `⇧ Shift`

应用内置自动更新，也可在「设置 → 帮助与更新 → 关于」中手动检查。

## 快捷键

| 按键 | 作用 |
| --- | --- |
| 双击 `⇧ Shift` | 有选中文字时收进 Toskr，无选中时呼出或收起面板 |
| `⌘ Enter` / `⌘ 1-9` | 粘贴已选卡片 / 快速粘贴第 N 张卡片 |
| `⌘ F` · `Esc` | 搜索 · 逐层退出 |
| `⇧ ⌘ C` | 呼出或收起面板 |
| `⌥ Enter` | 把当前剪贴换个格式再粘贴 |
| `⌘ K` | 命令面板 |
| `⌃ ⌥ A` | 区域截图 |
| 长按 `⌥ Option` | 打开完整快捷键速查层 |

## 致谢与许可

灵感来自 [shadcn](https://github.com/shadcn) 的 Copper。感谢早期用户 cyberBetty 提出的宝贵建议。拼音搜索的读音取自 [go-pinyin](https://github.com/mozillazg/go-pinyin)，匹配规则改写自 [Quiet](https://github.com/s1dashu/quiet-md)，两者都是 MIT 许可。[Apache License 2.0](LICENSE)
