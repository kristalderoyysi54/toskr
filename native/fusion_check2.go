package main

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// runFuseEdgeCheck（开发用）：TOSKR_FUSE_NEW=<报告文件>，TOSKR_FUSE_TARGET / TOSKR_FUSE_OTHER 是两个靶子进程
// （第一个四条边颜色不一样、收到 SIGUSR1 会烧 14 秒 CPU；第二个整个一个颜色）。核对：分边取色与屏幕上的接缝、
// 拖动时外框淡出再合拢、换应用（快捷键走的那条路）、状态标记、侧脊出屏藏起、空闲占用。
// 鼠标不动真的：「按着鼠标键」用测试替换，窗口用辅助功能挪或让靶子自己滑。报告里只有标识、尺寸、颜色、计数和耗时。
func (a *app) runFuseEdgeCheck(out string, pid, pid2 int32) {
	var b strings.Builder
	line := func(f string, args ...any) { fmt.Fprintf(&b, f+"\n", args...) }
	wait := func(ms int) { time.Sleep(time.Duration(ms) * time.Millisecond) }
	on := func(f func()) { mygo.RunOnMain(f) }
	until := func(sec float64, ok func() bool) (bool, float64) {
		t0 := time.Now()
		for time.Since(t0).Seconds() < sec {
			if ok() {
				return true, time.Since(t0).Seconds()
			}
			wait(50)
		}
		return ok(), time.Since(t0).Seconds()
	}
	var setBefore any
	var before mygo.Rectangle
	defer func() {
		on(func() {
			if a.fuse != nil {
				a.fuseExit("实机核对收尾")
			}
		})
		wait(600)
		var after mygo.Rectangle
		same := false
		on(func() {
			after = a.panel.Bounds()
			same = fmt.Sprint(a.store.Settings()) == fmt.Sprint(setBefore)
		})
		rz := false
		on(func() { rz = a.panel.IsResizable() })
		line("收尾 面板恢复可拖边缩放=%v", rz)
		line("收尾 面板回到进入前=%v（前 %+v 后 %+v）设置与进入前一致=%v", after == before, before, after, same)
		line("结束")
		_ = os.WriteFile(out, []byte(b.String()), 0o600)
		diag.Push("融合: 实机核对（分边 / 状态）完成，报告已写出")
	}()
	wait(1500)
	on(func() { before, setBefore = a.panel.Bounds(), a.store.Settings() })
	line("授权 辅助功能=%v 屏幕录制=%v 系统深色=%v", macos.AXTrusted(false), macos.ScreenCaptureAllowed(), macos.SystemDark())
	winOf := func(p int32) (w macos.Win) {
		for _, x := range macos.Windows() {
			if x.PID == p {
				return x
			}
		}
		return
	}
	w1, w2 := winOf(pid), winOf(pid2)
	if w1.ID == 0 || w2.ID == 0 {
		line("失败 没找到靶子窗口")
		return
	}
	o1, _ := macos.WindowFrame(w1.ID)
	o2, _ := macos.WindowFrame(w2.ID)
	var held atomic.Bool
	oDown := fuseMouseDown
	on(func() { fuseMouseDown = func() bool { return held.Load() || oDown() } })
	defer on(func() { fuseMouseDown = oDown })
	state := func() (f *fusion, adrift, parked bool, park uint8, frame mygo.Rectangle, cur uint32, n int) {
		on(func() {
			if f = a.fuse; f != nil {
				adrift, parked, park, frame, cur, n = f.adrift, f.parked, f.park, f.frame, f.cur.ID, len(f.slots)
			}
		})
		return
	}
	enter := func(w macos.Win) {
		on(func() {
			a.target = macos.FrontApp{PID: w.PID, BundleID: w.Bundle, Name: w.App}
			a.fuseEnterTarget()
		})
	}
	px := func(x, y float64) ui.Color { // 屏幕上这一点（3×3 平均）合成后的颜色
		pix, pw, ph := macos.CaptureRect(x-1, y-1, 3, 3, 0)
		if pix == nil || pw*ph == 0 {
			return ui.Color{}
		}
		var s [3]int
		for i := 0; i < pw*ph; i++ {
			for j := range 3 {
				s[j] += int(pix[i*4+j])
			}
		}
		return ui.RGB(uint8(s[0]/(pw*ph)), uint8(s[1]/(pw*ph)), uint8(s[2]/(pw*ph)))
	}
	far := func(a, b ui.Color) int {
		d := func(x, y uint8) int { return max(int(x)-int(y), int(y)-int(x)) }
		return max(d(a.R, b.R), d(a.G, b.G), d(a.B, b.B))
	}
	hex := func(c ui.Color) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

	// 一、进入：分边取色
	enter(w1)
	if ok, _ := until(4, func() bool { f, _, _, _, _, _, _ := state(); return f != nil }); !ok {
		line("失败 没有进入融合")
		return
	}
	if os.Getenv("TOSKR_FUSE_NEW_QUICK") != "" { // 进入后每 100ms 看一眼轨道那一条画出来没有（查偶发的外框空白）
		var fr mygo.Rectangle
		on(func() { fr = a.fuse.frame })
		var seq []string
		t0 := time.Now()
		for time.Since(t0) < 2200*time.Millisecond {
			c := px(float64(fr.X)+fuseRailW/2, float64(fr.Y)+float64(fr.Height)/2)
			seq = append(seq, fmt.Sprintf("%.1f:%s", time.Since(t0).Seconds(), hex(c)))
			wait(100)
		}
		line("轨道中段 时刻:颜色 %s", strings.Join(seq, " "))
	} else {
		wait(2200) // 摆好后的第二次取色 + 渐变走完
	}
	var set fuseTints
	var stage mygo.Rectangle
	on(func() {
		f := a.fuse
		set = fuseTints{key: f.cur.tint, edge: f.cur.edge}
		stage = fuseOnScreen(f.frame, fuseStage(f.frame.Width, f.frame.Height))
	})
	names := [...]string{fuseEdgeTop: "上", fuseEdgeRight: "右", fuseEdgeBottom: "下", fuseEdgeLeft: "左"}
	line("分边取色 主色=%s 各边停靠点：", hex(set.key))
	for e, n := range names {
		var ss []string
		for _, s := range set.edge[e] {
			ss = append(ss, fmt.Sprintf("%.2f:%s", s.at, hex(s.c)))
		}
		line("  %s %d 个 %s", n, len(set.edge[e]), strings.Join(ss, " "))
	}
	sx, sy, sw, sh := float64(stage.X), float64(stage.Y), float64(stage.Width), float64(stage.Height)
	line("屏幕上的接缝（外框一侧 / 窗口一侧 / 最大相差）：")
	worst := 0
	for _, p := range []struct {
		name           string
		ox, oy, ix, iy float64
	}{
		{"上边 1/4 处", sx + sw/4, sy - 3, sx + sw/4, sy + 3},
		{"上边 3/4 处", sx + sw*3/4, sy - 3, sx + sw*3/4, sy + 3},
		{"左边 上 1/8", sx - 4, sy + sh/8, sx + 3, sy + sh/8},
		{"左边 交界上 30pt", sx - 4, sy + sh*0.4 - 30, sx + 3, sy + sh*0.4 - 30},
		{"左边 交界下 30pt", sx - 4, sy + sh*0.4 + 30, sx + 3, sy + sh*0.4 + 30},
		{"左边 中", sx - 4, sy + sh/2, sx + 3, sy + sh/2},
		{"左边 下 7/8", sx - 4, sy + sh*7/8, sx + 3, sy + sh*7/8},
		{"右边 上 1/8", sx + sw + 3, sy + sh/8, sx + sw - 4, sy + sh/8},
		{"右边 交界上 30pt", sx + sw + 3, sy + sh*0.4 - 30, sx + sw - 4, sy + sh*0.4 - 30},
		{"右边 交界下 30pt", sx + sw + 3, sy + sh*0.4 + 30, sx + sw - 4, sy + sh*0.4 + 30},
		{"右边 交界上 30pt（侧脊上）", sx + sw + fuseGap + 20, sy + sh*0.4 - 30, sx + sw - 4, sy + sh*0.4 - 30},
		{"右边 交界下 30pt（侧脊上）", sx + sw + fuseGap + 20, sy + sh*0.4 + 30, sx + sw - 4, sy + sh*0.4 + 30},
		{"右边 中", sx + sw + 3, sy + sh/2, sx + sw - 4, sy + sh/2},
		{"右边 中（侧脊上）", sx + sw + fuseGap + 20, sy + sh/2, sx + sw - 4, sy + sh/2},
		{"右边 下 7/8（侧脊上）", sx + sw + fuseGap + 20, sy + sh*7/8, sx + sw - 4, sy + sh*7/8},
		{"下边 1/4 处", sx + sw/4, sy + sh + 3, sx + sw/4, sy + sh - 4},
		{"下边 交界左 30pt", sx + sw*0.4 - 30, sy + sh + 3, sx + sw*0.4 - 30, sy + sh - 4},
		{"下边 交界右 30pt", sx + sw*0.4 + 30, sy + sh + 3, sx + sw*0.4 + 30, sy + sh - 4},
		{"下边 3/4 处", sx + sw*3/4, sy + sh + 3, sx + sw*3/4, sy + sh - 4},
	} {
		o, i := px(p.ox, p.oy), px(p.ix, p.iy)
		d := far(o, i)
		worst = max(worst, d)
		line("  %s %s / %s / %d", p.name, hex(o), hex(i), d)
	}
	line("  各处最大相差=%d", worst)
	{ // 外框、底板、靶子、面板在窗口服务器里的位置和先后；外框那一圈的截图
		var fid, mid, pidn uint32
		var adrift bool
		var gen int
		on(func() {
			f := a.fuse
			fid, mid, pidn, adrift, gen = f.frameID, f.matID, macos.WindowNumber(a.panel.NativeHandle()), f.adrift, f.mixGen
		})
		for i, w := range macos.WindowStack() {
			for name, id := range map[string]uint32{"外框": fid, "底板": mid, "靶子": w1.ID, "面板": pidn} {
				if w.ID == id {
					line("  叠放 第%d %s 层=%d %+v", i+1, name, w.Layer, w.Frame)
				}
			}
		}
		showsNow := false
		var park uint8
		front := ""
		on(func() {
			showsNow, park = macos.WindowShows(a.fuse.win.NativeHandle()), a.fuse.park
			if fa, ok := a.sys.Frontmost(); ok {
				front = fa.BundleID
			}
		})
		line("  这时 淡出着=%v 换色次数=%d 外框露在屏上=%v 侧脊让开的原因=%04b 前台=%s", adrift, gen, showsNow, park, front)
		// 底板和外框是同一种建法：单取它这个窗口自己的画面，看画出来没有
		if pix, pw, ph := macos.CaptureWindow(mid, sx+sw/2-4, sy+sh/2-4, 8, 8, false); pix != nil && pw*ph > 0 {
			i := (ph/2*pw + pw/2) * 4
			got := ui.Color{R: pix[i], G: pix[i+1], B: pix[i+2], A: pix[i+3]}
			line("  底板自己的画面 中心=%s 不透明度=%d 与主色相差=%d", hex(got), got.A, far(got, set.key))
		} else {
			line("  底板自己的画面 没取到")
		}
		if pix, pw, ph := macos.CaptureRect(sx-fuseRailW-8, sy-fusePad-8, sw+fuseRailW+fuseGap+fuseSpineW+fusePad+16, sh+2*fusePad+16, 0); pix != nil {
			if fh, err := os.Create(out + ".seam.png"); err == nil {
				_ = png.Encode(fh, &image.RGBA{Pix: pix, Stride: pw * 4, Rect: image.Rect(0, 0, pw, ph)})
				_ = fh.Close()
			}
		}
	}

	if os.Getenv("TOSKR_FUSE_NEW_QUICK") != "" { // 只核对进入后的画面（反复跑、看偶发问题用）
		return
	}

	{
		var rz bool
		on(func() { rz = a.panel.IsResizable() })
		line("融合期间面板可拖边缩放=%v（应为 false：它的缩放热区会盖住停靠窗口的右边缘）", rz)
	}

	// 二、窗口自己滑动：外框淡出、原地不动；停稳后在新位置合拢
	railX, railY := float64(stage.X)-fuseRailW/2, float64(stage.Y)+sh/2 // 轨道中段（没有图标的地方）
	railBefore := px(railX, railY)
	_ = syscall.Kill(int(pid), syscall.SIGUSR2)
	type samp struct {
		e      float64
		adrift bool
		frame  mygo.Rectangle
		win    macos.Rect
		rail   ui.Color
		pass   bool
	}
	var all []samp
	t0 := time.Now()
	for time.Since(t0) < 2600*time.Millisecond {
		_, adrift, _, _, fr, _, _ := state()
		r, _ := macos.WindowBounds(w1.ID)
		pass := false
		on(func() { pass = a.fuse != nil && a.fuse.win.IgnoresMouseEvents() })
		all = append(all, samp{e: time.Since(t0).Seconds(), adrift: adrift, frame: fr, win: r, rail: px(railX, railY), pass: pass})
		wait(8)
	}
	first, moveAt, castAt, reformAt, lastMove := all[0], -1.0, -1.0, -1.0, 0.0
	moved, casts := false, 0
	gone, back := -1.0, -1.0 // 轨道那一处的颜色离开 / 回到外框颜色的时刻
	for i, s := range all {
		if s.win != first.win && moveAt < 0 {
			moveAt = s.e
		}
		if i > 0 && s.win != all[i-1].win {
			lastMove = s.e
		}
		if s.adrift && (i == 0 || !all[i-1].adrift) {
			casts++
			if castAt < 0 {
				castAt = s.e
			}
		}
		if !s.adrift && i > 0 && all[i-1].adrift {
			reformAt = s.e
		}
		if s.adrift && i > 0 && all[i-1].adrift && s.frame != all[i-1].frame { // 同一回淡出里外框挪了地方
			moved = true
		}
		if gone < 0 && far(s.rail, railBefore) > 40 {
			gone = s.e
		}
	}
	end := all[len(all)-1]
	endStage := fuseOnScreen(end.frame, fuseStage(end.frame.Width, end.frame.Height))
	for _, s := range all {
		if s.e > lastMove && far(px(float64(endStage.X)-fuseRailW/2, railY), railBefore) < 12 {
			back = s.e
			break
		}
	}
	passMid, passEnd := false, end.pass
	for _, s := range all {
		if s.adrift && s.pass {
			passMid = true
		}
	}
	line("滑动（靶子自己动，没按鼠标）采样=%d 窗口开始动=%.2fs 外框淡出=%.2fs（晚 %.0fms）淡出了 %d 回", len(all), moveAt, castAt, (castAt-moveAt)*1000, casts)
	line("  淡出期间外框位置变过=%v（应为 false）| 轨道那一处的颜色离开外框色=%.2fs | 淡出期间外框不接鼠标=%v", moved, gone, passMid)
	line("  窗口最后一次动=%.2fs 合拢=%.2fs（停稳后 %.0fms）| 合拢后 洞与窗口错位 横=%.0f 纵=%.0f | 外框重新接鼠标=%v | 轨道颜色回来=%v",
		lastMove, reformAt, (reformAt-lastMove)*1000, math.Abs(float64(endStage.X)-end.win.X), math.Abs(float64(endStage.Y)-end.win.Y), !passEnd, back >= 0)

	// 三、按着鼠标键拖（替换「按着」，窗口用辅助功能挪，大小不变）：外框跟到新位置、始终不淡出；松手停稳后拖完
	cur, _ := macos.WindowFrame(w1.ID)
	_, _, _, _, towFrom, _, _ := state()
	held.Store(true)
	_, _ = macos.SetWindowFrame(w1.ID, macos.Rect{X: cur.X + 60, Y: cur.Y + 30, W: cur.W, H: cur.H})
	faded := false
	okTow, dt := until(2, func() bool {
		_, adrift, _, _, fr, _, _ := state()
		faded = faded || adrift
		return fr.X == towFrom.X+60 && fr.Y == towFrom.Y+30
	})
	wait(900)
	_, adrift, _, _, _, _, _ := state()
	faded = faded || adrift
	held.Store(false)
	towing := func() bool { var on bool; mygo.RunOnMain(func() { on = a.fuse != nil && a.fuse.tow.on }); return on }
	okEnd, dt2 := until(3, func() bool { return !towing() })
	line("按着拖 外框跟到新位置=%v（%.0fms）途中淡出过=%v（应为 false）松手后拖完=%v（%.0fms）", okTow, dt*1000, faded, okEnd, dt2*1000)

	// 四、加第二个窗口；换应用（快捷键调的就是这两个函数）
	enter(w2)
	okJoin, _ := until(4, func() bool { _, _, _, _, _, _, n := state(); return n == 2 })
	wait(1200)
	_, _, _, _, _, c0, _ := state()
	on(func() { a.fuseNextApp() })
	okNext, tn := until(3, func() bool {
		_, _, _, _, _, c, _ := state()
		st := macos.WindowStack()
		return c != c0 && len(st) > 0 && func() bool {
			for _, w := range st {
				if w.ID == w1.ID || w.ID == w2.ID {
					return w.ID == c
				}
			}
			return false
		}()
	})
	on(func() { a.fusePrevApp() })
	okPrev, tp := until(3, func() bool { _, _, _, _, _, c, _ := state(); return c == c0 })
	keys := ""
	on(func() {
		st := a.store.Settings()
		keys = hotkeySlots[3].get(st) + " / " + hotkeySlots[4].get(st)
	})
	line("第二个窗口加入=%v | 下一个应用：换过去且在最上面=%v（%.0fms）| 上一个应用：换回来=%v（%.0fms）| 快捷键=%s（注册结果见诊断日志）", okJoin, okNext, tn*1000, okPrev, tp*1000, keys)
	wait(800)

	// 四之二、两个窗口时按着拖：另一个窗口和底板跟着当前窗口走，不留在原处
	{
		_, _, _, _, _, cid, _ := state()
		oid := w1.ID
		if cid == w1.ID {
			oid = w2.ID
		}
		var matID uint32
		on(func() { matID = a.fuse.matID })
		c0, _ := macos.WindowFrame(cid)
		held.Store(true)
		worstO, worstM := 0.0, 0.0
		for i := 1; i <= 8; i++ {
			_, _ = macos.SetWindowFrame(cid, macos.Rect{X: c0.X + float64(i)*30, Y: c0.Y + float64(i)*10, W: c0.W, H: c0.H})
			wait(120)
			cr, _ := macos.WindowBounds(cid)
			or, _ := macos.WindowBounds(oid)
			mr, _ := macos.WindowBounds(matID)
			worstO = max(worstO, math.Abs(or.X-cr.X), math.Abs(or.Y-cr.Y))
			worstM = max(worstM, math.Abs(mr.X-cr.X), math.Abs(mr.Y-cr.Y))
		}
		_, stillAdrift, _, _, _, _, _ := state()
		held.Store(false)
		okRe, _ := until(3, func() bool { _, adrift, _, _, _, _, _ := state(); return !adrift })
		wait(500)
		cr, _ := macos.WindowBounds(cid)
		or, _ := macos.WindowBounds(oid)
		mr, _ := macos.WindowBounds(matID)
		line("两个窗口按着拖（8 步，每步后 120ms 看）仍淡出着=%v | 另一个窗口离当前窗口最远=%.0fpt 底板最远=%.0fpt | 松手合拢=%v 之后另一个窗口错位=%.0f 底板错位=%.0f",
			stillAdrift, worstO, worstM, okRe, max(math.Abs(or.X-cr.X), math.Abs(or.Y-cr.Y)), max(math.Abs(mr.X-cr.X), math.Abs(mr.Y-cr.Y)))
		_, _ = macos.SetWindowFrame(cid, c0)
		until(3, func() bool { _, adrift, _, _, _, _, _ := state(); return !adrift })
		wait(900)
	}

	// 四之三、钩子报的状态：往真的事件文件里记几行（进程号用没在看的那个测试窗口的），看轨道上的状态跟不跟
	{
		_, _, _, _, _, cid, _ := state()
		opid := pid
		if cid == w1.ID {
			opid = pid2
		}
		say := func(ev string) {
			fh, err := os.OpenFile(agentEventsFile(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
			if err != nil {
				return
			}
			_, _ = fmt.Fprintf(fh, "claude %s %d fuse-probe\n", ev, opid)
			_ = fh.Close()
		}
		stOf := func() (st fuseState) {
			on(func() {
				for _, sl := range a.fuse.slots {
					if sl.PID == opid {
						st = a.fuse.stateOf(sl)
					}
				}
			})
			return st
		}
		say("run")
		okRun, dRun := until(7, func() bool { return stOf() == fuseRun })
		say("ask")
		okAsk, dAsk := until(3, func() bool { return stOf() == fuseAsk })
		say("run")
		say("done")
		okDone, dDone := until(3, func() bool { return stOf() == fuseDone })
		say("end")
		okEnd, _ := until(3, func() bool { st := stOf(); return st != fuseDone && st != fuseAsk && st != fuseRun })
		line("钩子状态（真的事件文件，进程归属由后台核）运行中=%v（%.1fs）等你确认=%v（%.2fs）已完成=%v（%.2fs）会话结束后消掉=%v",
			okRun, dRun, okAsk, dAsk, okDone, dDone, okEnd)
	}

	// 五、状态：第一个靶子在后面烧 14 秒 CPU（当前窗口是第二个靶子、它在前台）
	_, _, _, _, _, curNow, _ := state()
	if curNow != w2.ID {
		on(func() { a.fuseNextApp() })
		wait(800)
	}
	_ = macos.RaiseWindow(w2.ID)
	wait(2500)
	self := int32(os.Getpid())
	own := func(sec float64) float64 { // 本进程这段时间的占用（一个核的百分比）
		n0, _ := macos.ProcCPUNanos(self)
		t := time.Now()
		time.Sleep(time.Duration(sec * float64(time.Second)))
		n1, _ := macos.ProcCPUNanos(self)
		return float64(n1-n0) / float64(time.Since(t).Nanoseconds()) * 100
	}
	tm := func(n int, f func()) float64 { // 调一次多少微秒
		t := time.Now()
		for range n {
			f()
		}
		return float64(time.Since(t).Microseconds()) / float64(n)
	}
	line("各项开销（微秒 / 次） 读各屏位置=%.0f Dock 角标=%.0f 屏上窗口叠放=%.0f",
		tm(50, func() { on(func() { fuseDisplays() }) }), tm(3, func() { macos.DockBadges() }), tm(20, func() { macos.WindowStack() }))
	line("融合两个窗口、没有标记时本应用占用=%.2f%%", own(6))
	_ = syscall.Kill(int(pid), syscall.SIGUSR1)
	falseActivity, _ := until(21, func() bool {
		active := false
		on(func() {
			if f := a.fuse; f != nil {
				for _, sl := range f.slots {
					if sl.ID == w1.ID {
						active = f.stateOf(sl) != fuseQuiet
					}
				}
			}
		})
		return active
	})
	line("后台高负载及结束后，无事件时一直空闲=%v", !falseActivity)
	on(func() { a.fusePrevApp() })
	wait(300)
	_ = macos.RaiseWindow(w1.ID)

	// 六、侧脊出屏：把融合挪到侧脊槽位不在任何一块屏上的地方
	var disp []mygo.Rectangle
	var work mygo.Rectangle
	var fr0 mygo.Rectangle
	on(func() {
		disp = fuseDisplays()
		fr0 = a.fuse.frame
		work = fuseWorkArea(mygo.Point{X: fr0.X + fr0.Width/2, Y: fr0.Y + fr0.Height/2})
	})
	home, _ := macos.WindowFrame(w1.ID)
	// 往右一格格找：槽位出屏、但窗口还留在这块屏上的位置
	foundX := -1.0
	for dx := 40.0; dx < 4000; dx += 40 {
		hug := fuseHug(int(home.X+dx), int(home.Y), int(home.W), int(home.H))
		if !fuseSpineShown(fusePanelRect(hug, fuseSpineW, false), disp) {
			foundX = home.X + dx
			break
		}
	}
	if foundX < 0 {
		line("侧脊出屏 没找到能让槽位出屏的位置（各屏=%v）", disp)
	} else {
		_, _ = macos.SetWindowFrame(w1.ID, macos.Rect{X: foundX, Y: home.Y, W: home.W, H: home.H})
		okOff, tOff := until(4, func() bool { _, adrift, _, park, _, _, _ := state(); return !adrift && park&fuseParkOff != 0 })
		wait(300)
		var vis bool
		var openAt mygo.Rectangle
		var matOK, othersOK bool
		on(func() {
			vis = a.panel.IsVisible()
			f := a.fuse
			st := fuseOnScreen(f.frame, fuseStage(f.frame.Width, f.frame.Height))
			if f.mat != nil {
				matOK = f.mat.Bounds() == st
			}
		})
		r2, _ := macos.WindowFrame(w2.ID)
		r1, _ := macos.WindowFrame(w1.ID)
		othersOK = fuseNear(r1, r2)
		on(func() { a.fuseSetOpen(true) })
		wait(500)
		inside := false
		on(func() {
			openAt = a.panel.Bounds()
			inside = fuseInside(openAt, fuseWorkArea(mygo.Point{X: openAt.X + openAt.Width/2, Y: openAt.Y + openAt.Height/2}))
			a.fuseSetOpen(false)
		})
		wait(400)
		line("侧脊出屏 窗口挪到 x=%.0f（可用区 %+v）槽位不在屏上→藏起=%v（%.0fms）面板不可见=%v | 底板跟到舞台=%v 另一个窗口摆到同一处=%v | 这时叫出面板：整个在屏内=%v",
			foundX, work, okOff, tOff*1000, !vis, matOK, othersOK, inside)
		_, _ = macos.SetWindowFrame(w1.ID, home)
		okBack, tBack := until(4, func() bool { _, adrift, parked, _, _, _, _ := state(); return !adrift && !parked })
		wait(300)
		var slotOK bool
		on(func() {
			slotOK = a.panel.Bounds() == fusePanelRect(a.fuse.frame, fuseSpineW, false) && a.panel.IsVisible()
		})
		line("  挪回屏内 侧脊回来=%v（%.0fms）正好在槽位=%v", okBack, tBack*1000, slotOK)
	}

	// 七、退出：都回原位
	on(func() { a.fuseExit("实机核对") })
	wait(800)
	b1, _ := macos.WindowFrame(w1.ID)
	b2, _ := macos.WindowFrame(w2.ID)
	_, statErr := os.Stat(fuseRestorePath())
	line("退出 第一个回原位=%v 第二个回原位=%v 恢复清单已删=%v", fuseNear(b1, o1), fuseNear(b2, o2), os.IsNotExist(statErr))
}
