package main

import (
	"math"
	"path/filepath"
	"slices"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 任务状态来自 Claude Code / Codex 事件、Claude / Codex 桌面端及 Antigravity 会话库的明确运行状态。Dock 角标变化单独提示，应用负载不参与判断。
type fuseState uint8

const (
	fuseQuiet   fuseState = iota
	fuseNews              // Dock 有更新
	fuseRun               // 运行中
	fuseAsk               // 等你确认
	fuseDone              // 已完成，尚未查看
	fuseService           // 仅有常驻服务，不转圈
	fuseStale             // 钩子报过运行中，但很久没有新事件（fuseStaleAfter）
	fuseFail              // 出错停下（接口报错、额度用完），尚未查看
)

// over：这一轮停下了，做完或者出错，看一眼就收掉。
func (st fuseState) over() bool { return st == fuseDone || st == fuseFail }

type fuseBadge struct {
	value uint64
	news  bool
}

// syncDeskSlots：Codex / Antigravity 的桌面任务没有窗口号，融合里只有一个该应用的窗口时才归给它。
func (f *fusion) syncDeskSlots() {
	if t := f.only("com.openai.codex"); f.codexSlot.Swap(t) != t {
		f.codexRun = false
	}
	if t := f.only(fuseAntigravity); f.agSlot.Swap(t) != t {
		f.agRun = false
	}
}

// only：融合里这个应用的唯一窗口；没有或不止一个时为 nil（不猜归属）。
func (f *fusion) only(bundle string) *fuseSlot {
	var target *fuseSlot
	for _, s := range f.slots {
		if s.Bundle != bundle {
			continue
		}
		if target != nil {
			return nil
		}
		target = s
	}
	return target
}

// 用户在设置中接入 Codex 后才核对桌面状态。移除接入后下一拍即停。
func codexDesktopRunning(pid int32) bool {
	k := agentKindOf("codex")
	return k.state() == agentOn && macos.CodexDesktopRunning(filepath.Dir(k.file()), macos.ProcessStartMs(pid), time.Now())
}

func (a *app) fuseCodexStatus(f *fusion, slot *fuseSlot, running bool) {
	if a.fuse != f || f.codexSlot.Load() != slot || f.codexRun == running {
		return
	}
	before := f.stateOf(slot)
	f.codexRun = running
	if after := f.stateOf(slot); after != before {
		diag.Push("融合: Codex 窗口 %d 的状态 %s → %s（桌面任务）", slot.ID, fuseStateNames[before], fuseStateNames[after])
		a.fuseRepaint()
	}
}

const fuseAntigravity = "com.google.antigravity"

// antigravityConversations：Antigravity 存会话的目录（只读，见 internal/macos/antigravity_status.go）。
func antigravityConversations() string {
	return filepath.Join(agentHome(), ".gemini", "antigravity", "conversations")
}

func (a *app) fuseAgStatus(f *fusion, slot *fuseSlot, running bool, why string) {
	if a.fuse != f || f.agSlot.Load() != slot || f.agRun == running {
		return
	}
	before := f.stateOf(slot)
	f.agRun = running
	if after := f.stateOf(slot); after != before {
		if why == "" {
			why = "没有进行中的一轮"
		}
		diag.Push("融合: Antigravity 窗口 %d 的状态 %s → %s（自带代理 %s）", slot.ID, fuseStateNames[before], fuseStateNames[after], why)
		a.fuseRepaint()
	}
}

type fuseClaudeWindow struct {
	slot *fuseSlot
	pid  int32
	id   uint32
}

// fuseClaudeBusy：窗口上看得到有项目或会话在跑（云端跑的项目没有会话进程，也没有钩子事件）。
// 不改动会话事件。没读到（Sure=false）连着三拍才收掉，也不当成做完。做完时用户不在看，就留一个「已完成」，看过才消（fuseSeen）。
func (a *app) fuseClaudeBusy(f *fusion, w fuseClaudeWindow, work macos.ClaudeWork) {
	s := w.slot
	if a.fuse != f || !slices.Contains(f.slots, s) || s.ID != w.id || s.PID != w.pid || s.Bundle != macos.ClaudeDesktop {
		return
	}
	before := f.stateOf(s)
	watched := a.fuseWatched(s.PID)
	if work.Done && !watched && !s.claudeSaw && !s.claudeDone {
		s.claudeDone, s.claudeDoneAt = true, fuseNow()
	}
	if work.Stopped { // 确认做完要再等一拍：记住停下那一刻在不在看，看着它停下、随即切走的不再打勾
		s.claudeSaw = watched
	}
	if work.Busy || work.Sure || !s.claudeBusy {
		s.claudeBusy, s.claudeBusyMisses = work.Busy, 0
	} else if s.claudeBusyMisses++; s.claudeBusyMisses >= 3 {
		s.claudeBusy = false
	}
	if after := f.stateOf(s); before != after {
		diag.Push("融合: Claude 窗口 %d 的状态 %s → %s（窗口上有项目或会话在跑=%t，可核对=%t，做完=%t）", w.id, fuseStateNames[before], fuseStateNames[after], work.Busy, work.Sure, work.Done)
		a.fuseRepaint()
	}
}

// Stop 只结束当前轮次。独立保留后台命令计数，不改动会话事件和已读状态。
func (a *app) fuseClaudeStatus(f *fusion, w fuseClaudeWindow, count int, known bool, tasks ...macos.ClaudeTask) {
	s := w.slot
	if a.fuse != f || !slices.Contains(f.slots, s) || s.ID != w.id || s.PID != w.pid || s.Bundle != macos.ClaudeDesktop {
		return
	}
	if !known {
		if s.claudeTasks == 0 {
			return
		}
		s.claudeMisses++
		if s.claudeMisses < 3 { // 跨桌面、界面重绘时辅助功能树可能暂不可读。
			return
		}
		count, tasks = 0, nil
	}
	s.claudeMisses = 0
	if s.claudeTasks == count && slices.Equal(s.claudeDetails, tasks) {
		return
	}
	before, old := f.stateOf(s), s.claudeTasks
	s.claudeTasks, s.claudeDetails, s.claudeServices = count, tasks, 0
	for _, t := range tasks {
		if t.Service {
			s.claudeServices++
		}
	}
	if after := f.stateOf(s); before != after || old != count {
		diag.Push("融合: Claude 窗口 %d 后台命令 %d → %d（常驻 %d），状态 %s → %s（可核对=%t）", w.id, old, count, s.claudeServices, fuseStateNames[before], fuseStateNames[after], known)
	}
	a.fuseRepaint()
}

// 每两秒核对会话进程及桌面任务，每四秒读取 Dock 角标。
func (a *app) fuseFeel(f *fusion) {
	if a.panel == nil {
		return
	}
	go func() {
		var claude macos.ClaudeTaskReader
		var herdr herdrRootCache
		for n := 0; !f.done.Load(); n++ {
			pids := f.pids.Load()
			if sess := f.sessPids.Load(); pids != nil && sess != nil && len(*sess) > 0 {
				owner, dead := fuseOwners(*sess, *pids, func() map[int32]int32 {
					alma := f.almaPid.Load()
					if alma == 0 {
						return nil
					}
					hosted := map[int32]int32{}
					for _, p := range herdr.get() {
						hosted[p] = alma
					}
					return hosted
				})
				mygo.RunOnMain(func() {
					if a.fuse == f {
						a.fuseOwned(owner, dead)
					}
				})
			}
			if slot := f.codexSlot.Load(); slot != nil {
				running := codexDesktopRunning(slot.PID)
				mygo.RunOnMain(func() { a.fuseCodexStatus(f, slot, running) })
			}
			if slot := f.agSlot.Load(); slot != nil {
				if running, why, ok := macos.AntigravityRunning(antigravityConversations(), macos.ProcessStartMs(slot.PID), time.Now()); ok {
					mygo.RunOnMain(func() { a.fuseAgStatus(f, slot, running, why) })
				}
			}
			windows := f.claudeWindows.Load()
			enabled := windows != nil && len(*windows) > 0 && agentKindOf("claude").hooked()
			if !enabled {
				claude = macos.ClaudeTaskReader{}
			}
			if windows != nil {
				for _, w := range *windows {
					count, known := 0, true
					var tasks []macos.ClaudeTask
					var work macos.ClaudeWork
					if enabled {
						count, known, tasks, work = claude.Read(agentHome(), w.pid, w.id, len(*windows) == 1)
					}
					mygo.RunOnMain(func() {
						if f.claudeWindows.Load() == windows {
							a.fuseClaudeStatus(f, w, count, known, tasks...)
							a.fuseClaudeBusy(f, w, work)
						}
					})
				}
			}
			if n%2 == 0 {
				badges := macos.DockBadges()
				mygo.RunOnMain(func() {
					if a.fuse == f {
						a.fuseDockBadges(badges)
					}
				})
			}
			time.Sleep(2 * time.Second)
		}
	}()
}

// fuseWatched：用户这会儿是不是正看着进程 pid 的窗口——它在融合的最上面，而且它的应用在前台。
func (a *app) fuseWatched(pid int32) bool {
	f := a.fuse
	if f == nil || f.overview != nil || f.cur.PID != pid {
		return false
	}
	front, ok := a.sys.Frontmost()
	return ok && front.PID == pid
}

// 首次读取仅建立基线。Dock 暂时不可读时保留上次结果，恢复后不会误报。
func (a *app) fuseDockBadges(values map[string]uint64) {
	if values == nil {
		return
	}
	f := a.fuse
	next := make(map[int32]fuseBadge, len(f.slots))
	changed := false
	for _, s := range f.slots {
		if _, seen := next[s.PID]; seen {
			continue
		}
		old, known := f.badges[s.PID]
		value := values[s.App]
		news := old.news || (known && value != 0 && value != old.value && !a.fuseWatched(s.PID))
		next[s.PID] = fuseBadge{value: value, news: news}
		if news != old.news {
			changed = true
			diag.Push("融合: %s 的 Dock 角标有更新", s.Bundle)
		}
	}
	f.badges = next
	if changed {
		a.fuseRepaint()
	}
}

// fuseSeen：用户看到了当前窗口（换到它、它的应用到了前台）——它的「有更新」消掉。fuseTick 每拍调。
func (a *app) fuseSeen() {
	f := a.fuse
	for _, s := range f.slots {
		if s.filled && f.onStage(s) { // 拖文字填进去的草稿，看得见了
			s.filled = false
			a.fuseRepaint()
		}
	}
	if !a.fuseWatched(f.cur.PID) {
		return
	}
	if b := f.badges[f.cur.PID]; b.news {
		b.news = false
		f.badges[f.cur.PID] = b
		diag.Push("融合: %s 的状态 有更新 → 已看", f.cur.Bundle)
		a.fuseRepaint()
	}
	was := f.stateOf(f.cur)
	lines := f.agents.seen(f.cur)
	if len(lines) > 0 {
		agentKeepSeen(lines)
	}
	if len(lines) > 0 || f.cur.claudeDone {
		f.cur.claudeDone = false
		diag.Push("融合: %s 的状态 %s → 已看", f.cur.Bundle, fuseStateNames[was])
		a.fuseRepaint()
	}
}

var fuseStateNames = map[fuseState]string{fuseQuiet: "空闲", fuseNews: "有更新", fuseRun: "运行中", fuseAsk: "等你确认", fuseDone: "已完成", fuseService: "常驻服务", fuseStale: "久无动静", fuseFail: "出错停下"}

// 只在已关联的窗口上显示任务，Dock 提醒仍属于整个应用。
func (f *fusion) stateOf(s *fuseSlot) fuseState {
	st := f.agents.of(s)
	if s.claudeDone && fuseRank(st) < fuseRank(fuseDone) {
		st = fuseDone
	}
	if (s.claudeTasks > s.claudeServices || s.claudeBusy || (f.codexRun && f.codexSlot.Load() == s) || (f.agRun && f.agSlot.Load() == s)) && fuseRank(st) < fuseRank(fuseRun) {
		return fuseRun
	}
	if st != fuseQuiet {
		return st
	}
	if f.badges[s.PID].news {
		return fuseNews
	}
	if s.claudeServices > 0 {
		return fuseService
	}
	return fuseQuiet
}

// 状态标记：压在轨道图标右上角的小圆。
const (
	fuseMarkSize = 11  // 标记连同一圈底色的直径
	fuseSpinTurn = 1.1 // 运行中的弧转一圈几秒
	fuseSpinStep = 80 * time.Millisecond
)

// fuseNewsColor：「有更新」的点的颜色——琥珀色，浅底上用深一档的；哪一档都和底色分不开时改用前景色。
func fuseNewsColor(ground ui.Color, ink fuseInk) ui.Color {
	for _, c := range fuseAmbers {
		if contrast(c, ground) >= 3 {
			return c
		}
	}
	return ink.fg
}

// fuseDoneColor：「已完成」的勾的颜色——绿色，挑和底色分得开的一档；都分不开时用前景色。
func fuseDoneColor(ground ui.Color, ink fuseInk) ui.Color {
	for _, c := range fuseGreens {
		if contrast(c, ground) >= 3 {
			return c
		}
	}
	return ink.fg
}

// fuseFailColor：「出错停下」的三角的颜色——红色，挑和底色分得开的一档；都分不开时用前景色。
func fuseFailColor(ground ui.Color, ink fuseInk) ui.Color {
	for _, c := range fuseReds {
		if contrast(c, ground) >= 3 {
			return c
		}
	}
	return ink.fg
}

// 红色由浅到深三档（tailwind red-500 / 600 / 700）。
var fuseReds = [...]ui.Color{oklch(0.637, 0.237, 25.331, 1), oklch(0.577, 0.245, 27.325, 1), oklch(0.505, 0.213, 27.518, 1)}

// 绿色由浅到深三档（tailwind green-500 / 600 / 700）。
var fuseGreens = [...]ui.Color{oklch(0.723, 0.219, 149.579, 1), oklch(0.627, 0.194, 149.214, 1), oklch(0.527, 0.154, 150.069, 1)}

// 琥珀色由浅到深三档（tailwind amber-500 / 600 / 700）。
var fuseAmbers = [...]ui.Color{oklch(0.769, 0.188, 70.08, 1), oklch(0.666, 0.179, 58.318, 1), oklch(0.555, 0.163, 48.998, 1)}

// fuseStateMark：在格子右上角画状态标记（在格子的 Children 里调）。运行中：一段转着的弧（系统要求减少动态效果时不转）；有更新：一个实心点。
// ground 是格子所在那一处的底色：标记外面留一圈它，和图标分开。
func (a *app) fuseStateMark(c *ui.Context, st fuseState, ground ui.Color, ink fuseInk) {
	if st == fuseQuiet {
		return
	}
	still := reduceMotion(c)
	dot, done, fail := fuseNewsColor(ground, ink), fuseDoneColor(ground, ink), fuseFailColor(ground, ink)
	// 换状态（运行 → 完成 → 未读）时旧标记缩小淡出、新标记轻弹出来
	ui.Box(c).Absolute().Right(0).Top(0).Size(fuseMarkSize, fuseMarkSize).PassThrough().Key("state-" + itoa(int(st))).Transition(fusePopTr(c)).Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		p.Fill(r, ground, r.W/2)
		switch st {
		case fuseService: // 静态的双横条，与旋转、完成和未读状态分开。
			for _, dy := range []float32{-2.5, 0.5} {
				p.Fill(ui.Rect{X: cx - 3.5, Y: cy + dy, W: 7, H: 2}, ink.fg, 0.75)
			}
			return
		case fuseNews:
			in := float32(1.75)
			p.Fill(ui.Rect{X: r.X + in, Y: r.Y + in, W: r.W - 2*in, H: r.H - 2*in}, dot, (r.W-2*in)/2)
			return
		case fuseAsk: // 琥珀色的圆里一个叹号：停下来等你
			in := float32(0.75)
			p.Fill(ui.Rect{X: r.X + in, Y: r.Y + in, W: r.W - 2*in, H: r.H - 2*in}, dot, (r.W-2*in)/2)
			on := ui.RGB(0xff, 0xff, 0xff)
			if contrast(on, dot) < 3 {
				on = ui.RGB(0x1c, 0x1c, 0x1e)
			}
			p.Fill(ui.Rect{X: cx - 0.75, Y: cy - 3, W: 1.5, H: 3.6}, on, 0.75)
			p.Fill(ui.Rect{X: cx - 0.8, Y: cy + 1.5, W: 1.6, H: 1.6}, on, 0.8)
			return
		case fuseDone: // 绿色的勾：这一轮做完了
			p.StrokePolyline([][2]float32{{cx - 3, cy + 0.2}, {cx - 0.9, cy + 2.3}, {cx + 3.1, cy - 2.2}}, 1.8, done)
			return
		case fuseFail: // 红色三角里一个叹号：形状也和等确认的圆不同，不只靠颜色分
			var tri ui.Path
			tri.MoveTo(cx, cy-3.7).LineTo(cx+4.1, cy+3.4).LineTo(cx-4.1, cy+3.4).Close()
			tri.Join(ui.RoundJoin)
			p.StrokePath(&tri, 3.4, ground)
			p.StrokePath(&tri, 1.4, fail)
			p.FillPath(&tri, fail)
			on := ui.RGB(0xff, 0xff, 0xff)
			if contrast(on, fail) < 3 {
				on = ui.RGB(0x1c, 0x1c, 0x1e)
			}
			p.Fill(ui.Rect{X: cx - 0.65, Y: cy - 1.8, W: 1.3, H: 3}, on, 0.65)
			p.Fill(ui.Rect{X: cx - 0.7, Y: cy + 1.8, W: 1.4, H: 1.4}, on, 0.7)
			return
		case fuseRun, fuseStale:
			// 只在确认有运行中的任务时绘制转圈；久无动静画同一段弧，不转、用次要色。
		default:
			return
		}
		turn, stroke := 0.0, ink.fg
		if st == fuseStale {
			stroke = ink.muted
		} else if !still {
			turn = math.Mod(float64(p.Now().UnixMilli())/1000/fuseSpinTurn, 1) * 2 * math.Pi
			p.After(fuseSpinStep)
		}
		const rad, seg = 3.4, 14
		ring := make([][2]float32, 0, seg+1)
		for i := 0; i <= seg; i++ { // 四分之三圈
			t := turn + float64(i)/seg*1.5*math.Pi
			ring = append(ring, [2]float32{cx + rad*float32(math.Cos(t)), cy + rad*float32(math.Sin(t))})
		}
		p.StrokePolyline(ring, 1.6, stroke)
	})
}
