package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// 横幅只留一个主按钮：其余是文字链接，会丢改动的那个不是主按钮。
func TestBannerShots(t *testing.T) {
	base := curScheme
	defer func() { curScheme = base }()
	for _, theme := range []string{"", "platinum"} {
		curScheme = base
		a, tt := testApp(t, "甲", "乙")
		if theme != "" {
			a.setStyleTheme(theme)
		}
		tt.SetSize(380, 420)
		a.permAX = false
		settled(tt, false)
		if !tt.HasText("打开辅助功能设置") {
			t.Fatal(tt.Texts())
		}
		shotLD(t, a, tt, "banner-ax"+theme)
		a.permAX, a.permNoAuth = true, 2
		settled(tt, false)
		main, ok1 := tt.Find("重置授权")
		open, ok2 := tt.Find("打开设置")
		again, ok3 := tt.Find("重启")
		if !ok1 || !ok2 || !ok3 || main.X > 60 || open.X < 200 || again.X < open.X {
			t.Fatalf("主按钮在左、链接在右 %+v %+v %+v", main, open, again)
		}
		shotLD(t, a, tt, "banner-stuck"+theme)
		a.permNoAuth, a.permAX = 0, true
		a.adoptErr = "旧版的数据文件读不出来（详情见 设置 → 诊断）"
		settled(tt, false)
		shotLD(t, a, tt, "banner-adopt"+theme)
	}
}

// 能撤销的气泡不用移上去就看得见「撤销」；✕ 移上去才出现，到期气泡的一直在。
func TestHUDUndoAlwaysShown(t *testing.T) {
	a, _ := testApp(t)
	hud := ui.NewTester(a.hudView, hudW, hudH+28)
	corner := func(find string) string { // 那一块画了没有：和气泡底色不同的像素数
		hud.Advance(1e9)
		hud.Frame()
		r, ok := hud.Find(find)
		if !ok {
			return "没有"
		}
		img := hud.Image()
		scale := float32(img.Bounds().Dx()) / hudW
		at := func(x, y float32) uint32 { r, _, _, _ := img.At(int(x*scale), int(y*scale)).RGBA(); return r >> 8 }
		bg, n := at(r.X-3, r.Y+r.H/2), 0
		for x := r.X; x < r.X+r.W; x += 0.5 {
			for y := r.Y; y < r.Y+r.H; y += 0.5 {
				if d := int(at(x, y)) - int(bg); d > 12 || d < -12 {
					n++
				}
			}
		}
		if n > 20 {
			return "看得见"
		}
		return "空白"
	}
	a.showHUDUndo("ok", "已删除 3 条", func() {})
	if u, x := corner("撤销"), corner("关闭"); u != "看得见" || x != "空白" {
		t.Fatalf("平时：撤销 %s，关闭 %s", u, x)
	}
	shotHUD(t, a, "hud-undo")
	a.hudHover = true
	if u, x := corner("撤销"), corner("关闭"); u != "看得见" || x != "看得见" {
		t.Fatalf("移上去：撤销 %s，关闭 %s", u, x)
	}
	shotHUD(t, a, "hud-undo-hover")
	a.hudHover = false
	a.showDueHUD("交周报", []string{"x"})
	if x := corner("关闭"); x != "看得见" {
		t.Fatalf("到期气泡不会自己收起，关闭钮要一直在：%s", x)
	}
}

// 系统打开「增强对比度」：次要文字和边线都更重，五种配色都跟；Platinum 不动。
func TestHighContrast(t *testing.T) {
	base := curScheme
	defer func() { curScheme = base }()
	names := []string{""}
	for n := range schemes {
		if !strings.HasSuffix(n, "-dark") && !isTheme(n) {
			names = append(names, n)
		}
	}
	for _, name := range append(names, "platinum") {
		curScheme = name
		var k tokens
		var s settingsTokens
		probe := ui.NewTester(func(c *ui.Context) { k, s = tok(c), stok(c) }, 100, 100)
		for _, dark := range []bool{false, true} {
			probe.SetDark(dark)
			probe.SetPreferences(ui.Preferences{})
			probe.Frame()
			k0, s0 := k, s
			probe.SetPreferences(ui.Preferences{HighContrast: true})
			probe.Frame()
			away := func(c ui.Color) int { d := int(c.R) - int(k.fg.R); return max(d, -d) }
			if name == "platinum" {
				if k.muted != k0.muted || k.inputBorder != k0.inputBorder || s.rowBorder != s0.rowBorder {
					t.Error("Platinum 不该变")
				}
				continue
			}
			if away(k.muted) >= away(k0.muted) || k.inputBorder.A <= k0.inputBorder.A || k.bandLine.A <= k0.bandLine.A || k.floatBorder.A <= k0.floatBorder.A || s.rowBorder.A <= s0.rowBorder.A {
				t.Errorf("「%s」深色=%v 没有变重", name, dark)
			}
		}
		if name == "platinum" || shotPath("") == "" {
			continue
		}
		a, tt := testApp(t, "周报草稿", "另一条")
		tt.SetSize(380, 420)
		tt.SetPreferences(ui.Preferences{HighContrast: true})
		a.chosen.Add(a.notes[0].ID)
		a.searchOpen = true
		curScheme = name
		shotLD(t, a, tt, "contrast-"+name)
	}
}

// 批量条图标、页签有角色和名字：读屏和按名字点都找得到。
func TestPanelButtonsNamed(t *testing.T) {
	a, tt := testApp(t, "甲", "乙")
	a.chosen.Add(a.notes[0].ID)
	a.chosen.Add(a.notes[1].ID)
	settled(tt, false)
	for _, n := range []string{"合并笔记", "删除", "清除选择", "笔记", "任务"} {
		if _, ok := tt.Find(n); !ok {
			t.Errorf("找不到「%s」", n)
		}
	}
	mustClick(t, tt, "合并笔记")
	if len(a.store.Notes()) != 1 && a.chosen.Len() != 0 {
		t.Error("按名字点合并没生效")
	}
}
