package main

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

const fuseSplitGap = 6

// fuseSplitMax：并排最多几扇（用户 2026-12-16）。fuseSplitPaneMin：再加一扇后每扇至少这么宽才加——应用的最小宽度常在
// 300–500pt，窄了大多摆不下；放不下就改成替换最早加入的那扇（fuseRailDrag.placement）。
const (
	fuseSplitMax     = 5
	fuseSplitPaneMin = 360
)

// 并排：舞台从左到右分成 2–5 扇。shares 是每扇占可用宽度（舞台宽减去缝）的比例，和为 1；frames 是应用实际接受的位置。
// 加入、移走一扇后各扇等分；拖分隔线只改相邻两扇；换位时每扇带着自己的宽度走。Origin 仍是加入前的位置。
type fuseSplit struct {
	slots   []*fuseSlot              // 从左到右
	fixed   []macos.Rect             // 定向替换时按原窗格摆，不能挤动其他窗口；落位后清掉
	frames  []macos.Rect             // 与 slots 同序
	shares  []float64                // 与 slots 同序
	joined  []*fuseSlot              // 加入的先后，最早的在前：扇数满了、或舞台放不下再一扇时替换最早那扇（不随切换焦点或换位变化）
	dragged *fuseSlot                // 用户按着拖走的那扇（按下时光标在它上面、大小没变）：只有它按「拖出外框 / 换位」处理
	out     bool                     // 拖着时光标此刻在外框外：外框描边提示「松开结束并排」（松手按最后一次按着时的状态算）
	to      int                      // 拖着时光标对着第几扇的位置：松开拖着那扇换到这里，其余按原顺序让开（fusion_split_swap.go）
	live    bool                     // 正按着拖：舞台上画各扇落点，松手就收起
	shots   map[*fuseSlot]*ui.Bitmap // 这次拖动开始时取的各扇截图（替身、松手过渡用）；nil = 还没取（每次拖动只取一次）
	grab    ui.Point                 // 按住的位置在拖着那扇窗口里的偏移（替身缩小后这一点仍在光标下）
	sway    float32                  // 替身此刻的摆角（度，顺时针为正），按横向速度算、弹簧回正
	swayX   float32                  // 上一帧光标的横坐标与时刻，算速度用
	swayAt  time.Time
	float   ui.Rect        // 上一帧替身画在外框视图里的位置（松手从这里过渡到摆好的位置）
	stood   bool           // 这次拖动画过替身（松手时按替身的位置过渡，不露出被拖偏的真窗口）
	stashT  float32        // 替身缩向侧脊的进度（0 = 正常大小，1 = 暂存的小块），按帧趋近（fusion_stash.go）
	last    *fuseSlot      // 收成一页时在用的那扇（恢复这一页时它在前，fusion_page.go）
	pop     mygo.Rectangle // 拖着笔记出了外框：松手它落在哪（屏幕坐标）；空 = 不会变回独立窗口
	guide   fuseDropGuide  // 画在 pop 上的落点轮廓（外框外的地方外框画不到，单开一扇不接鼠标的透明窗口）
}

// fuseSplitOf：按 slots 从左到右等分，加入先后同左右顺序。
func fuseSplitOf(slots ...*fuseSlot) *fuseSplit {
	return &fuseSplit{slots: slots, shares: fuseEqualShares(len(slots)), joined: slices.Clone(slots)}
}

func fuseEqualShares(n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = 1 / float64(n)
	}
	return out
}

func (p *fuseSplit) index(s *fuseSlot) int {
	if p == nil || s == nil {
		return -1
	}
	return slices.Index(p.slots, s)
}

// count：几扇（p 为 nil 时 0）。
func (p *fuseSplit) count() int {
	if p == nil {
		return 0
	}
	return len(p.slots)
}

// has：s 在这组并排里（p 为 nil 时没有）。
func (p *fuseSplit) has(s *fuseSlot) bool { return p.index(s) >= 0 }

func (p *fuseSplit) hasID(id uint32) bool {
	return p != nil && slices.ContainsFunc(p.slots, func(s *fuseSlot) bool { return s.ID == id })
}

// partner：两扇并排时 s 旁边那扇；三扇以上、或 s 不在里面时为 nil（只有两扇时「另一扇」才有意义：结束并排后由它铺满）。
func (p *fuseSplit) partner(s *fuseSlot) *fuseSlot {
	if i := p.index(s); i >= 0 && len(p.slots) == 2 {
		return p.slots[1-i]
	}
	return nil
}

// oldest：最早加入的那扇。
func (p *fuseSplit) oldest() *fuseSlot {
	for _, s := range p.joined {
		if p.has(s) {
			return s
		}
	}
	return p.slots[0]
}

// oldestBut：最早加入、又不是 x 的那扇（替换时不换掉正在用的窗口）。
func (p *fuseSplit) oldestBut(x *fuseSlot) *fuseSlot {
	for _, s := range p.joined {
		if s != x && p.has(s) {
			return s
		}
	}
	for _, s := range p.slots {
		if s != x {
			return s
		}
	}
	return p.slots[0]
}

// clone：布局副本（后台摆放只改副本，不碰界面线程上的这份）。拖动状态不带。
func (p *fuseSplit) clone() *fuseSplit {
	return &fuseSplit{slots: slices.Clone(p.slots), frames: slices.Clone(p.frames), shares: slices.Clone(p.shares), joined: slices.Clone(p.joined)}
}

// moved：第 from 扇换到第 to 扇的位置，其余按原顺序让开，每扇带着自己的宽度。
func (p *fuseSplit) moved(from, to int) *fuseSplit {
	q := p.clone()
	s, w := q.slots[from], q.shares[from]
	q.slots, q.shares = slices.Delete(q.slots, from, from+1), slices.Delete(q.shares, from, from+1)
	q.slots, q.shares = slices.Insert(q.slots, to, s), slices.Insert(q.shares, to, w)
	q.frames = nil
	return q
}

// with：s 加在第 at 扇的位置，各扇等分。
func (p *fuseSplit) with(s *fuseSlot, at int) *fuseSplit {
	q := p.clone()
	q.slots = slices.Insert(q.slots, at, s)
	q.shares, q.frames = fuseEqualShares(len(q.slots)), nil
	q.joined = append(q.joined, s)
	return q
}

// without：去掉 s，其余等分。
func (p *fuseSplit) without(s *fuseSlot) *fuseSplit {
	q := p.clone()
	i := q.index(s)
	q.slots = slices.Delete(q.slots, i, i+1)
	q.shares, q.frames = fuseEqualShares(len(q.slots)), nil
	q.joined = slices.DeleteFunc(q.joined, func(x *fuseSlot) bool { return x == s })
	return q
}

// replaced：old 那扇换成 s，宽度不变；s 算最新加入的。
func (p *fuseSplit) replaced(old, s *fuseSlot) *fuseSplit {
	q := p.clone()
	q.slots[q.index(old)] = s
	q.frames = nil
	q.joined = append(slices.DeleteFunc(q.joined, func(x *fuseSlot) bool { return x == old }), s)
	return q
}

// fuseSplitFits：舞台宽 w 能不能横排放下 slots（各扇按已知下限：笔记窗 fuseOwnMinW，应用 fuseSplitPaneMin）。
func fuseSplitFits(w float64, slots []*fuseSlot) bool {
	n := len(slots)
	need := float64(n-1) * fuseSplitGap
	for _, s := range slots {
		need += fuseSplitPaneNeed(s, macos.Rect{})
	}
	return n <= fuseSplitMax && need <= w
}

// splitRoom：横排最宽能有多宽——外框拉到屏幕可用区域整宽时的舞台宽（同 fuseSplitWiden 的上限）。
func (f *fusion) splitRoom() float64 {
	return f.stage.W + float64(f.frameWork().Width-f.frame.Width)
}

// matAnchor：底板垫在哪扇窗下面——并排时是几扇里叠在最下面的那扇（按屏上的前后），否则是当前窗口。
func (f *fusion) matAnchor() uint32 {
	if p := f.split; p != nil {
		if id := f.splitBottom(f.host.Stack()); id != 0 {
			return id
		}
		for _, s := range p.slots {
			if s != f.cur && !f.noteHigh(s) {
				return s.ID
			}
		}
	}
	return f.cur.ID
}

// splitBottom：stack（自顶向下）里并排各扇最靠下的那扇；一扇都不在时为 0。
func (f *fusion) splitBottom(stack []macos.StackWin) uint32 {
	var id uint32
	for _, w := range stack {
		if f.split.hasID(w.ID) && !f.highID(w.ID) {
			id = w.ID
		}
	}
	return id
}

func (f *fusion) splitLive(s *fuseSlot) bool {
	pid, ok := f.host.Owner(s.ID)
	return ok && pid == s.PID && f.host.OnScreen(s.ID) && !f.done.Load()
}

// errSplitSize：各扇的最小宽度加起来超出舞台——只有这种拉宽外框才有用。errSplitShape：应用没按给的大小摆（高度对不上、
// 比给的窄、自己挪了位置），拉宽不解决（2026-12-16 前三次「请拉宽」都发生在每扇 700pt 以上的宽舞台上）。
// errSplitScreen：外框拉宽到屏幕可用区域那么宽也放不下（fuseSplitWiden）。
var (
	errSplitSize   = errors.New("窗口最小尺寸超出舞台")
	errSplitShape  = errors.New("窗口没按舞台给的大小摆")
	errSplitScreen = errors.New("屏幕放不下")
)

// fuseSplitShort：errSplitSize 带上放得下要多宽的舞台（need），外框照这个拉宽再摆（fuseSplitWiden）。
type fuseSplitShort struct {
	need   float64
	detail string
}

func (e *fuseSplitShort) Error() string { return errSplitSize.Error() + e.detail }
func (e *fuseSplitShort) Unwrap() error { return errSplitSize }

// fuseSplitPaneNeed：一扇至少要多宽。摆到过就按读回的宽度（不肯变窄时就是它的最小宽度；肯的话它要的不比这多）；
// 没摆到（前面几扇已经占满）按已知下限估：笔记窗 fuseOwnMinW，应用 fuseSplitPaneMin——估少了，拉宽后再摆一次就知道了。
func fuseSplitPaneNeed(s *fuseSlot, seen macos.Rect) float64 {
	switch {
	case seen.W > 0:
		return seen.W
	case s.own != nil:
		return fuseOwnMinW
	}
	return fuseSplitPaneMin
}

// fuseSplitSlack：拉宽时多给的几点：应用按字符格取整、读回差一两点也放得下。
const fuseSplitSlack = 8

// fuseSplitBusyWait：一扇没答复时等多久再请一次（Chromium 系按新尺寸排版实测 0.4–0.75 秒）。
const fuseSplitBusyWait = 300 * time.Millisecond

// fuseSplitWiden：舞台宽 stageW 摆不下、要 need 宽时外框该去哪——向右拉宽，碰到屏幕可用区域右缘就往左挪（用户 2026-12-16）。
// 比可用区域还宽时 false（屏幕本身放不下）。
func fuseSplitWiden(frame mygo.Rectangle, stageW, need float64, work mygo.Rectangle) (mygo.Rectangle, bool) {
	r := frame
	r.Width += int(math.Ceil(need-stageW)) + fuseSplitSlack
	if r.Width > work.Width {
		return frame, false
	}
	r.X = max(min(r.X, work.X+work.Width-r.Width), work.X)
	return r, true
}

// fuseSplitWidths：按比例分给各扇的宽度（最后一扇拿剩下的，摆的时候算）。
func fuseSplitWidths(stageW float64, shares []float64) []float64 {
	n := len(shares)
	usable := stageW - float64(n-1)*fuseSplitGap
	// 与可选窗口下限一致，极窄的舞台保留等分机会。应用自己的下限由读回值决定。
	minWidth := min(120, usable/float64(n))
	out := make([]float64, n)
	for i, s := range shares {
		out[i] = math.Round(max(minWidth, usable*s))
	}
	return out
}

// 按上次分配的宽度从左到右摆。遇到应用最小宽度时，记下它要的宽度，其余各扇按比例让出余量再摆一次。外框拖动也走这里，
// 在后台只使用本次布局的副本。任一步失败都退回上次接受的尺寸。retry：一扇没答复时等一下再请一次（只在后台摆时，界面线程上不等）。
func (p fuseSplit) layout(f *fusion, stage macos.Rect, retry bool) ([]macos.Rect, error) {
	const gap = fuseSplitGap
	n := len(p.slots)
	before := slices.Clone(p.frames)
	p.frames = make([]macos.Rect, n)
	copy(p.frames, before)
	end := stage.X + stage.W
	asked := make([]float64, n)
	seen := make([]macos.Rect, n) // 各扇最后一次读回的位置（失败时写进日志）
	late := make([]bool, n)
	put := func(i int, x, w float64) error {
		asked[i] = w
		if w <= 0 {
			return errSplitSize
		}
		s := p.slots[i]
		if !f.splitLive(s) {
			return macos.ErrNoWindow
		}
		r := stage
		r.X, r.W = x, w
		got, err := f.host.SetFrame(s.ID, r)
		if retry && errors.Is(err, macos.ErrWindowBusy) {
			// 这一下没答复（Chromium 系刚切过来、正排版时连读回都要等）：等一下再请一次，不整次判失败（实机 2026-12-16：
			// 点侧脊上暂存的笔记，Alma 报没响应、笔记弹回暂存，再点一次就成）。头一次的请求还排在应用那里，这次排在后面，最后落在 r
			late[i] = true
			fuseSleep(fuseSplitBusyWait)
			got, err = f.host.SetFrame(s.ID, r)
		}
		if err != nil {
			late[i] = late[i] || errors.Is(err, macos.ErrWindowBusy)
			return err
		}
		seen[i] = got
		if math.Abs(got.Y-r.Y) > 1 || got.H > r.H+1 || got.H < r.H-25 || got.W < w-16 {
			return errSplitShape
		}
		p.frames[i] = got
		return nil
	}
	run := func(widths []float64) error {
		x := stage.X
		for i := range n {
			w := widths[i]
			if i == n-1 {
				w = end - x
			}
			if err := put(i, x, w); err != nil {
				return err
			}
			x += p.frames[i].W + gap
		}
		return nil
	}
	var err error
	if len(p.fixed) == n {
		for i, r := range p.fixed {
			if before[i] != r {
				err = put(i, r.X, r.W)
				if err != nil {
					break
				}
			}
			if math.Abs(p.frames[i].W-r.W) > 1 || math.Abs(p.frames[i].X-r.X) > 1 {
				err = errSplitSize
				break
			}
		}
	} else {
		err = run(fuseSplitWidths(stage.W, p.shares))
	}
	if last := p.frames[n-1]; err == nil && p.fixed == nil && last.X+last.W > end+1 {
		// 有应用不肯变窄：它们按读回的宽度定死，其余各扇按比例分剩下的，再摆一次
		usable := stage.W - float64(n-1)*gap
		var fixed, flex float64
		for i, fr := range p.frames {
			if fr.W > asked[i]+1 {
				fixed += fr.W
			} else {
				flex += p.shares[i]
			}
		}
		rest := usable - fixed
		if rest <= 0 || flex <= 0 {
			err = errSplitSize
		} else {
			again := make([]float64, n)
			for i, fr := range p.frames {
				if fr.W > asked[i]+1 {
					again[i] = fr.W
				} else {
					again[i] = math.Round(rest * p.shares[i] / flex)
				}
			}
			err = run(again)
		}
	}
	if err == nil {
		first, last := p.frames[0], p.frames[n-1]
		if last.X+last.W > end+1 {
			err = errSplitSize
		} else if math.Abs(first.X-stage.X) > 1 {
			err = errSplitShape
		}
		for i := 1; i < n && err == nil; i++ {
			l, r := p.frames[i-1], p.frames[i]
			if l.X+l.W+gap > r.X+1 || r.X-l.X-l.W > gap+16 {
				err = errSplitShape
			}
		}
	}
	if err != nil {
		p.restore(f, before, late)
		if errors.Is(err, errSplitSize) || errors.Is(err, errSplitShape) {
			var each []string
			need := float64(n-1) * gap
			for i, s := range p.slots {
				each = append(each, fmt.Sprintf("%d 给 %.0f 得 %.0f×%.0f", s.ID, asked[i], seen[i].W, seen[i].H))
				need += fuseSplitPaneNeed(s, seen[i])
			}
			detail := fmt.Sprintf("（舞台 %.0f×%.0f：%s）", stage.W, stage.H, strings.Join(each, "，"))
			if errors.Is(err, errSplitSize) {
				return before, &fuseSplitShort{need: need, detail: detail}
			}
			err = fmt.Errorf("%w%s", err, detail)
		}
		return before, err
	}
	return p.frames, nil
}

// late[i]：第 i 扇改大小的请求没等到答复。请求还排在应用那里，迟早照办（Chromium 系排完版才答复），此刻读到的还是旧位置——
// 不看读到的，照样请它回原位：排在那个请求后面，最后落在原位（不然它稍后缩成半宽，外框按它重新围成窄的，下一次就真放不下了）。
func (p *fuseSplit) restore(f *fusion, frames []macos.Rect, late []bool) {
	for i, s := range p.slots {
		if i >= len(frames) || frames[i].W <= 0 {
			continue
		}
		if f.splitLive(s) {
			if r, ok := f.host.Bounds(s.ID); i < len(late) && late[i] || ok && !fuseNear(r, frames[i]) {
				if _, err := f.host.SetFrame(s.ID, frames[i]); err != nil {
					diag.Push("融合: 横排窗口 %d 未能复位: %v", s.ID, err)
				}
			}
		}
	}
}

// fuseStartSplit：slots 从左到右横排（2–fuseSplitMax 扇），最左那扇当前。
func (a *app) fuseStartSplit(f *fusion, slots ...*fuseSlot) {
	if f.split == nil && len(slots) >= 2 {
		a.fusePlaceSplit(f, fuseSplitOf(slots...), slots[0], func(bool) {})
	}
}

func fuseSplitIDs(p *fuseSplit) []uint32 {
	ids := make([]uint32, len(p.slots))
	for i, s := range p.slots {
		ids[i] = s.ID
	}
	return ids
}

// then 为 nil：同步摆好再返回（恢复上次融合时后面的步骤要看结果）。
// 否则改大小、置前放到后台：每次要等应用答复（最多 0.3 秒），几扇窗加起来可能好几秒，界面线程上等会卡住总览（用户 2026-12-15）。
// 摆的期间 f.placing 挡住定时检查和新的并排；摆好回到界面线程，融合没变才采用，再调 then。
func (a *app) fusePlaceSplit(f *fusion, p *fuseSplit, active *fuseSlot, then func(ok bool)) {
	var t func(bool, string)
	if then != nil {
		t = func(ok bool, _ string) { then(ok) }
	}
	a.fusePlaceSplitAs(f, p, active, false, t)
}

// fusePlaceSplitAs：同 fusePlaceSplit，摆不成时 then 另带给用户看的原因（"" = 说不出具体的）。quiet：不弹提示，由调用方
// 按自己的结果说（笔记停不进融合时说「…，笔记已单独打开」，用户 2026-12-16：原来一律是「请选择当前桌面上的窗口」）。
func (a *app) fusePlaceSplitAs(f *fusion, p *fuseSplit, active *fuseSlot, quiet bool, then func(ok bool, why string)) {
	fail := func(why string) {
		if then != nil {
			then(false, why)
		}
	}
	say := func(kind, text string) {
		if !quiet {
			a.showHUD(kind, text)
		}
	}
	busy := fuseBusyWhy()
	n := len(p.slots)
	dup := false
	for i, s := range p.slots {
		dup = dup || slices.Index(p.slots, s) != i
	}
	switch {
	case a.fuse != f || n < 2 || dup || !p.has(active):
		fail("")
		return
	case f.resize != nil || f.moving() || f.shot || a.fuseDropBusy():
		fail(busy)
		return
	case n > fuseSplitMax:
		fail(fmt.Sprintf(trAs("最多横排 %d 个窗口", "At most %d windows side by side"), fuseSplitMax))
		return
	}
	if len(p.shares) != n {
		p.shares = fuseEqualShares(n)
	}
	previous := f.split
	p.frames = make([]macos.Rect, n)
	for i, s := range p.slots {
		frame, ok := f.host.Bounds(s.ID)
		if !ok || !slices.Contains(f.slots, s) || s.away || !f.splitLive(s) || fuseFullDisplay(frame) {
			pid, owned := f.host.Owner(s.ID)
			diag.Push("融合: 横排摆不成，窗口 %d 位置=%v 在融合=%v 不在=%v 归属=%v/%d 在屏=%v 全屏=%v", s.ID, ok, slices.Contains(f.slots, s),
				s.away, owned, pid, f.host.OnScreen(s.ID), ok && fuseFullDisplay(frame))
			say("warn", trAs("请选择当前桌面上的窗口", "Choose windows on this desktop"))
			switch {
			case s.own != nil:
				fail(trAs("笔记窗口还没准备好", "The note window isn't ready"))
			case ok && fuseFullDisplay(frame):
				fail(s.App + trAs(" 在全屏", " is full screen"))
			default:
				fail(s.App + trAs(" 不在本桌面", " is on another desktop"))
			}
			return
		}
		p.frames[i] = frame
	}
	if f.aligning || f.placing {
		say("info", trAs("正在调整窗口，请稍后重试", "Adjusting windows. Try again shortly."))
		fail(busy)
		return
	}
	f.pickID.Store(0)
	f.mark.Store(nil)
	// 后台只用这里取好的值，不读融合的状态。置前顺序：其余各扇（本来就在前台的当前窗口不重复激活，免得与新窗口争抢焦点）→ 要用的那扇
	stage, cur, frame, work := f.stage, f.cur, f.frame, f.frameWork()
	// 只有并排里新加了窗口才拉宽外框：重排、换位、等分、系统挪了外框后的重摆不是用户要多放一扇，外框不能自己变宽
	grow := p.fixed == nil && slices.ContainsFunc(p.slots, func(s *fuseSlot) bool { return !previous.has(s) })
	// 台前调度左侧条开着：往左挪不进条里（同 fuseShelfClear），省得被系统推开再整体跟过去
	if inset := a.store.Settings().FuseShelfInset; grow && inset > 0 && fuseShelfOn(f.host.Stack(), work) {
		left := min(work.X+inset, frame.X)
		work.Width, work.X = work.X+work.Width-left, left
	}
	var raise []uint32
	for _, s := range p.slots {
		if s != active && (s != f.cur || f.want != nil || f.overview != nil) {
			raise = append(raise, s.ID)
		}
	}
	raise = append(raise, active.ID)
	var back []uint32 // 摆不成时把原来那组并排的其余各扇、当前窗口按原样置前
	if previous != nil {
		for _, s := range previous.slots {
			if s != f.cur {
				back = append(back, s.ID)
			}
		}
	}
	// to：摆好后外框在哪（拉宽过就不是 frame）
	async := then != nil // then 为 nil 时在界面线程上同步摆
	place := func() (frames []macos.Rect, to mygo.Rectangle, err error) {
		at := stage
		to = frame
		frames, err = p.layout(f, at, async)
		// 各扇的最小宽度加起来超出舞台：外框拉宽到放得下再摆（用户 2026-12-16：原来提示「请拉宽融合外框」让用户自己拖）。
		// 最多再摆两次：没摆到的那扇要摆了才知道它的最小宽度
		for range 2 {
			var short *fuseSplitShort
			if !grow || !errors.As(err, &short) || short.need <= at.W {
				break
			}
			wider, ok := fuseSplitWiden(to, at.W, short.need, work)
			if !ok {
				err = fmt.Errorf("%w：舞台要 %.0f，可用区域宽 %d（%v）", errSplitScreen, short.need, work.Width, err)
				break
			}
			diag.Push("融合: 横排 %v 放不下，外框宽 %d → %d 再摆：%v", fuseSplitIDs(p), to.Width, wider.Width, err)
			to = wider
			at = fuseRectOf(fuseOnScreen(to, fuseStage(to.Width, to.Height)))
			frames, err = p.layout(f, at, async)
		}
		if err == nil {
			for _, id := range raise {
				if err = f.host.Raise(id); err != nil {
					break
				}
			}
			if err != nil {
				p.restore(f, p.frames, nil)
				for _, id := range back {
					_ = f.host.Raise(id)
				}
				if f.splitLive(cur) {
					_ = f.host.Raise(cur.ID)
				}
			}
		}
		if err != nil {
			to = frame
		}
		return frames, to, err
	}
	why := ""
	commit := func(frames []macos.Rect, to mygo.Rectangle, err error) bool {
		if err != nil {
			diag.Push("融合: 横排失败 %v: %v", fuseSplitIDs(p), err)
			shape := trAs("有窗口调不成横排的大小", "A window can't resize to fit side by side")
			screen := trAs("这块屏幕放不下这两个窗口", "This screen can't fit both windows")
			if n > 2 {
				screen = trAs("这块屏幕放不下 "+itoa(n)+" 个窗口", "This screen can't fit "+itoa(n)+" windows")
			}
			switch {
			case p.fixed != nil && (errors.Is(err, errSplitSize) || errors.Is(err, errSplitShape)):
				say("warn", trAs("窗口不适合原宽度，请换一扇", "Window does not fit. Choose another pane."))
			case errors.Is(err, errSplitScreen):
				say("warn", screen)
			case errors.Is(err, errSplitSize) && n == 2:
				say("warn", trAs("两个窗口放不下，请拉宽外框", "Widen the frame to fit both windows"))
			case errors.Is(err, errSplitSize):
				say("warn", trAs(itoa(n)+" 个窗口放不下，请拉宽外框", "Widen the frame to fit "+itoa(n)+" windows"))
			case errors.Is(err, errSplitShape):
				say("warn", shape)
			default:
				say("warn", trAs("窗口暂时无法横排", "Could not arrange these windows"))
			}
			switch {
			case errors.Is(err, errSplitScreen):
				why = screen
			case errors.Is(err, errSplitSize):
				why = fmt.Sprintf(trAs("放不下 %d 个窗口", "Can't fit %d windows"), n)
			case errors.Is(err, errSplitShape):
				why = shape
			}
			return false
		}
		if to != f.frame { // 放不下时拉宽了外框：外框、底板、舞台跟过去，其余成员由 fuseAlign 摆进新舞台
			diag.Push("融合: 横排放不下，外框拉宽 %d×%d@%d,%d → %d×%d@%d,%d", f.frame.Width, f.frame.Height, f.frame.X, f.frame.Y,
				to.Width, to.Height, to.X, to.Y)
			a.fuseMoveTo(to)
			f.zoomed, f.unzoom = mygo.Rectangle{}, mygo.Rectangle{} // 不是最大化：双击不按旧的还原位置
		}
		p.frames, p.fixed = frames, nil
		f.split = p
		a.fuseNotesOff()
		if previous != nil && !slices.ContainsFunc(previous.slots, p.has) { // 换成了另一页：原来的收起来（fusion_page.go）
			f.shelvePage(previous, cur)
		}
		f.prunePages()
		if previous != nil {
			// 旧窗先退到底板后，再由 fuseSplitTick 铺满，不提前拆掉旧组合。
			f.strays = true
		}
		f.retrySplit = false
		a.fuseSetCur(active, "横排")
		f.previewRegion()
		f.sync()
		f.want, f.wantAt = active, fuseNow()
		a.shadeStage()
		f.uncover()
		f.still, f.loose = 0, false
		// 外接屏切换桌面后，底板可能仍属于旧桌面。只在缺席时让它回到当前桌面，再排到几扇之下。
		if f.mat != nil && !f.host.OnScreen(f.matID) {
			f.mat.Hide()
			f.mat.ShowInactive()
			fuseSetMat(f, raise[0])
		}
		a.fuseRepaint()
		diag.Push("融合: 横排 %v", fuseSplitIDs(p))
		return true
	}
	if then == nil {
		commit(place())
		return
	}
	done := func(ok bool) {
		if ok {
			then(true, "")
		} else {
			fail(why)
		}
	}
	f.placing = true
	start := fuseNow()
	fuseAsync(func() {
		frames, to, err := place()
		a.onMain(func() {
			f.placing = false
			if a.fuse != f || f.done.Load() {
				fail(trAs("融合已经关了", "Fusion has closed"))
				return
			}
			diag.Push("融合: 横排摆放 %v 用时 %dms", fuseSplitIDs(p), fuseNow().Sub(start).Milliseconds())
			gone := slices.ContainsFunc(p.slots, func(s *fuseSlot) bool { return s.away || !slices.Contains(f.slots, s) })
			if err == nil && (f.split != previous || f.resize != nil || gone || to != frame && f.frame != frame) {
				// 摆的期间融合变了（旧并排结束、成员离开、开始拖外框、拉宽时外框被挪了）：不采用，几扇窗交给 fuseAlign 送回舞台
				diag.Push("融合: 横排摆好时融合已变化，不采用 %v（横排换了=%v 在拖外框=%v 有窗口不在=%v 外框被挪=%v）", fuseSplitIDs(p),
					f.split != previous, f.resize != nil, gone, to != frame && f.frame != frame)
				for _, s := range p.slots {
					s.returning = true
				}
				f.strays = true
				a.fuseRepaint()
				fail(fuseChangedWhy())
				return
			}
			done(commit(frames, to, err))
		})
	})
}

// fuseSplitLose：s 离开了并排（关掉、拖出外框、去了别的桌面、从融合里分离）。只剩一扇就结束并排；
// 否则其余各扇等分重排，s 交给 fuseAlign 铺回舞台（它若还在融合里）。重排不成也结束并排。
func (a *app) fuseSplitLose(s *fuseSlot, why string) {
	f := a.fuse
	p := f.split
	if !p.has(s) {
		return
	}
	if len(p.slots) <= 2 {
		a.fuseEndSplit()
		return
	}
	np := p.without(s)
	active := f.cur
	if !np.has(active) {
		active = np.slots[0]
	}
	s.returning, f.strays = true, true
	diag.Push("融合: 窗口 %d 离开横排（%s），其余 %d 扇重排", s.ID, why, len(np.slots))
	// 不是用户要的重排：摆不成就结束并排（看得见），不弹「放不下」之类的提示
	a.fusePlaceSplitAs(f, np, active, true, func(ok bool, _ string) {
		if !ok && f.split == p {
			a.fuseEndSplit()
		} else if ok {
			a.fuseSnapshot()
		}
	})
}

func (a *app) fuseEndSplit() {
	f := a.fuse
	p := f.split
	f.split = nil
	a.fuseNotesOff()
	f.previewRegion()
	f.pickID.Store(0)
	f.mark.Store(nil)
	var ids []uint32
	for _, s := range p.slots {
		if s.away || !slices.Contains(f.slots, s) || !f.splitLive(s) {
			continue
		}
		ids = append(ids, s.ID)
		s.returning = true
	}
	// 两扇改回满宽要等应用答复（每次最多 0.3 秒、每扇约 6 次）：放到后台，界面线程照常收起总览、重画外框。
	// 原来在这里同步等，应用忙时界面卡住、总览停在屏上（用户 2026-12-15）。改完之前不接新的并排（fusePlaceSplit 看 aligning）
	if len(ids) > 0 {
		own := !f.aligning
		f.aligning = true
		h, stage, start := f.host, f.stage, fuseNow()
		veil := a.fuseVeilHold(f)
		fuseAsync(func() {
			if veil {
				fuseSleep(fuseVeilLead) // 盖板先盖上，再让几扇变宽
			}
			for _, id := range ids {
				if f.done.Load() {
					break
				}
				if _, err := h.SetFrame(id, stage); err != nil {
					a.onMain(func() { diag.Push("融合: 结束横排窗口 %d 未能铺满: %v", id, err) })
				}
			}
			a.onMain(func() {
				if own {
					f.aligning = false
				}
				if veil {
					a.fuseVeilDrop(f)
				}
				diag.Push("融合: 结束横排 %d 扇窗口铺满用时 %dms", len(ids), fuseNow().Sub(start).Milliseconds())
			})
		})
	}
	f.seenID, f.still, f.askedAt = 0, 0, fuseNow()
	f.loose, f.strays = true, true
	f.sync()
	a.fuseRepaint()
	diag.Push("融合: 结束双窗横排")
}

// 切换焦点不改变布局。内部窗口被移动后等用户松手，再按两侧各自的位置归位。
func (a *app) fuseSplitTick(stack []macos.StackWin, at map[uint32]int) bool {
	f := a.fuse
	p := f.split
	f.loose = false
	if f.strays && f.want == nil {
		a.fuseAlign()
	}
	for i, s := range p.slots {
		j, on := at[s.ID]
		if !on { // 刚露出来的笔记窗，窗口列表里还没有它（fuseTick）
			continue
		}
		r := stack[j].Frame
		if fuseNear(r, p.frames[i]) {
			continue
		}
		down := fuseMouseDown()
		if down {
			// 每次按住认一次：光标在这扇上、大小没变才算用户拖着它走（点 Dock、台前调度时窗口被挪，拖边改大小都不算）。
			// 上一次松手后还没停稳又按下（比如点了 Dock）也要重新认
			if !p.live {
				p.dragged = nil
				a.fuseSplitOut(p, false)
				if fuseGrabbing(r) && fuseSameSize(r, p.frames[i]) {
					pt := fuseCursor()
					p.dragged, p.grab = s, ui.Point{X: float32(float64(pt.X) - r.X), Y: float32(float64(pt.Y) - r.Y)}
				}
			}
			if p.dragged == s {
				a.fuseSplitDragTrack(p, i)
			}
		} else if p.dragged == s && p.live { // 刚松手：收起落点；对着别的位置就换过去，否则停稳后按「拖出外框 / 归位」处理
			p.live = false
			a.fuseRepaint()
			if !p.out && (p.to != i || p.stood) { // 画过替身：原位松手也由替身过渡回去，不露出拖偏的真窗口
				a.fuseSplitSwap(p, s, r)
				return false
			}
		}
		if down || f.seenID != s.ID || !fuseNear(f.seen, r) {
			f.seenID, f.seen, f.still = s.ID, r, 0
			return false
		}
		f.still++
		if f.still == fuseStillTicks {
			a.fuseSplitReturn(p, s, r)
		}
		return false
	}
	f.still = 0
	a.fuseSplitDragReset(p)
	return true
}

// fuseSplitReturn：并排里的一扇停在了别处。读位置、归位要等应用答复，放到后台（f.placing 期间定时检查不看位置）；
// 用户拖出外框的就结束并排，其余按两侧各自的位置归位。
func (a *app) fuseSplitReturn(p *fuseSplit, s *fuseSlot, r macos.Rect) {
	f := a.fuse
	out := p.dragged == s && p.out
	layout, stage := *p.clone(), f.stage
	f.placing = true
	fuseAsync(func() {
		// 系统切换桌面时，窗口列表可能暂时显示缩略图的尺寸。只处理应用也确认的位移。
		current, err := f.host.Frame(s.ID)
		moved := err == nil && fuseNear(current, r)
		var frames []macos.Rect
		var lerr error
		if moved && !out {
			frames, lerr = layout.layout(f, stage, true)
		}
		a.onMain(func() {
			f.placing = false
			if a.fuse != f || f.done.Load() || !moved {
				return
			}
			if f.split != p {
				if !out { // 归位期间并排已经结束：刚摆成窄条的几扇交给 fuseAlign 送回舞台
					for _, s := range p.slots {
						s.returning = true
					}
					f.strays = true
				}
				return
			}
			if out { // 应用或系统自己挪出去的（换显示器、应用恢复自己的位置）照旧归位
				a.fuseSplitDraggedOut(s)
				return
			}
			a.fuseSplitDragReset(p)
			if lerr != nil {
				a.fuseEndSplit()
			} else {
				p.frames = frames
				f.previewRegion()
			}
		})
	})
}

// fuseOutside：光标在外框外（用户 2026-12-16：拖着的光标出了外框才算拖出去；窗口边露出去一点不算，原来按窗口边越出 24pt 判）。
func fuseOutside(pt mygo.Point, frame mygo.Rectangle) bool {
	return pt.X < frame.X || pt.Y < frame.Y || pt.X >= frame.X+frame.Width || pt.Y >= frame.Y+frame.Height
}

// fuseSplitOut：改「越出外框」提示，变了才重画。
func (a *app) fuseSplitOut(p *fuseSplit, out bool) {
	if p.out != out {
		p.out = out
		a.fuseRepaint()
		if out { // 舞台上的窗口盖在外框上面，字写在外框里看不见：走气泡
			if p.dragged != nil && p.dragged.own != nil {
				a.showHUD("info", fusePopLabel())
			} else {
				a.showHUD("info", trAs("松开结束横排", "Release to unsplit"))
			}
		}
	}
}

// fuseSplitOutView：拖着并排里的窗口越出外框时，外框描一圈主色（说明走气泡，见 fuseSplitOut）。
func fuseSplitOutView(c *ui.Context, f *fusion) {
	w, h := c.Size()
	accent := stok(c).primary
	ui.Overlay(c, func() { // 浮层每帧都在：描边消失时能淡出（Exit 要父层还在才画）
		if p := f.dragging(); p == nil || !p.out {
			return
		}
		ui.Box(c).Absolute().Left(0).Top(0).Size(w, h).PassThrough().Key("split-out").Transition(fuseOpacityTr(c)).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, accent, fuseCorner, 3)
		})
	})
}

// fuseSplitDraggedOut：并排时把其中一扇拖到外框外松手。两扇时回到单窗，留在外框里的那扇顶上来；
// 三扇以上时其余各扇等分重排（fuseSplitLose）。拖出去的窗口仍在融合里（拆开只走分离按钮或把左栏图标拖出外框），
// 和其余窗口一样放回舞台（用户 2026-12-15）。
func (a *app) fuseSplitDraggedOut(s *fuseSlot) {
	f := a.fuse
	p := f.split
	diag.Push("融合: 横排里的窗口 %d 拖出了外框", s.ID)
	if len(p.slots) > 2 {
		a.fuseSplitLose(s, "拖出了外框")
		a.showHUD("info", trAs("已移出横排", "Removed from split"))
		return
	}
	partner := p.slots[1-p.index(s)]
	a.fuseEndSplit()
	if slices.Contains(f.slots, partner) {
		a.fuseSetCur(partner, "横排里的另一个拖出了外框")
		f.want, f.wantAt = partner, fuseNow()
		h, id := f.host, partner.ID
		fuseAsync(func() { _ = h.Raise(id) })
	}
	a.showHUD("info", trAs("已结束横排", "Split ended"))
}
