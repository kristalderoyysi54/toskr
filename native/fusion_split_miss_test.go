package main

import (
	"slices"
	"strings"
	"testing"
)

// 应用没在时限内答复、请求迟到才照办（Chromium 系排完版才答复）：并排失败后它不能停在半宽，外框也不能跟着围成半宽
// （实机 2026-12-16：Alma 迟到缩成半宽，外框 1393 → 746，下一次就真放不下，弹「两个窗口放不下，请拉宽融合外框」）。
// 没答复一次会等一下再请（TestFuseUnstashBusyCur），这里是再请也没答复。
func TestFuseSplitLateAnswer(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	frame, stage := f.frame, f.stage
	h.wins[l.ID].lag = 2
	a.fuseStartSplit(f, l, r)
	h.flush(l.ID) // 迟到的答复到了
	fuseTicks(a, fuseStillTicks+4)
	if f.split != nil || h.wins[l.ID].win.Frame != stage || f.frame != frame {
		t.Fatalf("迟到的答复不能把窗口留在半宽、外框跟着缩：窗口 %+v，外框 %+v → %+v", h.wins[l.ID].win.Frame, frame, f.frame)
	}
	if strings.Contains(a.hudText, "拉宽") {
		t.Fatalf("应用没答复不是放不下：%q", a.hudText)
	}
}

// 「请拉宽」只在各扇的最小宽度加起来超出舞台时说；应用没按给的高度摆（拉宽也没用）说别的。
func TestFuseSplitMissHint(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	l, r := f.slots[0], f.slots[1]
	h.wins[r.ID].maxH = f.stage.H - 100
	a.fuseStartSplit(f, l, r)
	if f.split != nil || a.hudText != "有窗口调不成横排的大小" {
		t.Fatalf("高度对不上不该叫用户拉宽：split=%v %q", f.split != nil, a.hudText)
	}
	fuseTicks(a, fuseStillTicks+4)
	h.wins[r.ID].maxH = 0
	h.wins[l.ID].minW, h.wins[r.ID].minW = f.stage.W*.6, f.stage.W*.6
	a.fuseStartSplit(f, l, r)
	if f.split != nil || a.hudText != "这块屏幕放不下这两个窗口" {
		t.Fatalf("两扇的最小宽度超出屏幕可用区域：split=%v %q", f.split != nil, a.hudText)
	}
}

// 两扇的最小宽度加起来超出舞台、屏幕还有余量：外框向右拉宽到放得下再摆，不提示（用户 2026-12-16：原来提示「请拉宽融合外框」）；
// 碰到可用区域右缘就往左挪；没摆到的那扇要摆过才知道最小宽度，再拉宽一次；可用区域本身放不下才提示，外框不动。
func TestFuseSplitWiden(t *testing.T) {
	for _, c := range []struct {
		name       string
		x          int     // 拉宽前外框左缘（宽 900，舞台 796）
		minL, minR float64 // 两扇的最小宽度
		wantX      int     // 拉宽后外框左缘、宽；宽 0 = 放不下、外框不动
		wantW      int
	}{
		{"向右拉宽", 100, 500, 450, 100, 900 + (500 + 450 + 6 - 796) + fuseSplitSlack},
		{"碰到右缘往左挪", 600, 500, 450, fuseTestWork.X + fuseTestWork.Width - 1068, 1068},
		{"右边那扇摆过才知道", 100, 792, 450, 100, 1360}, // 左边占满舞台，右边没摆到、先按 360 估，摆过才知道要 450
		{"屏幕放不下", 100, 700, 750, 100, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			a, h := splitTestApp(t)
			f := a.fuse
			l, r := f.slots[0], f.slots[1]
			want := f.frame
			want.X, want.Width = c.x, 900
			f.resize = &fuseResize{edge: "e", start: f.frame, want: want, up: true}
			a.fuseResizeApply(f, f.resize)
			fuseTicks(a, fuseStillTicks+4)
			if f.frame != want || f.stage.W != 796 {
				t.Fatalf("准备：外框应先拖窄到 %+v，实际 %+v 舞台 %.0f", want, f.frame, f.stage.W)
			}
			a.hudText = ""
			h.wins[l.ID].minW, h.wins[r.ID].minW = c.minL, c.minR
			a.fuseStartSplit(f, l, r)
			fuseTicks(a, fuseStillTicks+4)
			if c.wantW == 0 {
				if f.split != nil || f.frame != want || a.hudText != "这块屏幕放不下这两个窗口" || h.wins[l.ID].win.Frame != f.stage {
					t.Fatalf("屏幕放不下：外框不动、提示屏幕放不下：split=%v 外框 %+v %q", f.split != nil, f.frame, a.hudText)
				}
				return
			}
			if f.split == nil || f.frame.X != c.wantX || f.frame.Width != c.wantW || f.frame.Y != want.Y || f.frame.Height != want.Height {
				t.Fatalf("应拉宽到 x=%d 宽 %d 再并排：split=%v 外框 %+v %q", c.wantX, c.wantW, f.split != nil, f.frame, a.hudText)
			}
			if a.hudText != "" {
				t.Fatalf("拉宽成了不提示：%q", a.hudText)
			}
			fr := f.split.frames
			if fr[0].X != f.stage.X || fr[0].W < c.minL || fr[1].W < c.minR || fr[1].X+fr[1].W > f.stage.X+f.stage.W+1 ||
				h.wins[l.ID].win.Frame != fr[0] || h.wins[r.ID].win.Frame != fr[1] {
				t.Fatalf("两扇应摆进拉宽后的舞台 %+v：%+v", f.stage, fr)
			}
		})
	}
}

// 笔记停进窄外框（实机 2026-12-16 的触发场景）：当前窗口和笔记窗（最窄 fuseOwnMinW）放不下，外框拉宽后停进来，不弹回独立窗口。
func TestFuseOwnDockWiden(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	want := f.frame
	want.Width = 800
	f.resize = &fuseResize{edge: "e", start: f.frame, want: want, up: true}
	a.fuseResizeApply(f, f.resize)
	fuseTicks(a, fuseStillTicks+4)
	cur := f.cur
	h.wins[cur.ID].minW = 450
	if f.frame != want || f.stage.W >= 450+fuseOwnMinW+fuseSplitGap {
		t.Fatalf("准备：舞台应窄到放不下两扇，外框 %+v 舞台 %.0f", f.frame, f.stage.W)
	}
	a.hudText = ""
	p := &detailPane{st: &detailState{}}
	ok, why := false, "-"
	if !a.fuseDockOwn(ownTestWin(a, h, 60), 60, "笔记", p, ownTestOrigin, func(o bool, w string) { ok, why = o, w }) {
		t.Fatal("融合空闲时应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	note := a.fuseOwnSlot(p)
	if !ok || note == nil || f.split == nil || !slices.Equal(f.split.slots, []*fuseSlot{cur, note}) {
		t.Fatalf("外框拉宽后笔记应停进并排：ok=%v why=%q split=%v", ok, why, f.split)
	}
	if f.frame.X != want.X || f.frame.Width != 800+(450+fuseOwnMinW+fuseSplitGap-696)+fuseSplitSlack || a.hudText != "" {
		t.Fatalf("外框应向右拉宽、不提示：%+v %q", f.frame, a.hudText)
	}
	if fr := f.split.frames; fr[0].W < 450 || fr[1].W < fuseOwnMinW || fr[1].X+fr[1].W > f.stage.X+f.stage.W+1 {
		t.Fatalf("两扇应摆进拉宽后的舞台 %+v：%+v", f.stage, fr)
	}
	// 重摆同一组（系统挪了外框、等分、换位）不是新加一扇：放不下也不拉宽，外框不自己变宽
	frame := f.frame
	h.wins[cur.ID].minW = 600
	a.fusePlaceSplitAs(f, f.split.clone(), f.cur, true, nil)
	if f.frame != frame {
		t.Fatalf("重排不该拉宽外框：%+v → %+v", frame, f.frame)
	}
}
