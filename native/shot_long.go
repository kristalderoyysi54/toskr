package main

import (
	"fmt"
	"image"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
)

// 长截屏（screenshot.rs long + screenshot_long.rs + LongFrameView / LongPreviewView）：
// 遮罩结束后选区四周画框、旁边放预览面板，用户自己上下滚动页面；定时截取选区、按重叠行拼接（往上越过起点补到顶部），
// 点「完成」进长图标注窗，「取消」或 Esc 放弃。

type longCapture struct {
	region, display shot.Rect // 全局 pt
	from            shotFrom
	reopen          bool // 截图前面板开着：取消 / 失败 / 标注窗关掉后恢复
	frameWin        *mygo.Window
	panelWin        *mygo.Window
	frameID         atomic.Uint32 // 边框窗的 CGWindowID：只截它下面的内容
	stop            atomic.Int32  // shot.Stop
	done            bool

	mu      sync.Mutex
	preview shot.LongPreview
	pw, ph  int     // 已拼尺寸（像素）
	left    float64 // 到长度上限还能拼几屏
	stalled bool
	bm      *ui.Bitmap // 预览位图（主线程用）
	bmRows  int
}

const longMinInterval = 60 * time.Millisecond // 取帧最短间隔：画面静止时不空转

func (a *app) shotStartLong(c *ui.Context, d *shotDisplay) {
	e := &d.ed
	if e.sel == nil {
		return
	}
	if len(e.hist.Shapes) > 0 {
		e.flash(c, tr("长截屏不保留标注，请先撤销标注"))
		return
	}
	sel, s := *e.sel, a.shot
	// 选区对齐整数 pt，避免 SCStream sourceRect 出现小数缩放重采样导致每帧像素漂移
	rx, ry := math.Round(d.X+sel.X), math.Round(d.Y+sel.Y)
	rw, rh := math.Max(1, math.Round(sel.W)), math.Max(1, math.Round(sel.H))
	lc := &longCapture{region: shot.Rect{X: rx, Y: ry, W: rw, H: rh},
		display: shot.Rect{X: d.X, Y: d.Y, W: d.W, H: d.H}, from: s.from(d), reopen: s.wasVisible}
	a.keepShotArea(d)
	a.endShot(false)
	a.longCap.Store(lc)
	go a.runLong(lc)
}

// longEsc：滚动截取中按 Esc（焦点在被截的应用上，由全局键盘 tap 转来）。
func (a *app) longEsc() bool {
	lc := a.longCap.Load()
	if lc == nil {
		return false
	}
	lc.stop.Store(int32(shot.StopCancelled))
	return true
}

func (a *app) runLong(lc *longCapture) {
	time.Sleep(300 * time.Millisecond) // 等遮罩藏好、焦点回到原应用，滚轮事件才落到目标窗口
	opened := make(chan struct{})
	a.panel.Update(func() { a.openLongWindows(lc); close(opened) })
	<-opened
	r := lc.region
	macos.WarpCursor(r.X+r.W/2, r.Y+r.H/2)
	time.Sleep(120 * time.Millisecond)
	// ScreenCaptureKit 连续取帧（macOS 14+，排除本应用窗口）；不可用时退回逐帧截屏
	stream, serr := macos.StartRegionStream(r.X, r.Y, r.W, r.H)
	if serr != nil {
		diag.Push("长截屏 ScreenCaptureKit 不可用，退回逐帧截屏：%v", serr)
	}
	var last time.Time
	capture := func() ([]byte, int, int, error) {
		if stream != nil {
			// 有新帧立即返回；画面静止时最多等 100ms 交回上一帧，循环照常检查完成 / 取消
			pix, w, h, err := stream.Next(100 * time.Millisecond)
			if err == nil {
				return pix, w, h, nil
			}
			diag.Push("长截屏 ScreenCaptureKit 取帧失败，退回逐帧截屏：%v", err)
			stream.Close()
			stream = nil
		}
		if wait := longMinInterval - time.Since(last); wait > 0 {
			time.Sleep(wait)
		}
		last = time.Now()
		if pix, w, h := macos.CaptureRect(r.X, r.Y, r.W, r.H, lc.frameID.Load()); pix != nil {
			return pix, w, h, nil
		}
		img, err := captureRect(mygo.Rectangle{X: int(math.Round(r.X)), Y: int(math.Round(r.Y)), Width: int(math.Round(r.W)), Height: int(math.Round(r.H))})
		if err != nil {
			return nil, 0, 0, err
		}
		return img.Pix, img.Rect.Dx(), img.Rect.Dy(), nil
	}
	started := time.Now()
	first, w, h, err := capture()
	var st *shot.Stitcher
	stop, stats := shot.StopNone, shot.LongStats{}
	if err == nil {
		st = shot.NewStitcher(first, w, h)
		lc.stitched(a, st)
		stop, stats, err = shot.Follow(st, capture, func() shot.Stop { return shot.Stop(lc.stop.Swap(0)) },
			func() { lc.stitched(a, st) }, func(v bool) { lc.setStalled(a, v) }, nil)
	}
	stream.Close()
	a.longCap.CompareAndSwap(lc, nil)
	a.panel.Update(func() {
		lc.frameWin.Destroy()
		lc.panelWin.Destroy()
		if err != nil && (st == nil || st.TotalH <= h) { // 一屏都没拼出来：没有可留的
			diag.Push("长截屏失败：%v", err)
			a.showHUD("warn", tr("长截屏失败，详情见诊断日志"))
			if lc.reopen {
				restorePanelFn(a)
			}
			return
		}
		if err != nil {
			diag.Push("长截屏中断，保留已拼的部分：%v", err)
			st.Flush()
		}
		ms := time.Since(started).Milliseconds()
		n := max(int64(stats.Frames), 1)
		diag.Push("长截屏 %d×%d 结束=%d 耗时 %dms 帧 %d（平均 %dms，取帧 %dms）接不上 %d（最长连续 %d，其间相邻帧可对齐 %d/%d）最大位移 %d%%",
			st.W, st.TotalH, stop, ms, stats.Frames, ms/n, stats.CaptureMs/n, stats.Misses, stats.LongestMissRun, st.LostAligned, st.LostPairs, st.MaxStep*100/max(h, 1))
		if stop == shot.StopCancelled {
			if lc.reopen {
				restorePanelFn(a)
			}
			return
		}
		img := &image.RGBA{Pix: st.Out, Stride: st.W * 4, Rect: image.Rect(0, 0, st.W, st.TotalH)}
		a.openLongEditor(img, float64(st.W)/r.W, lc.display, longOrigin{front: lc.from.front, frontID: lc.from.frontID, web: lc.from.web, clip: lc.from.clip, reopen: lc.reopen})
		if kind, msg := longStopNote(stop, err); msg != "" {
			a.showHUD(kind, msg)
		}
	})
}

// longStopNote：不是用户按「完成」结束的，说明为什么。没截到的用警告类，隐身时也能看到。
func longStopNote(stop shot.Stop, err error) (kind, msg string) {
	switch {
	case err != nil:
		return "warn", trAs("截取中断，已保留前面的部分", "Capture interrupted. The part so far was kept")
	case stop == shot.StopLimit:
		return "warn", trAs("已到长度上限，后面的内容没有截到", "Length limit reached. The rest was not captured")
	case stop == shot.StopIdle:
		return "info", trAs("2 分钟没有新内容，已自动结束", "Nothing new for 2 minutes, so capture ended")
	}
	return "", ""
}

// longLeftNote：快到长度上限时，预览卡片里提醒还能截多少。
func longLeftNote(left float64) string {
	switch {
	case left >= 1.5:
		return ""
	case left >= 0.5:
		return trAs("还能再截约 1 屏", "About 1 more screen fits")
	}
	return trAs("快到长度上限了", "Almost at the length limit")
}

func (lc *longCapture) stitched(a *app, st *shot.Stitcher) {
	lc.mu.Lock()
	lc.preview.Extend(st.Out, st.W, st.TotalH, st.Origin)
	lc.pw, lc.ph = st.W, st.TotalH
	lc.left = float64(shot.LongMaxPixels/st.W-st.TotalH) / float64(max(st.H, 1))
	lc.mu.Unlock()
	lc.refresh()
}

func (lc *longCapture) setStalled(a *app, v bool) {
	lc.mu.Lock()
	lc.stalled = v
	lc.mu.Unlock()
	lc.refresh()
}

func (lc *longCapture) refresh() {
	if lc.panelWin != nil {
		lc.panelWin.Invalidate()
	}
	if lc.frameWin != nil {
		lc.frameWin.Invalidate()
	}
}

func (a *app) openLongWindows(lc *longCapture) {
	r := lc.region
	pad := shot.LongFramePad
	fb := mygo.Rectangle{X: int(math.Round(r.X - pad)), Y: int(math.Round(r.Y - pad)), Width: int(math.Round(r.W + 2*pad)), Height: int(math.Round(r.H + 2*pad))}
	lc.frameWin = mygo.NewWindow(mygo.WindowOptions{
		Title: "Toskr Scrolling Capture", Panel: true, Hidden: true, Frameless: true, Transparent: true, DisableShadow: true, DisableResize: true,
		AlwaysOnTop: true, X: fb.X, Y: fb.Y, Width: fb.Width, Height: fb.Height,
		Content: ui.View(func(c *ui.Context) { a.longFrameView(c, lc) }),
	})
	lc.frameWin.SetBounds(fb)
	macos.MakeBorderless(lc.frameWin.NativeHandle(), true) // 选区贴屏顶时边框不被系统推到菜单栏下（与遮罩同因）
	lc.frameWin.SetIgnoreMouseEvents(true)                 // 滚轮要落到选区下面的页面
	lc.frameWin.SetVisibleOnAllWorkspaces(true)
	lc.frameWin.ShowInactive()
	lc.frameID.Store(macos.WindowNumber(lc.frameWin.NativeHandle()))

	pr := shot.LongPanelRect(lc.display, r)
	pb := mygo.Rectangle{X: int(math.Round(pr.X)), Y: int(math.Round(pr.Y)), Width: int(pr.W), Height: int(math.Round(pr.H))}
	lc.panelWin = mygo.NewWindow(mygo.WindowOptions{
		Title: "Toskr Scrolling Capture", Panel: true, Hidden: true, Frameless: true, Transparent: true, DisableShadow: true, DisableResize: true,
		AlwaysOnTop: true, X: pb.X, Y: pb.Y, Width: pb.Width, Height: pb.Height,
		Content: ui.View(func(c *ui.Context) { a.longPreviewView(c, lc) }),
	})
	lc.panelWin.SetBounds(pb)
	macos.MakeBorderless(lc.panelWin.NativeHandle(), true)
	lc.panelWin.SetVisibleOnAllWorkspaces(true)
	lc.panelWin.ShowInactive()
}

// longFrameView：选区边框（画在选区外）；接不上时变警示色闪烁并提示往回滚。
func (a *app) longFrameView(c *ui.Context, lc *longCapture) {
	lc.mu.Lock()
	stalled := lc.stalled
	lc.mu.Unlock()
	k := tok(c)
	c.Root().Background(ui.Transparent) // tok 可能重设窗口底色，取完主题再让框内透出原页面
	col := stok(c).primary
	if stalled {
		col = k.amberText.Alpha(0.5 + 0.5*float32(math.Abs(math.Cos(float64(c.Root().Loop("pulse", 2*time.Second, ui.Linear))*math.Pi))))
	}
	ui.Box(c).Absolute().Top(2).Left(2).Right(2).Bottom(2).Radius(rr(6)).Border(2, col).AlignItems(ui.Center).Children(func() {
		if !stalled {
			return
		}
		pal := shotColors(c)
		bar := ui.Box(c).Margin(8, 0, 0, 0).Padding(4, 8).Radius(rr(8))
		pal.float(bar, shadeLift).Children(func() { text(c, tr("滚太快接不上，往回滚一点"), 11, 16, 400, k.amberText) })
	})
}

// longPreviewView：整张长图等比缩放完整显示（越拼越长就越细），下方显示尺寸、操作与提示。
func (a *app) longPreviewView(c *ui.Context, lc *longCapture) {
	pal := shotColors(c)
	c.Root().Background(ui.Transparent)
	lc.mu.Lock()
	if lc.preview.Rows != lc.bmRows && lc.preview.Rows > 0 {
		img := image.NewRGBA(image.Rect(0, 0, shot.LongPreviewW, lc.preview.Rows))
		lc.preview.Pixels(img.Pix)
		lc.bm, lc.bmRows = ui.NewBitmap(img), lc.preview.Rows
	}
	pw, ph, left, stalled := lc.pw, lc.ph, lc.left, lc.stalled
	lc.mu.Unlock()
	ui.Column(c).Fill().Padding(0, 6, 6, 6).Gap(8).Children(func() {
		// 按操作栏实际占用后的剩余高度缩放，提示换行时仍显示完整长图。
		if bm := lc.bm; bm != nil {
			ui.Box(c).Grow(1).Basis(0).Draw(func(p *ui.Painter, r ui.Rect) {
				bw, bh := ui.ImageSize(bm)
				s := min(r.W/bw, r.H/bh)
				dst := ui.Rect{X: r.X + (r.W-bw*s)/2, Y: r.Y + r.H - bh*s, W: bw * s, H: bh * s}
				p.Shadow(dst, 6, 0, 2, 6, 0, gray(0, 0.22))
				p.Clip(dst, 6, func() { p.ImageRegion(bm, ui.Rect{}, dst, ui.ImageOptions{}) })
				p.Stroke(dst, gray(1, 0.7), 6, 1)
			})
		} else {
			ui.Spacer(c)
		}
		bar := ui.Column(c).Padding(10).Gap(8).Radius(rr(12)).Shrink(0)
		pal.float(bar, shadeLift).Background(pal.k.floatBtn).Border(1, pal.primary.Alpha(0.55)).Children(func() {
			ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
				licon(c, "scroll-text", 16, pal.primary)
				text(c, trAs("长截屏", "Capture"), 13, 18, 600, pal.fg).SingleLine()
				ui.Spacer(c)
				if pw > 0 {
					text(c, fmt.Sprintf("%d × %d", pw, ph), 11, 16, 500, pal.muted).Font(fontMono).FontFeatures("tnum").SingleLine()
				}
			})
			if note := longLeftNote(left); note != "" && pw > 0 {
				text(c, note, 11, 16, 500, pal.k.amberText).SingleLine()
			}
			tip := ""
			ui.Row(c).Gap(8).Children(func() {
				lc.actionButton(c, pal, shot.StopCancelled, &tip)
				lc.actionButton(c, pal, shot.StopFinished, &tip)
			})
			hint, col := tr("上下滚动或拖动滚动条截取长图"), pal.muted
			if stalled {
				hint, col = tr("滚太快接不上，往回滚一点"), pal.k.amberText
			}
			if tip != "" {
				hint, col = tip, pal.fg
			}
			text(c, hint, 11, 16, 400, col).Wrap()
		})
	})
}

func (lc *longCapture) actionButton(c *ui.Context, pal shotPalette, stop shot.Stop, hover *string) {
	b := ui.Row(c).Height(34).Radius(rr(8)).Gap(5).Center().Role(ui.RoleButton)
	label, tip := tr("取消"), tr("放弃长截屏")
	bg, fg := ui.Transparent, pal.fg
	if stop == shot.StopFinished {
		b.Grow(1).Key("lb-check")
		label, tip = tr("完成"), tr("完成长截屏")
		bg, fg = pal.primary, colWhite
		if contrast(bg, colBlack) > contrast(bg, colWhite) {
			fg = colBlack
		}
	} else {
		b.Width(60).Key("lb-x")
	}
	if lc.done {
		b.Opacity(0.45)
	} else if b.Hovered() {
		*hover = tip
		bg = pal.hover.Over(bg)
	}
	b.Label(label).Background(bg).Children(func() {
		if stop == shot.StopFinished {
			licon(c, "check", 16, fg)
		}
		text(c, label, 13, 18, 600, fg).SingleLine()
	})
	if b.Clicked() && !lc.done {
		lc.done = true
		lc.stop.Store(int32(stop))
	}
}
