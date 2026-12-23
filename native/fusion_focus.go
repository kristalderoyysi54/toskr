package main

import (
	"image"
	"slices"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 焦点模式（用户 2026-12-16）：舞台让出一条侧栏，舞台上照常是能操作的真窗口（主窗口），侧栏列出其余窗口的缩略图，
// 点一张 = 换它上舞台（fuseSwitch），刚换下来的那扇排回侧栏。侧栏默认在右（舞台与侧脊之间），顶上 ⇄ 换到左边（紧挨左栏），记住选择。
//   - 侧栏算外框的一部分：在舞台的洞外，照常着色、接鼠标；舞台 ⇄ 外框的换算（fuseStage / fuseHug）都带上它的宽度
//   - 开 / 关、换边都走外框改大小那条路（fuseReframe）：外框不动，当前窗口（并排时各扇）摆进新舞台，其余窗口 fuseAlign 跟上
//   - 缩略图只按事件取（每取一次，菜单栏的紫色录屏点亮十几秒；用户选了按事件）：开启时侧栏里的每扇、刚换下舞台的那扇、
//     状态变了的那扇、新加进来的那扇。不定时刷新；没有录屏授权时画应用图标
//   - 只在本次融合内有效：退出融合、重新进入从整块舞台开始
//   - 摆完再核一次（fuseFocusTick）：应用不肯变窄把外框撑出了屏幕、并排的几扇放不进变窄的舞台，就退回开之前的样子并提示

const (
	fuseFocusMinStage = 420             // 让出侧栏后舞台至少这么宽，不然不开（应用的最小宽度常在 300–500）
	fuseFocusGrabGap  = 3 * time.Second // 同一扇因状态变化两次取图至少隔这么久（状态来回跳时不连着取）
)

// fuseFocusGeo：侧栏的几何。外框只有一个；fuseStage / fuseHug 是纯函数、调用处多（含后台线程），所以挂在包级的原子指针上。
// 融合结束（done）后自动失效；fuseBegin 开新融合时清掉。
type fuseFocusGeo struct {
	inset int // 侧栏宽 + 它与舞台之间的缝
	left  bool
	owner *fusion
}

var fuseFocusGeoAt atomic.Pointer[fuseFocusGeo]

// fuseFocusInset：舞台此刻为侧栏让出多宽、侧栏在不在左边（没开焦点模式时 0）。
func fuseFocusInset() (int, bool) {
	g := fuseFocusGeoAt.Load()
	if g == nil || g.owner == nil || g.owner.done.Load() {
		return 0, false
	}
	return g.inset, g.left
}

// fuseFocusStripW：侧栏宽度，按开启时外框的宽度定。之后外框改大小它不变（fuseStage 与 fuseHug 才互为逆运算）。
func fuseFocusStripW(frameW int) int {
	return min(max(frameW*16/100, 168), 236)
}

type fuseFocus struct {
	left    bool
	thumbs  map[*fuseSlot]*ui.Bitmap
	took    map[*fuseSlot]time.Time // 上次取图的时刻（不论取没取到）
	due     map[*fuseSlot]time.Time // 要取图的窗口和最早什么时候取
	states  map[*fuseSlot]fuseState // 上一拍看到的状态：变了就重取那一张
	onStage map[*fuseSlot]bool      // 上一拍在舞台上：下了舞台就取它
	cards   map[*fuseSlot]ui.Rect   // 上一帧各张缩略图在外框视图里的位置：点了从这里长到舞台（fusion_photo.go focusGrow）
	busy    bool
	allowed bool // 上一拍有没有录屏授权：撤权后不留旧图，再授权时全部重取

	settle bool           // 刚开 / 刚换边，窗口还在摆：摆完核一次放不放得下（fuseFocusTick）
	before mygo.Rectangle // 这次开 / 换边之前的外框：放不下时退回这里

	hover bool // 指针停在侧栏上（fuseFocusTick 轮询）：这时侧栏顶上才出 ⇄、✕
	keyIn bool // 上一帧键盘焦点在侧栏里（fuseFocusView）：同样出 ⇄、✕
}

func newFuseFocus(left bool) *fuseFocus {
	return &fuseFocus{left: left, thumbs: map[*fuseSlot]*ui.Bitmap{}, took: map[*fuseSlot]time.Time{}, due: map[*fuseSlot]time.Time{},
		states: map[*fuseSlot]fuseState{}, onStage: map[*fuseSlot]bool{}}
}

// focusStaged：s 此刻在舞台上（当前窗口，或并排里的一扇）。
func (f *fusion) focusStaged(s *fuseSlot) bool {
	return s == f.cur || f.split.has(s)
}

// focusList：侧栏里列的窗口——不在舞台上的，按左栏的顺序。
func (f *fusion) focusList() []*fuseSlot {
	out := make([]*fuseSlot, 0, len(f.slots))
	for _, s := range f.slots {
		if !f.focusStaged(s) {
			out = append(out, s)
		}
	}
	return out
}

// focusAspect：缩略图的高宽比。侧栏里的窗口都摆成舞台那么大，按舞台算；太扁的夹住，太高的裁成 3:4（一屏多放几张）。
func (f *fusion) focusAspect() float64 {
	st := fuseStage(f.frame.Width, f.frame.Height)
	if st.Width <= 0 || st.Height <= 0 {
		return .62
	}
	return min(max(float64(st.Height)/float64(st.Width), .5), .75)
}

// focusGrabber：按侧栏卡片的大小取一扇窗口的画面（测试里换成 fuseOverviewImage）。
func (f *fusion) focusGrabber() func(id uint32, pid int32) (*image.NRGBA, string) {
	if fuseOverviewImage != nil {
		return fuseOverviewImage
	}
	w := float64(fuseFocusSlot(f.frame.Width, f.frame.Height).Width)
	h := w * f.focusAspect()
	return func(id uint32, pid int32) (*image.NRGBA, string) { return fuseOverviewShot(id, pid, w, h) }
}

// fuseFocusToggle：开着就关；没开就按上次的边打开（左栏按钮、总览标题栏、⌘K）。
func (a *app) fuseFocusToggle(via string) {
	f := a.fuse
	if f == nil {
		return
	}
	if f.focus != nil {
		a.fuseFocusSet(f, false, false, via)
		return
	}
	a.fuseFocusSet(f, true, a.store.Settings().FuseFocusLeft, via)
}

// fuseFocusFlip：侧栏换到另一边（侧栏顶上的 ⇄）。
func (a *app) fuseFocusFlip(via string) {
	if f := a.fuse; f != nil && f.focus != nil {
		a.fuseFocusSet(f, true, !f.focus.left, via)
	}
}

// fuseFocusSet：开 / 关焦点模式、换侧栏的边。外框不动，舞台让出（或收回）侧栏，窗口跟着摆进新舞台。界面线程。
func (a *app) fuseFocusSet(f *fusion, on, left bool, via string) bool {
	if a.fuse != f {
		return false
	}
	was := f.focus
	if on == (was != nil) && (!on || was.left == left) {
		return true
	}
	what := map[bool]string{true: "开焦点模式", false: "关焦点模式"}[on]
	if on && was != nil {
		what = "焦点侧栏换边"
	}
	// 同快捷键、菜单的闸门（fuseFrameFree）：别的手势进行中、外框不在当前桌面、走查开着时不动
	if f.resize != nil || f.cur.away || f.moving() || f.shot || a.fuseDropBusy() || f.grip != nil || f.lift != nil || f.placing ||
		f.railDrag != nil || f.railSort.active != "" || f.tourShown() || f.park&(fuseParkSpace|fuseParkOff|fuseParkDrag) != 0 {
		diag.Push("融合: %s%s没有执行（外框或当前窗口正忙）", via, what)
		a.showHUD("warn", trAs("窗口正忙，稍后再试", "Window busy. Try again."))
		return false
	}
	old := fuseFocusGeoAt.Load()
	var geo *fuseFocusGeo
	if on {
		inset := fuseFocusStripW(f.frame.Width) + fuseGap
		if was != nil { // 换边：宽度不变
			inset, _ = fuseFocusInset()
		}
		room := f.frame.Width - fuseRailW - fuseGap - fuseSpineW - fusePad - inset
		if room < fuseFocusMinStage {
			diag.Push("融合: %s%s没有执行（外框宽 %d，放不下侧栏）", via, what, f.frame.Width)
			a.showHUD("warn", trAs("外框太窄，请拉宽后再试", "Frame too narrow. Widen it and try again"))
			return false
		}
		// 横排的每扇放得下（同再加一扇的规矩）
		if n := f.split.count(); n > 1 && !fuseSplitFits(float64(room), f.split.slots) {
			diag.Push("融合: %s%s没有执行（%d 扇横排，舞台只剩 %d）", via, what, n, room)
			a.showHUD("warn", trAs("横排窗口太多，请先减少", "Too many windows side by side. Remove one first"))
			return false
		}
		geo = &fuseFocusGeo{inset: inset, left: left, owner: f}
	}
	f.closeOverview()
	f.closePreview()
	f.closeViewMenu()
	before := f.frame
	fuseFocusGeoAt.Store(geo)
	a.fuseMoveTo(f.frame) // 外框没动：舞台、底板按新的侧栏重算，其余窗口记为要跟上
	f.previewRegion()     // 外框接鼠标的区域跟着舞台变
	side := map[bool]string{true: "左", false: "右"}[left]
	if !a.fuseReframe(f, &fuseResize{work: f.frameWork(), want: f.frame}, via+what+"（侧栏在"+side+"）") {
		fuseFocusGeoAt.Store(old)
		a.fuseMoveTo(f.frame)
		f.previewRegion()
		return false
	}
	switch {
	case !on:
		f.focus = nil
	case was == nil:
		f.focus = newFuseFocus(left)
	default:
		was.left = left
	}
	if f.focus != nil {
		f.focus.settle, f.focus.before = true, before
	}
	if on && left != a.store.Settings().FuseFocusLeft {
		a.patchSettings(func(s *store.Settings) { s.FuseFocusLeft = left })
	}
	a.fuseRepaint()
	return true
}

// fuseFocusTick：fuseTick 每拍调。看哪些窗口要取图（刚下舞台、状态变了、第一次见到），够时间了就在后台取一轮。
func (a *app) fuseFocusTick(f *fusion) {
	ff := f.focus
	if ff == nil {
		return
	}
	f.focusHover()
	if ff.settle && f.resize == nil {
		ff.settle = false
		if why := f.focusMisfit(ff.before); why != "" {
			a.fuseFocusUndo(f, ff.before, why)
			return
		}
	}
	if !fuseCanCapture() {
		if ff.allowed {
			ff.allowed = false
			clear(ff.thumbs)
			if f.win != nil {
				f.win.Invalidate()
			}
		}
		return
	}
	if !ff.allowed { // 刚开启，或刚给了录屏授权：每扇都当第一次见到
		ff.allowed = true
		clear(ff.states)
		clear(ff.onStage)
	}
	now := fuseNow()
	for s := range ff.states {
		if !slices.Contains(f.slots, s) {
			delete(ff.states, s)
			delete(ff.onStage, s)
			delete(ff.took, s)
			delete(ff.due, s)
			delete(ff.thumbs, s)
		}
	}
	for _, s := range f.slots {
		staged, st := f.focusStaged(s), f.stateOf(s)
		before, seen := ff.states[s]
		switch {
		case staged:
		case !seen || ff.onStage[s]: // 第一次见到、刚换下舞台：马上取
			ff.due[s] = now
		case before != st: // 状态变了（比如生成完了）：画面多半也变了
			at := ff.took[s].Add(fuseFocusGrabGap)
			if at.Before(now) {
				at = now
			}
			ff.due[s] = at
		}
		ff.states[s], ff.onStage[s] = st, staged
	}
	a.fuseFocusGrab(f)
}

// focusHover：指针在不在侧栏上。按 fuseCursor 轮询，不靠界面的悬停：指针从侧栏进到舞台的洞里，外框收不到新一帧（同 fuseViewMenuTick）。
// 在没有录屏授权、刚开还在摆的时候也照常看。变了才重画。
func (f *fusion) focusHover() {
	r := fuseFocusSlot(f.frame.Width, f.frame.Height)
	pt := fuseCursor()
	x, y := pt.X-f.frame.X, pt.Y-f.frame.Y
	in := r.Width > 0 && x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height
	if in != f.focus.hover {
		f.focus.hover = in
		if f.win != nil {
			f.win.Invalidate()
		}
	}
}

// focusMisfit：开 / 换边摆完后放不下的原因（空 = 放得下）。外框比开之前变了（应用不肯变窄，外框按它的宽度重新围）
// 且出了屏幕可用区域；或并排的哪扇伸出了变窄的舞台（应用不肯变窄、摆放失败）。
func (f *fusion) focusMisfit(before mygo.Rectangle) string {
	if f.frame != before && !fuseInside(f.frame, f.frameWork()) {
		return "外框被撑出屏幕"
	}
	if p := f.split; p != nil {
		right := f.stage.X + f.stage.W
		for _, fr := range p.frames {
			if fr.X < f.stage.X-1 || fr.X+fr.W > right+1 {
				return "横排放不下"
			}
		}
	}
	return ""
}

// fuseFocusUndo：放不下，关掉焦点模式、外框回到开之前（back），提示用户。
func (a *app) fuseFocusUndo(f *fusion, back mygo.Rectangle, why string) {
	fuseFocusGeoAt.Store(nil)
	f.focus = nil
	a.fuseMoveTo(f.frame)
	f.previewRegion()
	a.fuseReframe(f, &fuseResize{work: f.frameWork(), want: back}, "焦点模式退回（"+why+"）")
	msg := trAs("外框太窄，请拉宽后再试", "Frame too narrow. Widen it and try again")
	if f.split != nil {
		msg = trAs("横排窗口太多，请先减少", "Too many windows side by side. Remove one first")
	}
	a.showHUD("warn", msg)
	a.fuseRepaint()
}

// fuseFocusGrab：到时间的那些窗口在后台取一轮图（串行，上一轮没完不排队）。
func (a *app) fuseFocusGrab(f *fusion) {
	ff := f.focus
	if ff.busy || f.shot || f.resize != nil {
		return
	}
	now := fuseNow()
	type shot struct {
		slot *fuseSlot
		id   uint32
		pid  int32
		img  *image.RGBA
	}
	var batch []shot
	for _, s := range f.slots {
		if at, ok := ff.due[s]; ok && !now.Before(at) {
			delete(ff.due, s)
			if !f.focusStaged(s) && !s.away {
				batch = append(batch, shot{slot: s, id: s.ID, pid: s.PID})
				ff.took[s] = now
			}
		}
	}
	if len(batch) == 0 {
		return
	}
	ff.busy = true
	grab := f.focusGrabber()
	fuseAsync(func() {
		start := time.Now()
		got := 0
		for i := range batch {
			if f.done.Load() {
				break
			}
			img, _ := grab(batch[i].id, batch[i].pid)
			if batch[i].img = fusePremul(img); img != nil { // 在后台换成预乘，界面线程不再转换
				got++
			}
		}
		ms := time.Since(start).Milliseconds()
		a.onMain(func() {
			ff.busy = false
			if a.fuse != f || f.focus != ff || !fuseCanCapture() {
				return
			}
			for _, w := range batch {
				s := w.slot
				if w.img == nil || s.ID != w.id || s.PID != w.pid || !slices.Contains(f.slots, s) {
					continue // 没取到时留着上一张
				}
				a.shadeFrost(s, w.img)
				if b := ff.thumbs[s]; b != nil {
					b.Update(w.img)
				} else {
					ff.thumbs[s] = ui.NewBitmap(w.img)
				}
			}
			diag.Push("融合: 焦点侧栏取图 %d 扇，取到 %d，%dms", len(batch), got, ms)
			if f.win != nil {
				f.win.Invalidate()
			}
		})
	})
}

// fuseFocusCommand：⌘K 里开关焦点模式。按着鼠标、拖窗口进来、走查 / 总览开着、外框不在当前桌面时不动（同快捷键）。
func (a *app) fuseFocusCommand() {
	if a.fuseFrameFree("命令开关焦点模式") != nil {
		a.fuseFocusToggle("命令")
	}
}
