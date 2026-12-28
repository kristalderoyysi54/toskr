package main

import (
	"cmp"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 融合布局实机核对（开发用）：TOSKR_FUSE_CHECK=<报告文件> TOSKR_FUSE_TARGET=<靶子进程 pid> 启动应用；
// 可选 TOSKR_FUSE_OTHER=<另一个靶子进程 pid>，充当「第三个应用」。
// go test 的进程没有辅助功能授权，读写别的应用窗口只能在已授权的应用里核对。
// 走的是正式的进入 / 展开 / 收回 / 退出流程，只动靶子进程的窗口，核对完放回原位，应用照常运行；
// 没设这两个环境变量时什么都不做。正式版一律不响应：别的进程带上环境变量就能启动它，借它的辅助功能和录屏授权挪窗口、截屏。
func (a *app) runFuseCheckIfAsked() {
	if released() {
		return
	}
	if out := os.Getenv("TOSKR_TINT_SURVEY"); out != "" && a.panel != nil {
		go runTintSurvey(out)
		return
	}
	if out := os.Getenv("TOSKR_DOT_CHECK"); out != "" && a.panel != nil {
		go runDotCheck(out)
		return
	}
	if out := os.Getenv("TOSKR_STATUS_SURVEY"); out != "" && a.panel != nil {
		go runStatusSurvey(out)
		return
	}
	if out := os.Getenv("TOSKR_OFFSCREEN_CHECK"); out != "" {
		go a.runOffscreenCheck(out)
		return
	}
	if out := os.Getenv("TOSKR_FUSE_NEW"); out != "" && a.panel != nil {
		pid, _ := strconv.Atoi(os.Getenv("TOSKR_FUSE_TARGET"))
		pid2, _ := strconv.Atoi(os.Getenv("TOSKR_FUSE_OTHER"))
		go a.runFuseEdgeCheck(out, int32(pid), int32(pid2))
		return
	}
	if out := os.Getenv("TOSKR_SPLIT_CHECK"); out != "" && a.panel != nil {
		runs, _ := strconv.Atoi(os.Getenv("TOSKR_SPLIT_RUNS"))
		go a.runSplitCheck(out, max(1, cmp.Or(runs, 10)))
		return
	}
	if out := os.Getenv("TOSKR_WIN_HAMMER"); out != "" {
		id, _ := strconv.Atoi(os.Getenv("TOSKR_WIN_HAMMER_ID"))
		go runWinHammer(out, uint32(id))
		return
	}
	out := os.Getenv("TOSKR_FUSE_CHECK")
	pid, _ := strconv.Atoi(os.Getenv("TOSKR_FUSE_TARGET"))
	if out == "" || pid <= 0 || a.panel == nil {
		return
	}
	go a.runFuseCheck(out, int32(pid))
}

func (a *app) runFuseCheck(out string, pid int32) {
	var b strings.Builder
	line := func(f string, args ...any) { fmt.Fprintf(&b, f+"\n", args...) }
	defer func() {
		line("结束")
		_ = os.WriteFile(out, []byte(b.String()), 0o600)
		diag.Push("融合: 实机核对完成，报告已写出")
	}()
	wait := func(ms int) { time.Sleep(time.Duration(ms) * time.Millisecond) }
	on := func(f func()) { mygo.RunOnMain(f) }
	fused := func() (f *fusion) { on(func() { f = a.fuse }); return }
	until := func(ok func() bool) bool { // 最多等 4 秒
		for range 40 {
			if ok() {
				return true
			}
			wait(100)
		}
		return ok()
	}
	shot := func(fr mygo.Rectangle, name string) {
		if !macos.ScreenCaptureAllowed() {
			return
		}
		pix, pw, ph := macos.CaptureRect(float64(fr.X-8), float64(fr.Y-8), float64(fr.Width+16), float64(fr.Height+16), 0)
		if pix == nil {
			line("截图 %s 失败", name)
			return
		}
		if f, err := os.Create(out + name); err == nil {
			_ = png.Encode(f, &image.RGBA{Pix: pix, Stride: pw * 4, Rect: image.Rect(0, 0, pw, ph)})
			_ = f.Close()
		}
	}

	wait(1500) // 等面板显示稳定
	line("授权 辅助功能=%v 屏幕录制=%v 系统深色=%v", macos.AXTrusted(false), macos.ScreenCaptureAllowed(), macos.SystemDark())
	var target macos.Win
	for _, w := range macos.Windows() {
		if w.PID == pid {
			target = w
			break
		}
	}
	if target.ID == 0 {
		line("失败 没找到靶子窗口 pid=%d", pid)
		return
	}
	origin, err := macos.WindowFrame(target.ID)
	line("靶子 id=%d bundle=%q 原位=%+v err=%v", target.ID, target.Bundle, origin, err)
	if err != nil {
		return
	}

	var before mygo.Rectangle
	var beforeShown bool
	var panelNum uint32
	var setBefore any
	on(func() {
		before, beforeShown = a.panel.Bounds(), a.panel.IsVisible()
		panelNum = macos.WindowNumber(a.panel.NativeHandle())
		setBefore = a.store.Settings()
	})
	line("面板 进入前 位置=%+v 显示=%v", before, beforeShown)

	enter := func() *fusion {
		on(func() {
			a.target = macos.FrontApp{PID: pid, BundleID: target.Bundle, Name: target.App}
			a.fuseEnterTarget()
		})
		if !until(func() bool { return fused() != nil }) {
			line("失败 没有进入融合")
			return nil
		}
		wait(500)
		return fused()
	}
	order := func(tag string, frameNum uint32) {
		pos, layer := map[uint32]int{}, map[uint32]int32{}
		for i, w := range macos.WindowStack() {
			pos[w.ID], layer[w.ID] = i, w.Layer
		}
		at := func(id uint32) string {
			i, ok := pos[id]
			if !ok {
				return "不在屏上"
			}
			return fmt.Sprintf("第%d层级%d", i, layer[id])
		}
		_, pOK := pos[panelNum]
		line("叠放（%s）面板=%s 外框=%s 靶子=%s 面板在靶子上面=%v", tag, at(panelNum), at(frameNum), at(target.ID), pOK && pos[panelNum] < pos[target.ID])
	}

	// 菜单栏右半段（进入前）
	bar := func(name string) {
		d := mygo.Screen.DisplayNearestPoint(mygo.Point{X: int(origin.X), Y: int(origin.Y)}).Bounds
		pix, pw, ph := macos.CaptureRect(float64(d.X+d.Width-700), float64(d.Y), 700, 34, 0)
		if pix == nil {
			return
		}
		if f, err := os.Create(out + name); err == nil {
			_ = png.Encode(f, &image.RGBA{Pix: pix, Stride: pw * 4, Rect: image.Rect(0, 0, pw, ph)})
			_ = f.Close()
		}
	}
	bar(".bar0.png")

	// 一、进入 → 展开 → 收回 → 退出（放回原位）
	f := enter()
	if f == nil {
		return
	}
	var fr, panelNow mygo.Rectangle
	var frameNum uint32
	var placed macos.Rect
	var ignores, focused bool
	on(func() {
		fr, placed = f.win.Bounds(), f.seen
		frameNum = macos.WindowNumber(f.win.NativeHandle())
		ignores = macos.WindowIgnoresMouse(f.win.NativeHandle())
		panelNow, focused = a.panel.Bounds(), a.panel.IsFocused()
	})
	stage := fuseRectOf(fuseOnScreen(fr, fuseStage(fr.Width, fr.Height)))
	now, _ := macos.WindowFrame(target.ID)
	line("进入 外框=%+v 等于算出的=%v 舞台=%+v 窗口实际=%+v 在舞台=%v 记的位置相符=%v", fr, fr == f.frame, stage, now, fuseNear(now, stage), fuseNear(now, placed))
	slot := fusePanelRect(fr, before.Width, false)
	line("侧脊 要求=%+v 实际=%+v 一致=%v 面板拿着键盘=%v", slot, panelNow, panelNow == slot, focused)
	line("恢复清单 条数=%d", len(loadFuseRestore(fuseRestorePath())))
	order("进入后", frameNum)
	front, _ := macos.Frontmost()
	line("前台应用 pid=%d 是靶子=%v", front.PID, front.PID == pid)
	cx, cy := macos.CursorLocation()
	inFrame := int(cx) >= fr.X && int(cx) < fr.X+fr.Width && int(cy) >= fr.Y && int(cy) < fr.Y+fr.Height
	inStage := cx >= stage.X && cx < stage.X+stage.W && cy >= stage.Y && cy < stage.Y+stage.H
	line("鼠标穿透 光标在外框内=%v 在舞台内=%v 外框此刻穿透=%v 相符=%v", inFrame, inStage, ignores, ignores == !(inFrame && !inStage))
	shot(fr, ".spine.png")

	// 取色：外框的颜色应等于窗口上沿在屏幕上的颜色（接缝两侧的实际像素相同）；靶子换底色后外框跟着变
	seam := func(tag string) {
		var tint ui.Color
		var tinted bool
		on(func() {
			if a.fuse != nil {
				tint, tinted = a.fuse.cur.tint, a.fuse.cur.tinted
			}
		})
		var win macos.Rect
		for _, w := range macos.WindowStack() {
			if w.ID == target.ID {
				win = w.Frame
			}
		}
		t0 := time.Now()
		set, ok := fuseSampleTint(target.ID, win)
		direct := set.key
		ms := float64(time.Since(t0).Microseconds()) / 1000
		// 屏幕上合成后的画面：窗口上沿上下各 6pt、宽 20pt 的一小块，逐行取平均
		pix, pw, ph := macos.CaptureRect(win.X+win.W/2-10, win.Y-6, 20, 12, 0)
		if pix == nil {
			line("取色（%s）截不到屏", tag)
			return
		}
		row := func(y int) (c [3]int) {
			for x := range pw {
				for j := range 3 {
					c[j] += int(pix[(y*pw+x)*4+j])
				}
			}
			for j := range 3 {
				c[j] /= pw
			}
			return c
		}
		var rows []string
		for y := range ph {
			c := row(y)
			rows = append(rows, fmt.Sprintf("%02x%02x%02x", c[0], c[1], c[2]))
		}
		above, below, diff := row(ph*2/12), row(ph*10/12), 0
		for j := range 3 {
			diff = max(diff, above[j]-below[j], below[j]-above[j])
		}
		line("取色（%s）已取=%v 外框=#%02x%02x%02x 直接取=#%02x%02x%02x ok=%v %.1fms | 屏幕上 外框一侧=#%s 窗口一侧=#%s 最大相差=%d",
			tag, tinted, tint.R, tint.G, tint.B, direct.R, direct.G, direct.B, ok, ms, rows[ph*2/12], rows[ph*10/12], diff)
		line("  各边分段 上%d 右%d 下%d 左%d", len(set.edge[fuseEdgeTop]), len(set.edge[fuseEdgeRight]), len(set.edge[fuseEdgeBottom]), len(set.edge[fuseEdgeLeft]))
		line("  自上而下逐行 %s", strings.Join(rows, " "))
		// 收着的侧脊：左边不该有影子落在窗口上（紧挨侧脊的窗口像素与远处的相同），侧脊自己与外框同色
		var sp mygo.Rectangle
		on(func() { sp = a.panel.Bounds() })
		y := float64(sp.Y + sp.Height*3/4)
		at := func(x float64) (c [3]int) {
			p, w, h := macos.CaptureRect(x, y, 1, 1, 0)
			if p == nil {
				return c
			}
			i := (h/2*w + w/2) * 4
			return [3]int{int(p[i]), int(p[i+1]), int(p[i+2])}
		}
		far := func(a, b [3]int) (d int) {
			for j := range 3 {
				d = max(d, a[j]-b[j], b[j]-a[j])
			}
			return d
		}
		line("  侧脊 紧挨它的窗口像素与远处相差=%d 侧脊底色与外框相差=%d 侧脊左沿一线与外框相差=%d",
			far(at(float64(sp.X)-2), at(float64(sp.X)-60)), far(at(float64(sp.X)+4), above), far(at(float64(sp.X)), above))
	}
	wait(1500) // 摆好后的那一次取色和渐变都走完
	seam("进入后")
	// 窗口的影子：外框在窗口上面时盖住了它；窗口被叫到外框上面（用户点进应用）之后，影子落在外框上
	halo := func(tag string) {
		var win macos.Rect
		pos := map[uint32]int{}
		for i, w := range macos.WindowStack() {
			pos[w.ID] = i
			if w.ID == target.ID {
				win = w.Frame
			}
		}
		px := func(x, y float64) [3]int {
			p, w, h := macos.CaptureRect(x, y, 1, 1, 0)
			if p == nil {
				return [3]int{}
			}
			i := (h/2*w + w/2) * 4
			return [3]int{int(p[i]), int(p[i+1]), int(p[i+2])}
		}
		ref := px(float64(fr.X)+4, win.Y+win.H/2) // 轨道最左边：离窗口最远的外框像素
		far := func(c [3]int) (d int) {
			for j := range 3 {
				d = max(d, c[j]-ref[j], ref[j]-c[j])
			}
			return d
		}
		var below, left []string
		for _, d := range []float64{1, 3, 5} {
			below = append(below, strconv.Itoa(far(px(win.X+win.W/2, win.Y+win.H+d))))
		}
		for _, d := range []float64{1, 4, 10, 20, 36} {
			left = append(left, strconv.Itoa(far(px(win.X-d, win.Y+win.H*0.75))))
		}
		line("影子（%s）外框在窗口上面=%v | 窗口下方 1/3/5pt 处与外框底色相差=%s | 窗口左侧 1/4/10/20/36pt 处相差=%s",
			tag, pos[frameNum] < pos[target.ID], strings.Join(below, "/"), strings.Join(left, "/"))
	}
	halo("进入后")
	_ = macos.RaiseWindow(target.ID) // 相当于用户点了一下应用：系统把它提到同层最前
	wait(500)
	halo("窗口被叫到前面之后")
	shot(fr, ".raised.png")
	// 侧脊展开拿过键盘、再点回应用：这条路上窗口也会被提到前面
	on(func() { a.fuseSetOpen(true); a.panel.Focus() })
	wait(400)
	_ = macos.RaiseWindow(target.ID)
	wait(500)
	on(func() { a.fuseSetOpen(false) })
	wait(400)
	halo("面板拿过键盘、再点回应用之后")
	bar(".bar1.png") // 取了几次色之后的菜单栏：与进入前那张对比，看系统有没有亮出「正在录屏」的标记
	if os.Getenv("TOSKR_FUSE_FLAT") != "" {
		for _, tag := range []string{"靶子换成米白", "靶子换回蓝色"} {
			var was ui.Color
			on(func() { was = a.fuse.cur.tint })
			t0 := time.Now()
			_ = syscall.Kill(int(pid), syscall.SIGUSR1)
			wait(600)                       // 靶子换色有一小段过渡
			on(func() { a.fuseResample() }) // 不定时取色：应用自己换了颜色要用户叫「重新取色」
			followed := until(func() (ok bool) {
				on(func() { ok = a.fuse != nil && !fuseColorNear(a.fuse.cur.tint, was, 16) })
				return
			})
			line("%s 外框跟着换了=%v 用时=%.1fs", tag, followed, time.Since(t0).Seconds())
			wait(900) // 渐变走完
			seam(tag)
			shot(fr, "."+map[string]string{"靶子换成米白": "light", "靶子换回蓝色": "blue"}[tag]+".png")
		}
	}

	// 窗口自己滑动（靶子收到 SIGUSR2：0.8 秒内以 500pt/s 滑出 400pt，停 0.4 秒，再以 1500pt/s 滑回），模拟被拖着走：
	// 同一份窗口服务器快照里比外框的洞和窗口差多少——差的就是拖动时看得见的错位
	if os.Getenv("TOSKR_FUSE_SLIDE") != "" {
		_ = syscall.Kill(int(pid), syscall.SIGUSR2)
		midNote, maxNote := "", ""
		type samp struct{ e, d, sp float64 } // 采样时刻（秒）、洞与窗口的错位（横纵里大的那个）、侧脊与外框的错位
		var all []samp
		var spine float64
		moved := 0
		var prev macos.Rect
		t0 := time.Now()
		for time.Since(t0) < 2300*time.Millisecond {
			var fw, tg, pn macos.Rect
			for _, w := range macos.WindowStack() {
				switch w.ID {
				case frameNum:
					fw = w.Frame
				case target.ID:
					tg = w.Frame
				case panelNum:
					pn = w.Frame
				}
			}
			if tg != prev {
				moved++
			}
			if e := time.Since(t0).Seconds(); e > 0.95 && e < 1.15 && midNote == "" { // 滑到头停着的那一段：侧脊实际在哪、算出来该在哪
				var real, want mygo.Rectangle
				var open, parked bool
				on(func() {
					real, want = a.panel.Bounds(), a.fusePanelBounds()
					open, parked = a.fuse.open, a.fuse.parked
				})
				midNote = fmt.Sprintf("外框=%+v 面板窗口=%+v 面板自报=%+v 算出来=%+v 展开=%v 让开=%v 屏幕可用区=%+v", fw, pn, real, want, open, parked,
					mygo.Screen.DisplayNearestPoint(mygo.Point{X: int(fw.X + fw.W/2), Y: int(fw.Y + fw.H/2)}).WorkArea)
			}
			prev = tg
			sp := -1.0
			if pn.W > 0 {
				sp = max(math.Abs(pn.X+pn.W+fusePad-(fw.X+fw.W)), math.Abs(pn.Y-fusePad-fw.Y))
				if sp > spine { // 错得最远的那一下：外框和侧脊在窗口服务器里各在哪
					maxNote = fmt.Sprintf("%.2fs 外框=%+v 侧脊=%+v 横差=%.0f 纵差=%.0f", time.Since(t0).Seconds(), fw, pn, pn.X+pn.W+fusePad-(fw.X+fw.W), pn.Y-fusePad-fw.Y)
				}
				spine = max(spine, sp)
			}
			all = append(all, samp{time.Since(t0).Seconds(), max(math.Abs(fw.X+fuseRailW-tg.X), math.Abs(fw.Y+fusePad-tg.Y)), sp})
			time.Sleep(4 * time.Millisecond)
		}
		stat := func(from, to float64) string { // 这段时间里错位的中位数 / 95 分位 / 最大
			var ds []float64
			for _, s := range all {
				if s.e >= from && s.e < to {
					ds = append(ds, s.d)
				}
			}
			if len(ds) == 0 {
				return "无采样"
			}
			sort.Float64s(ds)
			return fmt.Sprintf("中位=%.0f 95分位=%.0f 最大=%.0f（%d 个）", ds[len(ds)/2], ds[len(ds)*95/100], ds[len(ds)-1], len(ds))
		}
		line("跟随（窗口自己滑动）采样=%d 其中窗口在动=%d 侧脊与外框最大错位=%.0f", len(all), moved, spine)
		line("  500pt/s：起步 0.15 秒内 %s | 之后 %s", stat(0, 0.15), stat(0.15, 0.8))
		line("  1500pt/s：起步 0.1 秒内 %s | 之后 %s", stat(1.2, 1.3), stat(1.3, 1.2+400.0/1500))
		var sps []string
		for i, s := range all {
			if s.sp != 0 && (i == 0 || all[i-1].sp == 0 || i%6 == 0) {
				sps = append(sps, fmt.Sprintf("%.2fs=%.0f", s.e, s.sp))
			}
		}
		line("  侧脊错位不为 0 的时刻（-1 = 面板不在屏上）：%s", strings.Join(sps, " "))
		line("  滑到头时 %s", midNote)
		line("  侧脊错得最远时 %s | 各屏=%s", maxNote, func() (ds string) {
			on(func() {
				for _, d := range mygo.Screen.Displays() {
					ds += fmt.Sprintf(" %+v", d.Bounds)
				}
			})
			return
		}())
		t1 := time.Now()
		for range 400 {
			macos.WindowBounds(target.ID)
		}
		line("  问一次窗口位置=%.0f 微秒", float64(time.Since(t1).Microseconds())/400)
		var fw, tg macos.Rect
		for _, w := range macos.WindowStack() {
			switch w.ID {
			case frameNum:
				fw = w.Frame
			case target.ID:
				tg = w.Frame
			}
		}
		fused := false
		on(func() { fused = a.fuse != nil })
		line("  停下后 洞与窗口错位 横=%.0f 纵=%.0f 仍在融合=%v 外框=%+v", math.Abs(fw.X+fuseRailW-tg.X), math.Abs(fw.Y+fusePad-tg.Y), fused, fw)
	}

	// 第三个应用到前台再回来：侧脊让开又回来；外框跟着停靠的窗口回到第三个应用的窗口之上
	if other, _ := strconv.Atoi(os.Getenv("TOSKR_FUSE_OTHER")); other > 0 {
		var ow macos.Win
		for _, w := range macos.Windows() {
			if w.PID == int32(other) {
				ow = w
				break
			}
		}
		pos := func() map[uint32]int {
			m := map[uint32]int{}
			for i, w := range macos.WindowStack() {
				m[w.ID] = i + 1
			}
			return m
		}
		err := macos.RaiseWindow(ow.ID)
		wait(800)
		p := pos()
		parked := false
		on(func() { parked = a.fuse != nil && a.fuse.parked })
		line("第三个应用置前 err=%v 它在靶子之上=%v 侧脊让开=%v 面板在屏上=%v", err, p[ow.ID] < p[target.ID], parked, p[panelNum] != 0)
		line("  第三个应用的窗口整个在洞里：外框不用让，仍高一层=%v（第三个应用窗口=第%d 外框=第%d 靶子=第%d）",
			p[frameNum] < p[ow.ID], p[ow.ID], p[frameNum], p[target.ID])
		// 把它挪到压住外框左边（一半在外框外）：外框应退到它下面、仍在靶子上面
		was := ow.Frame
		_, e2 := macos.SetWindowFrame(ow.ID, macos.Rect{X: float64(fr.X) - 200, Y: was.Y, W: was.W, H: was.H})
		wait(500)
		p = pos()
		line("  第三个应用的窗口压到外框的边上 挪窗口err=%v 外框让到它下面=%v 仍在靶子上面=%v（第三个应用窗口=第%d 外框=第%d 靶子=第%d）",
			e2, p[frameNum] > p[ow.ID], p[frameNum] < p[target.ID], p[ow.ID], p[frameNum], p[target.ID])
		shot(fr, ".other.png")
		err = macos.RaiseWindow(target.ID)
		wait(800)
		p = pos()
		on(func() { parked = a.fuse != nil && a.fuse.parked })
		line("靶子回到前台 err=%v 靶子在第三个应用之上=%v 外框在第三个应用之上=%v 侧脊回来=%v 面板在屏上=%v 仍在融合=%v",
			err, p[target.ID] < p[ow.ID], p[frameNum] != 0 && p[frameNum] < p[ow.ID], !parked, p[panelNum] != 0, fused() != nil)
		order("第三个应用来回之后", frameNum)
	}
	wait(1200) // 过了刚摆好的头几拍：停靠位置应等于窗口服务器看到的
	var settled macos.Rect
	on(func() {
		if a.fuse != nil {
			settled = a.fuse.seen
		}
	})
	for _, w := range macos.WindowStack() {
		if w.ID == target.ID {
			line("停稳后 记的停靠位置=%+v 窗口服务器=%+v 相符=%v 仍在融合=%v", settled, w.Frame, fuseNear(settled, w.Frame), fused() != nil)
		}
	}

	on(func() { a.fuseSetOpen(true) })
	wait(500)
	var openNow mygo.Rectangle
	var panelW int
	on(func() {
		openNow = a.panel.Bounds()
		panelW, _ = panelSize(a.store.Settings())
	})
	want := fusePanelRect(fr, panelW, true)
	line("展开 要求=%+v 实际=%+v 一致=%v", want, openNow, openNow == want)
	order("展开后", frameNum)
	shot(fr, ".open.png")
	// 轮询在跑：展开着且光标没进过面板，不应自己收回；窗口没动，不应退出
	wait(1200)
	stillOpen := false
	on(func() { stillOpen = a.fuse != nil && a.fuse.open })
	line("展开 1.2 秒后仍展开=%v", stillOpen)
	on(func() { a.fuseSetOpen(false) })
	wait(400)
	on(func() { panelNow = a.panel.Bounds() })
	line("收回 实际=%+v 一致=%v", panelNow, panelNow == slot)

	on(func() { a.fuseExit("实机核对") })
	gone := until(func() (ok bool) { on(func() { ok = a.fuse == nil && !a.fuseGiving }); return })
	wait(400)
	back, _ := macos.WindowFrame(target.ID)
	var after mygo.Rectangle
	var afterShown, same bool
	on(func() {
		after, afterShown = a.panel.Bounds(), a.panel.IsVisible()
		same = reflect.DeepEqual(setBefore, a.store.Settings())
	})
	_, statErr := os.Stat(fuseRestorePath())
	_, frameOn := macos.WindowOwner(frameNum)
	line("退出 完成=%v 窗口=%+v 回到原位=%v 恢复清单已删=%v 外框已关=%v", gone, back, fuseNear(back, origin), os.IsNotExist(statErr), !frameOn)
	line("面板 退出后 位置=%+v 与进入前一致=%v 显示=%v 与进入前一致=%v 设置一字未变=%v", after, after == before, afterShown, afterShown == beforeShown, same)

	// 二、进入后把窗口挪走并改了大小（这里用辅助功能挪，等同用户拖动 / 缩放）：融合跟着走、外框重新围住它，不分开；退出时仍回到进融合前的原位
	if f = enter(); f == nil {
		return
	}
	dragged := macos.Rect{X: origin.X + 260, Y: origin.Y - 180, W: 900, H: 560}
	_, err = macos.SetWindowFrame(target.ID, dragged)
	wait(1200)
	var hole macos.Rect
	still := false
	on(func() {
		if still = a.fuse != nil; still {
			hole = a.fuse.stage
		}
	})
	var fw, tg macos.Rect
	for _, w := range macos.WindowStack() {
		switch w.ID {
		case macos.WindowNumber(f.win.NativeHandle()):
			fw = w.Frame
		case target.ID:
			tg = w.Frame
		}
	}
	line("挪走并改大小 挪窗口err=%v 仍在融合=%v 窗口=%+v 舞台=%+v 洞正好围住窗口=%v 外框窗口=%+v 等于围住窗口的外框=%v",
		err, still, tg, hole, fuseNear(tg, hole), fw, fuseNear(fw, fuseRectOf(fuseHug(int(tg.X), int(tg.Y), int(tg.W), int(tg.H)))))
	shot(mygo.Rectangle{X: int(fw.X) - 20, Y: int(fw.Y) - 20, Width: int(fw.W) + 40, Height: int(fw.H) + 40}, ".moved.png")
	on(func() { a.fuseExit("核对") })
	gone = until(func() (ok bool) { on(func() { ok = a.fuse == nil && !a.fuseGiving }); return })
	wait(300)
	back, _ = macos.WindowFrame(target.ID)
	_, statErr = os.Stat(fuseRestorePath())
	on(func() { after = a.panel.Bounds() })
	line("  之后退出 完成=%v 回到进融合前的原位=%v 恢复清单已删=%v 面板回到进入前=%v", gone, fuseNear(back, origin), os.IsNotExist(statErr), after == before)

	// 二之二、多个窗口：拖进来、加入、叠放、滑动时跟不跟得上、轨道切换、认 ⌘Tab、分离、全部退出
	if p3, _ := strconv.Atoi(os.Getenv("TOSKR_FUSE_THIRD")); p3 > 0 {
		p2, _ := strconv.Atoi(os.Getenv("TOSKR_FUSE_OTHER"))
		a.runFuseMultiCheck(line, shot, target, int32(p3), int32(p2))
	}

	// 三、没放回的清单在启动时放回：进入后直接留清单、关外框，模拟崩溃；再跑恢复
	if f = enter(); f == nil {
		return
	}
	on(func() {
		f.win.Close()
		a.fuse = nil
		a.fuseReleasePanel(f)
	})
	restored, total := fuseRecover(sysFuseHost{}, fuseRestorePath(), func(string) {})
	wait(300)
	back, _ = macos.WindowFrame(target.ID)
	_, statErr = os.Stat(fuseRestorePath())
	line("启动恢复 放回=%d/%d 回到原位=%v 恢复清单已删=%v", restored, total, fuseNear(back, origin), os.IsNotExist(statErr))
}

// runTintSurvey（开发用）：TOSKR_TINT_SURVEY=<报告文件>。屏上每个标准窗口的四条边各取一次色，不挪窗口。
// 报告里只有应用标识、窗口大小、颜色、占比和耗时——没有标题，没有像素。用来定「取哪条边、要不要连下面一起合成」。
func runTintSurvey(out string) {
	var b strings.Builder
	defer func() { _ = os.WriteFile(out, []byte(b.String()), 0o600) }()
	time.Sleep(1500 * time.Millisecond)
	fmt.Fprintf(&b, "授权 辅助功能=%v 屏幕录制=%v\n", macos.AXTrusted(false), macos.ScreenCaptureAllowed())
	if !macos.ScreenCaptureAllowed() {
		return
	}
	names := [...]string{"上", "右", "下", "左"}
	for _, w := range macos.Windows() {
		fmt.Fprintf(&b, "%s %.0f×%.0f\n", w.Bundle, w.Frame.W, w.Frame.H)
		for edge, name := range names {
			r, ok := fuseEdgeStrip(w.Frame, edge)
			if !ok {
				continue
			}
			fmt.Fprintf(&b, "  %s", name)
			for _, below := range []bool{false, true} {
				t := time.Now()
				pix, _, _ := macos.CaptureWindow(w.ID, r.X, r.Y, r.W, r.H, below)
				ms := float64(time.Since(t).Microseconds()) / 1000
				c, share, alpha, ok := fuseEdgeColor(pix)
				if !ok {
					fmt.Fprintf(&b, " | 合成=%v 没取到 %.1fms", below, ms)
					continue
				}
				fmt.Fprintf(&b, " | 合成=%v #%02x%02x%02x 占%.0f%% 不透明%.2f %.1fms", below, c.R, c.G, c.B, share*100, alpha, ms)
			}
			b.WriteString("\n")
		}
	}
}

// runDotCheck（开发用）：TOSKR_DOT_CHECK=<文件名前缀>。取一次窗口的边缘色之后，隔 3 / 8 / 15 / 30 秒各截一次菜单栏右端，
// 看系统的「正在录屏」标记亮多久（每次截菜单栏本身也算一次取图，所以每张看到的是上一次取图留下的）。
func runDotCheck(out string) {
	time.Sleep(20 * time.Second) // 启动后先静置：之前的取图留下的标记先灭掉
	bar := func(name string) {
		d := mygo.Screen.PrimaryDisplay().Bounds
		pix, pw, ph := macos.CaptureRect(float64(d.X+d.Width-240), float64(d.Y), 240, 34, 0)
		if pix == nil {
			return
		}
		if f, err := os.Create(out + name); err == nil {
			_ = png.Encode(f, &image.RGBA{Pix: pix, Stride: pw * 4, Rect: image.Rect(0, 0, pw, ph)})
			_ = f.Close()
		}
	}
	if ws := macos.Windows(); len(ws) > 0 {
		_, ok := fuseSampleTint(ws[0].ID, ws[0].Frame)
		_ = os.WriteFile(out+".txt", []byte(fmt.Sprintf("取色 ok=%v\n", ok)), 0o600)
	}
	for i, gap := range []int{3, 8, 15, 30} {
		time.Sleep(time.Duration(gap) * time.Second)
		bar(fmt.Sprintf(".%d-after%ds.png", i, gap))
	}
	_ = os.WriteFile(out+".done", nil, 0o600)
}

// runFuseMultiCheck（开发用）：多窗口那部分的实机核对。first 是第一个靶子，pid3 / pid2 是另外两个靶子进程。
// 鼠标不动真的：「按着鼠标键」和「光标在哪」用测试替换，窗口用辅助功能挪（等同用户拖动）或让靶子自己滑。
func (a *app) runFuseMultiCheck(line func(string, ...any), shot func(mygo.Rectangle, string), first macos.Win, pid3, pid2 int32) {
	wait := func(ms int) { time.Sleep(time.Duration(ms) * time.Millisecond) }
	on := func(f func()) { mygo.RunOnMain(f) }
	until := func(ok func() bool) bool {
		for range 40 {
			if ok() {
				return true
			}
			wait(100)
		}
		return ok()
	}
	winOf := func(p int32) (w macos.Win) {
		for _, x := range macos.Windows() {
			if x.PID == p {
				return x
			}
		}
		return
	}
	slots := func() (n int) {
		on(func() {
			if a.fuse != nil {
				n = len(a.fuse.slots)
			}
		})
		return
	}
	curID := func() (id uint32) {
		on(func() {
			if a.fuse != nil {
				id = a.fuse.cur.ID
			}
		})
		return
	}
	w3, w2 := winOf(pid3), winOf(pid2)
	if w3.ID == 0 || w2.ID == 0 {
		line("多窗口 失败 没找到另外两个靶子窗口")
		return
	}
	o1, _ := macos.WindowFrame(first.ID)
	o3, _ := macos.WindowFrame(w3.ID)
	o2, _ := macos.WindowFrame(w2.ID)
	var held atomic.Bool
	var fake atomic.Pointer[mygo.Point]
	oDown, oCursor := fuseMouseDown, fuseCursor
	on(func() {
		fuseMouseDown = func() bool { return held.Load() || oDown() }
		fuseCursor = func() mygo.Point {
			if p := fake.Load(); p != nil {
				return *p
			}
			return oCursor()
		}
	})
	defer on(func() { fuseMouseDown, fuseCursor = oDown, oCursor })
	dragOnto := func(id uint32, from macos.Rect, zone func() mygo.Rectangle, tag string) (seen, over bool) {
		held.Store(true)
		wait(250) // 按下那一拍：记下各个窗口在哪
		_, _ = macos.SetWindowFrame(id, macos.Rect{X: from.X + 90, Y: from.Y + 50, W: from.W, H: from.H})
		wait(250)
		on(func() { seen = a.fdrag.id == id })
		z := zone()
		fake.Store(&mygo.Point{X: z.X + z.Width/2, Y: z.Y + z.Height/2})
		wait(400)
		on(func() { over = a.fdrag.over() })
		shot(mygo.Rectangle{X: z.X - 30, Y: z.Y - 10, Width: z.Width + 60, Height: min(z.Height, 620) + 20}, tag)
		held.Store(false)
		wait(250)
		fake.Store(nil)
		return
	}

	// 1. 没开融合：窗口拖到面板上松手 = 开融合，原位是开始拖的地方
	var panelAt mygo.Rectangle
	on(func() { panelAt = a.panel.Bounds() })
	seen, over := dragOnto(w2.ID, o2, func() mygo.Rectangle { return panelAt }, ".droppanel.png")
	began := until(func() bool { return slots() == 1 })
	wait(600)
	var origin macos.Rect
	var stage macos.Rect
	on(func() {
		if a.fuse != nil {
			origin, stage = a.fuse.cur.Origin, a.fuse.stage
		}
	})
	now, _ := macos.WindowFrame(w2.ID)
	line("拖进来（没开融合）认出被拖的窗口=%v 到面板上出提示=%v 松手后开了融合=%v 原位是开始拖的地方=%v 窗口在舞台=%v", seen, over, began, fuseNear(origin, o2), fuseNear(now, stage))
	on(func() { a.fuseExit("核对") })
	gone := until(func() (ok bool) { on(func() { ok = a.fuse == nil && !a.fuseGiving }); return })
	wait(300)
	now, _ = macos.WindowFrame(w2.ID)
	line("  退出 完成=%v 回到开始拖的地方=%v", gone, fuseNear(now, o2))

	// 2. 两个窗口叠在一起
	enter := func(w macos.Win) {
		on(func() {
			a.target = macos.FrontApp{PID: w.PID, BundleID: w.Bundle, Name: w.App}
			a.fuseEnterTarget()
		})
	}
	enter(first)
	if !until(func() bool { return slots() == 1 }) {
		line("多窗口 失败 没有进入融合")
		return
	}
	wait(500)
	enter(w3)
	joined := until(func() bool { return slots() == 2 })
	wait(1300)
	var f *fusion
	var frameNum, matNum uint32
	var frame mygo.Rectangle
	on(func() {
		if f = a.fuse; f != nil {
			stage, frameNum, matNum, frame = f.stage, f.frameID, f.matID, f.frame
		}
	})
	if f == nil {
		line("多窗口 失败 融合没开着")
		return
	}
	rects := func() (fw, tg, ot, mt macos.Rect, pos map[uint32]int) {
		pos = map[uint32]int{}
		cur := f.curID.Load()
		for i, w := range macos.WindowStack() {
			pos[w.ID] = i
			switch {
			case w.ID == frameNum:
				fw = w.Frame
			case w.ID == matNum:
				mt = w.Frame
			case w.ID == cur:
				tg = w.Frame
			case w.ID == first.ID || w.ID == w3.ID:
				ot = w.Frame
			}
		}
		return
	}
	fw, tg, ot, mt, pos := rects()
	line("加入 成功=%v 当前是后加的=%v 当前在舞台=%v 另一个在舞台=%v 底板在舞台=%v 外框=%+v", joined, curID() == w3.ID, fuseNear(tg, stage), fuseNear(ot, stage), fuseNear(mt, stage), fw)
	line("  叠放 自上而下 外框=%d 当前=%d 底板=%d 另一个=%d 顺序对=%v", pos[frameNum], pos[w3.ID], pos[matNum], pos[first.ID],
		pos[frameNum] < pos[w3.ID] && pos[w3.ID] < pos[matNum] && pos[matNum] < pos[first.ID])
	idle := os.Getenv("TOSKR_FUSE_IDLE") != ""
	var busyFused float64
	if idle { // 融合着、什么都不动：这 8 秒本进程用了多少 CPU（退出融合后再量一次作对比）
		time.Sleep(2500 * time.Millisecond)
		busyFused = fuseCPUOver(8 * time.Second)
	}
	shot(frame, ".multi.png")

	// 3. 当前窗口自己滑动（模拟被拖着走，期间当作按着鼠标键）：外框、底板、另一个窗口各跟得怎么样
	if os.Getenv("TOSKR_FUSE_SLIDE") != "" {
		type samp struct{ e, hole, mat, out float64 }
		var all []samp
		held.Store(true)
		_ = syscall.Kill(int(pid3), syscall.SIGUSR2)
		t0 := time.Now()
		shots := 0
		for time.Since(t0) < 2300*time.Millisecond {
			fw, tg, ot, mt, _ := rects()
			if e := time.Since(t0).Seconds(); (shots == 0 && e > 0.45) || (shots == 1 && e > 1.3) { // 滑动中各截一张：慢的一段、快的一段
				shots++
				shot(mygo.Rectangle{X: int(fw.X) - 40, Y: int(fw.Y) - 40, Width: int(fw.W) + 80, Height: int(fw.H) + 80}, fmt.Sprintf(".slide%d.png", shots))
				continue
			}
			all = append(all, samp{time.Since(t0).Seconds(),
				max(math.Abs(fw.X+fuseRailW-tg.X), math.Abs(fw.Y+fusePad-tg.Y)),
				max(math.Abs(mt.X-fw.X-fuseRailW), math.Abs(mt.Y-fw.Y-fusePad)),
				max(fw.X-ot.X, ot.X+ot.W-fw.X-fw.W, fw.Y-ot.Y, ot.Y+ot.H-fw.Y-fw.H, 0)})
			time.Sleep(4 * time.Millisecond)
		}
		held.Store(false)
		stat := func(from, to float64, get func(samp) float64) string {
			var ds []float64
			for _, s := range all {
				if s.e >= from && s.e < to {
					ds = append(ds, get(s))
				}
			}
			if len(ds) == 0 {
				return "无采样"
			}
			sort.Float64s(ds)
			return fmt.Sprintf("中位=%.0f 95分位=%.0f 最大=%.0f", ds[len(ds)/2], ds[len(ds)*95/100], ds[len(ds)-1])
		}
		for _, ph := range []struct {
			name     string
			from, to float64
		}{{"500pt/s", 0, 0.8}, {"1500pt/s", 1.2, 1.2 + 400.0/1500}} {
			line("跟随（两个窗口，%s）洞与当前窗口错位 %s | 底板与洞错位 %s | 另一个窗口露出外框 %s", ph.name,
				stat(ph.from, ph.to, func(s samp) float64 { return s.hole }),
				stat(ph.from, ph.to, func(s samp) float64 { return s.mat }),
				stat(ph.from, ph.to, func(s samp) float64 { return s.out }))
		}
		wait(1200)
		on(func() { stage = f.stage })
		fw, tg, ot, mt, _ = rects()
		line("  停稳后 当前在舞台=%v 另一个在舞台=%v 底板在舞台=%v 洞对着窗口=%v", fuseNear(tg, stage), fuseNear(ot, stage), fuseNear(mt, stage),
			math.Abs(fw.X+fuseRailW-tg.X) <= 1 && math.Abs(fw.Y+fusePad-tg.Y) <= 1)
	}

	// 4. 轨道上换到第一个：多久到最上面、盖板撤没撤、底板跟没跟
	topIs := func(id uint32) bool {
		p := map[uint32]int{}
		for i, w := range macos.WindowStack() {
			p[w.ID] = i
		}
		return p[id] < p[first.ID]+p[w3.ID]-p[id]
	}
	t0 := time.Now()
	on(func() { a.fuseSwitch(f.slots[0]) })
	covered := false
	on(func() { covered = f.cover })
	up := until(func() bool { return topIs(first.ID) })
	upMs := time.Since(t0).Milliseconds()
	clear := until(func() (ok bool) { on(func() { ok = !f.cover && f.want == nil }); return })
	clearMs := time.Since(t0).Milliseconds()
	wait(700)
	_, _, _, _, pos = rects()
	line("轨道切换 盖板盖上=%v 新窗口到最上面=%v（%d 毫秒） 盖板撤掉=%v（%d 毫秒） 当前=第一个=%v 底板紧贴在它下面=%v",
		covered, up, upMs, clear, clearMs, curID() == first.ID, pos[matNum] == pos[first.ID]+1)
	shot(frame, ".switched.png")
	// 5. 不经轨道把另一个叫到最上面（等同 ⌘Tab / 点 Dock）
	t0 = time.Now()
	_ = macos.RaiseWindow(w3.ID)
	follow := until(func() bool { return curID() == w3.ID })
	line("别处换过来 当前跟着换=%v（%d 毫秒）", follow, time.Since(t0).Milliseconds())
	wait(600)

	// 6. 融合开着：窗口拖到侧脊上松手 = 加进来
	o2, _ = macos.WindowFrame(w2.ID)
	seen, over = dragOnto(w2.ID, o2, func() (r mygo.Rectangle) { on(func() { r = a.fusePanelBounds() }); return }, ".dropspine.png")
	added := until(func() bool { return slots() == 3 })
	wait(1000)
	on(func() { origin, stage = f.cur.Origin, f.stage })
	now, _ = macos.WindowFrame(w2.ID)
	line("拖进来（融合开着）认出=%v 到侧脊上=%v 加进来了=%v 当前是它=%v 原位是开始拖的地方=%v 在舞台=%v", seen, over, added, curID() == w2.ID, fuseNear(origin, o2), fuseNear(now, stage))

	// 7. 分离当前的：它回原位，其余还在；再全部退出
	on(func() { a.fuseDetachCur() })
	back := until(func() bool { r, _ := macos.WindowFrame(w2.ID); return fuseNear(r, o2) })
	wait(500)
	r1, _ := macos.WindowFrame(first.ID)
	r3, _ := macos.WindowFrame(w3.ID)
	on(func() { stage = f.stage })
	line("分离 分出去的回到原位=%v 还剩=%d 其余还在舞台=%v/%v 当前=%d", back, slots(), fuseNear(r1, stage), fuseNear(r3, stage), curID())
	on(func() { a.fuseExit("核对") })
	gone = until(func() (ok bool) { on(func() { ok = a.fuse == nil && !a.fuseGiving }); return })
	wait(300)
	r1, _ = macos.WindowFrame(first.ID)
	r3, _ = macos.WindowFrame(w3.ID)
	_, statErr := os.Stat(fuseRestorePath())
	line("全部退出 完成=%v 两个窗口各回原位=%v/%v 恢复清单已删=%v", gone, fuseNear(r1, o1), fuseNear(r3, o3), os.IsNotExist(statErr))
	if idle {
		time.Sleep(2500 * time.Millisecond)
		line("空闲 CPU（占一个核的百分比，各量 8 秒）融合着两个窗口=%.2f%% 没开融合=%.2f%%", busyFused, fuseCPUOver(8*time.Second))
	}

	// 8. 同一个窗口被几个线程同时问、挪、置前、忘掉（winHammer）
	n, okN := winHammer(w2.ID, o2, 3*time.Second)
	_, _ = macos.SetWindowFrame(w2.ID, o2)
	line("并发窗口调用 6 个线程 3 秒 共 %d 次（成功 %d 次） 应用还活着=true", n, okN)
}

// winHammer（开发用）：同一个窗口被 6 个线程同时问、挪、置前、忘掉，持续 d。返回调用次数和其中成功的次数。
// 窗口元素的缓存以前是「借着用」的：一个线程正在用，另一个线程查同一个窗口时把它换掉并释放，整个应用崩掉
// （SIGTRAP @ elementFrame，2026-12-12 实机核对分离时撞到）。现在每次用都自己 retain。
func winHammer(id uint32, at macos.Rect, d time.Duration) (calls, good int64) {
	var n, okN atomic.Int64
	stop := time.Now().Add(d)
	var wg sync.WaitGroup
	for i := range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := 0; time.Now().Before(stop); k++ {
				var err error
				switch (i + k) % 5 {
				case 0:
					_, err = macos.WindowFrame(id)
				case 1:
					_, err = macos.SetWindowFrame(id, macos.Rect{X: at.X + float64(k%7), Y: at.Y, W: at.W, H: at.H})
				case 2:
					macos.MoveWindow(id, at.X+float64(k%5), at.Y)
				case 3:
					macos.ForgetWindow(id)
				default:
					err = macos.RaiseWindow(id)
				}
				n.Add(1)
				if err == nil {
					okN.Add(1)
				}
			}
		}()
	}
	wg.Wait()
	return n.Load(), okN.Load()
}

// runWinHammer（开发用）：TOSKR_WIN_HAMMER=<报告文件> TOSKR_WIN_HAMMER_ID=<窗口号>。只跑 winHammer，不进融合——锁屏时也能跑。
func runWinHammer(out string, id uint32) {
	time.Sleep(1500 * time.Millisecond)
	at, err := macos.WindowFrame(id)
	if err != nil {
		_ = os.WriteFile(out, []byte(fmt.Sprintf("失败 读不到窗口 %d: %v\n结束\n", id, err)), 0o600)
		return
	}
	n, okN := winHammer(id, at, 4*time.Second)
	_, _ = macos.SetWindowFrame(id, at)
	_ = os.WriteFile(out, []byte(fmt.Sprintf("并发窗口调用 6 个线程 4 秒 共 %d 次（成功 %d 次） 应用还活着=true\n结束\n", n, okN)), 0o600)
}

// fuseCPUOver（开发用）：本进程在 d 这段时间里用掉的 CPU（用户态 + 内核态），折成占一个核的百分比。
func fuseCPUOver(d time.Duration) float64 {
	used := func() time.Duration {
		var ru syscall.Rusage
		_ = syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
		return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
	}
	c0, t0 := used(), time.Now()
	time.Sleep(d)
	return float64(used()-c0) / float64(time.Since(t0)) * 100
}

// runOffscreenCheck（开发用）：TOSKR_OFFSCREEN_CHECK=<报告文件>。新开一个侧脊那么大的临时窗口（不碰面板，面板的位置会被记住），
// 设到「内建屏右缘之外」的几个位置，读系统实际给的位置——融合被拖出屏幕时侧脊会被系统挪到哪。
func (a *app) runOffscreenCheck(out string) {
	time.Sleep(2 * time.Second)
	var rep []string
	on := func(fn func()) {
		done := make(chan struct{})
		a.onMain(func() { fn(); close(done) })
		<-done
	}
	var w *mygo.Window
	var main mygo.Rectangle
	on(func() {
		for _, d := range mygo.Screen.Displays() {
			rep = append(rep, fmt.Sprintf("屏幕 %+v", d.Bounds))
		}
		main = mygo.Screen.PrimaryDisplay().Bounds
		w = mygo.NewWindow(mygo.WindowOptions{Title: "offscreen", Panel: true, Frameless: true, DisableShadow: true, DisableMove: true, DisableResize: true, Width: fuseSpineW, Height: 974})
		w.Show()
	})
	right := main.X + main.Width
	for _, p := range []mygo.Point{{X: right - 77, Y: 60}, {X: right - 40, Y: 60}, {X: right - 20, Y: 80}, {X: right + 100, Y: 100}, {X: right + 323, Y: 160}, {X: right + 323, Y: 400}} {
		want := mygo.Rectangle{X: p.X, Y: p.Y, Width: fuseSpineW, Height: 974}
		var got mygo.Rectangle
		on(func() { w.SetBounds(want) })
		time.Sleep(200 * time.Millisecond)
		on(func() { got = w.Bounds() })
		rep = append(rep, fmt.Sprintf("要=%d,%d 得=%d,%d %dx%d 横差=%d 纵差=%d", want.X, want.Y, got.X, got.Y, got.Width, got.Height, got.X-want.X, got.Y-want.Y))
	}
	on(func() { w.Close() })
	_ = os.WriteFile(out, []byte(strings.Join(rep, "\n")+"\n结束\n"), 0o600)
}

// runStatusSurvey（开发用）：TOSKR_STATUS_SURVEY=<报告文件>。屏上每个标准窗口所属的应用，12 秒里每秒看一次：
// 进程树用掉的 CPU、进程树里新冒出来的进程数、窗口标题变了几次；另外各看一次 Dock 角标和界面树里的「停止」按钮。
// 报告里只有应用标识和数字——没有标题、没有角标文字、没有界面树里的任何文字。用来定「执行中 / 空闲」靠哪个信号分得开。
func runStatusSurvey(out string) {
	var b strings.Builder
	flush := func() { _ = os.WriteFile(out, []byte(b.String()), 0o600) }
	defer flush()
	time.Sleep(1500 * time.Millisecond)
	fmt.Fprintf(&b, "授权 辅助功能=%v\n", macos.AXTrusted(false))
	type app struct {
		bundle, name string
		pid          int32
		wins         []uint32
		seen         map[int32]uint64 // 进程 → 上次的 CPU 时间
		cpu, spawn   []string
		sums         map[uint32]uint64
		flips        int
		readable     int
	}
	var apps []*app
	by := map[int32]*app{}
	for _, w := range macos.Windows() {
		p := by[w.PID]
		if p == nil {
			p = &app{bundle: w.Bundle, name: w.App, pid: w.PID, seen: map[int32]uint64{}, sums: map[uint32]uint64{}}
			by[w.PID] = p
			apps = append(apps, p)
		}
		p.wins = append(p.wins, w.ID)
	}
	var front int32
	if f, ok := macos.Frontmost(); ok {
		front = int32(f.PID)
	}
	t0 := time.Now()
	badges := macos.DockBadges()
	fmt.Fprintf(&b, "Dock 角标 %d 个，读取 %dms\n", len(badges), time.Since(t0).Milliseconds())
	const rounds = 12
	last := time.Now()
	for round := 0; round <= rounds; round++ {
		if round > 0 {
			time.Sleep(time.Second)
		}
		now := time.Now()
		dt := now.Sub(last).Seconds()
		last = now
		procs := macos.ProcTable()
		for _, p := range apps {
			var used uint64
			fresh := 0
			tree := procs.Tree(p.pid, 512)
			next := map[int32]uint64{}
			for _, pid := range tree {
				ns, ok := macos.ProcCPUNanos(pid)
				if !ok {
					continue
				}
				next[pid] = ns
				if was, had := p.seen[pid]; had {
					if ns > was {
						used += ns - was
					}
				} else if round > 0 {
					fresh++
					used += ns
				}
			}
			p.seen = next
			if round > 0 {
				p.cpu = append(p.cpu, fmt.Sprintf("%.0f", float64(used)/1e9/dt*100))
				p.spawn = append(p.spawn, strconv.Itoa(fresh))
			}
			for _, id := range p.wins {
				sum, ok := macos.WindowTitleSum(id)
				if !ok {
					continue
				}
				if was, had := p.sums[id]; had && was != sum {
					p.flips++
				} else if !had {
					p.readable++
				}
				p.sums[id] = sum
			}
		}
	}
	for _, p := range apps {
		mark := ""
		if p.pid == front {
			mark = " [前台]"
		}
		_, badge := badges[p.name]
		t := time.Now()
		nodes, stop, busy := macos.WindowScan(p.wins[0], 400)
		fmt.Fprintf(&b, "%s%s 窗口=%d 进程=%d 角标=%v 标题可读=%d 标题变=%d次\n  CPU%%=%s\n  新进程=%s\n  界面树: %d 个节点 %dms 停止按钮=%v 进度=%v\n",
			p.bundle, mark, len(p.wins), len(p.seen), badge, p.readable, p.flips, strings.Join(p.cpu, " "), strings.Join(p.spawn, " "),
			nodes, time.Since(t).Milliseconds(), stop, busy)
		flush()
	}
	b.WriteString("结束\n")
}
