package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"slices"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

// 截图编辑器（移植 Tauri ScreenshotView + screenshot.rs）：每块屏一扇遮罩窗，盖住冻结帧；
// 选区、标注、出图都在本进程内完成。遮罩窗是 Panel：拿键盘但不激活本应用，结束后原应用仍在前台。

type shotSession struct {
	displays   []*shotDisplay
	wasVisible bool            // 截图前面板开着：取消 / 存入后再打开
	hiddenPins []*pinWin       // 「截图时隐藏 Toskr」时暂时藏起的钉图，结束后放回
	front      string          // 截图时前台应用名（入库来源）
	frontID    string          // 前台应用 bundle id
	done       chan struct{}   // 结束时关闭：停掉光标轮询
	hint       string          // 遮罩关掉后才弹的气泡（遮罩层级高于气泡，期间弹了也看不见）
	fail       string          // 一块屏都没截到时的提示
	wins       []macos.WinRect // 冻结那一刻屏上的窗口，自顶向下
	web        *shotWeb        // 前台窗口里的网页（shot_from.go）
	clip       *shotClip       // 剪贴板里原来的内容
}

type shotDisplay struct {
	X, Y     float64 // 本屏左上角（全局 pt）
	W, H     float64 // 本屏大小（pt）
	pxW, pxH int     // 冻结帧像素
	sx, sy   float64 // 像素 / pt
	img      *image.RGBA
	bm       *ui.Bitmap
	windows  []shot.Rect // 屏上窗口（本屏 pt，自顶向下）：悬停吸附
	order    []int       // 各窗口在 shotSession.wins 里的下标，和 windows 一一对应
	work     shot.Rect   // 去掉菜单栏、程序坞之后的范围（本屏 pt）
	pasted   *shotSolo   // 冻结帧上现在贴着哪扇窗口自己的画面（syncSolo）
	win      *mygo.Window
	cursorAt func() shot.Point // 此刻的系统光标（本屏 pt）；主线程调用，用例里不接就只认指针事件
	ed       shotEditor
}

// screenshot：全局快捷键入口，按下就截。
func (a *app) screenshot() { a.screenshotAfter(0) }

// screenshotFromMenu：托盘菜单、命令面板入口。菜单选中后要一会儿才淡完，等它消失再截。
func (a *app) screenshotFromMenu() { a.screenshotAfter(250 * time.Millisecond) }

func (a *app) screenshotAfter(wait time.Duration) {
	if a.shot != nil || a.store.Settings().ScreenshotOff {
		return
	}
	if !macos.ScreenCaptureAllowed() {
		macos.RequestScreenCapture()
		diag.Push("截图: 缺少屏幕录制权限")
		a.showHUD("warn", tr("需要「屏幕录制」权限：系统设置 → 隐私与安全性 → 屏幕录制，勾选后重试"))
		return
	}
	s := &shotSession{done: make(chan struct{})}
	if f, ok := a.sys.Frontmost(); ok && f.PID != a.sys.SelfPID() {
		s.front, s.frontID, s.web = f.Name, f.BundleID, a.readShotWeb(f)
	}
	s.clip = a.readShotClip()
	// 默认截到的就是屏幕上看到的样子（同 Tauri screenshotHideSelf=false）；开了「截图时隐藏 Toskr」才先藏面板与钉图
	hideSelf := a.store.Settings().ShotHideSelf
	s.wasVisible = a.panel != nil && a.panel.IsVisible()
	if hideSelf && macos.CancelMenuTracking() { // 开着的菜单也是 Toskr 的：一并藏掉
		diag.Push("截图: 关闭打开中的菜单（隐藏 Toskr）")
	}
	if s.wasVisible && hideSelf {
		a.hidePanelNow()
	}
	if hideSelf {
		a.fuseShotHide() // 融合开着：外框和侧脊也藏
	}
	if hideSelf {
		s.hiddenPins = a.hideAllPins()
		a.miniHold(miniForShot)
	}
	if hideSelf || a.hud != nil && a.hud.IsVisible() {
		wait = max(wait, 80*time.Millisecond) // 等刚藏起的窗口真正离屏，免得拍进冻结帧
	}
	if a.hud != nil {
		a.hud.Hide()
	}
	a.shot = s
	displays := mygo.Screen.Displays()
	go func() {
		time.Sleep(wait)
		start := time.Now()
		frames, errs := make([]*image.RGBA, len(displays)), make([]error, len(displays))
		var wg sync.WaitGroup
		for i, d := range displays {
			wg.Add(1)
			go func() {
				defer wg.Done()
				img, err := grabScreen(d.Bounds)
				if err != nil {
					diag.Push("截图: 第 %d 屏取帧失败 %v", i, err)
				}
				frames[i], errs[i] = img, err
			}()
		}
		wg.Wait()
		wins := macos.WindowRects(a.sys.SelfPID(), !hideSelf)
		diag.Push("截图: 取帧 %d 屏 %dms 窗口 %d", len(displays), time.Since(start).Milliseconds(), len(wins))
		s.fail = shotFailText(errs)
		a.panel.Update(func() { a.openShot(s, displays, frames, wins) })
	}()
}

// shotKeyOverMenu：原生菜单打开期间 Carbon 热键不送达（菜单关掉后才补发，那时菜单已不在画面里），
// 由键盘监听线程认出截图快捷键并直接开始截图。菜单关掉后补发的那一次落在 a.shot != nil 上被忽略。
func (a *app) shotKeyOverMenu(ev macos.KeyEvent) {
	if !macos.MenuTracking() {
		return
	}
	st := a.store.Settings()
	code, flags, ok := accelKeycode(st.ScreenshotKey)
	const mods = macos.FlagShift | macos.FlagControl | macos.FlagOption | macos.FlagCommand
	if !ok || st.ScreenshotOff || int(ev.Keycode) != code || ev.Flags&mods != flags {
		return
	}
	diag.Push("截图快捷键 %s 触发（菜单打开中）", st.ScreenshotKey)
	a.panel.Update(a.screenshot)
}

// 系统截图命令卡住时到点放弃：遮罩要等它截完才开，一直不回来，截图键从此就没反应了。测试里替换。
var (
	shotCmd      = "/usr/sbin/screencapture"
	shotCmdWait  = 8 * time.Second
	errShotStuck = errors.New("截图命令没有回应")
)

// shotFailText：一块屏都没截到时的提示。命令没有回应多半是一时的，再按一次就好。
func shotFailText(errs []error) string {
	if slices.Contains(errs, errShotStuck) {
		return trAs("系统截图没有回应，请再按一次", "macOS screen capture didn't respond. Try again")
	}
	return tr("截图失败，详情见诊断日志")
}

// 测试替换
var (
	shotGrab     = macos.ScreenImage
	shotGrabWait = 2 * time.Second
)

// grabScreen：取一块屏的冻结帧。在应用内直接取，三块屏约 0.1 秒；系统截图命令要压成 PNG 写盘再读回，
// 要 0.6–1 秒，只在应用内取不到、到点没回来时用。
func grabScreen(r mygo.Rectangle) (*image.RGBA, error) {
	got, grab := make(chan *image.RGBA, 1), shotGrab
	go func() {
		got <- grab(macos.Rect{X: float64(r.X), Y: float64(r.Y), W: float64(r.Width), H: float64(r.Height)})
	}()
	select {
	case img := <-got:
		if img != nil {
			return img, nil
		}
	case <-time.After(shotGrabWait):
	}
	diag.Push("截图: 应用内取帧失败，改用系统截图命令")
	return captureRect(r)
}

// captureRect：screencapture -R 按全局 pt 截一块屏（免去显示器序号映射），得到原生像素。
func captureRect(r mygo.Rectangle) (*image.RGBA, error) {
	f, err := os.CreateTemp("", "toskr-shot-*.png")
	if err != nil {
		return nil, err
	}
	path := f.Name()
	f.Close()
	defer os.Remove(path)
	arg := fmt.Sprintf("-R%d,%d,%d,%d", r.X, r.Y, r.Width, r.Height)
	ctx, cancel := context.WithTimeout(context.Background(), shotCmdWait)
	defer cancel()
	cmd := exec.CommandContext(ctx, shotCmd, "-x", "-t", "png", arg, path)
	cmd.WaitDelay = 500 * time.Millisecond // 杀掉之后，输出还被它的子进程占着也不再等
	if out, err := cmd.CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return nil, errShotStuck
		}
		return nil, fmt.Errorf("%v %s", err, out)
	}
	rf, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer rf.Close()
	br := bufio.NewReaderSize(rf, 64<<10)
	head, _ := br.Peek(64 << 10)
	if profile := pngProfile(head); needsSRGB(profile) { // 广色域屏：像素是显示器色域下的数值，换算到 sRGB 再用
		if img := macos.PNGToSRGB(path); img != nil {
			diag.Push("截图: 色彩配置「%s」已换算到 sRGB", profile)
			return img, nil
		}
		diag.Push("截图: 色彩配置「%s」换算失败，照原数值用", profile)
	}
	src, err := png.Decode(br) // 边读边解：不把整个 PNG（5K 屏约 25MB）先读进内存
	if err != nil {
		return nil, err
	}
	return asRGBA(src), nil
}

// asRGBA：解出来的整屏帧转成从原点起的 RGBA。screencapture 的 PNG 解出来是 NRGBA：就地预乘、共用同一块像素，
// 不再整帧复制一份（5K 屏一帧 56MB，三块屏每截一次要多出近 100MB 峰值）。其余类型照旧复制。
func asRGBA(src image.Image) *image.RGBA {
	switch m := src.(type) {
	case *image.RGBA:
		if m.Rect.Min == (image.Point{}) {
			return m
		}
	case *image.NRGBA:
		if m.Rect.Min == (image.Point{}) && m.Stride == 4*m.Rect.Dx() {
			p := m.Pix
			for i := 0; i+3 < len(p); i += 4 {
				if a := uint32(p[i+3]); a != 255 { // 截屏几乎全不透明：只有半透明像素要预乘
					p[i] = uint8(uint32(p[i]) * a / 255)
					p[i+1] = uint8(uint32(p[i+1]) * a / 255)
					p[i+2] = uint8(uint32(p[i+2]) * a / 255)
				}
			}
			return &image.RGBA{Pix: p, Stride: m.Stride, Rect: m.Rect}
		}
	}
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Rect, src, b.Min, draw.Src)
	return dst
}

// openShot 建遮罩窗：光标所在屏先显示并拿键盘。
func (a *app) openShot(s *shotSession, displays []mygo.Display, frames []*image.RGBA, wins []macos.WinRect) {
	if a.shot != s {
		return
	}
	// 菜单还开着（快捷键是在菜单打开时按的）：冻结帧已经拍到它，这里关掉——菜单追踪会独占鼠标，遮罩收不到拖选
	if macos.CancelMenuTracking() {
		diag.Push("截图: 关闭打开中的菜单")
	}
	cur := mygo.Screen.CursorScreenPoint()
	s.wins = wins
	var first *shotDisplay
	for i, d := range displays {
		img := frames[i]
		if img == nil {
			continue
		}
		b := d.Bounds
		sd := &shotDisplay{X: float64(b.X), Y: float64(b.Y), W: float64(b.Width), H: float64(b.Height), img: img,
			pxW: img.Rect.Dx(), pxH: img.Rect.Dy(),
			work: shot.Rect{X: float64(d.WorkArea.X - b.X), Y: float64(d.WorkArea.Y - b.Y), W: float64(d.WorkArea.Width), H: float64(d.WorkArea.Height)}}
		sd.sx, sd.sy = float64(sd.pxW)/sd.W, float64(sd.pxH)/sd.H
		sd.bm = ui.NewBitmap(img).Pixelated()
		for i, w := range wins {
			r := shot.Rect{X: w.X - sd.X, Y: w.Y - sd.Y, W: w.W, H: w.H}
			if w.Snap && r.X < sd.W && r.Y < sd.H && r.X+r.W > 0 && r.Y+r.H > 0 {
				sd.windows, sd.order = append(sd.windows, r), append(sd.order, i)
			}
		}
		sd.ed.reset()
		sd.cursorAt = func() shot.Point {
			x, y := macos.CursorLocation()
			return shot.Point{X: x - sd.X, Y: y - sd.Y}
		}
		if cur.X >= b.X && cur.X < b.X+b.Width && cur.Y >= b.Y && cur.Y < b.Y+b.Height {
			sd.ed.cursor = &shot.Point{X: float64(cur.X - b.X), Y: float64(cur.Y - b.Y)}
			first = sd
		}
		s.displays = append(s.displays, sd)
	}
	if len(s.displays) == 0 {
		a.endShot(true)
		a.showHUD("warn", s.fail)
		return
	}
	if first == nil {
		first = s.displays[0]
	}
	setShotCursor(true)
	for _, sd := range s.displays {
		sd.win = mygo.NewWindow(mygo.WindowOptions{
			Title: tr("Toskr 截图"), Panel: true, Hidden: true, Frameless: true, DisableResize: true, DisableShadow: true,
			X: int(sd.X), Y: int(sd.Y), Width: int(sd.W), Height: int(sd.H), BackgroundColor: "#000000",
			Content: ui.View(func(c *ui.Context) { a.shotView(c, sd) }),
		})
		sd.win.SetBounds(mygo.Rectangle{X: int(sd.X), Y: int(sd.Y), Width: int(sd.W), Height: int(sd.H)})
		macos.MakeOverlay(sd.win.NativeHandle())
	}
	for _, sd := range s.displays {
		if sd != first {
			sd.win.ShowInactive()
		}
	}
	first.win.Show()
	first.win.Focus()
	for _, sd := range s.displays { // 显示之后再钉一次 frame：系统在显示时会把窗口推到菜单栏下方（冻结画面整体下移）
		before, after := macos.PinOverlayFrame(sd.win.NativeHandle(), sd.X, sd.Y, sd.W, sd.H)
		if before != after {
			diag.Push("截图: 遮罩 frame 被系统挪动 %.0f,%.0f %.0f×%.0f → 复位 %.0f,%.0f", before[0], before[1], before[2], before[3], after[0], after[1])
		}
	}
	time.AfterFunc(300*time.Millisecond, func() { // 系统的上屏约束发生在显示之后的下一轮：再核一次（实测旧版此时下移 38 / 25pt）
		a.panel.Update(func() {
			if a.shot != s {
				return
			}
			for _, sd := range s.displays {
				if before, after := macos.PinOverlayFrame(sd.win.NativeHandle(), sd.X, sd.Y, sd.W, sd.H); before != after {
					diag.Push("截图: 遮罩显示后被挪动 %.0f,%.0f → 复位 %.0f,%.0f", before[0], before[1], after[0], after[1])
				}
			}
		})
	})
	diag.Push("截图: 遮罩 %d 屏", len(s.displays))
	go a.pollShotCursor(s)
}

// pollShotCursor：看光标进了哪块屏、出了哪块屏，键盘跟着换。圈选前跟着光标走的是 followCursor，
// 不在这里：后台线程优先级低，机器忙时会晚醒 20–30ms，在 120Hz 屏上只有 62 帧、间隔忽长忽短。
func (a *app) pollShotCursor(s *shotSession) {
	t := time.NewTicker(16 * time.Millisecond)
	defer t.Stop()
	for tick := 0; ; tick++ {
		select {
		case <-s.done:
			return
		case <-t.C:
		}
		p := mygo.Screen.CursorScreenPoint()
		a.panel.Update(func() {
			if a.shot != s {
				return
			}
			if tick%5 == 0 && s.typing() { // 约 80ms 一次（同 Tauri set_typing 轮询）
				a.raiseIMEWindows()
			}
			for _, d := range s.displays {
				in := float64(p.X) >= d.X && float64(p.X) < d.X+d.W && float64(p.Y) >= d.Y && float64(p.Y) < d.Y+d.H
				e := &d.ed
				if e.drag != nil || e.draft != nil || e.edrag != nil {
					continue
				}
				switch {
				case !in && e.cursor != nil:
					e.cursor = nil
					d.win.Invalidate()
				case in && !e.gotPointer && !e.showCross(): // 按 R 直接有了选区、鼠标还没动过
					q := shot.Point{X: float64(p.X) - d.X, Y: float64(p.Y) - d.Y}
					if e.cursor == nil || *e.cursor != q {
						e.cursor = &q
						d.win.Invalidate()
					}
				case in && e.cursor == nil:
					q := shot.Point{X: float64(p.X) - d.X, Y: float64(p.Y) - d.Y}
					e.cursor = &q
					d.win.Invalidate()
				}
				// 键盘跟着光标走：还没有屏选出选区时，光标进哪块屏哪块接键（取色 C、Esc）
				if in && !d.win.IsFocused() && !a.shotHasSelection() {
					d.win.Focus()
				}
			}
		})
	}
}

// typing：遮罩里有文字 / 批注说明输入框（输入法候选窗要提到遮罩之上）。
func (s *shotSession) typing() bool {
	for _, d := range s.displays {
		if d.ed.editing != nil || d.ed.note != nil {
			return true
		}
	}
	return false
}

// raiseIMEWindows：把本进程里不属于 mygo 的可见窗口（输入法候选窗）提到遮罩之上。
func (a *app) raiseIMEWindows() {
	ours := map[uintptr]bool{}
	for _, w := range mygo.Windows() {
		ours[w.NativeHandle()] = true
	}
	for _, r := range macos.RaiseIMEWindows(ours) {
		diag.Push("截图输入 提升候选窗 %s", r)
	}
}

func (a *app) shotHasSelection() bool {
	if a.shot == nil {
		return false
	}
	for _, d := range a.shot.displays {
		if d.ed.sel != nil {
			return true
		}
	}
	return false
}

// endShot 关掉全部遮罩；reopen 为 true 时恢复截图前开着的面板。
func (a *app) endShot(reopen bool) {
	s := a.shot
	if s == nil {
		return
	}
	a.shot = nil
	if len(a.duePend)+len(a.billPend)+len(a.drops.notes) > 0 {
		a.onMain(func() { // 截图时把气泡藏了：没处理的到期任务放回来
			if a.hud != nil && !a.hud.IsVisible() {
				a.raiseDue()
			}
		})
	}
	setShotCursor(false)
	close(s.done)
	for _, d := range s.displays {
		d.ed.walk.log(d)
		if d.win != nil {
			d.win.Destroy()
		}
		d.bm, d.img = nil, nil
	}
	time.AfterFunc(2*time.Second, func() { // 整屏帧（三块屏约 100MB）与遮罩窗的原生大块此时已无引用：立即还给系统，不等运行时慢慢归还
		debug.FreeOSMemory()
		macos.ReleaseFreeMemory()
		diag.Push("截图: 关闭后整理内存 实占 %dMB", macos.PhysFootprint(int32(os.Getpid()))>>20)
	})
	a.fuseShotShow()
	if reopen && s.wasVisible && a.panel != nil && a.fuse == nil { // 融合时面板回到侧脊（上一行），不展开
		a.panel.Show()
	}
	a.restoreHiddenPins(s.hiddenPins)
	a.miniUnhold(miniForShot)
	if s.hint != "" {
		a.showHUD("info", s.hint)
	}
}

// ---- 出图后的动作（对应 screenshot.rs commit / save / save_as / copy_color / save_text）----

type shotAction string

const (
	shotSave    shotAction = "save"    // 复制并存入「剪贴」
	shotSection shotAction = "section" // 复制并存入指定笔记分组
	shotSend    shotAction = "send"    // 存入「剪贴」后发送到当前目标
	shotPin     shotAction = "pin"     // 钉在屏幕上（不入库）
	shotSaveAs  shotAction = "saveas"  // 另存为 PNG
)

// commitShot：出图（已含标注与圆角阴影）后结束会话并执行动作。place 为出图左上角的全局 pt（钉图用）。
func (a *app) commitShot(d *shotDisplay, act shotAction, out *image.RGBA, place shot.Point, section, caption string) {
	s := a.shot
	var buf bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&buf, out); err != nil {
		a.endShot(true)
		a.showHUD("warn", tr("截图保存失败：")+errText(err))
		return
	}
	raw := buf.Bytes()
	w, h := out.Rect.Dx(), out.Rect.Dy()
	from := s.from(d)
	a.keepShotArea(d)
	var keep *longEditor
	if act == shotSaveAs { // 遮罩关了选区原图就没了：先留一份，保存面板里取消时能找回
		keep = a.shotKeep(d)
	}
	a.endShot(act == shotSave || act == shotSection)
	diag.Push("截图: 出图 %d×%d %s", w, h, act)
	switch act {
	case shotPin:
		a.pinShot(out, d.X+place.X, d.Y+place.Y, float64(w)/d.sx, float64(h)/d.sy, caption)
		return
	case shotSaveAs:
		go a.saveShotAs(raw, keep, caption)
		return
	}
	a.storeShot(out, raw, act, section, caption, from)
}

// storeShot：图片入库（剪贴或指定分组）后按动作复制 / 发送 / 打开。
func (a *app) storeShot(img *image.RGBA, raw []byte, act shotAction, section, caption string, from shotFrom) {
	name, err := a.store.SaveImage(raw)
	if err != nil {
		a.showHUD("warn", tr("截图保存失败：")+errText(err))
		return
	}
	w, h := img.Rect.Dx(), img.Rect.Dy()
	if caption == "" {
		caption = fmt.Sprintf(tr("图片 %d×%d"), w, h)
	}
	sec := store.SectionClipboard
	if act == shotSection && section != "" {
		sec = section
	}
	n := store.Note{Section: sec, Kind: "image", ImageFile: name, ImageW: w, ImageH: h, Text: caption,
		SourceApp: from.front, BundleID: from.frontID}
	read := from.web.put(&n)
	n, dup, err := a.store.Add(n)
	if err != nil {
		a.showHUD("warn", errText(err))
		return
	}
	if !read && !dup {
		a.shotWebLate(n.ID, from.web)
	}
	if act == shotSend {
		a.send([]store.Note{n})
		return
	}
	before := a.sys.ChangeCount()
	wrote := core.WriteOwn(a.sys, []macos.Item{{macos.TypePNG: raw}}) // 已入库：登记自写，监听器不再收一条
	a.thumbs.put(thumbJob{name: name, row: true}.key(), rowThumbOf(img))
	a.showShotHUD(n, dup, func() { from.clip.back(a.sys, before, wrote) })
}

func (a *app) sectionName(id string) string {
	for _, s := range a.store.Sections() {
		if s.ID == id {
			return sectionName(s)
		}
	}
	return id
}

var saveShotDialog = func(o mygo.SaveDialogOptions) (string, error) { return mygo.Dialog.Save(o) } // 测试替换

// shotSaveDirPath：上次另存为的文件夹（一行路径），下次保存面板直接打开那里。
func shotSaveDirPath() string {
	return filepath.Join(filepath.Dir(fuseRestorePath()), "shot-save-dir.txt")
}

func shotSaveDir() string {
	if raw, err := os.ReadFile(shotSaveDirPath()); err == nil {
		if fi, err := os.Stat(string(raw)); err == nil && fi.IsDir() {
			return string(raw)
		}
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Desktop")
}

// saveShotAs：系统保存面板，默认上次的文件夹（没有就是桌面）、「Toskr 截图 2026-10-31 14.05.03.png」。
// keep 是出图前的样子（图、标注、裁剪）：取消或写入失败时气泡可「撤销」放回编辑窗；nil = 图还在别处（钉图），不用找回。
// caption 是批注说明：文件里只有编号，存好后气泡给一颗「复制说明」。
func (a *app) saveShotAs(raw []byte, keep *longEditor, caption string) {
	name := tr("Toskr 截图") + time.Now().Format(" 2006-01-02 15.04.05.png")
	path, err := saveShotDialog(mygo.SaveDialogOptions{DefaultPath: filepath.Join(shotSaveDir(), name),
		CreateDirectories: true, Filters: []mygo.FileFilter{{Name: "PNG", Extensions: []string{"png"}}}})
	if err != nil || path == "" {
		if keep != nil {
			diag.Push("截图另存为：没有选位置（可撤销）err=%v", err)
			a.onMain(func() { a.longLost(keep, "info", tr("图片没有保存")) })
		}
		return
	}
	if err = os.WriteFile(path, raw, 0o644); err == nil {
		_ = os.WriteFile(shotSaveDirPath(), []byte(filepath.Dir(path)), 0o600)
	}
	a.onMain(func() {
		if err != nil {
			diag.Push("截图另存为失败：%v", err)
			if keep != nil {
				a.longLost(keep, "warn", tr("保存失败，详情见诊断日志"))
			} else {
				a.showHUD("warn", tr("保存失败，详情见诊断日志"))
			}
			return
		}
		a.showHUD("ok", fmt.Sprintf(tr("已保存「%s」"), filepath.Base(path)))
		if caption != "" {
			a.hudOfferAction(tr("复制说明"), "copy", func() { a.copyText(caption) })
		}
	})
}

// copyShotColor：取色写剪贴板并存入「剪贴」，遮罩不关。
func (a *app) copyShotColor(v string) {
	core.WriteOwn(a.sys, []macos.Item{{macos.TypeString: []byte(v)}})
	s := a.shot
	_, _, _ = a.store.Add(store.Note{Section: store.SectionClipboard, Text: v, SourceApp: s.front, BundleID: s.frontID})
	diag.Push("截图取色存入剪贴 %s", v)
}

// copyShotText：识别结果只复制（不入库），结束截图并用气泡回报字数。
func (a *app) copyShotText(text string) {
	a.endShot(true)
	a.copyText(text)
}

// copyText：复制一段文字（不入库），气泡报字数。
func (a *app) copyText(text string) {
	a.sys.Write([]macos.Item{{macos.TypeString: []byte(text)}}, false)
	a.saidCopied(trn("已复制 %d 字", utf8.RuneCountInString(text)))
}

// saveShotText：识别结果复制并存入「剪贴」，结束截图。
func (a *app) saveShotText(text string) {
	s := a.shot
	a.endShot(true)
	a.saveClipText(text, s.front, s.frontID)
}

// saveClipText：文字复制并存入「剪贴」（来源记为 front）。
func (a *app) saveClipText(text, front, frontID string) {
	core.WriteOwn(a.sys, []macos.Item{{macos.TypeString: []byte(text)}})
	_, _, _ = a.store.Add(store.Note{Section: store.SectionClipboard, Text: text, SourceApp: front, BundleID: frontID})
	a.showHUD("ok", tr("文字已复制，存入「剪贴」"))
}
