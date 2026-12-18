package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

func TestFuseDropCenter(t *testing.T) {
	for _, tc := range []string{"停稳", "展开", "掠过", "移开", "移出取消", "移回", "Esc", "晃动", "缩放", "无窗口移动", "后台移动", "遮挡", "切换桌面", "满额", "截图", "投递", "多选窗口", "异步退出"} {
		t.Run(tc, func(t *testing.T) {
			a, _, h, now := fuseTestApp(t)
			a.fuseEnterTarget()
			f := a.fuse
			if tc == "展开" {
				a.fuseSetOpen(true)
			}
			if tc == "满额" {
				for i := 1; i < fuseMaxSlots; i++ {
					fuseAddWin(a, h, uint32(30+i), int32(80+i), "App", fuseWinC)
					a.fuseEnterTarget()
				}
			}
			if tc == "遮挡" {
				h.add(macos.Win{ID: 15, PID: 47, Frame: f.stage})
			}
			fuseAddWin(a, h, 8, 43, "Alma", fuseWinB)
			start := mygo.Point{X: int(fuseWinB.X) + 90, Y: int(fuseWinB.Y) + 15}
			pos, down := start, true
			fuseMouseDown = func() bool { return down }
			fuseCursor = func() mygo.Point { return pos }
			move := func(x, y int) {
				pos = mygo.Point{X: x, Y: y}
				if tc != "无窗口移动" {
					h.Move(8, float64(x-90), float64(y-15))
				}
			}
			a.fuseDragTick()
			z := fuseCenterBox(f, a.fusePanelHit())
			move(z.X-30, z.Y+10)
			a.fuseDragTick()
			if tc == "停稳" && (!a.fdrag.near || a.fdrag.over()) {
				t.Fatal("靠近应显示中央提示，不点亮")
			}
			move(z.X+z.Width/2, z.Y+z.Height/2)
			if tc == "后台移动" {
				h.wins[8].win.Frame.X -= 60
			}
			a.fuseDragTick()
			*now = now.Add(fuseCenterDwell - time.Millisecond)
			if tc == "晃动" {
				move(pos.X+18, pos.Y)
			}
			a.fuseDragTick()
			if a.fdrag.ready {
				t.Fatal("未满 250ms")
			}
			*now = now.Add(time.Millisecond)
			if tc != "掠过" {
				move(pos.X+2, pos.Y-3)
				a.fuseDragTick()
			}
			var resume func()
			switch tc {
			case "停稳", "展开":
				if !a.fdrag.ready || a.fdrag.side != fuseDropCenter {
					t.Fatalf("微动后应可松开 %+v", a.fdrag)
				}
			case "移开":
				move(z.X-22, pos.Y)
			case "移出取消", "移回":
				move(z.X-22, pos.Y)
				a.fuseDragTick()
				tt := ui.NewTester(a.fuseGuideView, z.Width, z.Height)
				tt.Frame()
				if a.fdrag.ready || !tt.HasText("松开取消") {
					t.Fatal("离开落点应清除就绪并显示松开取消", tt.Texts())
				}
				if tc == "移回" {
					move(z.X+z.Width/2, pos.Y)
					a.fuseDragTick()
					tt.Frame()
					if a.fdrag.ready || !tt.HasText("稍停一下") {
						t.Fatal("移回应重新等待停稳", tt.Texts())
					}
					*now = now.Add(fuseCenterDwell)
					a.fuseDragTick()
					tt.Frame()
					if !a.fdrag.ready || !tt.HasText("松开加入") {
						t.Fatal("移回停稳后应可加入", tt.Texts())
					}
				}
			case "Esc":
				a.dropEsc.Add(1)
			case "缩放":
				h.wins[8].win.Frame.W += 5
			case "切换桌面":
				f.frameID = 500
			case "投递":
				a.deliverBusy = true
			case "多选窗口":
				a.batch = &fuseBatch{}
			case "截图":
				a.fuseShotHide()
			case "异步退出":
				fuseAsync = func(fn func()) { resume = fn }
			}
			down = false
			a.fuseDragTick()
			if a.fdrag.id != 0 || a.fdrag.ready || a.fdrag.near {
				t.Fatal("松手后应清理落点")
			}
			if tc == "异步退出" {
				if resume == nil {
					t.Fatal("应已请求窗口信息")
				}
				fuseAsync = func(fn func()) { fn() }
				a.fuseQuit()
				resume()
				if a.fuse != nil {
					t.Fatal("迟到的结果不应重开融合")
				}
				return
			}
			if tc != "停稳" && tc != "展开" && tc != "移回" {
				if f.has(8) || a.hudUndo != nil {
					t.Fatal("普通拖动、取消或未停稳时不应加入")
				}
				return
			}
			if f.cur.ID != 8 || f.cur.Origin != fuseWinB || a.hudUndo == nil {
				t.Fatal("新窗口应加入并可撤销")
			}
			undo := a.hudUndo
			undo()
			if f.has(8) || h.wins[8].win.Frame != fuseWinB || f.cur.ID != 7 {
				t.Fatal("撤销应还原拖动开始时的位置")
			}
			a.fuseEnterTarget()
			undo()
			if !f.has(8) {
				t.Fatal("过期撤销不得移除重新加入的同一窗口")
			}
		})
	}
}

func TestFuseDropGuideShots(t *testing.T) {
	a, _, _, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	for _, w := range []int{fuseFloorW, 390, 520, 1400} {
		f.frame.Width = w
		panel := a.fusePanelHit()
		z := fuseCenterBox(f, panel)
		if z.Width < 196 || z.X <= f.frame.X+fuseRailW+fuseDropPad || z.X+z.Width >= panel.X-fuseDropPad {
			t.Fatalf("%d 中央落点不应遮住两侧 %+v", w, z)
		}
	}
	fuseMouseDown = func() bool { return true }
	for _, dark := range []bool{false, true} {
		for _, tc := range []struct {
			name, label string
			w, h        int
			drag        fuseDrag
		}{
			{"first", "拖动标题栏到中央加入融合", 280, 38, fuseDrag{}},
			{"near", "拖入融合", 540, 278, fuseDrag{near: true, app: "Alma"}},
			{"inside", "稍停一下", 540, 278, fuseDrag{near: true, app: "Alma", side: fuseDropCenter, hot: 1, since: now.Add(-120 * time.Millisecond), anchor: fuseCursor()}},
			{"ready", "松开加入", 540, 278, fuseDrag{near: true, app: "Alma", ready: true, side: fuseDropCenter, hot: 3, since: now.Add(-time.Second)}},
			{"leave", "松开取消", 540, 278, fuseDrag{near: true, app: "Alma", since: now.Add(-time.Second)}},
			{"compact", "松开加入", 196, 164, fuseDrag{near: true, app: "Alma", ready: true, side: fuseDropCenter, hot: 3, since: now.Add(-time.Second)}},
		} {
			a.fdrag = tc.drag
			tt := ui.NewTester(a.fuseGuideView, tc.w, tc.h)
			settled(tt, dark)
			if tc.drag.near {
				img := tt.Image()
				at := 28 * img.Bounds().Dx() / tc.w
				if alpha := img.RGBAAt(at, at).A; alpha == 0 || alpha > 140 {
					t.Fatalf("%s 拖动时不应盖住下层窗口，alpha=%d", tc.name, alpha)
				}
			}
			if !tt.HasText(tc.label) {
				t.Fatalf("阶段 %s 文案 %v", tc.name, tt.Texts())
			}
			if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
				save(t, filepath.Join(dir, "native-"+tc.name+"-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
			}
		}
	}
}

func TestFuseDropGuideLifecycle(t *testing.T) {
	a, _, _, now := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	for _, covered := range []bool{true, false} {
		f.shot = covered
		if intro := a.fuseGuideBounds(f); (intro.Width > 0) == covered {
			t.Fatalf("截图=%v，引导=%+v", covered, intro)
		}
	}
	*now = now.Add(4200 * time.Millisecond)
	if a.fuseGuideBounds(f).Width != 0 {
		t.Fatal("首入提示应在 4.2 秒后消失")
	}
	f.dropGuide.close()
	if a.fuseGuideBounds(f).Width != 0 {
		t.Fatal("普通使用期间不能反复弹出提示")
	}
	a.fdrag = fuseDrag{near: true, down: true}
	f.frame.X = -600
	guide := a.fuseGuideBounds(f)
	if guide.Width == 0 || !fuseInside(guide, fuseTestScreen) {
		t.Fatalf("应在露出的舞台上显示：%+v", guide)
	}
	if got := a.fuseDropAt(a.fusePanelHit(), mygo.Point{X: guide.X + 1, Y: guide.Y + 1}); got != fuseDropCenter {
		t.Fatal("提示和命中矩形不一致")
	}
	f.frame.X = -2000
	if a.fuseGuideBounds(f).Width != 0 {
		t.Fatal("出屏时不应把引导窗挪到其他屏幕")
	}
}

// 拖着标题栏、窗口已盖住舞台，光标却在中央框上方松手：拒绝日志要写清没进过落点、光标离中央框多远。
func TestFuseDropRejectLogsWhere(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	z := fuseCenterBox(f, a.fusePanelHit())
	pt := mygo.Point{X: z.X + z.Width/2, Y: z.Y - 40}
	fuseCursor = func() mygo.Point { return pt }
	a.fdrag = fuseDrag{down: true, id: 8, near: true, group: f, esc: a.dropEsc.Load(), bundle: "com.example.agent"}
	diag.Push("mark-reject")
	a.fuseDragEnd()
	got := strings.Join(sinceMarker("mark-reject"), "\n")
	for _, want := range []string{"com.example.agent", "停过=无", "松手处=无", "在舞台上=true", fmt.Sprintf("光标=%d,%d", pt.X, pt.Y)} {
		if !strings.Contains(got, want) {
			t.Fatalf("拒绝日志缺 %q：%s", want, got)
		}
	}
	if f.has(8) {
		t.Fatal("中央框外松手不应加入")
	}
}
