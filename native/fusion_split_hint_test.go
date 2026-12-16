package main

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// 单色标记不同窗口，直接核对分区内的画面，避免只对上应用名称。
func splitHintImage(c color.NRGBA) *image.NRGBA {
	im := image.NewNRGBA(image.Rect(0, 0, 480, 300))
	draw.Draw(im, im.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	return im
}

// settleHint：落点块换边、出现都有过渡，等它停稳再核对像素
func settleHint(tt *ui.Tester) {
	for range 10 {
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
	}
}

func TestFuseSplitHintThumbnails(t *testing.T) {
	for _, source := range []string{"左栏", "总览左栏", "预览卡片"} {
		t.Run(source, func(t *testing.T) {
			a, _ := splitTestApp(t)
			f := a.fuse
			l, r := f.slots[0], f.cur
			r.App, r.Bundle, r.Title = l.App, l.Bundle, "go.mod"
			old := fuseOverviewImage
			t.Cleanup(func() { fuseOverviewImage = old })
			fuseCanCapture = func() bool { return true }
			red, blue := color.NRGBA{220, 20, 50, 255}, color.NRGBA{20, 50, 220, 255}
			calls := 0
			fuseOverviewImage = func(id uint32, pid int32) (*image.NRGBA, string) {
				calls++
				if id == l.ID && pid == l.PID {
					return splitHintImage(red), ""
				}
				if id != r.ID || pid != r.PID {
					t.Fatal("读到了无关的窗口")
				}
				return splitHintImage(blue), ""
			}
			label := "Cursor · main.go · 空闲"
			if source != "左栏" {
				a.fuseToggleOverview(f)
			}
			if source == "预览卡片" {
				label = "Cursor · 空闲 · ⌘1"
			}
			tt := ui.NewTester(a.fuseFrameView, 1100, 676)
			settled(tt, false)
			check := func(left, right color.NRGBA, px int) {
				t.Helper()
				settleHint(tt)
				want := map[int]color.NRGBA{293: left, 791: right}
				if source == "预览卡片" {
					// 拖着的缩略图跟着指针走，它要去的那块只留落位框
					if px < 550 {
						delete(want, 293)
					} else {
						delete(want, 791)
					}
					if c := tt.Image().RGBAAt(px, 550); c.R != red.R || c.G != red.G || c.B != red.B {
						t.Fatalf("指针下应是拖着的窗口缩略图，得到 %v", c)
					}
				}
				for x, want := range want {
					c := tt.Image().RGBAAt(x, 300)
					if c.R != want.R || c.G != want.G || c.B != want.B || c.A != 255 {
						t.Fatalf("分区 %d 缺少对应缩略图，得到 %v，预期 %v", x, c, want)
					}
				}
				if calls != 2 {
					t.Fatalf("同次拖动换边应复用两张图，实际读取 %d 次", calls)
				}
			}
			dragRailTo(t, tt, label, 125, 550)
			check(red, blue, 125)
			tt.Move(960, 550)
			check(blue, red, 960)
			tt.Key(0, ui.KeyEscape)
			tt.Release(960, 550)
			tt.Frame()
			if tt.HasText("松开放在右侧") || f.split != nil || f.railDrag != nil {
				t.Fatal("取消后残留分区或改变了布局")
			}
		})
	}
}

func TestFuseSplitHintReplace(t *testing.T) {
	a, h := splitTestApp(t)
	f := a.fuse
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	// 舞台放不下第三扇（每扇至少 fuseSplitPaneMin）：拖进来的替换最早加入的那扇
	a.fuseMoveTo(mygo.Rectangle{X: f.frame.X, Y: f.frame.Y, Width: 1100, Height: f.frame.Height})
	fuseTicks(a, fuseSettleTicks)
	a.fusePlaceSplit(f, fuseSplitAt(f.slots[0], f.slots[1], .6, true), f.slots[1], nil)
	fuseTicks(a, fuseSettleTicks)
	old := fuseOverviewImage
	t.Cleanup(func() { fuseOverviewImage = old })
	fuseCanCapture = func() bool { return true }
	fuseOverviewImage = func(id uint32, _ int32) (*image.NRGBA, string) {
		if id == 8 {
			t.Fatal("被替换的窗口不应占用缩略图")
		}
		return splitHintImage(color.NRGBA{R: uint8(id * 20), A: 255}), ""
	}
	tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	settled(tt, true)
	dragRailTo(t, tt, "Alma · 空闲", 150, 150)
	settleHint(tt)
	if !tt.HasText("松开替换 Claude") || tt.Image().RGBAAt(330, 400).R != 140 || tt.Image().RGBAAt(850, 400).R != 180 {
		t.Fatal("应按实际并排比例显示保留的左窗和新右窗")
	}
}

func TestFuseSplitHintCapture(t *testing.T) {
	a, _ := splitTestApp(t)
	f := a.fuse
	old := fuseOverviewImage
	t.Cleanup(func() { fuseOverviewImage = old })
	allowed := false
	fuseCanCapture = func() bool { return allowed }
	calls := 0
	fuseOverviewImage = func(id uint32, _ int32) (*image.NRGBA, string) {
		calls++
		if id == 8 {
			return nil, ""
		}
		return splitHintImage(color.NRGBA{R: 200, A: 255}), ""
	}
	tt := ui.NewTester(a.fuseFrameView, 900, 560)
	settled(tt, false)
	drag := func() { dragRailTo(t, tt, "Cursor · 空闲", 110, 390) }
	cancel := func() {
		tt.Key(0, ui.KeyEscape)
		tt.Release(110, 390)
		tt.Frame()
	}
	drag()
	if calls != 0 || !tt.HasText("松开放在左侧") {
		t.Fatal("没有录屏权限时只显示原来的提示")
	}
	cancel()
	allowed = true
	var jobs []func()
	run := fuseAsync
	fuseAsync = func(job func()) { jobs = append(jobs, job) }
	drag()
	late := f.railDrag
	cancel()
	fuseAsync = run
	drag()
	for _, job := range jobs {
		job()
	}
	settleHint(tt)
	if len(jobs) == 0 || len(late.cards) != 0 || len(f.railDrag.cards) != 1 || !tt.HasText("右侧") || tt.Image().RGBAAt(230, 220).R != 200 {
		t.Fatal("迟到的图应丢弃，单侧缺图时另一侧仍显示预览")
	}
	allowed = false
	a.fuseTick()
	tt.Frame()
	if len(f.railDrag.cards) != 0 || tt.Image().RGBAAt(230, 220).R == 200 {
		t.Fatal("撤权后仍保留了拖动缩略图")
	}
	cancel()
}
