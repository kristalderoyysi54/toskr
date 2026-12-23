package main

import (
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// shadePage 画一张像聊天窗口的图：白底、绿头、左右气泡，气泡里是一行行细字。
func shadePage(w, h int) *image.NRGBA {
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	fill := func(x0, y0, x1, y1 int, c color.NRGBA) {
		draw.Draw(im, image.Rect(x0, y0, x1, y1), image.NewUniform(c), image.Point{}, draw.Src)
	}
	fill(0, 0, w, h, color.NRGBA{250, 250, 250, 255})
	fill(0, 0, w, h/12, color.NRGBA{40, 170, 90, 255})
	fill(0, h/12, w/4, h, color.NRGBA{228, 230, 236, 255})
	for i := range 6 {
		y, x, c := h/8+i*h/7, w/4+w/30, color.NRGBA{255, 255, 255, 255}
		if i%2 == 1 {
			x, c = w/2, color.NRGBA{150, 230, 120, 255}
		}
		fill(x, y, x+w*2/5, y+h/9, c)
		for l := range 3 {
			for g := range 24 { // 一格格像字的竖条
				if (g*7+l*5+i)%5 != 0 {
					gx := x + 8 + g*w/70
					fill(gx, y+4+l*h/32, gx+max(1, w/160), y+4+l*h/32+h/60, color.NRGBA{30, 30, 34, 255})
				}
			}
		}
	}
	return im
}

// 糊掉的图里不剩字：相邻像素几乎没有差别；大块的颜色还在，长宽比不变。
func TestShadeFrosted(t *testing.T) {
	src := shadePage(960, 600)
	steps := func(im image.Image, y int) (most int) {
		prev := -1
		for x := im.Bounds().Dx() * 3 / 10; x < im.Bounds().Dx()*8/10; x++ {
			r, g, b, _ := im.At(x, y).RGBA()
			l := int(r+g+b) / 3 >> 8
			if prev >= 0 {
				most = max(most, max(l-prev, prev-l))
			}
			prev = l
		}
		return
	}
	tt := ui.NewTester(func(c *ui.Context) { ui.Image(c, shadeFrosted(src)).Size(960, 600) }, 960, 600)
	tt.Frame()
	got := tt.Image()
	for _, y := range []int{95, 180, 270, 350, 440} {
		if n := steps(got, y); n > 4 {
			t.Fatalf("第 %d 行还有清楚的边：相邻像素差 %d（原图 %d）", y, n, steps(src, y))
		}
	}
	top, side := got.RGBAAt(480, 6), got.RGBAAt(40, 400)
	if int(top.G)-int(top.R) < 40 || side.R > 240 {
		t.Fatalf("大块的颜色应还在：顶 %v 侧 %v", top, side)
	}
	if w, h := shadeFrosted(src).Size(); w*600/960 != h {
		t.Fatalf("长宽比变了：%d×%d", w, h)
	}
}

// 左栏、总览、焦点侧栏里都不露名字和内容；停半秒写真名；共享期间不写；在台上揭开后恢复原样。
func TestShadeFaces(t *testing.T) {
	d := shadeTestApp(t)
	f := d.fuse2(shadeChatID, 7) // Chat 在左栏里，没在台上
	overviewMarked(t, f)
	grabbed := fuseOverviewImage
	fuseOverviewImage = func(id uint32, pid int32) (*image.NRGBA, string) {
		if id == shadeChatID {
			return shadePage(480, 300), "和张三的聊天"
		}
		return grabbed(id, pid)
	}
	const masked = "私密窗口 · 空闲"
	open := func() *ui.Tester {
		tt := ui.NewTester(d.fuseFrameView, f.frame.Width, f.frame.Height)
		settled(tt, false)
		return tt
	}
	clean := func(tt *ui.Tester, when string) {
		t.Helper()
		for _, s := range tt.Texts() {
			if s == "Chat" || s == "和张三的聊天" || s == "Chat 的窗口" || s == "Chat · 空闲" {
				t.Fatalf("%s：露出了 %q %v", when, s, tt.Texts())
			}
		}
	}
	hover := func(tt *ui.Tester, label string, dur time.Duration) {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("应有 %q：%v", label, tt.Texts())
		}
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		tt.Advance(dur)
		tt.Frame()
	}

	tt := open()
	clean(tt, "左栏")
	hover(tt, masked, 300*time.Millisecond)
	clean(tt, "左栏上停 0.3 秒")
	hover(tt, masked, 900*time.Millisecond)
	if !tt.HasText("Chat · 空闲") {
		t.Fatalf("左栏上停够了，提示里应写真名：%v", tt.Texts())
	}
	if f.preview != nil {
		t.Fatal("遮着的窗口不出悬停卡片")
	}
	d.watched = true
	d.run(time.Second)
	hover(tt, masked, 900*time.Millisecond)
	clean(tt, "共享期间停在左栏上")
	d.watched = false
	d.run(2 * time.Second)

	d.fuseToggleOverview(f)
	tt = open()
	d.run(time.Second)
	tt.Advance(fuseOverviewZoomTime + 300*time.Millisecond)
	settled(tt, false)
	clean(tt, "总览")
	if !tt.HasText("鼠标停半秒看名字") {
		t.Fatalf("总览卡片应说怎么看名字：%v", tt.Texts())
	}
	if f.slots[0].frost == nil {
		t.Fatal("取到图时应备好糊掉的一张")
	}
	hover(tt, masked+" · ⌘1", 700*time.Millisecond)
	if !tt.HasText("Chat") || tt.HasText("和张三的聊天") {
		t.Fatalf("总览卡片上停够了应写真名，标题仍不写：%v", tt.Texts())
	}
	f.closeOverview()
	d.run(time.Second)

	d.fuseFocusToggle("测试")
	t.Cleanup(func() { fuseFocusGeoAt.Store(nil) })
	d.run(time.Second)
	tt = open()
	clean(tt, "焦点侧栏")
	hover(tt, masked, 100*time.Millisecond)
	d.fuseFocusToggle("测试")
	d.run(time.Second)

	d.fuseSwitch(f.slots[0]) // 换上台，鼠标停上去揭开
	st := f.stage
	d.at = mygo.Point{X: int(st.X + st.W/2), Y: int(st.Y + st.H/2)}
	d.run(2 * time.Second)
	d.want(true, shadeChatID, "停在台上的窗口里")
	tt = open()
	if _, ok := tt.Find("Chat · 空闲"); !ok {
		t.Fatalf("揭开着时左栏写真名：%v", tt.Texts())
	}
	d.at = mygo.Point{X: 5, Y: 5}
	d.run(4 * time.Second)
	clean(open(), "又蒙上了")
}

// 截图目检：左栏、总览、焦点侧栏里两扇私密窗口。
func TestShadeFaceShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	for _, dark := range []bool{false, true} {
		for _, view := range []string{"overview", "focus"} {
			a, _, h, _ := fuseTestApp(t)
			t.Cleanup(func() { fuseFocusGeoAt.Store(nil) })
			fuseCanCapture = func() bool { return true }
			fuseOverviewImage = func(id uint32, _ int32) (*image.NRGBA, string) { return shadePage(960, 600), "main.go" }
			t.Cleanup(func() { fuseOverviewImage = nil })
			a.fuseEnterTarget()
			for i, name := range []string{"Claude", "Chat", "Video", "Codex"} {
				fuseAddWin(a, h, uint32(8+i), int32(43+i), name, fuseWinB)
				a.fuseEnterTarget()
			}
			a.patchSettings(func(s *store.Settings) { s.PrivateApps = []string{bossChat, "com.example.video"} })
			for b, icon := range map[string]string{"cursor": "cursor", "claude": "claude", "codex": "codex"} {
				a.appIcons["com.example."+b] = brandIcon(icon)
			}
			f := a.fuse
			fuseTicks(a, fuseSettleTicks)
			f.badges = map[int32]fuseBadge{44: {news: true}}
			f.cur.tint, f.cur.tinted = map[bool]ui.Color{false: ui.RGB(0xf2, 0xef, 0xe7), true: ui.RGB(0x1d, 0x1d, 0x20)}[dark], true
			tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
			settled(tt, dark)
			if view == "overview" {
				a.fuseToggleOverview(f)
			} else {
				a.fuseFocusSet(f, true, false, "截图")
			}
			fuseTicks(a, 12)
			tt.Advance(time.Second)
			settled(tt, dark)
			if r, ok := tt.Find("私密窗口 · 有更新"); ok && view == "focus" { // 左栏那格的提示
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
				tt.Advance(200 * time.Millisecond)
				tt.Frame()
			}
			save(t, filepath.Join(dir, "shade-"+view+map[bool]string{false: "-light", true: "-dark"}[dark]+".png"), tt.Image())
		}
	}
}
