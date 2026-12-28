package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 把选中的文字拖到左栏另一个应用的图标上：填进那扇窗口的输入框，不按回车，舞台不换窗口（用户 2026-12-24 选「通9 拖到图标」）。
// 后台应用收不到 ⌘V，所以把键盘借给目标约半秒（macos.KeyTo，窗口前后不变），贴完还给原来那扇。

type fuseRailFill struct {
	over  string       // 文字正拖在哪一格上（上一帧）：这时不出悬停预览和文字提示
	next  string       // 这一帧的，画完换给 over
	down  bool         // 按着鼠标
	seq   atomic.Int64 // 上次松开鼠标时拖放剪贴板的版本号；按着时变了 = 系统正在拖东西
	catch uint8        // 外框这会儿怎么接鼠标（fuseCatch*）
	live  atomic.Bool  // 系统正在拖东西

	// 这一次按下的经过，松手时记日志、没拖起来时给提示
	from  mygo.Point    // 按下时指针在外框里的位置
	at    time.Time     // 什么时候按下的
	moved bool          // 按下后指针动过了
	held  time.Duration // 按住多久才动
	rail  bool          // 到过左栏
	on    string        // 指针此刻压着哪一格（不管系统有没有在拖东西）
	onAt  time.Time     // 什么时候压上去的
	took  bool          // 那一格收到了系统的拖动

	cells map[string]ui.Rect // 左栏每一格在外框里的位置，上一帧的
	drags map[string]bool    // 从这个应用拖出来过：没拖起来就不是它不支持
	told  map[string]bool    // 提示过的（应用 + 哪一种）：每次进融合各说一次，选字划过头时不反复打扰
}

const (
	fuseCatchNone uint8 = iota // 照常：按区域（inputRegions）
	fuseCatchTake              // 拖着东西到了左栏附近：整扇接住
	fuseCatchPass              // 又离开了：整扇放行，舞台里的应用照常能接
)

const fuseCatchPad = 24 // 左栏往舞台里多认这么宽：指针进格子之前就要接住

const (
	fuseHoldEnough = 400 * time.Millisecond // 按住这么久才动还没拖起来，就是应用不支持（一拍 0.1 秒，所以比提示里说的半秒短一点）
	fuseStuckDwell = 300 * time.Millisecond // 在图标上停这么久才松手，才算想拖过来，不是选字划过了头
)

// 测试替换。
var (
	fuseKeyTo      = macos.KeyTo
	fuseKeyWindow  = macos.KeyWindow
	fuseDragSeq    = macos.DragSeq
	fuseDragTypes  = macos.DragTypes
	fusePasteFocus = macos.CheckPasteFocus
	fuseFillOver   = ui.DataDragOver
	fuseCatch      = func(f *fusion, through bool) {
		if f.win != nil {
			f.win.SetIgnoreMouseEvents(through)
		}
	}
)

// fuseCatchTick：从舞台里的应用拖文字到左栏时，让外框接得住。外框只有左栏和四边接鼠标（SetInputRegion），
// 而且按着鼠标期间一直保持按下时的样子，从舞台按下的拖动整段都会穿过去。
// 系统只在指针移动时才重新判断落在哪扇窗口：接晚了、指针已经停在图标上，这一次就收不到（实测），
// 所以按着鼠标时由 fuseWatch 每 12ms 看版本号，变了就调这里，不等监督循环的 0.1 秒一拍。界面线程。
func (a *app) fuseCatchTick() {
	f := a.fuse
	if f == nil {
		return
	}
	r := &f.fill
	if !fuseMouseDown() {
		if r.down {
			if line := r.trace(f); line != "" {
				diag.Push("%s", line)
				a.fuseStuckTip(f)
			}
			r.down, r.moved, r.held, r.rail, r.on = false, false, 0, false, ""
			r.live.Store(false)
		}
		r.seq.Store(int64(fuseDragSeq())) // 有的应用松手后才清拖放剪贴板：每拍都记，免得下次按下被当成在拖东西
		if r.catch != fuseCatchNone {
			r.catch = fuseCatchNone
			if !f.adrift {
				fuseCatch(f, false) // 没按着鼠标时立刻按区域重算
			}
		}
		return
	}
	p := fuseCursor()
	x, y := p.X-f.frame.X, p.Y-f.frame.Y
	now := fuseNow()
	if !r.down {
		r.down, r.from, r.at = true, mygo.Point{X: x, Y: y}, now
	}
	if dx, dy := x-r.from.X, y-r.from.Y; !r.moved && dx*dx+dy*dy > 16 {
		r.moved, r.held = true, now.Sub(r.at)
	}
	r.rail = r.rail || x >= 0 && x < fuseRailW && y >= 0 && y < f.frame.Height
	r.took = r.over != ""
	if on := r.hit(x, y); on != r.on {
		r.on, r.onAt = on, now
	}
	if r.seq.Load() == 0 || f.overview != nil || f.adrift { // 淡出的外框不接鼠标（fuseCastOff）
		return
	}
	if !r.live.Load() {
		if !r.dragging() {
			return
		}
		r.live.Store(true)
	}
	in := x >= 0 && x < fuseRailW+fuseCatchPad && y >= 0 && y < f.frame.Height
	switch {
	case in && r.catch != fuseCatchTake:
		r.catch = fuseCatchTake
		fuseCatch(f, false)
	case !in && r.catch == fuseCatchTake:
		r.catch = fuseCatchPass
		fuseCatch(f, true)
	}
}

// trace：松手时记一行，说清这一次拖动断在哪一步：应用没开始拖、外框没接住，还是格子没收。只看从舞台拖到左栏的。
func (r *fuseRailFill) trace(f *fusion) string {
	switch {
	case !r.rail || r.from.X < fuseRailW || r.from.X >= f.frame.Width || r.from.Y < 0 || r.from.Y >= f.frame.Height:
		return ""
	case !r.live.Load():
		return fmt.Sprintf("融合: 从舞台按着鼠标到了左栏，但 %s 没有开始拖东西（按住 %d 毫秒才动，松手时在图标上=%v）", f.cur.Bundle, r.held.Milliseconds(), r.on != "")
	}
	return fmt.Sprintf("融合: 从 %s 拖东西到左栏，外框接住=%v 松手时在图标上=%v 格子收到=%v 淡出=%v 类型=%v", f.cur.Bundle, r.catch == fuseCatchTake, r.on != "", r.took, f.adrift, fuseDragTypes())
}

func (r *fuseRailFill) hit(x, y int) string {
	for key, b := range r.cells {
		if fx, fy := float32(x), float32(y); fx >= b.X && fx < b.X+b.W && fy >= b.Y && fy < b.Y+b.H {
			return key
		}
	}
	return ""
}

// fuseStuckTip：按着鼠标从当前窗口到了左栏的图标上，应用却没开始拖——说怎么做，不然看着像没反应（用户 2026-12-25 选）。
// 分两种：多数应用要先按住选中的文字，马上移动会变成重新选字；有的应用按多久都拖不出来（Alma 这类 mygo 写的），给另一条路。
func (a *app) fuseStuckTip(f *fusion) {
	r := &f.fill
	bundle := f.cur.Bundle
	if r.live.Load() {
		if r.drags == nil {
			r.drags = map[string]bool{}
		}
		r.drags[bundle] = true
		return
	}
	front, ok := a.sys.Frontmost()
	if r.on == "" || fuseNow().Sub(r.onAt) < fuseStuckDwell || !ok || front.PID != f.cur.PID || f.cur.own != nil || f.adrift || f.overview != nil || f.moving() {
		return
	}
	cant := r.held >= fuseHoldEnough && !r.drags[bundle]
	key := fmt.Sprint(bundle, cant)
	if r.told[key] {
		return
	}
	if r.told == nil {
		r.told = map[string]bool{}
	}
	r.told[key] = true
	if cant {
		a.showHUD("info", fmt.Sprintf(trAs("%s 的文字拖不出来，选中后双击 %s 收进来再发", "Can’t drag text out of %s. Select it, double-tap %s, then send"), a.slotName(f.cur), a.captureKeyLabel()))
		return
	}
	a.showHUD("info", trAs("先按住选中的文字半秒，再拖", "Hold the selected text for half a second, then drag"))
}

// dragging：按下鼠标以后系统开始拖东西了（或已经认出在拖）。fuseWatch 在后台线程问，一次约 0.01 毫秒。
func (r *fuseRailFill) dragging() bool {
	seq := r.seq.Load()
	return r.live.Load() || seq != 0 && int64(fuseDragSeq()) != seq
}

// fuseFillTarget：拖到左栏这一格时填哪扇，填不了时 why 说原因。文字多半是从当前窗口拖出来的，不填回它自己：
// 同一格里还有别的窗口时填那扇。其余和点这一格会切到的那扇一致。
func (a *app) fuseFillTarget(f *fusion, it fuseRailItem) (s *fuseSlot, why string) {
	s = f.railPick(it)
	if front, ok := a.sys.Frontmost(); s == f.cur && ok && front.PID == f.cur.PID {
		rest := slices.DeleteFunc(slices.Clone(it.slots), func(x *fuseSlot) bool { return x == f.cur || x.own != nil })
		switch {
		case len(rest) == 0:
			return nil, trAs("这就是当前窗口", "This is the current window")
		case it.stacked():
			s = it.beside(f.cur)
		case len(rest) > 1:
			return nil, trAs("横排里的窗口，直接拖过去", "Drag straight to the window in this split")
		default:
			s = rest[0]
		}
	}
	switch {
	case s.own != nil:
		return nil, trAs("拖到右栏的「笔记」格可存成笔记", "Drop on Notes in the right rail to save it")
	case s.away:
		return nil, trAs("它不在台前，先点图标叫出来", "Not on stage. Click the icon first")
	}
	return s, ""
}

// fuseRailFillCell：让左栏的一格接拖来的文字。拖在上面时描边并说明会填到哪，松开返回要做的事（等这一帧画完再做）。
func (a *app) fuseRailFillCell(c *ui.Context, f *fusion, it fuseRailItem, cell ui.Element, ink fuseInk) (act func()) {
	if f.fill.cells == nil {
		f.fill.cells = map[string]ui.Rect{}
	}
	f.fill.cells[it.key()] = cell.Bounds()
	files := ui.Local(cell, "fillFiles", func() bool { return false }) // 从访达拖文件也带着文件名这段文字，不能当成文字填
	drop, dropped := ui.DropData(cell, fuseDropFormats)
	offer, over := fuseFillOver(cell, fuseDropFormats)
	if over {
		*files = slices.Contains(offer.Formats, transfer.FileList)
	}
	if !over && !dropped {
		return nil
	}
	s, why := a.fuseFillTarget(f, it)
	if *files {
		s, why = nil, trAs("只能拖文字，文件还不支持", "Text only. Files aren’t supported yet")
	}
	if dropped {
		if s == nil {
			return func() { a.fuseFillNo("info", why) }
		}
		for _, x := range drop.Data.Items() {
			if raw, err := x.Read(transfer.Text); err == nil && strings.TrimSpace(string(raw)) != "" {
				return func() { a.fuseFill(f, s, string(raw)) }
			}
		}
		return func() { a.fuseFillNo("info", trAs("没有可填的文字", "No text to insert")) }
	}
	f.fill.next = it.key()
	label, more := why, ""
	if s != nil {
		cell.Border(1.5, ink.fg.Alpha(.8))
		label, more = trAs("松开填进 ", "Drop to insert into ")+a.fuseFillName(it, s), trAs("不切过去，也不按回车", "Stays here. Doesn’t press Return")
	}
	ui.Overlay(c, func() {
		b := ui.Box(c).AttachTo(cell, ui.AnchorEnd, ui.AnchorStart).MarginStart(10).PassThrough().Role(ui.RoleTooltip).
			Key("rail-fill").Transition(fuseFadeTr(c, ui.Motion{Opacity: 0, X: -4}))
		fuseRailTip(c, b, tok(c), label, more)
	})
	return nil
}

// fuseFillName：一格里不止一扇时带上标题，说清是哪扇；私密窗口只说应用名。
func (a *app) fuseFillName(it fuseRailItem, s *fuseSlot) string {
	if len(it.slots) > 1 && s.Title != "" && s.Title != s.App && !a.shadeHides(s) {
		return a.slotName(s) + " · " + clipRunes(s.Title, 28)
	}
	return a.slotName(s)
}

// fuseFillNo：没填入时气泡说原因，日志也记一行，事后查得到。只记原因，不记文字。
func (a *app) fuseFillNo(kind, why string) {
	diag.Push("融合: 拖到左栏的文字没有填入：%s", why)
	a.showHUD(kind, why)
}

// fuseFill：把一段文字贴进 s 的输入框（光标处，已有的草稿留着），不按回车，舞台不换窗口。
// 不走 send：那条路会按方案回车、记一次发送、把笔记标成已发送。send 上的保护在这里逐项补齐。
func (a *app) fuseFill(f *fusion, s *fuseSlot, raw string) {
	if a.fuse != f || !slices.Contains(f.slots, s) {
		diag.Push("融合: 拖到左栏的文字没有填入：那扇窗口已经不在融合里")
		return
	}
	if a.rejectBusySend() { // 它自己写日志
		return
	}
	name := a.slotName(s)
	switch {
	case a.fanout != nil || a.fuseDropBusy():
		a.fuseFillNo("info", tr("请先处理正在进行的发送"))
		return
	case f.shot || f.resize != nil || f.moving() || s.away:
		a.fuseFillNo("info", trAs("现在填不了，稍后再试", "Can’t insert right now. Try again shortly"))
		return
	case slices.Contains(a.store.Settings().ExcludedApps, s.Bundle):
		a.fuseFillNo("warn", tr("该应用已排除，未填入"))
		return
	}
	body := strings.TrimRight(strings.TrimLeft(raw, "\r\n"), " \t\r\n") // 末尾的换行进终端会直接执行
	safe, reason := a.fuseDraftText(body)
	if reason != "" {
		a.fuseFillNo("warn", trAs("没有填入：", "Not inserted: ")+reason)
		a.hudOfferAction(trAs("存成笔记", "Save as note"), "notebook-pen", func() { a.fuseDropText("notebook-pen", raw) })
		return
	}
	from, ok := a.sys.Frontmost()
	if !ok || from.PID == 0 { // 不知道该还给谁，就不借
		a.fuseFillNo("warn", trAs("读不到当前应用，没有填入", "Couldn’t read the current app. Not inserted"))
		return
	}
	target := macos.FrontApp{PID: s.PID, BundleID: s.Bundle, Name: name}
	known := a.caretApps[s.Bundle] // 以前读得到它的输入框：这次焦点不在输入框里就是真的没有光标
	var back uint32
	lent, refused, blind := false, false, false
	opt := core.Options{ // 没有 Enter：谁也不能让它按回车
		WindowID: s.ID, Firewall: !a.scanRules().Off, StartedMs: fuseProcStart(s.PID), Trace: diag.Push, ExpectCaret: known, OnClipboard: a.clipboardNotice,
		Current: func() bool { return !f.done.Load() && !refused && !blind },
		Activate: func() {
			lent = fuseKeyTo(s.PID, s.ID, from.PID, back)
			refused = !lent
		},
		Unkey: func() {
			a.unkeyForPaste()
			blind = known && s.Bundle != macos.ClaudeDesktop && fusePasteFocus(target, s.ID) == macos.PasteUnfocused
		},
	}
	a.deliverBusy, a.keyLent = true, true
	fuseAsync(func() {
		back = fuseKeyWindow(from.PID)
		check, err := core.DeliverWith(a.sys, target, core.Payload{Text: safe}, opt)
		if lent {
			if err == nil && check != core.CheckVerified {
				a.sys.Sleep(200 * time.Millisecond) // 没等过核对：给它一点时间收下粘贴
			}
			a.fuseKeyBack(from, back, s)
		}
		diag.Push("融合: 拖文字到左栏 %d 字符 → %s 窗口=%d check=%s 没有光标=%v err=%v", len([]rune(safe)), s.Bundle, s.ID, check, blind, err)
		a.onMain(func() {
			a.deliverBusy, a.keyLent = false, false
			a.noteCaret(s.Bundle, check)
			switch {
			case blind:
				a.showHUD("warn", fmt.Sprintf(trAs("%s 里没有光标，没有填入", "No cursor in %s. Not inserted"), name))
			case errors.Is(err, core.ErrTargetFocus):
				a.showHUD("warn", fmt.Sprintf(trAs("没能把键盘交给 %s，没有填入", "Couldn’t reach %s. Not inserted"), name))
				return
			case err != nil:
				a.showHUD("warn", errText(err))
				return
			case check == core.CheckVerified:
				msg := fmt.Sprintf(trAs("已填进 %s，没有切走", "Inserted into %s"), name)
				if safe != body {
					msg += trAs(" · 已化名", " · Aliases applied")
				}
				a.showHUD("ok", msg)
			case check == core.CheckNoCaret:
				a.showHUD("warn", fmt.Sprintf(tr("%s 里没有光标，内容可能没粘贴进去"), name))
			case check == core.CheckUnchanged:
				a.showHUD("warn", tr("已粘贴，但输入框没变化，请看一眼"))
			default: // 终端、画布类读不到输入框，核实不了
				a.showHUD("info", fmt.Sprintf(trAs("已粘贴到 %s，请看一眼", "Pasted into %s. Please check"), name))
			}
			if a.fuse != f || !slices.Contains(f.slots, s) {
				return
			}
			if err == nil && !f.onStage(s) {
				s.filled = true
			}
			a.hudOfferAction(trAs("去看看", "Show"), "eye", func() { a.fuseSwitch(s) })
			a.fuseRepaint()
		})
	})
}

// fuseKeyBack：键盘还给原来那扇。期间用户自己切走了就不抢。等系统承认换回来了才返回，免得发送目标跟着跳一下。
func (a *app) fuseKeyBack(from macos.FrontApp, back uint32, s *fuseSlot) {
	if now, ok := a.sys.Frontmost(); !ok || now.PID != s.PID {
		return
	}
	if back == 0 || !fuseKeyTo(from.PID, back, s.PID, s.ID) {
		a.sys.Activate(from.PID)
	}
	for range 10 {
		if now, ok := a.sys.Frontmost(); ok && now.PID == from.PID {
			return
		}
		a.sys.Sleep(30 * time.Millisecond)
	}
	diag.Push("融合: 键盘没还回 %s", from.BundleID)
}

// fuseFilledMark：左栏图标左上角的一支笔——拖文字填进去过、还没发，切过去就收掉（fuseSeen）。
func fuseFilledMark(c *ui.Context, ground ui.Color, ink fuseInk) {
	ui.Box(c).Absolute().Left(-2).Top(-2).Size(14, 14).Radius(rr(5)).Center().Background(ink.fg).Border(1, ground).PassThrough().
		Key("filled").Transition(fusePopTr(c)).Children(func() {
		licon(c, "pencil", 9, fuseInkOn(ink.fg).fg).PassThrough()
	})
}
