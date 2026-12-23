package main

import (
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/ai"
)

// 设置搜索：页名、页签名、分组名和别名都能搜到；结果写全路径，点「查看」跳过去并让那一行亮一下。
// 别处的提示也用同一个跳转（hudGoSettings / openSettingsRow）。

// setLit 是跳转要找的那一行：page 是 advKey，换到别的页就作废。
type setLit struct {
	page, title string
	warn        bool        // 缺的就是这一行：标琥珀小点，直到补上（still 返回 false）或换页
	still       func() bool // 可空
	at          time.Time
	done        bool // 已经亮过
}

const setLitFor = time.Second

// setPageAlias：每个页签还能用哪些词搜到（中英都写，不区分大小写）。改了设置的名字要一起看这里。
var setPageAlias = map[string]string{
	"窗口与外观": "界面 外观 window appearance", "通用": "深色 暗色 夜间 皮肤 主题 声音 字体 大小 语言 dark theme sound font language", "伴随停靠": "磁吸 吸附 贴着窗口 dock companion snap",
	"融合": "工作台 组合 老板键 fusion workspace", "右键菜单": "卡片菜单 context menu", "快捷键": "热键 按键 键盘 hotkey shortcut keyboard",
	"捕获": "收集 capture", "划词捕获": "选中 取词 双击 selection", "剪贴板": "复制 历史 clipboard history", "截图": "截屏 屏幕截图 screenshot",
	"粘贴与隐私": "发送 paste privacy", "粘贴规则": "发送方案 输出格式 回车 markdown 纯文本 目标应用 paste rule enter format", "隐私保护": "脱敏 打码 敏感 手机号 化名 privacy redact mask", "提示词模板": "prompt 模板 template",
	"更多功能": "实验 features", "功能开关": "开启功能 关闭功能 toggle", "AI 智能": "模型 密钥 润色 翻译 openai deepseek api key model", "到期提醒": "通知 闹钟 due reminder",
	"日历与提醒事项": "日程 同步 calendar reminders", "消息监听": "群消息 推推 im message", "秘文": "加密 暗号 解密 encrypt vault",
	"数据与备份": "导出 导入 恢复 迁移 数据目录 backup restore export import", "权限": "授权 辅助功能 输入监控 permission access",
	"帮助与更新": "帮助 help update", "使用概览": "统计 教程 usage stats", "关于": "版本 更新 反馈 about version update", "诊断": "日志 报错 崩溃 问题 log crash bug",
}

// setRowAlias：用户常用的说法 → 设置行的标题。
var setRowAlias = []struct{ words, title string }{
	{"深色 暗色 夜间 dark night", "模式"}, {"皮肤 skin", "主题"}, {"热键 hotkey", "快捷键"}, {"声音 提示音 sound", "音效"}, {"字体 字大小 font", "字号"},
	{"透明 opacity", "不透明度"}, {"动画 animation", "减弱动态效果"}, {"置顶 on top", "面板置顶"}, {"自启 登录时打开 autostart startup", "开机启动"},
	{"上次备份 last backup", "备份正常"}, {"上次备份 last backup", "备份失败"},
}

func containsFold(s, q string) bool { return strings.Contains(strings.ToLower(s), strings.ToLower(q)) }

// setAliasHit：q 是某个别名的开头一段（「热键」「hot」都算），或者整句里带着这个别名。
func setAliasHit(words, q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	return q != "" && slices.ContainsFunc(strings.Fields(strings.ToLower(words)), func(w string) bool { return strings.HasPrefix(w, q) || strings.Contains(q, w) })
}

func rowHit(r setRow, q string) bool {
	if r.hidden {
		return false
	}
	if r.matches(q) {
		return true
	}
	if want, ok := parseCombo(q); ok && slices.ContainsFunc(r.keys, want.in) {
		return true
	}
	for _, x := range setRowAlias {
		if setAliasHit(x.words, q) && strings.Contains(r.title, tr(x.title)) {
			return true
		}
	}
	return false
}

// keyCombo：搜索词里的组合键。只写了修饰键时 key 为空，匹配所有带着它们的。
type keyCombo struct {
	mods string // 用到的修饰键，按 ⌃⌥⇧⌘ 排
	key  string // 主键，写法见 comboKey
}

const comboMods = "⌃⌥⇧⌘"

var comboWords = map[string]string{
	"ctrl": "⌃", "control": "⌃", "alt": "⌥", "opt": "⌥", "option": "⌥", "shift": "⇧", "cmd": "⌘", "command": "⌘",
}

// comboNames：同一个主键的几种写法归成一种。
var comboNames = map[string]string{
	"空格": "SPACE", "ENTER": "⏎", "RETURN": "⏎", "回车": "⏎", "↩": "⏎", "DELETE": "⌫", "BACKSPACE": "⌫", "退格": "⌫", "ESCAPE": "ESC",
	"UP": "↑", "DOWN": "↓", "LEFT": "←", "RIGHT": "→", "上": "↑", "下": "↓", "左": "←", "右": "→",
}

func comboKey(s string) string {
	s = strings.ToUpper(s)
	if name := comboNames[s]; name != "" {
		return name
	}
	return s
}

func sortMods(mods string) (out string) {
	for _, m := range comboMods {
		if strings.ContainsRune(mods, m) {
			out += string(m)
		}
	}
	return out
}

// parseCombo 认「⌃⌥M」「ctrl alt m」「Cmd+Shift+C」。只写一个修饰键的英文名（shift）当普通词。
func parseCombo(q string) (keyCombo, bool) {
	var mods, key string
	sym := false
	for _, w := range strings.FieldsFunc(strings.ToLower(q), func(r rune) bool { return r == ' ' || r == '+' }) {
		rest := strings.TrimLeft(w, comboMods)
		if rest != w {
			mods += strings.TrimSuffix(w, rest)
			sym = true
		}
		for _, part := range comboParts(rest) {
			if m := comboWords[part]; m != "" {
				mods += m
			} else if part != "" && key == "" {
				key = comboKey(part)
			} else if part != "" {
				return keyCombo{}, false
			}
		}
	}
	mods = sortMods(mods)
	return keyCombo{mods, key}, mods != "" && (key != "" || sym || len([]rune(mods)) > 1)
}

// comboParts：「ctrl-alt-m」按 - 拆开；单独的 - 是减号键。
func comboParts(w string) []string {
	if len(w) < 2 {
		return []string{w}
	}
	return strings.Split(w, "-")
}

// in：label（「⌃⌥M」「⌘← →」「⌃⌥1–9」这类写法）里有没有这个组合键。
func (q keyCombo) in(label string) bool {
	first := ""
	for i, way := range keyCaps(label) {
		last := len(way) - 1
		mods := strings.Join(way[:last], "")
		if i == 0 {
			first = mods
		} else if mods == "" { // 「⌘← →」的第二种按法也带 ⌘
			mods = first
		}
		mods = sortMods(mods)
		if q.key == "" {
			if !slices.ContainsFunc([]rune(q.mods), func(m rune) bool { return !strings.ContainsRune(mods, m) }) {
				return true
			}
			continue
		}
		key := comboKey(way[last])
		if r := []rune(key); len(r) == 3 && (r[1] == '-' || r[1] == '–') && len(q.key) == 1 && q.key[0] >= byte(r[0]) && q.key[0] <= byte(r[2]) {
			key = q.key // 「1–9」里的任一个数字
		}
		if mods == q.mods && key == q.key {
			return true
		}
	}
	return false
}

func (a *app) searchResults(c *ui.Context, k tokens, s settingsTokens, pages []setPage) {
	q := strings.TrimSpace(a.setQuery)
	text(c, tr("搜索结果"), 15, 20, 600, k.fg)
	type place struct {
		path string
		jump func()
	}
	var places []place
	add := func(path, tab, title string) {
		places = append(places, place{path, func() { a.openSettingsRow(tab, title, false) }})
	}
	for _, p := range pages {
		if containsFold(p.label, q) || containsFold(tr(p.label), q) || len(p.subs) == 0 && setAliasHit(setPageAlias[p.label], q) {
			add(tr(p.label), p.label, "")
		}
		for i, group := range p.sections {
			path, tab := tr(p.label), p.label
			if i < len(p.subs) {
				tab = p.subs[i]
				path += " › " + tr(tab)
				if containsFold(tab, q) || containsFold(tr(tab), q) || setAliasHit(setPageAlias[tab], q) {
					add(path, tab, "")
				}
			}
			for _, sec := range group {
				if sec.title != "" && sec.title != tr(tab) && visibleSection(sec) && containsFold(sec.title, q) {
					add(path+" › "+sec.title, tab, sec.title)
				}
			}
		}
	}
	found := len(places) > 0
	ui.Column(c).Margin(16, 0, 0, 0).Gap(24).Children(func() {
		if found {
			rows := make([]setRow, len(places))
			for i, pl := range places {
				rows[i] = setRow{title: pl.path, control: func() {
					if linkButton(c, k, "set-open-"+itoa(i), trAs("打开", "Open")) {
						pl.jump()
					}
				}}
			}
			settingsSection(c, k, s, setSection{key: "places", rows: rows})
		}
		n := 0
		for _, p := range pages {
			for i, group := range p.sections {
				for _, sec := range group {
					var rows []setRow
					for _, r := range sec.rows {
						if rowHit(r, q) {
							rows = append(rows, r)
						}
					}
					if len(rows) == 0 {
						continue
					}
					found = true
					n++
					path, tab := tr(p.label), p.label
					if i < len(p.subs) {
						tab = p.subs[i]
						path += " › " + tr(tab)
					}
					if sec.title != "" && sec.title != tr(tab) {
						path += " › " + sec.title
					}
					ui.Column(c).Gap(6).Key("hit-" + itoa(n)).Children(func() {
						ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
							text(c, path, 13, 18, 600, k.fg).Wrap().Grow(1).Basis(0)
							if linkButton(c, k, "set-see-"+itoa(n), trAs("查看", "View")) {
								a.openSettingsRow(tab, rows[0].title, false)
							}
						})
						settingsSection(c, k, s, setSection{key: "hit-" + itoa(n), rows: rows})
					})
				}
			}
		}
		if !found {
			text(c, tr("没有匹配的设置"), 12, 17, 400, k.muted)
		}
	})
}

// openSettingsRow：打开设置的某个页签（页名 / 页签名），滚到 row 那一行（或那一组）并亮一下；warn 时标琥珀小点。
func (a *app) openSettingsRow(tab, row string, warn bool) {
	a.setJump, a.setLit = tab, nil
	if row != "" {
		a.setLit = &setLit{title: row, warn: warn}
	}
	if a.settingsWin != nil && a.settingsWin.IsVisible() { // 就在设置窗里跳：不重读编辑态
		a.settingsWin.Show()
		a.settingsWin.Focus()
		a.settingsWin.Invalidate()
		return
	}
	a.openSettings()
}

// hudGoSettings：弹提示并挂「去设置」一类的按钮。
func (a *app) hudGoSettings(kind, msg, act, tab, row string, warn bool) {
	a.showHUD(kind, msg)
	a.hudOfferAction(act, "settings-2", func() { a.openSettingsRow(tab, row, warn) })
}

// litRows 把要找的那一行标上记号；在「高级」折叠里就先展开。分组名对上时整组第一行算。
func (a *app) litRows(key string, secs []setSection) []setSection {
	l := a.setLit
	if l == nil {
		return secs
	}
	if l.page == "" {
		l.page = key
	}
	if l.page != key || l.done && !l.warn || l.warn && l.still != nil && !l.still() {
		a.setLit = nil
		return secs
	}
	secs = slices.Clone(secs)
	for i := range secs {
		sec := &secs[i]
		at := slices.IndexFunc(sec.rows, func(r setRow) bool { return !r.hidden && r.title == l.title })
		if at < 0 && sec.title == l.title {
			at = slices.IndexFunc(sec.rows, func(r setRow) bool { return !r.hidden })
		}
		if at < 0 {
			continue
		}
		sec.rows = slices.Clone(sec.rows)
		sec.rows[at].lit = l
		sec.rows[at].warn = sec.rows[at].warn || l.warn
		if sec.advanced {
			if a.setAdvOpen == nil {
				a.setAdvOpen = advOpen{}
			}
			a.setAdvOpen[key] = true
		}
		break
	}
	return secs
}

// ---- AI 没配好时的三种提示 ----

// aiMissing：AI 还差哪一步；msg 为空 = 都好了。
func (a *app) aiMissing() (msg, act, row string) {
	cfg := a.aiConfig("")
	switch {
	case cfg.Off:
		return aiNeed(ai.ErrDisabled)
	case cfg.OtherKey && !cfg.Local():
		return aiNeed(ai.ErrOtherKey)
	case strings.TrimSpace(cfg.Key) == "" && !cfg.Local():
		return aiNeed(ai.ErrNoKey)
	case strings.TrimSpace(cfg.Model) == "":
		return aiNeed(ai.ErrNoModel)
	}
	return "", "", ""
}

func aiNeed(err error) (msg, act, row string) {
	switch {
	case errors.Is(err, ai.ErrDisabled):
		return trAs("AI 还没打开", "AI is off"), trAs("打开 AI", "Turn on AI"), tr("AI 智能")
	case errors.Is(err, ai.ErrOtherKey):
		return trAs("还没填这个服务的密钥", "No key for this service yet"), trAs("填密钥", "Add key"), "API Key"
	case errors.Is(err, ai.ErrNoKey):
		return trAs("还没填 AI 密钥", "No AI key yet"), trAs("填密钥", "Add key"), "API Key"
	case errors.Is(err, ai.ErrNoModel):
		return trAs("还没选 AI 模型", "No AI model yet"), trAs("选模型", "Pick a model"), tr("模型名")
	}
	return "", "", ""
}

// openAISettings：到「AI 智能」页，标出还差的那一行。
func (a *app) openAISettings() {
	_, _, row := a.aiMissing()
	a.openSettingsRow("AI 智能", row, row != "")
	if row != "" {
		a.setLit.still = func() bool { _, _, now := a.aiMissing(); return now == row }
	}
}
