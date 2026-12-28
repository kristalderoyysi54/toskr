package main

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// ⌘K 换个说法也搜得到：拆成词逐个对，最像的在最前（回车就是它）。
func TestCommandOtherWords(t *testing.T) {
	a, _ := testApp(t, "一张卡")
	a.patchSettings(func(s *store.Settings) { s.ClipboardWatch = true })
	for q, want := range map[string]string{
		"剪贴 暂停": "暂停记录剪贴板…", "暂停 剪贴板": "暂停记录剪贴板…", "剪贴 30": "暂停记录剪贴板 · 暂停 30 分钟",
		"深色主题": "主题：深色", "主题 深色": "主题：深色", "打开最近删除": "最近删除", "打开 最近删除": "最近删除", "回收站": "最近删除", "打开回收站": "最近删除",
		"切任务": "切到任务页", "切换到任务页": "切到任务页", "设置 截图": "捕获 · 截图", "设置截图": "捕获 · 截图", "截图": "区域截图", "打开任务": "打开任务",
		"诊断": "帮助与更新 · 诊断", "快捷键": "快捷键", "热键设置": "快捷键", "open trash": "最近删除",
	} {
		if got := cmdLabels(a.commandItems(q)); got[0] != want {
			t.Errorf("搜「%s」第一条是「%s」，应为「%s」：%v", q, got[0], want, got)
		}
	}
	only := func(q string) []string { // 对不上的不凑数：只剩「在设置里搜索」
		return slices.DeleteFunc(cmdLabels(a.commandItems(q)), func(s string) bool { return strings.HasPrefix(s, "在设置里搜索") })
	}
	for _, q := range []string{"切水果", "设置备忘", "动作", "暂停键盘", "删 除 库"} {
		if got := only(q); len(got) != 0 {
			t.Errorf("「%s」不该有结果：%v", q, got)
		}
	}
}

// 几段都要标得出来：标在名字里命中的字上。
func TestCommandMarks(t *testing.T) {
	a, _ := testApp(t, "一张卡")
	for q, want := range map[string]string{"深色主题": "[主题]：[深色]", "打开最近删除": "[最近删除]", "回收站": "最近删除", "切任务": "[切]到[任务]页"} {
		it := a.commandItems(q)[0]
		var b strings.Builder
		for _, s := range splitWords(it.label, it.marks) {
			if s.hit {
				b.WriteString("[" + s.text + "]")
			} else {
				b.WriteString(s.text)
			}
		}
		if b.String() != want {
			t.Errorf("搜「%s」标成 %s，应为 %s", q, b.String(), want)
		}
	}
}

// 卡片在正文里命中：标题下面写出那一句；标题上看得见的不重复；蒙住的不写正文，密钥打码。
func TestCommandSnippets(t *testing.T) {
	a, tt := testApp(t)
	add := func(title, body string, blur bool) {
		_, _, _ = a.store.Add(store.Note{Section: store.SectionInbox, Title: title, Text: body, Blur: blur})
	}
	add("登录页改版", "第一段\n灰度后旧节点报 401，先核对密钥版本", false)
	add("401 怎么处理", "401 的排查步骤", false)
	add("工资条", "银行卡 401 尾号", true)
	add("部署说明", "先登录跳板机\nexport API_KEY=sk-live-401abcdefghijklmnopqrstuvwx\n再重启", false)
	add("", "这一行很长很长很长很长很长很长很长很长很长很长很长很长，最后才写到网关 401", false)
	a.store.AddTask(store.Task{Text: "查网关\n凌晨 2 点批量 401"})
	a.reload()
	subs := map[string]string{}
	for _, it := range a.commandItems("401") {
		subs[it.label] = it.sub
	}
	if s := subs["登录页改版"]; !strings.Contains(s, "旧节点报 401") {
		t.Errorf("应写出命中的那句：%q", s)
	}
	if s, ok := subs["401 怎么处理"]; !ok || s != "" {
		t.Errorf("标题里看得见的不重复写：%q", s)
	}
	if s, ok := subs["工资条"]; !ok || s != "" {
		t.Errorf("蒙住的卡不写正文：%q", s)
	}
	if s, ok := subs["部署说明"]; !ok || strings.Contains(s, "401abc") {
		t.Errorf("密钥不能露出来：%q", s)
	}
	if s := subs["查网关"]; !strings.Contains(s, "批量 401") {
		t.Errorf("任务同样写出那一句：%q", s)
	}
	long := slices.IndexFunc(a.commandItems("网关 401"), func(it cmdItem) bool { return strings.HasPrefix(it.label, "这一行很长") })
	if long < 0 || !strings.Contains(a.commandItems("网关 401")[long].sub, "网关 401") {
		t.Errorf("标题太长、命中处看不见时也写：%v", cmdLabels(a.commandItems("网关 401")))
	}
	// 几个词都要有：分别在标题和正文里也算
	if got := cmdLabels(a.commandItems("登录 401")); got[0] != "部署说明" && got[0] != "登录页改版" || slices.Contains(got, "401 怎么处理") {
		t.Errorf("每个词都要对上：%v", got)
	}
	a.switchPage(pageTasks) // 底下的列表里别再有同名的卡
	a.openCommands()
	a.cmdQuery = "401"
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	one, _ := tt.Find("登录页改版")
	two, _ := tt.Find("401 怎么处理")
	if one.H != cmdRowH+cmdSubH || two.H != cmdRowH || !tt.HasText("旧节点报 401") {
		t.Errorf("有句子的行要高一些：%v %v %v", one, two, tt.Texts())
	}
	shotLD(t, a, tt, "cmd-snippet")
}

// ⌘⏎ 把选中的卡片直接发出去；底部写着这时候能按什么，没有目标就不写 ⌘⏎。
func TestCommandSendCard(t *testing.T) {
	a, tt := testApp(t, "回滚步骤：先停写", "另一条")
	sys := &recSys{}
	a.sys = sys
	open := func(q string) {
		a.openCommands()
		tt.Frame()
		tt.Type(q)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
	}
	open("回滚")
	if !tt.HasText("定位") || tt.HasText("⌘⏎") || slices.ContainsFunc(tt.Texts(), func(s string) bool { return strings.HasPrefix(s, "发到") }) {
		t.Fatalf("没有目标时不写 ⌘⏎：%v", tt.Texts())
	}
	a.target = macos.FrontApp{PID: 42, Name: "Cursor", BundleID: "com.todesktop.cursor"}
	tt.Frame()
	if !tt.HasText("发到 Cursor") || !tt.HasText("定位") || !tt.HasText("关闭") {
		t.Fatalf("底部应写明按键：%v", tt.Texts())
	}
	shotLD(t, a, tt, "cmd-send")
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	waitFor(t, func() bool { return len(sys.sent()) == 1 })
	if a.cmdOpen || !strings.Contains(sys.sent()[0], "回滚步骤") {
		t.Fatalf("⌘⏎ 应发出去并关掉面板：%v %v", a.cmdOpen, sys.sent())
	}
	open("设置") // 命令：回车执行
	if !tt.HasText("执行") || tt.HasText("定位") {
		t.Fatalf("选中命令时写「执行」：%v", tt.Texts())
	}
	a.cmdOpen = false
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "身份证 11010519491231002X 回滚联系人"})
	a.reload()
	open("回滚联系人") // 敏感内容照走预检，不直接发
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	if len(a.pending) != 1 || a.pending[0].ID != n.ID || len(sys.sent()) != 1 {
		t.Fatalf("应先进预检：%d %v", len(a.pending), sys.sent())
	}
}

// 常用设置在 ⌘K 里直接拨：回车切换、面板不关、不进「最近用过」；⌘⏎ 去设置里那一行。
func TestCommandSwitches(t *testing.T) {
	a, tt := testApp(t, "一张卡")
	a.openCommands()
	tt.Frame()
	tt.Type("音效")
	tt.Frame()
	it := a.commandItems("音效")[0]
	if it.label != "音效" || it.on == nil || !*it.on {
		t.Fatalf("第一条应是音效的开关：%+v", it)
	}
	for _, want := range []bool{true, false} {
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if a.store.Settings().SoundOff != want || !a.cmdOpen || a.cmdQuery != "音效" || a.cmdCursor != 0 {
			t.Fatalf("回车应当场切换、面板不关：关=%v 开着=%v", a.store.Settings().SoundOff, a.cmdOpen)
		}
	}
	if len(a.cmdRecents()) != 0 {
		t.Fatal("拨开关不算用过的命令", a.cmdRecents())
	}
	tt.Advance(time.Second)
	shotLD(t, a, tt, "cmd-switch")
	if !tt.HasText("切换") || !tt.HasText("去设置里看") {
		t.Fatalf("底部应写明按键：%v", tt.Texts())
	}
	mustClick(t, tt, "音效") // 点一下也是切换
	tt.Frame()
	if !a.store.Settings().SoundOff || !a.cmdOpen {
		t.Fatal("点这一行应切换一次")
	}
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	if a.cmdOpen || a.setJump != "通用" || a.setLit == nil || a.setLit.title != "音效" {
		t.Fatalf("⌘⏎ 应去设置里那一行：%q %+v", a.setJump, a.setLit)
	}
	for q, want := range map[string]string{"声音": "音效", "关闭音效": "音效", "失焦": "失焦自动隐藏", "面板置顶": "面板置顶"} {
		if got := cmdLabels(a.commandItems(q)); got[0] != want {
			t.Errorf("搜「%s」第一条是「%s」，应为「%s」", q, got[0], want)
		}
	}
	if got := cmdLabels(a.commandItems("")); slices.Contains(got, "音效") {
		t.Fatal("没输入时不列开关")
	}
}

// 登记的每个开关在设置窗里都有同名的一行，拨它改的就是那一行，别的设置不动。
func TestCommandSwitchesMatchSettings(t *testing.T) {
	a, _ := testApp(t, "一张卡")
	a.patchSettings(func(s *store.Settings) { s.ClipboardWatch, s.SubscriptionsEnabled = true, true })
	rows := map[string]string{} // 标题 → 所在页签
	settingsPagesSeen = func(pages []setPage) {
		for _, p := range pages {
			for i, group := range p.sections {
				tab := p.label
				if i < len(p.subs) {
					tab = p.subs[i]
				}
				for _, sec := range group {
					for _, r := range sec.rows {
						if !r.hidden {
							rows[tab+"/"+r.title] = tab
						}
					}
				}
			}
		}
	}
	t.Cleanup(func() { settingsPagesSeen = nil })
	a.openSettingsState()
	st := ui.NewTester(a.settingsView, 1040, 760)
	st.Frame()
	seen := map[string]bool{}
	for _, sw := range cmdSwitches {
		if rows[sw.tab+"/"+sw.label()] == "" {
			t.Errorf("设置里「%s」页没有「%s」这一行", sw.tab, sw.title)
		}
		if seen[sw.title] {
			t.Errorf("「%s」登记了两次", sw.title)
		}
		seen[sw.title] = true
		before := a.store.Settings()
		was := sw.on(before)
		a.cmdFlip(sw)
		if now := a.store.Settings(); sw.on(now) == was {
			t.Errorf("「%s」没有切换", sw.title)
		}
		a.cmdFlip(sw)
		if after := a.store.Settings(); !reflect.DeepEqual(before, after) {
			t.Errorf("「%s」拨两次应和原来一样", sw.title)
		}
	}
	if len(cmdSwitches) < 10 {
		t.Fatal("应登记十来个", len(cmdSwitches))
	}
}
