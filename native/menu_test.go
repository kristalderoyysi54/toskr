package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 卡片右键菜单自定义（同 Tauri 方案 A）：一级是发送区 + 常用区，「整理」「转换与导出」是二级；
// 设置里关掉的项不出现，区内排序生效；整个区都关了就不出该二级菜单；删除始终在。
func TestCardMenuConfig(t *testing.T) {
	a, tt := testApp(t, "一条笔记")
	open := func() []string {
		tt.Frame()
		_ = tt.RightClick("一条笔记")
		return tt.Menu()
	}
	m := open()
	want := []string{"发送到对话", "检查后发送…", "用模板发送", "-", "预览", "复制原文（不脱敏）", "编辑", "标记完成", "设为常用 · 发送后保留", "-", "整理", "转换与导出"}
	if !slices.Equal(m[:len(want)], want) || !slices.Equal(m[len(m)-3:], []string{"删除", "-", "自定义此菜单…"}) {
		t.Fatalf("默认骨架 %s", strings.Join(m, "|"))
	}
	if err := tt.ChooseMenuItem("整理", "重命名…"); err != nil || a.titleEditID == "" {
		t.Fatalf("整理二级菜单里应有重命名 %v", err)
	}
	a.titleEditID = ""

	st := a.store.Settings()
	st.ContextMenu = store.MoveMenuItem(nil, "send-template", -1)
	for i, x := range st.ContextMenu {
		switch x.ID {
		case "send-preflight", "rename", "blur", "tags", "move":
			st.ContextMenu[i].On = false
		}
	}
	_ = a.store.SetSettings(st)
	m = open()
	if !slices.Equal(m[:3], []string{"发送到对话", "用模板发送", "-"}) {
		t.Fatalf("关掉检查后发送、模板上移 %s", strings.Join(m, "|"))
	}
	if slices.Contains(m, "整理") || !slices.Contains(m, "转换与导出") || m[len(m)-3] != "删除" {
		t.Fatalf("整理区全关就不出二级菜单 %s", strings.Join(m, "|"))
	}
}

// 设置「卡片右键菜单」：开关写回、区内下移写回，分区标题齐全。
func TestCardMenuSettings(t *testing.T) {
	a, _ := testApp(t)
	a.openSettingsState()
	a.setJump = "右键菜单" // 低频定制在「窗口与外观」的独立子页签
	tt := ui.NewTester(a.settingsView, 1040, 4000)
	tt.Frame()
	for _, s := range []string{"卡片右键菜单", "一级菜单 · 发送", "一级菜单 · 常用", "整理", "转换与导出", "导出笔记包"} {
		if !tt.HasText(s) {
			t.Fatalf("缺 %q", s)
		}
	}
	if err := tt.Click("区内下移"); err != nil { // 第一个：发送区的「发送到对话」
		t.Fatal(err)
	}
	tt.Frame()
	if p := store.PartitionMenu(a.store.Settings().ContextMenu, false)["send"]; !slices.Equal(p, []string{"send-preflight", "send", "send-template"}) {
		t.Fatalf("区内下移应写回 %v", p)
	}
	r, ok := tt.Find("检查后发送")
	if !ok {
		t.Fatal("找不到行")
	}
	tt.ClickAt(r.X-30, r.Y+r.H/2) // 行首开关
	tt.Frame()
	if p := store.PartitionMenu(a.store.Settings().ContextMenu, false)["send"]; slices.Contains(p, "send-preflight") {
		t.Fatalf("关掉后不应出现 %v", p)
	}
}

// 设置里的预览和真菜单对得上：同样的项、同样的顺序；关掉一项，预览里也没有。
func TestMenuPreviewMatchesMenu(t *testing.T) {
	a, tt := testApp(t, "一条笔记")
	cfg := store.DefaultMenu()
	flat := func(clip bool) (main []string) {
		parts := store.PartitionMenu(cfg, clip)
		for _, g := range []string{"send", "main"} {
			for _, id := range parts[g] {
				if l, _, only := menuPreviewLabel(id, clip); l != "" && only == "" {
					main = append(main, l)
				}
			}
			main = append(main, "-")
		}
		return main
	}
	tt.Frame()
	_ = tt.RightClick("一条笔记")
	if m, want := tt.Menu(), flat(false); !slices.Equal(m[:len(want)], want) {
		t.Fatalf("笔记\n菜单 %v\n预览 %v", m, want)
	}
	n, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Text: "一条剪贴"})
	a.page = pageClip
	a.reload()
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	_ = tt.RightClick(n.Text)
	m := slices.DeleteFunc(slices.Clone(tt.Menu()), func(s string) bool { return s == "-" })
	want := slices.DeleteFunc(flat(true), func(s string) bool { return s == "-" })
	if len(m) < len(want) || !slices.Equal(m[:len(want)], want) {
		t.Fatalf("剪贴\n菜单 %v\n预览 %v", m, want)
	}
	for _, r := range store.MenuRegistry {
		if l, _, _ := menuPreviewLabel(r.ID, false); l == "" {
			t.Errorf("预览不认识 %q", r.ID)
		}
	}
}

// 拖动换位、分区恢复默认（可撤销）、预览切换卡片；窄窗时预览在列表下面。
func TestMenuSettingsDragResetPreview(t *testing.T) {
	a, _ := testApp(t)
	tt := settingsAt(t, a, "右键菜单")
	tt.Frame()
	send := func() []string { return store.PartitionMenu(a.store.Settings().ContextMenu, false)["send"] }
	if tt.HasText("恢复默认") {
		t.Fatal("没改过不该有「恢复默认」")
	}
	flowShot(t, tt, "menu-set")
	r, _ := tt.Find("用模板发送") // 列表里的先画
	to, _ := tt.Find("发送到对话")
	tt.Press(r.X+20, r.Y+r.H/2)
	tt.Move(r.X+20, r.Y-10)
	tt.Frame()
	tt.Move(r.X+20, to.Y+to.H/2)
	tt.Frame()
	tt.Frame()
	flowShot(t, tt, "menu-set-drag")
	tt.Release(r.X+20, to.Y+to.H/2)
	tt.Frame()
	if got := send(); !slices.Equal(got, []string{"send-template", "send", "send-preflight"}) {
		t.Fatalf("拖动后 %v", got)
	}
	tt.Frame()
	if err := tt.Click("恢复默认"); err != nil {
		t.Fatal(err)
	}
	if got := send(); got[0] != "send" {
		t.Fatalf("恢复默认 %v", got)
	}
	a.hudUndo()
	if got := send(); got[0] != "send-template" {
		t.Fatalf("撤销后 %v", got)
	}
	tt.Frame()
	if err := tt.Click("剪贴"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("置顶 · 不被清理") || !tt.HasText("粘贴为…") || tt.HasText("导出笔记包…") {
		t.Fatalf("剪贴预览 %v", tt.Texts())
	}
	tt.SetSize(560, 1500)
	tt.Frame()
	list, _ := tt.Find("移动到分组")
	prev, _ := tt.Find("预览")
	if prev.Y < list.Y && prev.X < list.X+200 {
		t.Fatalf("窄窗时预览应在列表下面 %v %v", list, prev)
	}
	flowShot(t, tt, "menu-set-narrow")
}
