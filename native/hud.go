package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"slices"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// HUD 按 Tauri HudView 复刻（窗口 264×100，透明、置顶、默认点击穿透）：
// 可操作的提示（可撤销 / 粘性）是「纸白说话气泡 + 尾巴指向右下角 logo」，其余是右对齐的小药丸。
// 光标进入气泡时关闭穿透：关闭钮可点，可撤销的提示显出「撤销」。

const hudW, hudH = 264, 100

//go:embed resources/hud-logo.png
var hudLogoPNG []byte

var (
	hudLogoOnce          sync.Once
	hudLogo, hudLogoMask ui.ImageSource // 原图与纯黑剪影（剪影模糊后作「跟随透明轮廓」的投影）
)

func loadHUDLogo() {
	hudLogo, _ = ui.DecodeImage(hudLogoPNG)
	src, err := png.Decode(bytes.NewReader(hudLogoPNG))
	if err != nil {
		return
	}
	b := src.Bounds()
	mask := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, al := src.At(x, y).RGBA()
			mask.SetNRGBA(x, y, color.NRGBA{A: uint8(al >> 8)})
		}
	}
	var buf bytes.Buffer
	if png.Encode(&buf, mask) == nil {
		hudLogoMask, _ = ui.DecodeImage(buf.Bytes())
	}
}

// hudIcons：Tauri HudIcon 每类的圆底色（/0.9）与图标。
var hudIcons = map[string]struct {
	icon  string
	color ui.Color
}{
	"added":     {"check", oklch(0.696, 0.17, 162.48, 0.9)},
	"ok":        {"check", oklch(0.696, 0.17, 162.48, 0.9)},
	"duplicate": {"copy-check", oklch(0.769, 0.188, 70.08, 0.9)},
	"warn":      {"triangle-alert", oklch(0.705, 0.213, 47.604, 0.9)},
	"undone":    {"undo-2", oklch(0.552, 0.016, 285.938, 0.9)},
	"info":      {"info", oklch(0.552, 0.016, 285.938, 0.9)},
	"sent":      {"send", oklch(0.685, 0.169, 237.323, 0.9)},
	"due":       {"alarm-clock", oklch(0.577, 0.245, 27.325, 0.9)},
	"xmas":      {"sparkles", ui.RGBA(198, 91, 78, 0.9)},                    // 融合的节日气泡（fusion_xmas.go）
	"ask":       {"circle-question-mark", oklch(0.577, 0.245, 27.325, 0.9)}, // 融合里的 AI 停下来了（fusion_ping.go）
	"aidone":    {"check", oklch(0.696, 0.17, 162.48, 0.9)},
	"aifail":    {"triangle-alert", oklch(0.577, 0.245, 27.325, 0.9)},
}

func hudTitle(kind, text string, count int) string {
	switch kind {
	case "added":
		if count > 1 {
			return tr("已捕获 ×") + capCount(count)
		}
		return tr("已捕获")
	case "duplicate":
		return tr("已存在相同内容")
	}
	if text != "" {
		return text
	}
	return map[string]string{"warn": tr("注意"), "undone": tr("已撤销"), "sent": tr("已发送"), "ok": tr("完成"), "info": tr("提示"), "due": tr("任务到期")}[kind]
}

// showHUD 弹出提示气泡；kind: added / duplicate / sent / warn / ok / info / undone。
// added / duplicate 的 text 是内容预览（副行），其余 kind 的 text 即标题。
// 隐身模式下只显示 warn（发送失败等必须知道的事）。主线程调用。
func (a *app) showHUD(kind, text string) { a.showHUDUndo(kind, text, nil) }

// showHUDUndo 同 showHUD，undo 非空时为可撤销气泡（带「撤销」钮）。
func (a *app) showHUDUndo(kind, text string, undo func()) {
	if kind != "warn" && a.store.Settings().Stealth {
		diag.Push("隐身: 静默气泡 kind=%s", kind)
		a.pushUndo(kind, text, undo) // 同 Tauri：隐身只压气泡，⌘Z 仍可撤销
		return
	}
	a.showHUDForce(kind, text)
	a.pushUndo(kind, text, undo)
}

// hudRetext：还在场的这条可撤销气泡换字、重新计时，不重播入场。
func (a *app) hudRetext(text string, undo func()) {
	a.hudText, a.hudUntil = text, time.Now().Add(a.store.Settings().HUDDuration())
	a.pushUndo(a.hudKind, text, undo)
	if a.hud != nil {
		a.hud.Invalidate()
	}
}

func hudOverlapsPanel(b, panel mygo.Rectangle) bool {
	return image.Rect(b.X, b.Y, b.X+b.Width, b.Y+b.Height).
		Overlaps(image.Rect(panel.X, panel.Y, panel.X+panel.Width, panel.Y+panel.Height))
}

// 操作行在弹出后才加上，按最高的气泡留位置，避免右侧按钮落进「完整」的悬停区。
func hudBounds(work, panel mygo.Rectangle) (mygo.Rectangle, bool) {
	const gap = 8
	b := mygo.Rectangle{X: work.X + work.Width - hudW - gap, Y: work.Y + gap, Width: hudW, Height: hudH}
	tall := b
	tall.Height += 28
	if hudOverlapsPanel(tall, panel) {
		if panel.X-gap-hudW < work.X {
			return b, true // 窄屏上展开的面板可能占满整屏，气泡留在屏内、排到面板上方。
		}
		b.X = panel.X - gap - hudW
	}
	return b, false
}

func (a *app) hudPanel() mygo.Rectangle {
	f := a.fuse
	if f == nil || f.shot {
		return mygo.Rectangle{}
	}
	if a.panel != nil && a.panel.IsVisible() {
		if f.cardWide() && !a.hudOverCard(f) {
			return a.fusePanelHit() // 旁边开着单页卡片：照旧指着侧脊顶上的 logo
		}
		return a.panel.Bounds() // 展开动画一开始，原生窗口就已占到最终宽度。
	}
	// 直接拖应用标题栏时，侧栏暂时藏起，按同一扇窗口的最新位置跟随。
	if f.park == fuseParkAdrift && f.seen.W > 0 && f.cur != nil && f.seenID == f.cur.ID && !f.cur.away {
		r := f.seen
		return fusePanelRect(fuseHug(int(r.X), int(r.Y), int(r.W), int(r.H)), fuseSpineW, false)
	}
	return mygo.Rectangle{}
}

// hudOverCard：气泡摆在侧脊旁会压住单页卡片（卡片拖高了、外框矮），改排到卡片左边。
func (a *app) hudOverCard(f *fusion) bool {
	h := fusePanelRect(f.frame, fuseSpineW, false).Height
	return f.cardOn() && a.fuseCardBox(f).Y < fuseSpinePad+fuseSpineCellH(h)/2-hudTipY+hudH+28
}

const hudTipY = 24 // 气泡上留白 8 点，尖角对齐第一行中心

func (a *app) hudLayout(panel mygo.Rectangle) (bounds mygo.Rectangle, side, above bool) {
	if panel.Width > 0 {
		// 「完整」下方文字占 13 点，间距 2 点。短窗隐藏文字，图标在按钮正中。
		cell, z := float32(fuseSpineCellH(panel.Height)), a.store.Settings().Zoom()
		if cell/z >= 36 {
			cell -= 15 * z
		}
		logo := mygo.Point{X: panel.X + panel.Width - fuseSpineW/2, Y: panel.Y + fuseSpinePad + int(cell/2+0.5)}
		work := fuseWorkArea(logo)
		b := mygo.Rectangle{X: panel.X - hudW, Y: max(work.Y, logo.Y-hudTipY), Width: hudW, Height: hudH + 28}
		if fuseInside(b, work) && logo.X < work.X+work.Width && logo.Y >= work.Y {
			b.Height = hudH
			return b, true, false
		}
	}
	b, above := hudBounds(fuseWorkArea(fuseCursor()), panel)
	return b, false, above
}

func (a *app) placeHUD(panel mygo.Rectangle, height int) {
	b, side, above := a.hudLayout(panel)
	a.hudDock, a.hudSide = panel, side
	b.Height = height
	a.hud.SetBounds(b)
	if above {
		macos.SetWindowLevel(a.hud.NativeHandle(), 4) // 浮动面板为 3
	} else {
		a.hud.SetAlwaysOnTop(true)
	}
	a.hud.Invalidate()
}

// 移动和缩放时与右栏同一拍更新，沿用当前通知的操作行高度、计时和动画。
func (a *app) followHUD() {
	if a.hud == nil || !a.hud.IsVisible() {
		return
	}
	panel := a.hudPanel()
	if panel == a.hudDock {
		return
	}
	// 指针正在操作通知时，侧栏收起不应把按钮从指针下移走。
	if a.hudHover && panel.Width == fuseSpineW && a.hudDock.Width > panel.Width &&
		panel.X+panel.Width == a.hudDock.X+a.hudDock.Width && panel.Y == a.hudDock.Y {
		return
	}
	a.placeHUD(panel, a.hud.Bounds().Height)
}

func (a *app) showHUDForce(kind, text string) {
	// 连发：上一条仍在场时作「被顶替」的残影下沉淡出；窗口原本收着时 logo 一并重新入场
	onScreen := a.hud != nil && a.hud.IsVisible() && !a.hudLeaving
	wasBurst := a.hudBurstOn()
	if kind == "added" && a.hudKind == "added" && (onScreen || a.hud == nil) { // 连续捕获 ×N（同 Tauri hud.streak）；没有窗口（视图测试）当作还在场
		a.hudStreak++
	} else {
		a.hudStreak, a.hudBurst = 1, nil
	}
	stay := a.hudHover && a.hudStreak > 1 // 指针还停在上面时又收进一条：清单接着开着，不先收起再展开
	if onScreen && a.hudKind != "" {
		a.hudGhost, a.hudGhostAt = &hudBubble{kind: a.hudKind, text: a.hudText, actionable: a.hudActionable(), undo: a.hudUndo != nil, due: a.hudDue, file: a.hudFile, count: a.hudStreakOf(a.hudKind), src: a.hudSrc, tag: a.hudTag, sub: a.hudSub, resend: a.hudResendTo, replace: a.hudReplaceTo, burst: wasBurst, pic: a.hudPic}, time.Time{}
	} else {
		a.hudGhost, a.hudLogoAt = nil, time.Time{}
	}
	a.hudAt, a.hudLeaving = time.Time{}, false
	a.hudKind, a.hudText, a.hudUndo, a.hudHover, a.hudTarget, a.hudDue = kind, text, nil, stay, "", nil
	a.hudSrc, a.hudTag, a.hudSub, a.hudFile, a.hudPic = "", "", "", nil, ""
	a.hudResend, a.hudResendTo = nil, ""
	a.hudReplace, a.hudReplaceTo = nil, ""
	a.hudAct, a.hudActLabel, a.hudActIcon, a.hudActInline = nil, "", "", false
	a.hudAct2, a.hudAct2Label, a.hudBills, a.hudBoxH = nil, "", nil, 0
	a.hudWhy, a.hudSwipe = failReason(kind, text), hudSwipe{}
	a.hudGen++
	gen := a.hudGen
	a.hudUntil = time.Time{}
	if a.hud == nil {
		return // 无窗口（视图测试）
	}
	height := hudH
	if a.hudWhy != "" {
		height = a.hudTall()
	}
	a.placeHUD(a.hudPanel(), height)
	a.hud.SetIgnoreMouseEvents(!stay)
	a.hud.ShowInactive()
	hold := a.store.Settings().HUDDuration() // 提示显示时长（Tauri hudDurationMs，默认 3 秒）
	switch kind {
	case "warn":
		hold = max(hold, 4*time.Second)
	case "aidone", "aifail":
		hold = max(hold, pingHold)
	}
	sticky := kind == "due" || kind == "ask" // 同 Tauri：到期气泡 sticky，只能手动点掉；等确认的答了也会收（fusePingTick）
	if sticky {
		hold = 100 * 365 * 24 * time.Hour
	}
	go a.watchHUDHover(gen, time.Now().Add(hold), sticky)
}

// hudActionable：说话气泡形态（可撤销 / 到期 / 可定位到卡，同 Tauri hudActionable 看 targetId）。
func (a *app) hudActionable() bool {
	return a.hudUndo != nil || a.hudAct != nil || a.hudWhy != "" || len(a.hudDue) > 0 || len(a.hudBills) > 0 || a.hudTarget != "" || (a.upd.pendingOpen || a.upd.newsPending) && a.hudKind == "info"
}

func (a *app) hudStreakOf(kind string) int {
	if kind != "added" {
		return 1
	}
	if !a.hudBurstOn() {
		return max(a.hudStreak, 1)
	}
	n := 0
	for _, x := range a.hudBurst { // 在气泡里撤掉的不算
		if !x.off {
			n++
		}
	}
	return n
}

// watchHUDHover 轮询光标：在气泡上时关闭穿透并暂停计时，离开后重新计时，到时收起。
func (a *app) watchHUDHover(gen int, deadline time.Time, sticky bool) {
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	for range t.C {
		p := mygo.Screen.CursorScreenPoint()
		done := false
		// Update 异步投递，下一拍前必须等主线程核对通知代次和落位，并写回 done。
		mygo.RunOnMain(func() {
			if a.hudGen != gen {
				done = true
				return
			}
			a.followHUD() // 补上侧栏隐藏、恢复、退出融合等没有移动事件的情况。
			b := a.hud.Bounds()
			in := p.X >= b.X && p.X < b.X+b.Width && p.Y >= b.Y && p.Y < b.Y+a.hudBubbleH() || a.hudSwipe.by != "" // 气泡区（不含下方 logo）；正拨着时不放手
			if in != a.hudHover {
				a.hudHover = in
				a.hud.SetIgnoreMouseEvents(!in)
				a.hud.Invalidate()
			}
			if a.hudUntil.After(deadline) {
				deadline = a.hudUntil
			}
			if (in || a.band != nil && a.band.phase == "sending" && a.band.progressHUD == gen) && !sticky {
				deadline = time.Now().Add(1200 * time.Millisecond)
			} else if time.Now().After(deadline) {
				a.dismissHUD()
				done = true
			}
		})
		if done {
			return
		}
	}
}

// dismissHUD 收起气泡：先播离场（opacity → 0、scale → 0.96，120ms ease-standard），160ms 后藏窗（同 Tauri window.rs 的 emit exit → sleep 160ms → hide）。
func (a *app) dismissHUD() {
	a.hudGen++
	gen := a.hudGen
	if a.hud == nil {
		return
	}
	a.hudLeaving, a.hudLeaveAt, a.hudGhost = true, time.Time{}, nil
	a.hud.Invalidate()
	wait := 160 * time.Millisecond
	if !a.hudSwipe.out.IsZero() { // 往右滑出去的慢一点
		wait = hudSwipeOut + 20*time.Millisecond
	}
	go func() {
		time.Sleep(wait)
		a.hud.Update(func() {
			if a.hudGen == gen && a.hudLeaving {
				a.hud.Hide()
				a.hudLeaving = false
				a.hudGone()
			}
		})
	}()
}

// hudBubble 是一条气泡的内容（当前条或被顶替的残影）。
type hudBubble struct {
	kind, text string
	actionable bool
	undo       bool             // 有可撤销操作（带「撤销」钮）
	count      int              // 连续捕获计数
	due        []string         // 任务到期气泡的任务（>1 为批量）：气泡里直接完成或稍后
	src, tag   string           // 捕获气泡：来源应用 bundle、内容类型小标
	file       []fileSuggestion // 捕获气泡：可直接归到的分组
	sub        string           // 标题下的一行小字
	resend     string           // 「添加到卡片」气泡：可改发到的目标应用名
	replace    string           // 捕获气泡：几乎相同的旧卡预览（可用新内容替换它）
	act, act2  string           // 通用操作钮的文字（hud_action.go）
	inline     bool             // act 放在标题行右侧「撤销」的位置
	why        bool             // 失败气泡：有完整的原因可以复制
	burst      bool             // 连着收的几条：右上角是「全部撤销」
	open       bool             // 指针停在上面：逐条列出来（hud_burst.go）
	pic        string           // 截图存好了：左边画这张图（hud_shot.go）
}

// captureTag：捕获气泡预览前的类型小标——纯文本不标，其余同卡片通栏（图文 ×N / 图片 / 链接 / 语言名）。
func captureTag(n store.Note) string {
	if t := cardTitle(n); t != tr("文本") {
		return t
	}
	return ""
}

// hudProgress 返回从 *at 起经过 d 的进度（0…1），*at 为零时记为本帧；动画中持续要帧。无窗口（视图测试）时恒为 1。
func (a *app) hudProgress(c *ui.Context, at *time.Time, d time.Duration) float32 {
	if a.hud == nil {
		return 1
	}
	now := c.Now()
	if at.IsZero() {
		*at = now
	}
	t := float32(now.Sub(*at)) / float32(d)
	if t < 1 {
		c.AnimationFrame()
	}
	return min(max(t, 0), 1)
}

// hudGhostPose：被顶替气泡的关键帧（1140ms，times 0 / .14 / .75 / 1，ease easeOut / linear / easeIn）。
func hudGhostPose(t float32) (y, scale, op float32) {
	switch {
	case t < 0.14:
		u := easeMOut(t / 0.14)
		return 8 * u, 1 - 0.05*u, 1 - 0.15*u
	case t < 0.75:
		return 8, 0.95, 0.85
	}
	u := easeMIn((t - 0.75) / 0.25)
	return 8 + 2*u, 0.95 - 0.02*u, 0.85 * (1 - u)
}

func (a *app) hudView(c *ui.Context) {
	registerFonts()
	k := tok(c) // 会重设窗口底色，要在下一行之前取
	c.Root().Background(ui.Transparent)
	reduce := reduceMotion(c)
	cur := hudBubble{kind: a.hudKind, text: a.hudText, actionable: a.hudActionable(), undo: a.hudUndo != nil, due: a.hudDue, file: a.hudFile, count: a.hudStreakOf(a.hudKind), src: a.hudSrc, tag: a.hudTag, sub: a.hudSub, resend: a.hudResendTo, replace: a.hudReplaceTo, act: a.hudActLabel, act2: a.hudAct2Label, inline: a.hudActInline, why: a.hudWhy != "", burst: a.hudBurstOn(), pic: a.hudPic}
	if cur.open = cur.burst && a.hudHover; !cur.open {
		a.hudBurstAt = time.Time{}
	}
	// 进场：opacity 0 → 1、y 10 → 0、scale 0.982 → 1（160ms ease-standard）；离场叠乘 opacity → 0、scale → 0.96
	duration := 160 * time.Millisecond
	if a.hudSide && !reduce {
		duration = 210 * time.Millisecond
	}
	e := easeStandard(a.hudProgress(c, &a.hudAt, duration))
	op, dy, sc := e, 10*(1-e), 0.982+0.018*e
	lop := easeStandard(a.hudProgress(c, &a.hudLogoAt, 160*time.Millisecond)) // logo 独立进场：opacity + y 4 → 0
	ldy := 4 * (1 - lop)
	if a.hudLeaving {
		l := easeStandard(a.hudProgress(c, &a.hudLeaveAt, 120*time.Millisecond))
		lop *= 1 - l
		if a.hudSwipe.out.IsZero() || reduce {
			op, sc = op*(1-l), sc*(1-0.04*l)
		}
	}
	if a.hudSide {
		dy, sc = 0, 0.18+0.82*op
	}
	var ghost *hudBubble
	var gy, gs, gop, gt float32
	if a.hudGhost != nil {
		gt = a.hudProgress(c, &a.hudGhostAt, 1140*time.Millisecond)
		if gt >= 1 {
			a.hudGhost = nil
		} else {
			ghost = a.hudGhost
			gy, gs, gop = hudGhostPose(gt)
		}
	}
	if reduce { // 减弱动效：只淡入淡出，不位移不缩放（MotionConfig reducedMotion="user"）
		dy, sc, ldy, gy, gs = 0, 1, 0, 0, 1
	}
	ui.Column(c).Fill().Padding(8, 12, 0, 12).AlignItems(ui.End).Children(func() {
		ui.Box(c).FillWidth().Children(func() {
			if ghost != nil {
				ui.Column(c).Absolute().Top(0).Left(0).Right(0).PassThrough().Opacity(gop).Translate(0, gy).Scale(gs, gs).
					Children(func() { a.hudBubbleView(c, k, *ghost, gt*1140) })
			}
			bubble := ui.Column(c).FillWidth().HandleInput(func(ev ui.InputEvent) bool { return a.hudScroll(ev) })
			dx, left := a.hudSwipeShift(c, bubble)
			bubble.Opacity(op * left)
			if a.hudSide {
				// 以右侧尖角为原点，气泡从图标向左展开，再原路收回。
				bubble.TransformOrigin(1+10.0/(hudW-24), 0).Scale(sc, sc).Translate(dx, (hudTipY-8)*(1-sc))
			} else {
				bubble.Translate(dx, dy).Scale(sc, sc)
			}
			bubble.Children(func() { a.hudBubbleView(c, k, cur, -1) })
		})
		if !cur.actionable || a.hudSide {
			return
		}
		hudLogoOnce.Do(loadHUDLogo)
		if hudLogo != nil {
			dy, sigma, alpha := float32(2), float32(5), float32(0.28)
			if c.Theme().Dark {
				dy, sigma, alpha = 3, 7, 0.55
			}
			ui.Box(c).Size(36, 36).Margin(-6, 2, 0, 0).Opacity(lop).Translate(0, ldy).Children(func() {
				if hudLogoMask != nil {
					ui.Image(c, hudLogoMask).Absolute().Top(dy).Left(0).Size(36, 36).Blur(sigma).Opacity(alpha)
				}
				ui.Image(c, hudLogo).Absolute().Top(0).Left(0).Size(36, 36)
			})
		}
	})
}

// hudBubbleView 画一条气泡；ghostMs ≥ 0 时是被顶替的残影（纸色 160ms 换暗一档、尾巴 80ms 淡出，不响应指针）。
func (a *app) hudBubbleView(c *ui.Context, k tokens, b hudBubble, ghostMs float32) {
	paper, ink, ghostPaper := oklch(0.965, 0.012, 90, 1), oklch(0.24, 0.01, 90, 1), oklch(0.885, 0.014, 90, 1)
	if c.Theme().Dark {
		paper, ink, ghostPaper = oklch(0.9, 0.014, 90, 1), gray(0.205, 1), oklch(0.8, 0.014, 90, 1)
	}
	th := theme()
	if p, i, g, ok := th.HudColors(); ok {
		paper, ink, ghostPaper = p, i, g
	}
	ghost := ghostMs >= 0
	tailOp := float32(1)
	if ghost {
		paper = mixColor(paper, ghostPaper, easeStandard(min(ghostMs/160, 1)))
		tailOp = 1 - easeMInOut(min(ghostMs/80, 1))
	}
	if a.hudSide && !ghost && a.hudDock.Width == fuseSpineW {
		// 最后画，盖住气泡边线。完整面板展开时右栏图标不可见，不画尖角。
		defer func() {
			ui.Icon(c, hudSideTail).Absolute().Right(-11).Top(7).Size(16, 18).TextColor(ink.Alpha(.2)).IgnoreInput(true)
			ui.Icon(c, hudSideTail).Absolute().Right(-10).Top(8).Size(16, 16).TextColor(paper).IgnoreInput(true)
		}()
	}
	ic := hudIcons[b.kind]
	if ic.icon == "" {
		ic = hudIcons["info"]
	}
	icon := func() {
		ui.Box(c).Size(20, 20).Shrink(0).Children(func() {
			ui.Box(c).Size(20, 20).Radius(10).Background(ic.color).Center().Children(func() { licon(c, ic.icon, 12, ui.RGB(255, 255, 255)) })
			if img := a.appIcon(b.src); img != nil { // 来源应用小图标叠在状态圆右下角
				ui.Image(c, img).Absolute().Left(11).Top(11).Size(12, 12).Label(tr("来源应用"))
			}
		})
	}
	title := hudTitle(b.kind, b.text, b.count)
	if !b.actionable {
		ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
			pill := ui.Row(c).Padding(4, 12, 4, 6).Gap(6).Radius(16).Background(paper).AlignItems(ui.Center)
			if !th.HudPill(pill) {
				shade(hudEdge(pill, k.dark), k, shadeLift)
			}
			pill.Children(func() {
				icon()
				if b.sub == "" {
					text(c, title, 12, 15, 500, ink).Wrap().MaxLines(3)
					return
				}
				ui.Column(c).Shrink(1).Children(func() {
					text(c, title, 12, 15, 500, ink).Wrap().MaxLines(2)
					text(c, b.sub, 10, 12.5, 400, ink.Alpha(0.55)).SingleLine()
				})
			})
			if !ghost {
				a.hudBoxH = int(pill.Bounds().Y + pill.Bounds().H)
				if a.hudPress(c, pill, "pill") {
					a.dismissHUD()
				}
			}
		})
		return
	}
	balloon := ui.Column(c).FillWidth().Padding(6, 6, 6, 10).Radius(rr(18)).Background(paper)
	if !th.HudBalloon(balloon) {
		shade(hudEdge(balloon, k.dark), k, shadeLift)
	}
	if !ghost {
		a.hudBoxH = int(balloon.Bounds().Y + balloon.Bounds().H)
	}
	hover := a.hudHover && !ghost
	main := func() {
		if b.pic != "" {
			a.hudShotRow(c, ink, b, title, hover, ghost)
			return
		}
		icon()
		body := tipOf(c, ui.Column(c).Grow(1).Basis(0), tr("点击查看")).Role(ui.RoleButton).Label(title)
		body.Children(func() {
			switch {
			case b.kind == "warn": // 失败的原因要看得全些
				text(c, title, 12, 15, 500, ink).Wrap().MaxLines(3).FillWidth()
			case len(b.due) > 0: // 到期的任务名同样：最多两行
				text(c, title, 12, 15, 500, ink).Wrap().MaxLines(2).FillWidth()
			default:
				tightText(c, title, 12, 15, 500, ink).FillWidth()
			}
			if b.open {
				if len(a.hudBurst) > hudBurstRows {
					tightText(c, trn("最近 %d 条", hudBurstRows), 10, 12.5, 400, ink.Alpha(0.55)).FillWidth()
				}
			} else if (b.kind == "added" || b.kind == "duplicate") && b.text != "" {
				if b.tag == "" {
					tightText(c, b.text, 10, 12.5, 400, ink.Alpha(0.55)).FillWidth()
				} else { // 类型小标 + 预览
					ui.Row(c).Gap(4).AlignItems(ui.Center).FillWidth().Children(func() {
						ui.Row(c).Height(12.5).Padding(0, 4).Radius(3).Background(ink.Alpha(0.1)).AlignItems(ui.Center).Shrink(0).
							Children(func() { text(c, b.tag, 9, 12.5, 500, ink.Alpha(0.7)).SingleLine() })
						tightText(c, b.text, 10, 12.5, 400, ink.Alpha(0.55)).Grow(1).Basis(0)
					})
				}
			}
			if b.sub != "" {
				tightText(c, b.sub, 10, 12.5, 400, ink.Alpha(0.55)).FillWidth()
			}
		})
		if !ghost && a.hudPress(c, body, "body") {
			a.hudOpen()
		}
		if len(b.due) > 0 { // 到期气泡没有撤销，只留关闭
			x := hudClose(c, ink, true)
			if !ghost && x.Clicked() {
				a.closeHUD()
			}
			return
		}
		// 标题行右侧的小按钮。它和 × 挨近一点：标题多出的 7pt 正好写全「已收进 · Claude Code」
		small := func(icon, label string) bool {
			return hudSmall(c, ink, icon, label).Margin(0, 0, 0, -2).Clicked() && !ghost
		}
		if !b.undo { // 没有撤销：只可定位（如「已存在相同内容」），或者右侧是「打开」一类
			if b.inline && small("", b.act) {
				a.hudActNow()
			}
			x := hudClose(c, ink, hover)
			if b.inline {
				x.Margin(0, 0, 0, -5)
			}
			if !ghost && x.Clicked() {
				a.closeHUD()
			}
			return
		}
		if b.burst {
			if small("undo-2", tr("全部撤销")) {
				a.hudUndoAll()
			}
		} else if small("undo-2", tr("撤销")) && a.hudUndo != nil {
			a.hudUndoNow()
		}
		x := hudClose(c, ink, hover).Margin(0, 0, 0, -5)
		if !ghost && x.Clicked() {
			a.dismissHUD()
		}
	}
	balloon.Children(func() {
		head := ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center)
		if b.burst {
			head.Height(hudBurstHead)
		}
		head.Children(main)
		if len(b.due) > 0 {
			a.hudDueActions(c, ink, paper, b.due, ghost)
		}
		if len(b.file) > 0 { // 去向钮单独一行，与标题左缘对齐（标题行右侧有撤销 / 关闭，放不下三个）
			a.hudFileActions(c, ink, b.file, ghost)
		}
		if b.resend != "" {
			a.hudResendAction(c, ink, b.resend, ghost)
		}
		if b.replace != "" {
			a.hudReplaceAction(c, ink, b.replace, ghost)
		}
		if b.act != "" && !b.inline || b.why {
			a.hudActAction(c, ink, b, ghost)
		}
		if b.open {
			a.hudBurstList(c, ink)
		}
	})
	if a.hudSide {
		return
	}
	// 尾巴：22×13 固定几何，从气泡右下弯向 logo
	ui.Row(c).FillWidth().Height(12).Margin(-1, 0, 0, 0).Justify(ui.End).Padding(0, 14, 0, 0).Opacity(tailOp).Children(func() {
		ui.Box(c).Size(22, 13).Children(func() {
			if !th.HudTail(c) {
				ui.Icon(c, hudTail).Absolute().Top(4).Left(0).Size(22, 13).TextColor(k.floatCastB).Blur(5) // 尾巴随气泡同一组投影
			}
			ui.Icon(c, hudTail).Absolute().Top(0).Left(0).Size(22, 13).TextColor(paper)
		})
	})
}

// hudSmall：气泡里的小按钮（撤销、打开、归到分组）。
func hudSmall(c *ui.Context, ink ui.Color, icon, label string) ui.Element {
	e := ui.Row(c).Height(20).Padding(2, 6).Gap(4).Radius(rr(6)).AlignItems(ui.Center).Shrink(0).Role(ui.RoleButton).Label(label)
	if e.Hovered() {
		e.Border(1, ink.Alpha(0.45)).Background(ink.Alpha(0.08))
	} else {
		e.Border(1, ink.Alpha(0.25))
	}
	e.Children(func() {
		if icon != "" {
			licon(c, icon, 10, ink.Alpha(0.75))
		}
		text(c, label, 10, 14, 400, ink.Alpha(0.75)).SingleLine()
	})
	return e
}

// hudEdge：气泡 / 胶囊的双线边（同 floatEdge 的两条线，纸色不变）：1px 外暗线 + 整圈 1px 内亮线。
// 外暗线画成外扩 1 的投影：气泡原来没有描边，用 Border 会把内容挤 1pt。
func hudEdge(e ui.Element, dark bool) ui.Element {
	line, rim := ui.RGBA(20, 20, 24, 0.13), gray(1, 0.6)
	if dark {
		line, rim = gray(0, 0.35), gray(1, 0.5)
	}
	return e.Shadow(0, 0, 0, 1, line).InsetShadow(0, 0, 0, 1, rim)
}

var hudSideTail = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill="currentColor" d="M0 0H4C7 5 10 6 15 7.3Q16.5 8 15 8.7C10 10 7 11 4 16H0Z"/></svg>`))
var hudTail = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 22 13"><path fill="currentColor" d="M2 0 H20 C19.6 3.8 20.2 7.6 21.6 10.8 Q22.4 12.6 20.6 12.3 C13.8 11.2 6 7.4 2 0 Z"/></svg>`))

func (a *app) createHUD() {
	a.hud = mygo.NewWindow(mygo.WindowOptions{
		Title: "Toskr HUD", Panel: true, Hidden: true, Frameless: true, Transparent: true, DisableShadow: true,
		Width: hudW, Height: hudH, DisableResize: true, AlwaysOnTop: true,
		Content: ui.View(a.hudView),
	})
	a.hud.SetIgnoreMouseEvents(true)
	a.hud.SetVisibleOnAllWorkspaces(true)
	// 气泡在屏上时收起面板，系统会把键盘转给气泡：接着按的 ⌘W 关掉的是这扇窗口，之后所有气泡都不再出现、也不报错（用户 2026-12-24）。
	macos.NeverKey(a.hud.NativeHandle())
	a.hud.OnClose(func(e *mygo.CloseEvent) { // 别的工具也能关它：只收起，不销毁
		if !a.quitting {
			e.PreventDefault()
			diag.Push("气泡: 有人要关掉气泡窗口，只收起")
			a.dismissHUD()
		}
	})
}

func vibrancyFor(glassSetting string) mygo.Vibrancy {
	switch glassSetting {
	case "clear":
		return mygo.VibrancyGlassClear
	case "none":
		return mygo.VibrancyNone
	}
	return mygo.VibrancyGlass
}

// hudBubbleH：气泡区高度（光标在其中时关闭鼠标穿透）：按画出来的实际高度，下面的 logo 不算；还没画过时给一行的高度。
func (a *app) hudBubbleH() int {
	if a.hudBurstOn() && a.hudHover {
		return a.hudBurstBottom()
	}
	if a.hudBoxH > 0 {
		return a.hudBoxH
	}
	return 60
}

// hudOfferFile：刚捕获进收件箱的那条，气泡上直接给 2–3 个去向（建议分组排第一）；没有用户分组就不给。
func (a *app) hudOfferFile(n store.Note) {
	if n.Section != store.SectionInbox || a.hudKind != "added" || a.hudTarget != n.ID || a.hudBurstOn() {
		return // 捕获直接进了分组 / 隐身模式没弹气泡 / 连着收的几条在展开后逐条归
	}
	a.hudFile = a.newFileIndex(a.store.Notes()).choices(n, 3)
	if a.hud != nil && len(a.hudFile) > 0 {
		a.hud.SetSize(hudW, hudH+28)
	}
}

// hudFileActions：捕获气泡里的去向钮；点一下归过去，气泡换成可撤销的「已归到」。
func (a *app) hudFileActions(c *ui.Context, ink ui.Color, file []fileSuggestion, ghost bool) {
	ui.Row(c).Margin(4, 4, 2, 28).Gap(4).Children(func() {
		a.hudFileChips(c, ink, file, func(b ui.Element, section string) {
			if !ghost && b.Clicked() {
				a.hudFileTo(section)
			}
		})
	})
}

// hudFileChips 画一排去向，每颗交给 on 处理点击。建议分组（有依据）是浅底实心，其余只有描边。
func (a *app) hudFileChips(c *ui.Context, ink ui.Color, file []fileSuggestion, on func(b ui.Element, section string)) {
	for _, f := range file {
		name := a.sectionLabel(f.section)
		if name == "" {
			continue
		}
		tip := fmt.Sprintf(tr("归到「%s」"), name)
		if f.why != "" {
			tip += " · " + f.why
		}
		b := tipOf(c, ui.Row(c).Height(20).Padding(0, 7).Radius(rr(6)).AlignItems(ui.Center).Shrink(0).Key("hf-"+f.section).Role(ui.RoleButton).Label(tip), tip)
		bg, bd := ui.Transparent, ink.Alpha(0.25)
		if f.why != "" {
			bg, bd = ink.Alpha(0.1), ink.Alpha(0.1)
		}
		if b.Hovered() {
			bg, bd = ink.Alpha(0.16), ink.Alpha(0.3)
		}
		b.Background(bg).Border(1, bd)
		b.Children(func() { text(c, preview(name, 6), 10, 14, 500, ink.Alpha(0.85)).SingleLine() })
		on(b, f.section)
	}
}

// hudFileTo：把气泡对应的那条归到 section（已不在收件箱则只收起气泡）。
func (a *app) hudFileTo(section string) {
	id := a.hudTarget
	if a.fileInbox([]string{id}, func(store.Note) string { return section }, false) == 0 {
		a.dismissHUD()
		return
	}
	// 同一个气泡里点的：原地换成「已归到」——不留旧气泡的下沉残影（两条叠着淡出看着卡），也不重播进场
	a.hudGhost, a.hudAt = nil, time.Now().Add(-time.Second)
}

// hudOfferResend：「添加到卡片」气泡上加一颗「改发到 <目标>」——误进卡片时一步撤销并照常外发。
func (a *app) hudOfferResend(to string, resend func()) {
	a.hudResend, a.hudResendTo = resend, to
	if a.hud != nil {
		a.hud.SetSize(hudW, hudH+28)
	}
}

// hudResendAction：气泡第二行的「改发到 <目标>」钮（与去向钮同款，左缘对齐标题）。
func (a *app) hudResendAction(c *ui.Context, ink ui.Color, to string, ghost bool) {
	ui.Row(c).Margin(4, 4, 2, 28).Children(func() {
		label := fmt.Sprintf(tr("改发到 %s"), preview(to, 12))
		tip := fmt.Sprintf(tr("撤销添加，改为发送到 %s"), to)
		b := tipOf(c, ui.Row(c).Height(20).Padding(0, 7).Gap(4).Radius(rr(6)).AlignItems(ui.Center).Shrink(0).Key("hr-send").Role(ui.RoleButton).Label(tip), tip)
		bg, bd := ink.Alpha(0.1), ink.Alpha(0.1)
		if b.Hovered() {
			bg, bd = ink.Alpha(0.16), ink.Alpha(0.3)
		}
		b.Background(bg).Border(1, bd)
		b.Children(func() {
			licon(c, "send", 10, ink.Alpha(0.75))
			text(c, label, 10, 14, 500, ink.Alpha(0.85)).SingleLine()
		})
		if !ghost && b.Clicked() {
			a.hudResendNow()
		}
	})
}

// hudResendNow：执行改发（撤销添加 + 外发）；外发自己会弹结果气泡。
func (a *app) hudResendNow() {
	fn := a.hudResend
	if fn == nil {
		return
	}
	a.hudResend, a.hudResendTo = nil, ""
	a.dropHUDUndo()
	fn()
}

// hudDueActions：任务到期气泡底部一排按钮，占满宽度。单条「完成」+ 10 分 · 1 小时 · 今晚 · 明早；
// 几条一起到期时「逐条处理」+ 后三个（作用于全部）。悬停写推到几点；已过的时刻不给。
func (a *app) hudDueActions(c *ui.Context, ink, paper ui.Color, ids []string, ghost bool) {
	now := a.now()
	ui.Row(c).FillWidth().Margin(6, 0, 0, 0).Gap(4).Children(func() {
		btn := func(key, label, tip string, solid bool) bool {
			b := ui.Row(c).Height(22).Grow(1).Padding(0, 4).Radius(rr(7)).AlignItems(ui.Center).Justify(ui.Center).Key("hd-" + key).Role(ui.RoleButton).Label(label)
			if tip != "" {
				b = tipOf(c, b, tip)
			}
			col := ink.Alpha(0.8)
			switch {
			case solid:
				col = paper
				b.Background(ink.Alpha(map[bool]float32{true: 1, false: 0.86}[b.Hovered()]))
			case b.Hovered():
				b.Background(ink.Alpha(0.06)).Border(1, ink.Alpha(0.4))
			default:
				b.Border(1, ink.Alpha(0.25))
			}
			b.Children(func() { text(c, label, 10, 14, 500, col).SingleLine() })
			return !ghost && b.Clicked()
		}
		until := func(at time.Time) string { return fmt.Sprintf(tr("推迟到 %s"), dueBadge(at, now)) }
		if len(ids) > 1 {
			if btn("each", tr("逐条处理"), "", true) {
				a.hudTriage(ids)
			}
		} else {
			if btn("done", tr("完成"), "", true) {
				a.hudDueAction(ids, "complete", 0)
			}
			if btn("10", trAs("10 分", "10m"), until(now.Add(10*time.Minute)), false) {
				a.hudDueAction(ids, "snooze", 10)
			}
		}
		if btn("60", trAs("1 小时", "1h"), until(now.Add(time.Hour)), false) {
			a.hudDueAction(ids, "snooze", 60)
		}
		for _, o := range dueLaterOptions(now) { // D3：推到今晚 / 明早
			if btn(o.key, o.label, until(o.at), false) {
				a.hudDueTo(ids, o.at)
			}
		}
	})
}

// hudTriage：打开面板，直接逐条处理这几条。
func (a *app) hudTriage(ids []string) {
	a.closeHUD()
	if a.panel != nil {
		a.showPanel()
	}
	a.openDueTasks()
	if !a.hbar() { // 横栏没有放逐条处理的地方，停在任务页
		a.startTriage(ids)
	}
}

// dueLaterOptions：到期气泡里「今晚」（20:00）「明早」（9:00）（今晚已过 19:30 就不给今晚）。
func dueLaterOptions(now time.Time) []struct {
	key, label string
	at         time.Time
} {
	day := dayStart(now)
	var out []struct {
		key, label string
		at         time.Time
	}
	if tonight := day.Add(eveningHour * time.Hour); tonight.Sub(now) >= 30*time.Minute {
		out = append(out, struct {
			key, label string
			at         time.Time
		}{"tonight", trAs("今晚", "8 PM"), tonight})
	}
	out = append(out, struct {
		key, label string
		at         time.Time
	}{"morning", trAs("明早", "9 AM"), day.AddDate(0, 0, 1).Add(9 * time.Hour)})
	return out
}

// hudDueTo：把仍未完成的到期任务推到 at（清掉已提醒标记）。
func (a *app) hudDueTo(ids []string, at time.Time) {
	a.dismissHUD()
	n := 0
	for _, t := range a.store.Tasks() {
		if t.Status != "done" && slices.Contains(ids, t.ID) {
			t.Postpone(at)
			_ = a.store.UpdateTask(t)
			n++
		}
	}
	if n == 0 {
		a.showHUD("info", tr("任务已处理或已删除"))
		return
	}
	a.showHUD("ok", fmt.Sprintf(tr("已推迟到 %s"), dueBadge(at, a.now())))
}

// hudDueAction 同 Tauri HUD_DUE_ACTION：只处理仍未完成的任务；完成走 setTaskStatus（重复任务会生成下一期）。
func (a *app) hudDueAction(ids []string, action string, minutes int) {
	a.dismissHUD()
	var live []store.Task
	for _, t := range a.store.Tasks() {
		if t.Status != "done" && slices.Contains(ids, t.ID) {
			live = append(live, t)
		}
	}
	if len(live) == 0 {
		a.showHUD("info", tr("任务已处理或已删除"))
		return
	}
	if action == "complete" {
		if len(live) > 1 {
			a.bulkComplete(live)
		} else if !a.completeTask(live[0]) {
			a.showHUD("ok", tr("已完成"))
		}
		return
	}
	var liveIDs []string
	for _, t := range live {
		liveIDs = append(liveIDs, t.ID)
	}
	at := a.store.SnoozeTasks(liveIDs, minutes, a.now())
	a.showHUD("ok", fmt.Sprintf(tr("已推迟到 %s"), clockText(at, "15:04")))
}

// hudOpen：点气泡本体查看——到期提醒去提醒页（单条打开该任务），捕获类定位到那张卡，其余唤出面板。
func (a *app) hudOpen() {
	if f := a.fuse; f != nil && f.bell.gen == a.hudGen && a.hudAct != nil { // AI 停下来的提醒：点哪里都是去看那扇窗口
		a.hudActNow()
		return
	}
	due, target := a.hudDue, a.hudTarget
	bills := a.hudBills
	update := a.upd.pendingOpen && a.hudKind == "info"
	news := a.upd.newsPending && a.hudKind == "info"
	a.closeHUD() // 点开看过了：不再弹回来
	if news {
		a.openWhatsNew()
		return
	}
	if update {
		a.openUpdate()
		return
	}
	if len(bills) == 1 {
		a.focusBill(bills[0])
	} else if len(bills) > 1 {
		a.openBills()
	}
	if a.panel != nil {
		a.showPanel()
	}
	switch {
	case len(due) > 0:
		if len(due) == 1 {
			a.focusTask(due[0])
		} else {
			a.openDueTasks()
		}
	case target != "":
		if n, ok := a.store.Note(target); ok {
			a.focusNote(n)
		}
	}
}

// hudClose：气泡关闭钮，悬停底色加深、图标转实（同 Tauri HUD close hover）。会自己收起的气泡，鼠标移上来才显出它（show），位置一直占着。
func hudClose(c *ui.Context, ink ui.Color, show bool) ui.Element {
	x := tipOf(c, ui.Box(c).Size(22, 22).Radius(11).Center(), tr("关闭")).Role(ui.RoleButton).Label(tr("关闭"))
	x.Opacity(x.AnimateTo("reveal", map[bool]float32{true: 1}[show], tweenTw))
	bg, fg := ink.Alpha(0.1), ink.Alpha(0.6)
	if x.Hovered() {
		bg, fg = ink.Alpha(0.18), ink.Alpha(0.9)
	}
	fadeColor(x, "bg", bg, tweenControl)
	x.AnimatePose(ui.Pose{Scale: pressScale(x.Pressed(), 0.94)}, tweenControl)
	x.Children(func() { licon(c, "x", 14, fg) })
	return x
}
