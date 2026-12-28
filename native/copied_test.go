package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// failSys：剪贴板写不进去。
type failSys struct{ recSys }

func (*failSys) Write([]macos.Item, bool) int { return -1 }

// hoverRow：指针停到这行字上，等悬停按钮出来。
func hoverRow(t *testing.T, tt *ui.Tester, s string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Fatalf("找不到 %q：%v", s, tt.Texts())
	}
	tt.Move(r.X+10, r.Y+r.H/2)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	return r
}

// 点按钮复制：按钮自己变勾、不弹气泡，隐身模式下也一样；只有点的那张卡变，两秒后变回来。
func TestCopyButtonTurnsToCheck(t *testing.T) {
	const tip = "复制原文（不脱敏）"
	a, tt := testApp(t, "要复制的一条", "旁边的另一条")
	sys := &recSys{}
	a.sys = sys
	a.patchSettings(func(s *store.Settings) { s.Stealth = true })
	tt.Frame()
	hoverRow(t, tt, "要复制的一条")
	a.hudText = ""
	mustClick(t, tt, tip)
	tt.Frame()
	if w := sys.sent(); len(w) != 1 || w[0] != "要复制的一条" {
		t.Fatalf("写进剪贴板的是这一条：%q", w)
	}
	if !tt.HasText("已复制") || tt.HasText(tip) || a.hudText != "" {
		t.Fatalf("按钮应变勾、不弹气泡：%v 气泡 %q", tt.Texts(), a.hudText)
	}
	if shotPath("") != "" {
		tt.Advance(170 * time.Millisecond) // 扫到一半
		tt.Frame()
		save(t, shotPath("copied-card-mid.png"), tt.Image())
		tt.Advance(250 * time.Millisecond)
		tt.Frame()
		save(t, shotPath("copied-card.png"), tt.Image())
	}
	hoverRow(t, tt, "旁边的另一条")
	if tt.HasText("已复制") || !tt.HasText(tip) {
		t.Fatalf("别的卡片的复制按钮不跟着变：%v", tt.Texts())
	}
	hoverRow(t, tt, "要复制的一条")
	tt.Advance(copiedFor)
	tt.Frame()
	if tt.HasText("已复制") || !tt.HasText(tip) {
		t.Fatalf("两秒后变回来：%v", tt.Texts())
	}
}

// 菜单和快捷键复制没有留在屏上的按钮，照旧弹气泡；写不进剪贴板时提示失败，按钮不变勾。
func TestCopyWithoutButtonStillSays(t *testing.T) {
	a, tt := testApp(t, "要复制的一条")
	a.sys = &recSys{}
	n := a.store.Notes()[0]
	a.hudText = ""
	a.copyNote(n)
	if a.hudText != "已复制" {
		t.Fatalf("菜单复制照旧弹气泡：%q", a.hudText)
	}
	hoverRow(t, tt, "要复制的一条")
	if tt.HasText("已复制") {
		t.Fatal("不是点按钮复制的，按钮不变")
	}

	a.sys = &failSys{}
	a.daily = &daily{}
	c := buildCtx
	copyBy(c, "daily", a.copyDaily)
	if a.hudKind != "warn" || lastCopy.key == "daily" || lastCopy.doing {
		t.Fatalf("失败要提示、按钮不变勾：%s %q %+v", a.hudKind, a.hudText, lastCopy)
	}
	a.hudText = ""
	copyBy(c, "", a.copyDaily)
	a.saidCopied("已复制")
	if a.hudText != "已复制" || justCopied(c, "") {
		t.Fatalf("不是复制按钮的不受影响：%q", a.hudText)
	}
}

// 详情窗坞上的「复制」：字换成勾、宽度不变，旁边的按钮不挪。
func TestCopyDockKeepsWidth(t *testing.T) {
	a, _ := testApp(t, "# 小结\n\n第一段说明文字。\n\n- 第一点\n- 第二点")
	a.sys = &recSys{}
	dt := detailTester(t, a, a.store.Notes()[0])
	settled(dt, false)
	next, ok := dt.Find("编辑")
	if !ok {
		t.Fatal(dt.Texts())
	}
	a.hudText = ""
	mustClick(t, dt, "复制")
	dt.Frame()
	if !dt.HasText("已复制") || a.hudText != "" {
		t.Fatalf("按钮应变勾、不弹气泡：%v 气泡 %q", dt.Texts(), a.hudText)
	}
	if now, _ := dt.Find("编辑"); now != next {
		t.Fatalf("旁边的按钮不该挪：%v → %v", next, now)
	}
	if shotPath("") != "" {
		dt.Advance(170 * time.Millisecond)
		dt.Frame()
		save(t, shotPath("copied-dock-mid.png"), dt.Image())
		dt.Advance(250 * time.Millisecond)
		dt.Frame()
		save(t, shotPath("copied-dock.png"), dt.Image())
		dt.SetDark(true)
		dt.Frame()
		save(t, shotPath("copied-dock-dark.png"), dt.Image())
	}
}
