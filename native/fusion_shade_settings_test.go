package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 设置 › 融合 › 私密窗口：总开关、四种会蒙上的情形、名单、全部蒙上的快捷键。关掉总开关后名单留着（秒切工作台还用它），快捷键不占。
func TestShadeSettings(t *testing.T) {
	agentTestHome(t)
	a, _, _, _ := bossTestApp(t)
	a.bark.loaded = true
	names := appDisplayName
	appDisplayName = func(b string) string { return map[string]string{bossChat: "Chat", bossClaude: "Claude"}[b] }
	t.Cleanup(func() { appDisplayName = names })
	a.patchSettings(func(s *store.Settings) { s.PrivateApps = []string{bossChat, bossClaude} })
	a.openSettingsState()
	dir := os.Getenv("TOSKR_SHOT_DIR")
	page := func(jump, name string) *ui.Tester {
		var set *ui.Tester
		for _, dark := range []bool{false, true} {
			a.setJump = jump
			set = ui.NewTester(a.settingsView, 1040, 1500)
			settled(set, dark)
			if dir != "" {
				save(t, filepath.Join(dir, name+map[bool]string{false: "-light", true: "-dark"}[dark]+".png"), set.Image())
			}
		}
		return set
	}
	need := func(set *ui.Tester, has bool, want ...string) {
		t.Helper()
		for _, w := range want {
			if _, ok := set.Find(w); ok != has {
				t.Fatalf("%q 在不在页面上应是 %v：%v", w, has, set.Texts())
			}
		}
	}
	set := page("融合", "set-shade")
	need(set, true, "私密窗口", "自动蒙上", "鼠标移开", "3 秒后", "离开座位", "共享屏幕", "接上新屏幕", "私密应用", "Chat", "Claude", "⌃⌥M")
	mustClick(t, set, "移除 Chat")
	if got := a.store.Settings().PrivateApps; !slices.Equal(got, []string{bossClaude}) {
		t.Fatalf("移除后名单：%v", got)
	}
	need(page("快捷键", "set-shade-keys"), true, "全部蒙上 / 放开", "融合：全部蒙上 / 放开快捷键：⌃⌥M，点击录制")

	a.setShadeEnabled(false)
	if st := a.store.Settings(); !st.ShadeOff || !hotkeySlots[hotkeyShade].off(st) || len(shadeApps(st)) != 0 {
		t.Fatal("关掉后不该再蒙，也不占快捷键")
	}
	set = page("融合", "set-shade-off")
	need(set, false, "鼠标移开", "全部蒙上")
	need(set, true, "自动蒙上", "Claude")
	need(page("快捷键", "set-shade-keys-off"), false, "全部蒙上 / 放开")

	a.setShadeEnabled(true)
	setLanguage("en", nil)
	defer setLanguage("zh", nil)
	need(page("融合", "set-shade-en"), true, "Private windows", "Cover automatically", "Pointer leaves", "Private apps", "Cover all")
	if s := hotkeySlots[hotkeyShade]; tr(s.label) == s.label {
		t.Fatal("快捷键的名字没有英文")
	}
}

// 左栏图标右键「设为私密窗口」：加进名单、下一拍就蒙上；右键变成「取消私密窗口」，点了移出、揭开；都有提示、能撤销。设置窗开着时不会把旧名单写回来。笔记没有这一项。
func TestShadeMark(t *testing.T) {
	d := shadeTestApp(t)
	d.patchSettings(func(s *store.Settings) { s.PrivateApps = nil })
	d.openSettingsState()
	f := d.fuse2(7, shadeChatID)
	d.want(true, shadeChatID, "还没设为私密")
	mark := func(label, item string) {
		t.Helper()
		tt := ui.NewTester(d.fuseFrameView, 900, 560)
		settled(tt, false)
		if err := tt.RightClick(label); err != nil {
			t.Fatal(err, tt.Texts())
		}
		if err := tt.ChooseMenuItem(item); err != nil {
			t.Fatal(err, tt.Menu())
		}
		d.run(edgeTick)
	}
	mark("Chat · 空闲", "设为私密窗口")
	if got := d.store.Settings().PrivateApps; !slices.Equal(got, []string{bossChat}) || !strings.Contains(d.hudText, "秒切工作台") {
		t.Fatalf("应加进名单并说明秒切时一起隐藏：%v %q", got, d.hudText)
	}
	d.want(false, shadeChatID, "设为私密")
	d.saveSettings()
	if got := d.store.Settings().PrivateApps; !slices.Equal(got, []string{bossChat}) {
		t.Fatalf("设置窗把旧名单写回来了：%v", got)
	}
	mark("私密窗口 · 空闲", "取消私密窗口")
	d.want(true, shadeChatID, "取消私密")
	if len(d.store.Settings().PrivateApps) != 0 || !strings.Contains(d.hudText, "已取消私密") {
		t.Fatalf("应移出名单并说一声：%q", d.hudText)
	}
	d.hudUndo()
	d.run(edgeTick)
	d.want(false, shadeChatID, "撤销取消")
	if got := d.store.Settings().PrivateApps; !slices.Equal(got, []string{bossChat}) {
		t.Fatalf("撤销应放回名单：%v", got)
	}
	if f != d.app.fuse {
		t.Fatal("融合不该受影响")
	}
}

// 按住 ⌥ 点左栏图标：一步设为私密，再点一次取消，都不切过去；⌘K 里对前面的应用也有同一项。关了总开关：⌥ 点就是普通的点，⌘K 不出。
func TestShadeQuick(t *testing.T) {
	d := shadeTestApp(t)
	d.patchSettings(func(s *store.Settings) { s.PrivateApps = nil })
	f := d.fuse2(shadeChatID, 7)
	click := func(label string) {
		t.Helper()
		tt := ui.NewTester(d.fuseFrameView, 900, 560)
		settled(tt, false)
		if err := tt.ClickWith(ui.Alt, label); err != nil {
			t.Fatal(err, tt.Texts())
		}
		tt.Frame()
		d.run(edgeTick)
	}
	is := func(when string, apps ...string) {
		t.Helper()
		if got := d.store.Settings().PrivateApps; !slices.Equal(got, apps) || f.cur.ID != 7 {
			t.Fatalf("%s：名单 %v 当前 %d", when, got, f.cur.ID)
		}
	}
	click("Chat · 空闲")
	is("⌥ 点", bossChat)
	click("私密窗口 · 空闲")
	is("再 ⌥ 点")

	command := func() *cmdItem {
		for _, c := range d.sharedActions() {
			if c.id == "shade-app" {
				return &c
			}
		}
		return nil
	}
	d.target = macos.FrontApp{PID: 44, BundleID: bossChat, Name: "Chat"}
	if c := command(); c == nil || c.label != "设为私密窗口 Chat" {
		t.Fatalf("⌘K：%+v", c)
	}
	command().run()
	is("⌘K 设", bossChat)
	if c := command(); c.label != "取消私密窗口 Chat" {
		t.Fatalf("⌘K：%q", c.label)
	}
	command().run()
	is("⌘K 取消")

	d.setShadeEnabled(false)
	if command() != nil {
		t.Fatal("关了总开关不该再出")
	}
	click("Chat · 空闲")
	if f.cur.ID != shadeChatID || len(d.store.Settings().PrivateApps) != 0 {
		t.Fatal("关了总开关，⌥ 点就是切过去")
	}
}

// 融合选项菜单和 ⌘K 都能全部蒙上 / 放开；关了总开关就不出。
func TestShadeAllEntries(t *testing.T) {
	d := shadeTestApp(t)
	d.fuse2(shadeChatID, 7)
	pick := func(label string) {
		t.Helper()
		tt := ui.NewTester(d.fuseFrameView, 900, 560)
		settled(tt, false)
		mustClick(t, tt, railMenuLabel)
		if err := tt.ChooseMenuItem(label); err != nil {
			t.Fatal(err, tt.Menu())
		}
		d.run(edgeTick)
	}
	has := func(label string) bool {
		return slices.ContainsFunc(d.sharedActions(), func(c cmdItem) bool { return c.label == label })
	}
	if !has("全部蒙上") {
		t.Fatal("⌘K 里应有")
	}
	pick("全部蒙上")
	d.want(false, 7, "不私密的也蒙上")
	if !has("放开全部窗口") {
		t.Fatal("⌘K 里的名字应跟着换")
	}
	pick("放开全部窗口")
	d.run(time.Second)
	d.want(true, 7, "放开")
	d.setShadeEnabled(false)
	if has("全部蒙上") || d.shadeAllLabel() != "" {
		t.Fatal("关了总开关不该再出")
	}
}
