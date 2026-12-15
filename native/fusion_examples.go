package main

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 只带入可编辑的条件、动作及试跑样例。窗口位置、笔记授权和写入目标留给用户选。
type fuseExample struct {
	title, hint, sample string
	rule                store.FusionRule
	next                *fuseExample
}

func fuseExamples(bundle string) []fuseExample {
	var list []fuseExample
	add := func(title, hint, sample, pattern, action, param string) *fuseExample {
		r := store.FusionRule{Kind: fuseArea, Bundle: bundle, Action: action, Pattern: pattern, Param: param, Regex: pattern != "" && pattern != sample}
		list = append(list, fuseExample{title: title, hint: hint, sample: sample, rule: r})
		return &list[len(list)-1]
	}
	if bundle == fuseOtty {
		flow := add(trAs("npm init · 连续回答两次", "npm init · Two replies"), trAs("逐条写入描述和入口文件，每次回车", "Submit a description, then an entry."), "description:", `(?i)^description\s*[:：]\s*$`, fuseWrite, "demo")
		flow.rule.AfterKey = "enter"
		flow.next = &fuseExample{sample: "entry point: (index.js)", rule: store.FusionRule{Kind: fuseArea, Bundle: bundle, Regex: true, Pattern: `(?i)^entry point\s*[:：]`, Action: fuseWrite, Param: "index.js", AfterKey: "enter"}}
		add(trAs("测试失败 · 准备重跑", "Test failure · Prepare rerun"), trAs("写入 go test 命令，保留在输入行", "Type a go test command without Return"), "--- FAIL: TestLogin (0.03s)", `^--- FAIL[:：]\s+(Test\w+)`, fuseWrite, `go test -run '^\1$' .`)
	}
	if isFuseAI(bundle) {
		if bundle == macos.ClaudeDesktop {
			add(trAs("评审意见 · 提取待办", "Review · Extract tasks"), trAs("复制待办内容，去掉行首标签", "Copy the action item without its label"), "待办：补充边界测试", `^待办[:：]\s*(.+)$`, fuseReplace, `\1`)
		} else {
			add(trAs("Go 单测失败 · 生成追问", "Go test failure · Ask why"), trAs("选 Codex 空输入框，只起草，不发送", "Choose the empty Codex composer. Draft only."), "--- FAIL: TestLogin (0.03s)", `^--- FAIL[:：]\s+(Test\w+)`, fuseWrite, `请复现 \1，先说明失败原因。`)
		}
		add(trAs("项目环境 · 引用笔记", "Project setup · Use notes"), trAs("手选笔记行，确认后填入", "Select note lines. Review before filling."), "需要支持哪些平台", "需要支持哪些平台", fuseReply, "")
		add(trAs("验证建议 · 确认后填入", "Review a test request"), trAs("先在右栏确认，再填入草稿", "Review the draft in the sidebar"), "是否需要运行测试", "是否需要运行测试", fuseText, "请先运行相关测试，并列出仍未覆盖的情况。")
		add(trAs("失败项 · 改写到输入框", "Failure · Rewrite in composer"), trAs("把失败项改成追问，保留原始回复", "Turn a failure into a follow-up draft"), "失败项：登录超时", `^失败项[:：]\s*(.+)$`, fuseReplaceWrite, `请排查「\1」并给出复现步骤。`)
	}
	if fuseBrowser(bundle) {
		click := add(trAs("导出完成 · 点击下载", "Export ready · Download"), trAs("选下载按钮，核对页面新增的下载提示", "Pick Download and verify a new status message"), "导出完成", "导出完成", fuseWebClick, "")
		click.rule.Confirm, click.rule.Success, click.rule.Failure, click.rule.WaitSeconds = true, "下载已开始", "下载失败", 30
		add(trAs("工单编号 · 自动搜索", "Ticket ID · Search"), trAs("选空搜索框，填入编号并回车", "Pick an empty search field and submit the ID"), "工单号：DEV-128", `工单号[:：]\s*([A-Z]+-[0-9]+)`, fuseWebSend, `\1`)
		add(trAs("搜索就绪 · 按回车", "Search ready · Return"), trAs("需已聚焦目标搜索框，可能提交原有内容", "Requires a focused search field. Submits current text."), "搜索就绪", "搜索就绪", fuseWebEnter, "")
		add(trAs("本地服务就绪 · 打开网址", "Dev server ready · Open URL"), trAs("选浏览器地址栏，按实际端口改网址", "Choose the address bar and edit the port"), "服务已启动", "服务已启动", fuseWebSend, "http://localhost:3000/")
		visual := add(trAs("状态灯变化 · 展开右栏", "Status light · Open sidebar"), trAs("只框状态灯，画面连续两帧稳定再提醒", "Watch the indicator for a stable change"), "", "", fuseReveal, "")
		visual.rule.Change = true
	}
	if bundle == fuseAlma || bundle == fuseOtty || !fuseCanWrite(store.FusionRule{Kind: fuseArea, Bundle: bundle}) {
		add(trAs("开发服务 · 复制本地地址", "Dev server · Copy URL"), trAs("框住终端输出，只提取网址", "Watch terminal output and extract the URL"), "Local: http://localhost:5173/", `https?://(?:localhost|127\.0\.0\.1):[0-9]+/?`, fuseCopy, `\0`)
		add(trAs("构建出错 · 展开右栏", "Build error · Open sidebar"), trAs("匹配新出现的错误行", "Watch for new error lines"), "ERROR: build failed", `(?i)^(?:error[:：]|--- FAIL[:：]|npm ERR!)`, fuseReveal, "")
	}
	add(trAs("提交编号 · 复制", "Commit · Copy ID"), trAs("只复制提交哈希", "Copy only the commit hash"), "commit a72be41", `(?i)^commit\s+([0-9a-f]{7,40})\b`, fuseCopy, `\1`)
	add(trAs("工单 · 替换并复制", "Ticket · Reformat and copy"), trAs("将工单整理成 [编号] 标题", "Format as [ID] Title"), "DEV-128：修复登录", `^([A-Z]+-[0-9]+)[:：]\s*(.+)$`, fuseReplace, `[\1] \2`)
	add(trAs("定位失败原因 · 高亮", "Highlight failures"), trAs("定位失败关键词，OCR 标记整行", "Mark the keyword or the OCR line"), "测试失败", "测试失败", fuseHighlight, "")
	add(trAs("变更摘要 · 存笔记", "Save a change summary"), trAs("选笔记文件夹，保存摘要正文", "Choose a note folder for the summary"), "变更摘要：优化了重试逻辑", `^变更摘要[:：]\s*(.+)$`, fuseSave, `\1`)
	add(trAs("等待确认 · 仅提醒", "Review needed · Alert"), trAs("保留在右栏，不打断操作", "Leave a match in the sidebar"), "是否继续", "是否继续", "", "")
	bark := add(trAs("任务完成 · Bark 提醒", "Task done · Bark"), trAs("只推送固定提醒语，冷却 1 分钟", "Fixed message with a one-minute cooldown"), "任务完成", `^任务完成[。.!！]?$`, "", "")
	bark.rule.Bark, bark.rule.BarkText = true, "任务完成，请查看结果"
	return list
}

func (a *app) fuseExamplesView(c *ui.Context, k tokens) {
	f := a.fuse
	t := &f.tools
	ui.Scroll(c).Grow(1).Basis(0).FillWidth().Scrollbars(false).Key("examples-" + f.cur.Bundle).Children(func() {
		ui.Column(c).FillWidth().Padding(0, 11, 14, 11).Gap(8).Children(func() {
			if t.edit != nil && directTerminal(*t.edit) {
				fuseTip(c, k, trAs("沿用已绑定的窗格，试跑不执行动作。", "Uses the bound pane. Testing runs no actions."))
			} else if terminalApp(f.cur.Bundle) {
				fuseTip(c, k, trAs("选实例后可直连终端或框选屏幕。", "Choose an example, then a terminal pane or screen area."))
			} else {
				fuseTip(c, k, trAs("先选实例，再框选区域。试跑不会执行动作。", "Load a draft and test data. Choose the area and targets before enabling."))
			}
			for i, x := range fuseExamples(f.cur.Bundle) {
				if t.edit != nil && directTerminal(*t.edit) && (x.rule.Action == fuseHighlight || t.edit.Bundle == fuseAlma && fuseWrites(x.rule.Action)) {
					continue
				}
				if x.next != nil && len(t.plan) > 0 {
					continue
				}
				key := "example-" + itoa(i)
				todayCard(c, k, key, func() {
					icon := "scan-text"
					switch {
					case x.next != nil:
						icon = "list-ordered"
					case x.rule.Bark:
						icon = "sparkles"
					case fuseWrites(x.rule.Action):
						icon = "text-cursor-input"
					case fuseWebAction(x.rule.Action):
						icon = "mouse-pointer-click"
					case x.rule.Action == fuseCopy || x.rule.Action == fuseReplace:
						icon = "copy"
					case x.rule.Action == fuseSave || x.rule.Action == fuseReply:
						icon = "notebook-pen"
					}
					if fuseToolRow(c, k, key+"-pick", icon, x.title, x.hint) {
						if r := t.edit; r != nil && (r.ID != "" || r.Pattern != "" || r.TerminalEvent != "" || r.Action != "" || r.Change || r.Bark || r.Param != "") {
							t.replaceExample = x.title
						} else {
							a.fuseUseExample(x)
						}
					}
					if t.replaceExample == x.title {
						fuseTip(c, k, trAs("替换当前步骤的条件和动作，保留监听范围。", "Replace the condition and action. Keep the area."))
						ui.Row(c).Gap(10).Children(func() {
							if button(c, stok(c), tr("取消")) {
								t.replaceExample = ""
							}
							if button(c, stok(c), trAs("替换草稿", "Replace draft")) {
								a.fuseUseExample(x)
							}
						})
					}
				})
			}
		})
	})
}

func (a *app) fuseUseExample(x fuseExample) {
	t := &a.fuse.tools
	if t.edit == nil {
		a.fuseRuleEdit(store.FusionRule{Kind: fuseArea})
	}
	r := t.edit
	draft := x.rule
	draft.ID, draft.Next, draft.Pane = r.ID, r.Next, r.Pane
	draft.Area, draft.Exclude, draft.Follow = r.Area, r.Exclude, r.Follow
	t.stopSample()
	t.answer.stop()
	t.bark.resetForm()
	t.answer = fuseAnswerDraft{source: 1}
	t.checking, t.webIssue, t.query, t.feedback = nil, "", "", ""
	t.trialOpen, t.trial, t.example = false, fuseMatch{}, x.sample
	t.examples, t.replaceExample = false, ""
	*t.waitInput() = ""
	*r = draft
	a.fuseReuseOttyPane(r)
	if i := t.planIndex(); i >= 0 {
		t.plan[i].sample, t.plan[i].result, t.plan[i].unchanged = x.sample, r.Success, false
	} else if x.next != nil {
		a.fuseStartPlan()
		next := x.next.rule
		next.Pane = r.Pane
		if directTerminal(next) {
			a.fuseReuseOttyPane(&next)
		}
		next.Area, next.Exclude, next.Follow = r.Area, slices.Clone(r.Exclude), r.Follow
		t.plan = append(t.plan, fusePlanStep{rule: &next, anchor: t.anchor, sample: x.next.sample})
	}
	a.fuseToolsRepaint()
}
