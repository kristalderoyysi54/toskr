package main

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

func TestFuseRailAbsence(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	s := f.cur
	fuseAddWin(a, h, 8, 43, "Video", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	w := h.wins[s.ID]
	w.otherSpace = true
	fuseTicks(a, fuseLostTicks-1)
	if s.absence != macos.UnknownAbsence {
		t.Fatal("短暂消失不应误报")
	}
	tt := ui.NewTester(a.fuseFrameView, 620, 480)
	for _, want := range []macos.Absence{macos.OtherSpace, macos.FullScreen, macos.OtherSpace, macos.HiddenWindow} {
		w.fullScreen = want == macos.FullScreen
		w.hidden = want == macos.HiddenWindow // 隐藏 / 最小化也留在融合里，标「已隐藏」（用户 2026-12-15）
		fuseTicks(a, 20)
		tt.Frame()
		if _, ok := tt.Find("Cursor · 空闲 · " + fuseAwayName(want)); !ok || s.absence != want {
			t.Fatalf("脱离原因 %v，预期 %v，%v", s.absence, want, tt.Texts())
		}
	}
	w.otherSpace, w.hidden = false, false
	fuseTicks(a, 2)
	tt.Frame()
	if _, ok := tt.Find("Cursor · 空闲"); !ok || s.absence != macos.UnknownAbsence || s.away || !f.has(s.ID) {
		t.Fatal("窗口返回时应清除标志，仍在融合里")
	}
}

func previewFixture(t *testing.T) (*app, *fakeFuseHost, *time.Time, macos.Win) {
	t.Helper()
	a, _, h, now := fuseTestApp(t)
	h.wins[7].win.App = "Chrome"
	h.wins[7].win.Bundle = "com.google.Chrome"
	h.wins[7].win.Title = "项目进度"
	a.target.Name, a.target.BundleID = "Chrome", "com.google.Chrome"
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	w := macos.Win{ID: 8, PID: 42, App: "Chrome", Bundle: "com.google.Chrome", Title: "设计评审 - Google Chrome", Frame: fuseWinB}
	h.add(w)
	return a, h, now, w
}

func TestFusePreviewSelect(t *testing.T) {
	a, h, now, w := previewFixture(t)
	f := a.fuse
	old := f.cur
	old.group = "开发"
	tt := ui.NewTester(a.fuseFrameView, 620, 480)
	settled(tt, false)
	r, ok := tt.Find("Chrome · 空闲")
	if !ok {
		t.Fatal(tt.Texts())
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	fuseCursor = func() mygo.Point { return mygo.Point{X: f.frame.X + int(x), Y: f.frame.Y + int(y)} }
	tt.Move(x, y)
	tt.Frame()
	*now = now.Add(180 * time.Millisecond)
	a.fuseTick()
	if f.preview == nil || f.preview.ready {
		t.Fatal("悬停短暂经过不能开始截屏")
	}
	*now = now.Add(220 * time.Millisecond)
	a.fuseTick()
	settled(tt, false)
	if !tt.HasText("未开启屏幕录制") || f.cur != old || h.wins[8].win.Frame != w.Frame {
		t.Fatalf("悬停只预览 %v", tt.Texts())
	}
	r, ok = tt.Find("设计评审 · 换入此位置")
	if !ok {
		t.Fatal(tt.Texts())
	}
	x, y = r.X+10, r.Y+r.H/2
	y += 26
	a.fuseTick()
	*now = now.Add(100 * time.Millisecond)
	y -= 26
	tt.Move(x, y)
	a.fuseTick()
	if f.preview == nil {
		t.Fatal("鼠标进入面板不应消失")
	}
	f.tools.runs = map[string]*fuseRunState{"r": {source: old}}
	var before []uint32
	h.beforeSet = func() {
		if before == nil {
			before = fuseListed(t)
		}
	}
	mustClick(t, tt, "设计评审 · 换入此位置")
	if f.preview != nil || f.cur.ID != 8 || len(f.slots) != 1 || f.cur.group != old.group || f.cur.Origin != w.Frame || h.wins[7].win.Frame != old.Origin || h.wins[8].win.Frame != f.stage || h.order[0] != 8 {
		t.Fatalf("换窗没有保持位置 %v 当前 %d", fuseIDs(f), f.cur.ID)
	}
	if len(f.tools.runs) != 0 || !slices.Equal(before, []uint32{7, 8}) || !slices.Equal(fuseListed(t), []uint32{8}) {
		t.Fatal("私密规则或恢复清单异常", before, fuseListed(t))
	}
	a.fuseExit("测试")
	if h.wins[8].win.Frame != w.Frame {
		t.Fatal("新窗口未归位")
	}
}

func TestFusePreviewGuards(t *testing.T) {
	for _, kind := range []string{"关窗", "换进程", "忙碌", "投递", "跨桌面", "旧预览", "已融合"} {
		t.Run(kind, func(t *testing.T) {
			a, h, _, w := previewFixture(t)
			f := a.fuse
			old := f.cur
			p := &fusePreview{slot: old}
			f.preview = p
			row := fusePreviewRow{Win: w}
			switch kind {
			case "关窗":
				delete(h.wins, w.ID)
			case "换进程":
				h.wins[w.ID].win.PID = 99
			case "忙碌":
				h.wins[w.ID].busy = 1
			case "投递":
				a.deliverBusy = true
			case "跨桌面":
				h.wins[w.ID].otherSpace = true
				row.away = macos.OtherSpace
			case "旧预览":
				f.closePreview()
			case "已融合":
				a.fuseEnterTarget()
				a.fuseSwitch(old)
				fuseTicks(a, 4)
				f.preview = p
			}
			a.fuseChoosePreview(f, p, row)
			if kind == "已融合" {
				if f.cur.ID != 8 || !slices.Equal(fuseIDs(f), []uint32{7, 8}) {
					t.Fatal("应该直接切换到已有窗口", fuseIDs(f))
				}
				return
			}
			if f.cur != old || !slices.Equal(fuseListed(t), []uint32{7}) || h.wins[7].win.Frame != f.stage {
				t.Fatal("不应替换原窗口")
			}
		})
	}
}

func TestFusePreviewLeave(t *testing.T) {
	a, h, now, w := previewFixture(t)
	f := a.fuse
	fuseCursor = func() mygo.Point { return mygo.Point{X: f.frame.X + 20, Y: f.frame.Y + 80} }
	for _, single := range []bool{true, false} {
		h.wins[w.ID].hidden = single
		h.wins[w.ID].win.FullScreen = !single
		f.preview = &fusePreview{slot: f.cur, y: 80, since: now.Add(-time.Second)}
		a.fuseTick()
		if f.preview == nil || !f.preview.ready || (len(f.preview.rows) > 1) == single {
			t.Fatal("单窗或隐藏窗口不弹出")
		}
		if !single {
			if f.preview.rows[1].away != macos.FullScreen {
				t.Fatal("全屏工具栏与主窗分离时应以系统状态为准")
			}
			a.fuseNumber(0)
			if f.preview != nil {
				t.Fatal("键盘切换应立即关闭预览")
			}
		}
	}
	var queue []func()
	fuseAsync = func(fn func()) { queue = append(queue, fn) }
	f.preview = &fusePreview{slot: f.cur, y: 80, since: now.Add(-time.Second)}
	a.fusePreviewTick(f)
	fuseCursor = func() mygo.Point { return mygo.Point{} }
	a.fusePreviewTick(f)
	for _, fn := range queue {
		fn()
	}
	if f.preview != nil || f.cur.ID != 7 {
		t.Fatal("过时枚举不应重开")
	}
}

func TestFusePreviewAfterPage(t *testing.T) {
	a, h := splitTestApp(t)
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	after := f.slots[2]
	a.fuseStartSplit(f, f.slots[0], f.slots[1])
	fuseTicks(a, fuseSettleTicks)
	choose := func(w macos.Win) {
		f.preview = &fusePreview{slot: after}
		a.fuseChoosePreview(f, f.preview, fusePreviewRow{Win: w})
		fuseTicks(a, fuseSettleTicks)
		if f.cur.ID != w.ID {
			t.Fatal("预览必须指向选中的窗口", f.cur.ID, w.ID)
		}
	}
	w := h.wins[9].win
	choose(w)
	w.ID, w.Title, w.Frame = 10, "另一窗口", fuseWinB
	h.add(w)
	choose(w)
}

// 换进来的那扇关了（Alma 的图片查看窗口，用户 2026-12-25）：被它顶替的那扇还在，就换回原来那一格，应用不离开融合。
func TestFusePreviewSwapBack(t *testing.T) {
	for _, kind := range []string{"当前窗口", "已换到别的应用", "原位在拔掉的屏上", "正在放回原位", "原窗口也关了", "原窗口在别的桌面", "原窗口换了进程"} {
		t.Run(kind, func(t *testing.T) {
			a, h, _, w := previewFixture(t)
			f := a.fuse
			old := f.cur
			old.group = "开发"
			fuseAddWin(a, h, 9, 43, "Cursor", fuseWinC)
			a.fuseEnterTarget()
			fuseTicks(a, fuseSettleTicks)
			h.screenLost = kind == "原位在拔掉的屏上"
			f.preview = &fusePreview{slot: old}
			a.fuseChoosePreview(f, f.preview, fusePreviewRow{Win: w})
			fuseTicks(a, fuseSettleTicks)
			if !slices.Equal(fuseIDs(f), []uint32{8, 9}) || f.cur.ID != 8 {
				t.Fatal("没有换进来", fuseIDs(f), f.cur.ID)
			}
			origin := old.Origin
			stay := true
			switch kind {
			case "已换到别的应用":
				a.fuseSwitch(f.slots[1])
				fuseTicks(a, fuseSettleTicks)
			case "正在放回原位":
				a.fuseGiving = true
			case "原窗口也关了":
				delete(h.wins, 7)
				stay = false
			case "原窗口在别的桌面":
				h.wins[7].otherSpace = true
				stay = false
			case "原窗口换了进程":
				h.wins[7].win.PID = 99
				stay = false
			}
			f.agents.sess = map[string]*fuseSess{"claude:x": {window: 8, bound: true}} // 占位期间归到图片窗口名下的任务
			raised := len(h.calls)
			delete(h.wins, 8)
			fuseTicks(a, fuseLostTicks+2)
			if kind == "正在放回原位" {
				if !slices.Equal(fuseIDs(f), []uint32{8, 9}) {
					t.Fatal("放回途中不能抢着挪，也不该先移除", fuseIDs(f))
				}
				a.fuseGiving = false
				fuseTicks(a, 2)
			}
			if !stay {
				if !slices.Equal(fuseIDs(f), []uint32{9}) || len(f.missing) != 1 {
					t.Fatal("原窗口用不了时照常移除", fuseIDs(f))
				}
				return
			}
			if !slices.Equal(fuseIDs(f), []uint32{7, 9}) || len(f.missing) != 0 || len(a.fusePending) != 0 || len(a.fuseOwed) != 0 {
				t.Fatalf("应该换回原来那扇 %v 缺 %d 等 %d 欠 %d", fuseIDs(f), len(f.missing), len(a.fusePending), len(a.fuseOwed))
			}
			s := f.slots[0]
			if s.group != "开发" || s.Origin != origin || h.wins[7].win.Frame != f.stage || !slices.Equal(fuseListed(t), []uint32{7, 9}) {
				t.Fatalf("分组、原位、位置或恢复清单不对 %+v %v", s.fuseDock, fuseListed(t))
			}
			if x := f.agents.sess["claude:x"]; x != nil && x.window == 8 {
				t.Fatal("任务会话还绑在关掉的窗口上")
			}
			if slices.Contains(h.calls[raised:], "raise") {
				t.Fatal("窗口自己关掉时不能抢前台")
			}
			if kind == "已换到别的应用" && f.cur.ID != 9 {
				t.Fatal("用户正用着别的应用，不该切走", f.cur.ID)
			}
		})
	}
}
