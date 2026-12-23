package main

import (
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

func init() {
	// 节日装饰按日期出现：测试默认放在淡季，不跟着跑测试那天的季节变；要看装饰的测试自己换日期（xmasAt）
	fuseHolidayNow = func() time.Time { return time.Date(2026, 6, 15, 12, 0, 0, 0, time.Local) }
}

func xmasAt(t *testing.T, y int, m time.Month, d int) {
	t.Helper()
	old := fuseHolidayNow
	fuseHolidayNow = func() time.Time { return time.Date(y, m, d, 12, 0, 0, 0, time.Local) }
	t.Cleanup(func() { fuseHolidayNow = old })
}

func TestFuseHolidayOn(t *testing.T) {
	day := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 23, 59, 0, 0, time.Local) }
	for _, tc := range []struct {
		mode string
		at   time.Time
		want bool
	}{
		{"", day(11, 30), false}, {"", day(12, 1), true}, {"", day(12, 31), true},
		{"", day(1, 1), true}, {"", day(1, 6), true}, {"", day(1, 7), false}, {"", day(7, 1), false},
		{"on", day(7, 1), true}, {"off", day(12, 25), false}, {"其他", day(12, 2), true},
	} {
		if got := fuseHolidayOn(tc.mode, tc.at); got != tc.want {
			t.Errorf("模式 %q %s：得到 %v，应为 %v", tc.mode, tc.at.Format("01-02"), got, tc.want)
		}
	}
}

// 12 月 25 日第一次进融合弹节日气泡，一年一次；平日、关了装饰、隐身模式都不弹（隐身时不记年份，关了隐身当天还能看到）。
func TestFuseXmasGreet(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	xmasAt(t, 2026, 12, 25)
	a.fuseEnterTarget() // 走真实的进入路径
	if a.hudKind != "xmas" || a.hudText != "圣诞快乐" || a.store.Settings().FuseXmasGreeted != 2026 {
		t.Fatalf("12 月 25 日进融合应弹节日气泡并记下年份：kind=%q text=%q 年=%d", a.hudKind, a.hudText, a.store.Settings().FuseXmasGreeted)
	}
	fuseTicks(a, fuseSettleTicks)
	if a.hudKind != "xmas" {
		t.Fatalf("进入后几拍内气泡不该被别的提示顶掉：%q %q", a.hudKind, a.hudText)
	}
	for _, dark := range []bool{false, true} {
		hv := ui.NewTester(a.hudView, hudW, hudH)
		settled(hv, dark)
		if _, ok := hv.Find("圣诞快乐"); !ok {
			t.Fatalf("气泡应写「圣诞快乐」：%v", hv.Texts())
		}
		if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
			save(t, filepath.Join(dir, "xmas-hud-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), hv.Image())
		}
	}
	greet := func(y int, m time.Month, d int) string {
		fuseHolidayNow = func() time.Time { return time.Date(y, m, d, 9, 0, 0, 0, time.Local) }
		a.hudKind = ""
		a.fuseXmasGreet()
		return a.hudKind
	}
	if greet(2026, 12, 25) != "" {
		t.Fatal("同一年只弹一次")
	}
	if greet(2027, 12, 24) != "" {
		t.Fatal("12 月 24 日不弹")
	}
	a.patchSettings(func(s *store.Settings) { s.FuseHoliday = "off" })
	if greet(2027, 12, 25) != "" {
		t.Fatal("关了节日装饰不弹")
	}
	a.patchSettings(func(s *store.Settings) { s.FuseHoliday = ""; s.Stealth = true })
	if greet(2027, 12, 25) != "" || a.store.Settings().FuseXmasGreeted != 2026 {
		t.Fatal("隐身模式不弹、也不记年份")
	}
	a.patchSettings(func(s *store.Settings) { s.Stealth = false })
	if greet(2027, 12, 25) != "xmas" || a.store.Settings().FuseXmasGreeted != 2027 {
		t.Fatal("关了隐身，当天再进融合弹一次")
	}
}

// diffIn / diffOut：两张图在 r 里 / r 外不一样的像素数。
func xmasDiff(a, b image.Image, r image.Rectangle) (in, out int) {
	bd := a.Bounds()
	for y := bd.Min.Y; y < bd.Max.Y; y++ {
		for x := bd.Min.X; x < bd.Max.X; x++ {
			r1, g1, b1, a1 := a.At(x, y).RGBA()
			r2, g2, b2, a2 := b.At(x, y).RGBA()
			if r1 == r2 && g1 == g2 && b1 == b2 && a1 == a2 {
				continue
			}
			if image.Pt(x, y).In(r) {
				in++
			} else {
				out++
			}
		}
	}
	return
}

// 装饰画在外框、侧脊、总览上，舞台洞里一个像素都不动（外框压在应用窗口上面，画进洞会挡住应用）。
// 设了 TOSKR_SHOT_DIR 时落盘浅 / 深色与彩色窗口边缘底上的截图供目检。
func TestFuseXmasDecor(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	a.fuseSwitch(f.slots[0])
	dir := os.Getenv("TOSKR_SHOT_DIR")
	shot := func(name string, img image.Image) {
		if dir != "" {
			save(t, filepath.Join(dir, name+".png"), img)
		}
	}
	mode := map[bool]string{false: "light", true: "dark"}
	const fw, fh = 520, 420
	frame := func(dark bool) image.Image {
		tt := ui.NewTester(a.fuseFrameView, fw, fh)
		tt.SetScale(2)
		settled(tt, dark)
		return tt.Image()
	}
	s := fuseStage(fw, fh)
	hole := image.Rect(s.X*2, s.Y*2, (s.X+s.Width)*2, (s.Y+s.Height)*2)
	for _, dark := range []bool{false, true} {
		off := frame(dark)
		xmasAt(t, 2026, 12, 18)
		on := frame(dark)
		in, out := xmasDiff(off, on, hole)
		if in != 0 || out < 200 {
			t.Fatalf("外框装饰（dark=%v）：洞里变了 %d 像素（应为 0），洞外变了 %d 像素", dark, in, out)
		}
		shot("xmas-frame-"+mode[dark], on)
		fuseHolidayNow = func() time.Time { return time.Date(2026, 6, 15, 12, 0, 0, 0, time.Local) }
	}
	// 彩色窗口边缘：外框跟着变成深绿 / 砖红，贴纸靠白边仍然清楚
	xmasAt(t, 2026, 12, 18)
	for name, tint := range map[string]ui.Color{"green": ui.RGB(28, 74, 52), "red": ui.RGB(178, 50, 46), "paper": ui.RGB(240, 232, 214)} {
		f.cur.tinted, f.cur.tint = true, tint
		shot("xmas-frame-"+name, frame(false))
	}
	f.cur.tinted = false

	// 侧脊：标志戴帽、底部日历；12 月 25 日日历上多一颗金星
	spine := func(dark bool) *ui.Tester {
		tt := ui.NewTester(a.panelView, fuseSpineW, 560)
		tt.SetScale(2)
		settled(tt, dark)
		return tt
	}
	for _, dark := range []bool{false, true} {
		on := spine(dark).Image()
		fuseHolidayNow = func() time.Time { return time.Date(2026, 6, 15, 12, 0, 0, 0, time.Local) }
		off := spine(dark).Image()
		if _, out := xmasDiff(off, on, image.Rectangle{}); out < 200 {
			t.Fatalf("侧脊装饰（dark=%v）只变了 %d 像素", dark, out)
		}
		xmasAt(t, 2026, 12, 18)
		shot("xmas-spine-"+mode[dark], on)
	}
	xmasAt(t, 2026, 12, 25)
	eve := spine(false).Image()
	xmasAt(t, 2026, 12, 24)
	if _, out := xmasDiff(eve, spine(false).Image(), image.Rectangle{}); out == 0 {
		t.Fatal("12 月 25 日的日历应和平日不同")
	}
	shot("xmas-spine-eve", eve)

	// 帽子和左栏别的标记不打架：⌘ 序号（左下）、状态点（右上）、悬停分组时出现的分组标题（格子上方）
	xmasAt(t, 2026, 12, 18)
	f.badges = map[int32]fuseBadge{f.cur.PID: {news: true}}
	f.showNumbers = true
	busy := ui.NewTester(a.fuseFrameView, fw, fh)
	busy.SetScale(2)
	settled(busy, false)
	busy.Move(22, 50)
	settled(busy, false)
	shot("xmas-rail-busy", busy.Image())
	f.badges, f.showNumbers = nil, false

	// 总览：标题前冬青、「添加窗口」系上丝带和蝴蝶结；装饰不能挡住标题和卡片的读屏文字
	xmasAt(t, 2026, 12, 18)
	tt := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(tt, false)
	mustClick(t, tt, "窗口总览")
	for _, dark := range []bool{false, true} {
		settled(tt, dark)
		for _, want := range []string{"窗口总览", "添加窗口"} {
			if _, ok := tt.Find(want); !ok {
				t.Fatalf("总览应有 %q：%v", want, tt.Texts())
			}
		}
		shot("xmas-overview-"+mode[dark], tt.Image())
	}
}

// 设置 → 融合 →「节日装饰」三档：关闭 / 自动 / 开启。
func TestFuseHolidaySetting(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.setJump = "融合"
	set := ui.NewTester(a.settingsView, 1040, 2400)
	settled(set, false)
	if _, ok := set.Find("节日装饰"); !ok {
		t.Fatalf("融合页应有「节日装饰」：%v", set.Texts())
	}
	for _, tc := range []struct{ label, want string }{{"开启", "on"}, {"关闭", "off"}, {"自动", ""}} {
		mustClick(t, set, tc.label)
		settled(set, false)
		if got := a.store.Settings().FuseHoliday; got != tc.want {
			t.Fatalf("点「%s」后应存 %q，得到 %q", tc.label, tc.want, got)
		}
	}
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		for _, dark := range []bool{false, true} {
			settled(set, dark)
			save(t, filepath.Join(dir, "xmas-setting-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), set.Image())
		}
	}
}

// xmasRegion：两张图在 r 里有多少像素不一样。
func xmasRegion(a, b image.Image, r image.Rectangle) int {
	in, _ := xmasDiff(a, b, r)
	return in
}

// 指针移到贴纸上播一遍小动作：播的途中那一块在动，播完回到原样、不再申请动画帧；减弱动态时不播。
func TestFuseXmasHover(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	a.fuseSwitch(f.slots[0])
	xmasAt(t, 2026, 12, 18)
	dir := os.Getenv("TOSKR_SHOT_DIR")
	old := reduceMotionPref
	t.Cleanup(func() { reduceMotionPref = old })
	// 指针从 away 移到 at：和「悬停着、动效已播完」的样子比——播到一半时 area 里在动，播完一样；减弱动态时一直一样。
	// （悬停本身带出的分组标题、底色、提示不算：100ms 的底色渐变在 160ms 时已走完，area 也避开标题和提示）
	check := func(name string, tt *ui.Tester, away, at [2]float32, area image.Rectangle) {
		t.Helper()
		reduceMotionPref = false
		hover := func(d time.Duration) image.Image {
			tt.Move(away[0], away[1])
			tt.Frame()
			tt.Advance(2 * time.Second)
			tt.Frame()
			tt.Move(at[0], at[1])
			tt.Frame()
			tt.Advance(d)
			tt.Frame()
			return tt.Image()
		}
		rest := hover(2 * time.Second)
		mid := hover(160 * time.Millisecond)
		if xmasRegion(rest, mid, area) == 0 {
			t.Fatalf("%s：指针移上去后贴纸应该在动", name)
		}
		if dir != "" {
			save(t, filepath.Join(dir, "xmas-hover-"+name+".png"), mid)
		}
		tt.Advance(2 * time.Second)
		tt.Frame()
		if n := xmasRegion(rest, tt.Image(), area); n != 0 {
			t.Fatalf("%s：播完应回到原样，还差 %d 像素", name, n)
		}
		if tt.FramePending() {
			t.Fatalf("%s：播完指针停着不动，不该再要动画帧", name)
		}
		reduceMotionPref = true
		if n := xmasRegion(rest, hover(160*time.Millisecond), area); n != 0 {
			t.Fatalf("%s：减弱动态时不播，变了 %d 像素", name, n)
		}
		tt.Advance(time.Second)
		tt.Frame()
		if tt.FramePending() {
			t.Fatalf("%s：减弱动态时不该要动画帧", name)
		}
		reduceMotionPref = false
	}
	frame := ui.NewTester(a.fuseFrameView, 520, 420)
	settled(frame, false)
	// 当前图标（左栏第一格，中心约 22,77）上的帽子；树在左栏底部、融合选项按钮上面
	check("rail-hat", frame, [2]float32{300, 200}, [2]float32{22, 80}, image.Rect(0, 57, 12, 78))
	check("tree", frame, [2]float32{300, 200}, [2]float32{22, 316}, image.Rect(0, 286, 44, 338))
	settled(frame, true) // 深色：树顶的光晕是画出来的半透明圆，不是贴纸自带的颜色
	check("tree-dark", frame, [2]float32{300, 200}, [2]float32{22, 316}, image.Rect(0, 286, 44, 338))
	check("rail-hat-dark", frame, [2]float32{300, 200}, [2]float32{22, 80}, image.Rect(0, 57, 12, 78))

	spine := ui.NewTester(a.panelView, fuseSpineW, 560)
	settled(spine, false)
	bottom := float32(560 - fuseSpinePad)
	check("calendar", spine, [2]float32{23, 300}, [2]float32{23, bottom - 23}, image.Rect(0, int(bottom)-60, fuseSpineW, int(bottom)))
	if r, ok := spine.Find("打开 Toskr"); ok {
		check("logo-hat", spine, [2]float32{23, 300}, [2]float32{r.X + r.W/2, r.Y + r.H/2}, image.Rect(0, int(r.Y)-6, fuseSpineW, int(r.Y)+18))
	} else {
		t.Fatalf("侧脊应有 Toskr 那格：%v", spine.Texts())
	}
	settled(spine, true)
	check("calendar-dark", spine, [2]float32{23, 300}, [2]float32{23, bottom - 23}, image.Rect(0, int(bottom)-60, fuseSpineW, int(bottom)))

	ov := ui.NewTester(a.fuseFrameView, 1080, 675)
	settled(ov, false)
	reduceMotionPref = false
	mustClick(t, ov, "窗口总览")
	settled(ov, false)
	tile, ok := ov.Find("添加窗口")
	if !ok {
		t.Fatalf("总览应有添加窗口：%v", ov.Texts())
	}
	bx, by := int(tile.X+tile.W*.85), int(tile.Y+tile.H*.17)
	check("bow", ov, [2]float32{540, 600}, [2]float32{tile.X + tile.W/2, tile.Y + tile.H/2}, image.Rect(bx-30, by-24, bx+30, by+22))
	// 标题居中在舞台上方（左栏的「窗口总览」按钮同名，Find 会先找到它）：标题约 60 宽，冬青在它左边 20 处
	st := fuseStage(1080, 675)
	cx, cy := float32(st.X+st.Width/2), float32(st.Y+25)
	hx, hy := int(cx)-50, int(cy)
	check("holly", ov, [2]float32{540, 600}, [2]float32{cx, cy}, image.Rect(hx-20, hy-16, hx+20, hy+16))
	settled(ov, true)
	check("bow-dark", ov, [2]float32{540, 600}, [2]float32{tile.X + tile.W/2, tile.Y + tile.H/2}, image.Rect(bx-30, by-24, bx+30, by+22))
}

// 外框绘制耗时：真机大小（1680×1120，2 倍屏）装饰开 / 关各画若干帧对比。只在设了 TOSKR_XMAS_BENCH 时跑（go test -v）。
func TestFuseXmasPaintCost(t *testing.T) {
	if os.Getenv("TOSKR_XMAS_BENCH") == "" {
		t.Skip("设 TOSKR_XMAS_BENCH=1 才跑")
	}
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	a.fuseSwitch(a.fuse.slots[0])
	const n = 60
	run := func(on bool) (paint, raster time.Duration, deco time.Duration) {
		if on {
			fuseHolidayNow = func() time.Time { return time.Date(2026, 12, 18, 12, 0, 0, 0, time.Local) }
		} else {
			fuseHolidayNow = func() time.Time { return time.Date(2026, 6, 15, 12, 0, 0, 0, time.Local) }
		}
		tt := ui.NewTester(a.fuseFrameView, 1680, 1120)
		tt.SetScale(2)
		settled(tt, false)
		tt.Image()
		xmasCostReport()
		for range n {
			t0 := time.Now()
			tt.Frame()
			paint += time.Since(t0)
			t1 := time.Now()
			tt.Image()
			raster += time.Since(t1)
		}
		deco = xmasCost.deco
		xmasCostReport()
		return paint / n, raster / n, deco / n // 装饰按外框帧数平均
	}
	for range 2 { // 第一轮热身
		pOff, rOff, _ := run(false)
		pOn, rOn, dOn := run(true)
		t.Logf("外框一帧（构建+绘制）：关 %v / 开 %v；软件光栅化整窗：关 %v / 开 %v；其中装饰绘制调用 %v", pOff, pOn, rOff, rOn, dOn)
	}
	fuseHolidayNow = func() time.Time { return time.Date(2026, 6, 15, 12, 0, 0, 0, time.Local) }
}
