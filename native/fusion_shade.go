package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 私密窗口自动蒙上（用户 2026-12-22）：私密名单里的应用，窗口上盖一层系统磨砂；鼠标停上去，从光标处圆形擦开。
// 什么时候盖：鼠标移开 3 秒、1 分钟没动键盘鼠标、有程序在看屏幕、接上没见过的屏幕；融合里还可以按一下全部蒙上。
// 融合里外都管。一扇私密窗口配一扇蒙层窗口（internal/macos/shade.go），紧贴在它上面。不取画面，也不要录屏授权。
//
// 每一拍：后台先问好屏上的窗口和系统状态（shadeSight），回界面线程判断每扇该盖还是该揭（shadeTick）。
// 融合开着时搭它的监督循环（fuseSupervise），没有融合时自己问（shadeSupervise）。截图和拖边缩放期间照原样停着。

const (
	shadeEnter  = 200 * time.Millisecond // 鼠标停在蒙层上多久揭开：路过不揭
	shadeLeave  = 3 * time.Second        // 鼠标移开多久盖回
	shadeAway   = 60                     // 多少秒没动键盘鼠标算离开座位
	shadeTyping = 3                      // 多少秒内按过键算正在打字
	shadeWipe   = .55                    // 擦开用多少秒
	shadeFade   = .2                     // 盖回时淡入多少秒
	shadeMinW   = 120                    // 比这小的窗口不管：提示条、输入法一类
	shadeMinH   = 80
	shadeTop    = 8 // 别的应用排在这层以内的窗口才看；再往上是菜单、程序坞、系统浮层

	shadeLookNear = 200 * time.Millisecond // 没有融合时多久看一次：屏上有私密窗口
	shadeLookFar  = 500 * time.Millisecond // 屏上没有
	shadeLookRest = time.Second            // 没人在用电脑
	shadeAskEvery = 2 * time.Second        // 多久问一次名单里的应用在不在运行、接着哪些屏幕（前台换了应用时马上问）
	shadeWatchOn  = 300 * time.Millisecond // 连续这么久都有程序在看屏幕才算在共享：截一张图不算
	shadeWatchOff = time.Second
)

// shadeView 是一扇蒙层窗口（*macos.Shade；测试替换）。
type shadeView interface {
	ID() uint32
	SetLook(macos.ShadeLook)
	SetHot(x, y float64)
	Place(macos.Rect)
	Order(level int, above bool, other uint32)
	Here() bool
	Cover(fade float64)
	Wipe(x, y, sec float64)
	Fade(sec float64)
	Hide()
	Close()
}

// 测试替换。
var (
	newShade        = func(click func(x, y float64, button bool)) shadeView { return macos.NewShade(click) }
	shadeIdleSec    = macos.InputIdleSeconds
	shadeKeySec     = macos.KeyIdleSeconds
	shadeWatched    = screenWatched
	shadeScreens    = macos.OnlineScreens
	shadeThrough    = macos.OwnWindowIgnoresMouse
	shadeScreenName = func(id uint32) string {
		for _, d := range mygo.Screen.Displays() {
			if d.ID == int64(id) {
				return d.Label
			}
		}
		return ""
	}
)

// shadeSight：后台这一拍看到的。
type shadeSight struct {
	stack   []macos.StackWin
	idle    float64 // 多少秒没动键盘鼠标
	keys    float64 // 多少秒没按键
	watched bool    // 有别的程序在看屏幕
	asked   bool    // 这一拍问了下面两项
	pids    map[int32]string
	screens []macos.Screen
}

// shadeWhy：为什么鼠标停上去也不揭开。
type shadeWhy uint8

const (
	shadeOpen    shadeWhy = iota // 平常：停上去就揭
	shadeAll                     // 用户按键全部蒙上
	shadeStrange                 // 接上了没见过的屏幕
	shadeShared                  // 有程序在看屏幕
)

var shadeWhyNames = [...]string{"平常", "全部蒙上", "接上了没见过的屏幕", "有程序在看屏幕"}

type shades struct {
	wins    map[uint32]*shadeWin // 按被蒙的窗口号
	pids    map[int32]string     // 名单里正在运行的应用：进程号 → 包标识
	askedAt time.Time
	front   int32 // 上次看的时候前台是谁
	reading bool
	lookAt  time.Time // 没有融合时下一次什么时候看

	all     bool // 融合里的窗口全部蒙上（退出融合就作废）
	shared  bool
	turnAt  time.Time       // 「有没有程序在看」和 shared 对不上是从什么时候开始的
	pass    map[string]bool // 这次共享期间用户点过「仍要揭开」的应用
	trusted []string        // 信任的屏幕；nil = 还没读
	strange macos.Screen    // 接着的屏幕里头一块没见过的；UUID 空 = 没有
	name    string          // 它的名字

	peek shadePeeking // 鼠标停在哪个遮着的图标上（fusion_shade_face.go）
}

// shadeWin：一扇私密窗口和它的蒙层。
type shadeWin struct {
	id     uint32
	pid    int32
	bundle string
	rect   macos.Rect
	on     bool      // 蒙着
	since  time.Time // 鼠标进来（蒙着时）/ 走开（揭开着时）是从什么时候开始的
	lost   int       // 连续几拍不在屏上

	view   shadeView // nil = 还没用过
	shown  bool      // 蒙层窗口在屏上（含正在擦开）
	fresh  bool      // 刚排过前后：手上这份窗口列表是排之前问的，这一拍不核对
	lift   bool      // 排在高一层（外框正下方）
	look   macos.ShadeLook
	doneAt time.Time // 擦到这时候收掉蒙层窗口；零 = 没在擦
}

// shadeSpot：这一拍屏上一扇该管的窗口。
type shadeSpot struct {
	macos.StackWin
	at      int       // 自顶向下第几个
	slot    *fuseSlot // 融合里的窗口；nil = 融合外
	stage   bool      // 在舞台上看得见（当前窗口、并排的几扇）
	private bool      // 在私密名单里；false = 只因为「全部蒙上」才管
	bundle  string
}

// shadeApps：私密名单；总开关关着时为空。
func shadeApps(st store.Settings) []string {
	if st.ShadeOff {
		return nil
	}
	return st.PrivateApps
}

func (a *app) shadePrivate(bundle string) bool {
	return bundle != "" && slices.Contains(shadeApps(a.store.Settings()), bundle)
}

// shadeHides：融合里的窗口 s 此刻要不要遮住图标、名字和缩略图——在名单里，而且蒙着或没在台上。
func (a *app) shadeHides(s *fuseSlot) bool {
	if s == nil || s.own != nil || !a.shadePrivate(s.Bundle) {
		return false
	}
	w := a.shade.wins[s.ID]
	return w == nil || w.on || a.fuse == nil || !a.fuse.onStage(s)
}

// onStage：s 在舞台上看得见。
func (f *fusion) onStage(s *fuseSlot) bool { return !s.away && (s == f.cur || f.split.has(s)) }

// shadeAsk：这一拍后台该问什么；没有名单、也没有全部蒙上时返回 nil，顺手撤掉剩下的蒙层。界面线程。
// 返回的函数在后台跑；stack 是已经问好的窗口列表，nil = 还没问（名单里的应用都没在运行时就不问了）。
func (a *app) shadeAsk() func(h fuseHost, stack []macos.StackWin) *shadeSight {
	sh, apps := &a.shade, shadeApps(a.store.Settings())
	if len(apps) == 0 && !sh.all {
		a.shadeDrop()
		return nil
	}
	now := fuseNow()
	front, _ := a.sys.Frontmost()
	ask := sh.askedAt.IsZero() || now.Sub(sh.askedAt) >= shadeAskEvery || int32(front.PID) != sh.front
	if sh.front = int32(front.PID); ask {
		sh.askedAt = now
	}
	pids := sh.pids
	return func(h fuseHost, stack []macos.StackWin) *shadeSight {
		sg := &shadeSight{idle: shadeIdleSec(), keys: shadeKeySec(), watched: shadeWatched(), asked: ask}
		if ask {
			sg.pids = map[int32]string{}
			for _, b := range apps {
				for _, pid := range h.Running(b) {
					sg.pids[pid] = b
				}
			}
			pids, sg.screens = sg.pids, shadeScreens()
		}
		if stack == nil && len(pids) > 0 {
			stack = h.Stack()
		}
		sg.stack = stack
		return sg
	}
}

// shadeSupervise：没有融合时的一拍（界面线程，约 0.1 秒来一次）。
func (a *app) shadeSupervise() {
	sh, now := &a.shade, fuseNow()
	if a.fuse != nil || sh.reading || a.shot != nil {
		return
	}
	front, _ := a.sys.Frontmost()
	if now.Before(sh.lookAt) && int32(front.PID) == sh.front { // 换了前台应用就不等：私密窗口可能刚被叫到最前面
		return
	}
	ask := a.shadeAsk()
	if ask == nil {
		return
	}
	h := fuseSys
	sh.reading = true
	fuseAsync(func() {
		sg := ask(h, nil)
		fuseQuietMain(func() {
			sh.reading = false
			if a.fuse != nil {
				return
			}
			a.shadeTick(sg)
			sh.lookAt = fuseNow().Add(sh.pace(sg))
		})
	})
}

// pace：没有融合时隔多久再看。
func (sh *shades) pace(sg *shadeSight) time.Duration {
	every := shadeLookFar
	if sg.idle >= shadeAway {
		return shadeLookRest
	}
	for _, w := range sh.wins {
		if !w.since.IsZero() || !w.doneAt.IsZero() { // 正数着时间、正在擦：每一拍都看
			return 0
		}
		if w.lost == 0 {
			every = shadeLookNear
		}
	}
	return every
}

// shadeTick：看一遍该管的窗口，该盖的盖上、该揭的揭开，蒙层的位置和前后跟上。界面线程。
func (a *app) shadeTick(sg *shadeSight) {
	if sg == nil || a.shot != nil { // 截图时照原样停着：遮罩盖住全屏，鼠标不在任何窗口上
		return
	}
	sh, now := &a.shade, fuseNow()
	if sg.asked {
		sh.pids = sg.pids
		a.shadeScreensNow(sg.screens)
	}
	sh.watch(sg.watched, now)
	if sh.wins == nil {
		sh.wins = map[uint32]*shadeWin{}
	}
	p := fuseCursor()
	x, y := float64(p.X), float64(p.Y)
	over, onWin := a.shadeOver(sg.stack, p)
	front, _ := a.sys.Frontmost()
	down := fuseMouseDown()
	seen := map[uint32]bool{}
	for _, t := range a.shadeSpots(sg.stack) {
		seen[t.ID] = true
		w := a.shadeWinOf(t, sg.stack)
		w.rect, w.lost = t.Frame, 0
		why := sh.why(t.bundle, t.private, t.slot != nil)
		hover := onWin && (over.ID == t.ID || over.PID == t.PID && fuseMeets(over.Frame, t.Frame)) // 它自己的弹层、子窗口也算
		hold := down || sg.keys < shadeTyping && int32(front.PID) == t.PID                         // 正在里面打字、按着鼠标拖东西：不盖
		if want := w.want(now, hover, hold, why != shadeOpen || sg.idle >= shadeAway, t.private); want != w.on {
			if want {
				a.shadeCover(w, t, why, shadeFade, sg.stack)
			} else {
				a.shadeReveal(w, x, y)
			}
		} else if w.on {
			a.shadeKeep(w, t, why, sg.stack)
			w.view.SetHot(x, y)
		}
	}
	for id, w := range sh.wins {
		if !w.doneAt.IsZero() && !now.Before(w.doneAt) { // 擦完了
			w.hide()
		}
		if !seen[id] {
			a.shadeLost(w)
		}
	}
}

// want：这一拍该不该蒙着。forced = 不管鼠标在哪都要蒙；不在名单里的窗口只有 forced 时才蒙。
func (w *shadeWin) want(now time.Time, hover, hold, forced, private bool) bool {
	against, wait := hover, shadeEnter // 蒙着：等鼠标停上来
	if !w.on {
		against, wait = !hover && !hold, shadeLeave // 揭开着：等鼠标走开，也没在里面打字
	}
	switch {
	case forced:
		w.since = time.Time{}
		return true
	case !private:
		return false
	case !against:
		w.since = time.Time{}
		return w.on
	case w.since.IsZero():
		w.since = now
	}
	if now.Sub(w.since) < wait {
		return w.on
	}
	w.since = time.Time{}
	return !w.on
}

func (sh *shades) why(bundle string, private, fused bool) shadeWhy {
	switch {
	case private && sh.shared && !sh.pass[bundle]:
		return shadeShared
	case private && sh.strange.UUID != "":
		return shadeStrange
	case fused && sh.all:
		return shadeAll
	}
	return shadeOpen
}

// watch：有没有程序在看屏幕。要连续一小段都是才认，免得别的应用截一张图就全蒙上。
func (sh *shades) watch(on bool, now time.Time) {
	if on == sh.shared {
		sh.turnAt = time.Time{}
		return
	}
	if sh.turnAt.IsZero() {
		sh.turnAt = now
	}
	wait := shadeWatchOff
	if on {
		wait = shadeWatchOn
	}
	if now.Sub(sh.turnAt) >= wait {
		sh.shared, sh.turnAt, sh.pass = on, time.Time{}, nil
		diag.Push("私密窗口: 有程序在看屏幕=%v", on)
	}
}

// shadeSpots：屏上该管的窗口，自顶向下。
func (a *app) shadeSpots(stack []macos.StackWin) []shadeSpot {
	sh, f := &a.shade, a.fuse
	var out []shadeSpot
	for i, w := range stack {
		if w.Shelved || w.Layer < 0 || w.Layer > shadeTop || w.Frame.W < shadeMinW || w.Frame.H < shadeMinH || a.miniHas(w.ID) { // 收成小窗的停在屏幕角外，小窗自己蒙
			continue
		}
		t := shadeSpot{StackWin: w, at: i, bundle: sh.pids[w.PID]}
		t.private = t.bundle != ""
		if f != nil {
			if n := slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s.ID == w.ID }); n >= 0 {
				t.slot = f.slots[n]
				t.stage = f.onStage(t.slot)
				t.bundle = t.slot.Bundle
			}
		}
		if t.private || sh.all && (t.stage || t.slot != nil && sh.wins[w.ID] != nil) { // 换下去的也留着：新窗口还没上来时它仍露在外面
			out = append(out, t)
		}
	}
	return out
}

// shadeOver：光标底下最上面的那扇窗口。跳过光标穿得过去的：融合的底板、外框的洞、蒙层、不接鼠标的浮层，
// 以及别的进程的系统层（程序坞有几层盖满屏幕的透明窗口）。光标在外框的边、浮层或总览上时，算在外框上。
func (a *app) shadeOver(stack []macos.StackWin, p mygo.Point) (macos.StackWin, bool) {
	f, x, y, self := a.fuse, float64(p.X), float64(p.Y), int32(a.sys.SelfPID())
	for _, w := range stack {
		r := w.Frame
		if x < r.X || x >= r.X+r.W || y < r.Y || y >= r.Y+r.H {
			continue
		}
		switch {
		case w.PID != self:
			if w.Layer < 0 || w.Layer > shadeTop {
				continue
			}
		case f != nil && w.ID == f.frameID:
			if !f.takesMouse(p) {
				continue
			}
		case f != nil && w.ID == f.matID, a.shade.owns(w.ID), shadeThrough(w.ID):
			continue
		}
		return w, true
	}
	return macos.StackWin{}, false
}

// takesMouse：屏幕上的 p 点在外框上，由外框接鼠标（不是穿过洞落到窗口上）。
func (f *fusion) takesMouse(p mygo.Point) bool {
	x, y := p.X-f.frame.X, p.Y-f.frame.Y
	return f.overview != nil || slices.ContainsFunc(f.inputRegions(), func(r mygo.Rectangle) bool {
		return x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height
	})
}

func (sh *shades) owns(id uint32) bool {
	for _, w := range sh.wins {
		if w.view != nil && w.view.ID() == id {
			return true
		}
	}
	return false
}

func fuseMeets(a, b macos.Rect) bool {
	return a.X < b.X+b.W && a.X+a.W > b.X && a.Y < b.Y+b.H && a.Y+a.H > b.Y
}

// shadeWinOf：t 的记录。头一次见到的私密窗口先蒙上再说；同一个应用揭开着的窗口上又弹出一扇（表情面板、图片查看），跟着那扇揭开。
func (a *app) shadeWinOf(t shadeSpot, stack []macos.StackWin) *shadeWin {
	sh := &a.shade
	if w := sh.wins[t.ID]; w != nil && w.pid == t.PID {
		return w
	} else if w != nil { // 窗口号被别的进程用上了
		w.close()
	}
	w := &shadeWin{id: t.ID, pid: t.PID, bundle: t.bundle, rect: t.Frame}
	beside := t.slot == nil && func() bool {
		for _, o := range sh.wins {
			if o.pid == t.PID && !o.on && fuseMeets(o.rect, t.Frame) {
				return true
			}
		}
		return false
	}()
	sh.wins[t.ID] = w
	if t.private && !beside {
		a.shadeCover(w, t, sh.why(t.bundle, true, t.slot != nil), 0, stack)
	}
	return w
}

// shadeCover：盖上。stack 见 shadeLift。
func (a *app) shadeCover(w *shadeWin, t shadeSpot, why shadeWhy, fade float64, stack []macos.StackWin) {
	if w.view == nil {
		id := w.id
		w.view = newShade(func(x, y float64, button bool) { a.shadeClicked(id, x, y, button) })
	}
	if reduceMotionPref {
		fade = 0
	}
	w.on, w.since, w.doneAt = true, time.Time{}, time.Time{}
	w.view.Place(t.Frame)
	a.shadeDress(w, t, why)
	a.shadeOrder(w, t, a.shadeLift(t, stack))
	w.view.Cover(fade)
	diag.Push("私密窗口: 蒙上 %d（%s）", w.id, shadeWhyNames[why])
	a.shadeChanged()
}

// shadeReveal：从屏幕上的 (x, y) 擦开。
func (a *app) shadeReveal(w *shadeWin, x, y float64) {
	w.on, w.since = false, time.Time{}
	if w.view == nil || !w.shown {
		return
	}
	sec := shadeWipe
	if reduceMotionPref {
		sec = .12
		w.view.Fade(sec)
	} else {
		w.view.Wipe(x, y, sec)
	}
	w.doneAt = fuseNow().Add(time.Duration(sec * float64(time.Second)))
	diag.Push("私密窗口: 揭开 %d", w.id)
	a.shadeChanged()
}

// shadeKeep：蒙着的这一拍跟上窗口的位置、前后和牌子上的字。
func (a *app) shadeKeep(w *shadeWin, t shadeSpot, why shadeWhy, stack []macos.StackWin) {
	w.view.Place(t.Frame)
	a.shadeDress(w, t, why)
	if w.fresh {
		w.fresh = false
		return
	}
	lift := a.shadeLift(t, stack)
	id := w.view.ID()
	at := slices.IndexFunc(stack, func(o macos.StackWin) bool { return o.ID == id })
	ok := w.shown && at >= 0 && lift == w.lift
	switch {
	case !ok:
	case lift: // 高一层、压在外框下面
		fi := slices.IndexFunc(stack, func(o macos.StackWin) bool { return o.ID == a.fuse.frameID })
		ok = at < t.at && (fi < 0 || fi < at)
	default: // 紧贴着它
		ok = at == t.at-1
	}
	if ok {
		return
	}
	if at < 0 && w.shown { // 显示着却不在屏上：留在了别的桌面。先收起，再排就出现在这个桌面
		w.hide()
	}
	a.shadeOrder(w, t, lift)
	w.view.Cover(0)
}

// shadeLift：蒙层能不能排到高一层、外框的正下方。舞台上的窗口平时这样排：应用自己把窗口叫到最前也越不过它。
// 有不相干的窗口压在它上面时（对话框、别的应用）退回去紧贴着它，不能把人家也蒙了。stack 为 nil = 还没看，先按没有算。
func (a *app) shadeLift(t shadeSpot, stack []macos.StackWin) bool {
	f := a.fuse
	if f == nil || !t.stage || f.z != fuseZLift && f.z != 0 {
		return false
	}
	for i := 0; i < t.at && i < len(stack); i++ {
		if w := stack[i]; w.Layer == 0 && w.ID != f.frameID && !f.has(w.ID) && !a.shade.owns(w.ID) && fuseMeets(w.Frame, t.Frame) {
			return false
		}
	}
	return true
}

func (a *app) shadeOrder(w *shadeWin, t shadeSpot, lift bool) {
	w.lift, w.shown, w.fresh = lift, true, true
	if lift {
		w.view.Order(1, false, a.fuse.frameID)
	} else {
		w.view.Order(int(t.Layer), true, t.ID)
	}
}

// shadeDress：牌子上写什么、用浅还是深。
func (a *app) shadeDress(w *shadeWin, t shadeSpot, why shadeWhy) {
	l := macos.ShadeLook{Title: shadeTitle(), Dark: fuseSysDark()}
	if t.slot != nil && t.slot.tinted {
		l.Dark = fuseLuma(t.slot.tint) < .18
	}
	switch why {
	case shadeShared:
		l.Title, l.Sub, l.Button = trAs("正在共享屏幕", "Screen is being shared"), trAs("结束后自动放开", "Shows again when it ends"), trAs("仍要揭开", "Show anyway")
	case shadeStrange:
		l.Title, l.Sub, l.Button = trAs("接上了新屏幕", "New display connected"), a.shade.name, trAs("信任这块屏", "Trust display")
	case shadeAll:
		l.Title, l.Sub = trAs("已全部蒙上", "All covered"), trAs("点一下放开", "Click to show")
		if key := shadeKeyOf(a.store.Settings()); key != "" {
			l.Sub = trAs("再按 "+keyLabel(key)+" 放开", "Press "+keyLabel(key)+" to show")
		}
	}
	if l != w.look {
		w.look = l
		w.view.SetLook(l)
	}
}

// shadeClicked：点了蒙层。平常点哪都揭开（这一下不会点到里面）；锁着时只认牌子上的按钮；全部蒙上时点哪都放开。
func (a *app) shadeClicked(id uint32, x, y float64, button bool) {
	sh := &a.shade
	w := sh.wins[id]
	if w == nil || !w.on {
		return
	}
	private := a.shadePrivate(w.bundle)
	switch why := sh.why(w.bundle, private, a.fuseSlotOf(id) != nil); {
	case why == shadeAll:
		a.shadeAllSet(false, x, y)
	case why != shadeOpen && !button:
		return
	case why == shadeShared:
		if sh.pass == nil {
			sh.pass = map[string]bool{}
		}
		sh.pass[w.bundle] = true
		diag.Push("私密窗口: 共享期间放开这个应用")
	case why == shadeStrange:
		a.shadeTrust()
	}
	if sh.why(w.bundle, private, a.fuseSlotOf(id) != nil) == shadeOpen {
		a.shadeReveal(w, x, y)
	}
}

// shadeAllKey：快捷键、融合选项菜单里的「全部蒙上」。
func (a *app) shadeAllKey() {
	p := fuseCursor()
	a.shadeAllSet(!a.shade.all, float64(p.X), float64(p.Y))
}

// shadeAllSet：融合里的窗口全部蒙上 / 放开。放开时不在名单里的当场从光标处擦开，名单里的照平常的规矩。
func (a *app) shadeAllSet(on bool, x, y float64) {
	sh, f := &a.shade, a.fuse
	if f == nil || on == sh.all {
		return
	}
	sh.all = on
	diag.Push("私密窗口: 全部蒙上=%v", on)
	if on {
		a.shadeStage()
		return
	}
	for _, s := range f.slots {
		if w := sh.wins[s.ID]; w != nil && w.on && !a.shadePrivate(s.Bundle) {
			a.shadeReveal(w, x, y)
		}
	}
}

// shadeStage：舞台上现在这几扇该蒙的当场蒙好，不等下一拍——换窗口时新的那扇在露面之前就已经盖着；
// 换下去的退回去贴着它自己，跟着一起被盖住。
func (a *app) shadeStage() {
	sh, f := &a.shade, a.fuse
	if f == nil || len(shadeApps(a.store.Settings())) == 0 && !sh.all {
		return
	}
	if sh.wins == nil {
		sh.wins = map[uint32]*shadeWin{}
	}
	for _, s := range f.slots {
		w, stage := sh.wins[s.ID], f.onStage(s)
		t := shadeSpot{StackWin: macos.StackWin{ID: s.ID, PID: s.PID, Frame: f.spotOf(s)}, slot: s, stage: stage, private: a.shadePrivate(s.Bundle), bundle: s.Bundle}
		why := sh.why(t.bundle, t.private, true)
		switch {
		case !stage:
			if w != nil && w.on && w.lift {
				a.shadeOrder(w, t, false)
			}
		case w == nil && (t.private || why != shadeOpen):
			w = &shadeWin{id: s.ID, pid: s.PID, bundle: s.Bundle, rect: t.Frame}
			sh.wins[s.ID] = w
			a.shadeCover(w, t, why, 0, nil)
		case w != nil && why != shadeOpen && !w.on:
			a.shadeCover(w, t, why, shadeFade, nil)
		case w != nil && w.on:
			w.view.Place(t.Frame)
			a.shadeOrder(w, t, a.shadeLift(t, nil))
			w.view.Cover(0)
		}
	}
}

// shadeFollow：舞台挪过、改过大小，或并排换了宽度，台上的蒙层当场跟过去，不等下一拍。
func (a *app) shadeFollow() {
	f := a.fuse
	for _, w := range a.shade.wins {
		if s := a.fuseSlotOf(w.id); w.shown && s != nil && f.onStage(s) {
			w.rect = f.spotOf(s)
			w.view.Place(w.rect)
		}
	}
}

// spotOf：台上的窗口 s 该在哪：整个舞台，并排时是它那一扇。
func (f *fusion) spotOf(s *fuseSlot) macos.Rect {
	if p := f.split; p.has(s) && len(p.frames) == len(p.slots) {
		return p.frames[p.index(s)]
	}
	return f.stage
}

// shadePart：这几扇要离开融合、放回各自的原位了。蒙层退回去贴着它们，先到原位等着。
func (a *app) shadePart(docks []fuseDock) {
	for _, d := range docks {
		w := a.shade.wins[d.ID]
		if w == nil || !w.on || !w.shown {
			continue
		}
		if fuseHasOrigin(d.Origin) {
			w.rect = d.Origin
			w.view.Place(d.Origin)
		}
		a.shadeOrder(w, shadeSpot{StackWin: macos.StackWin{ID: d.ID, PID: d.PID}}, false)
	}
}

// shadeAllEnd：退出融合时「全部蒙上」作废，只因为它才蒙着的当场撤掉。
func (a *app) shadeAllEnd() {
	sh := &a.shade
	if !sh.all {
		return
	}
	sh.all = false
	for _, w := range sh.wins {
		if w.on && !a.shadePrivate(w.bundle) {
			w.on = false
			w.hide()
		}
	}
}

// shadeLost：这一拍屏上没有它。蒙层也不在眼前的，是用户换了桌面：留着，跟它一起回来。
func (a *app) shadeLost(w *shadeWin) {
	if w.shown && w.doneAt.IsZero() && w.view.Here() { // 正在擦开的让它擦完
		w.hide()
	}
	if w.lost++; w.lost >= shadeForget && !w.shown {
		w.close()
		delete(a.shade.wins, w.id)
	}
}

const shadeForget = 50 // 这么多拍不在屏上就忘掉它：再出现时按新窗口算，先蒙上

func (w *shadeWin) hide() {
	w.doneAt = time.Time{}
	if w.shown {
		w.shown = false
		w.view.Hide()
	}
}

func (w *shadeWin) close() {
	if w.view != nil {
		w.view.Close()
		w.view, w.shown = nil, false
	}
}

// shadeDrop：全部撤掉（关了总开关、清空了名单）。
func (a *app) shadeDrop() {
	for _, w := range a.shade.wins {
		w.close()
	}
	if len(a.shade.wins) > 0 {
		diag.Push("私密窗口: 全部撤掉")
		a.shadeChanged()
	}
	a.shade = shades{trusted: a.shade.trusted, reading: a.shade.reading}
}

// shadeChanged：左栏、侧栏里它的图标和缩略图跟着换（shadeHides）。
func (a *app) shadeChanged() {
	if a.mini != nil { // 小窗上的「设为 / 取消私密」跟着换
		a.mini.repaint()
	}
	if a.fuse != nil {
		a.fuseRepaint()
	}
}

func (a *app) fuseSlotOf(id uint32) *fuseSlot {
	if f := a.fuse; f != nil {
		if i := slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s.ID == id }); i >= 0 {
			return f.slots[i]
		}
	}
	return nil
}

// —— 没见过的屏幕 ——

func shadeScreensPath() string {
	return filepath.Join(filepath.Dir(fuseRestorePath()), "fusion-screens.json")
}

// shadeScreensNow：接着的屏幕里有没有没见过的。头一次用这个功能时，已经接着的都算信任。
func (a *app) shadeScreensNow(list []macos.Screen) {
	sh := &a.shade
	if len(list) == 0 {
		return
	}
	if sh.trusted == nil {
		sh.trusted = []string{}
		raw, err := os.ReadFile(shadeScreensPath())
		if err != nil || json.Unmarshal(raw, &sh.trusted) != nil || sh.trusted == nil {
			sh.trusted = []string{}
			for _, s := range list {
				sh.trusted = append(sh.trusted, s.UUID)
			}
			a.shadeSaveScreens()
		}
	}
	var next macos.Screen
	for _, s := range list {
		if !s.Builtin && s.UUID != "" && !slices.Contains(sh.trusted, s.UUID) {
			next = s
			break
		}
	}
	if next.UUID != sh.strange.UUID {
		sh.strange, sh.name = next, ""
		if next.UUID != "" {
			sh.name = shadeScreenName(next.ID)
		}
		diag.Push("私密窗口: 接着没见过的屏幕=%v", next.UUID != "")
	}
}

// shadeTrust：信任眼前这块没见过的屏幕，以后接它不拦。
func (a *app) shadeTrust() {
	sh := &a.shade
	sh.trusted = append(sh.trusted, sh.strange.UUID)
	sh.strange, sh.name, sh.askedAt = macos.Screen{}, "", time.Time{} // 可能还接着另一块没见过的：下一拍重新看
	diag.Push("私密窗口: 信任了这块屏幕")
	a.shadeSaveScreens()
}

func (a *app) shadeSaveScreens() {
	raw, _ := json.Marshal(a.shade.trusted)
	if err := fuseReplaceFile(shadeScreensPath(), raw); err != nil {
		diag.Push("私密窗口: 信任的屏幕没写成: %v", err)
	}
}
