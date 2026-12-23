package main

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// fakeShade 是一扇假的蒙层窗口。h 非空时它真的排进假桌面的叠放顺序里，用例看的是屏上露没露出来，不是调了哪些函数。
type fakeShade struct {
	h      *fakeFuseHost
	id     uint32
	r      macos.Rect
	look   macos.ShadeLook
	clear  bool // 全透明，或已经从某一点擦开
	wipes  [][2]float64
	covers int
	gone   bool // 销毁了
	click  func(x, y float64, button bool)
}

func (s *fakeShade) ID() uint32                { return s.id }
func (s *fakeShade) SetLook(l macos.ShadeLook) { s.look = l }
func (s *fakeShade) SetHot(x, y float64)       {}
func (s *fakeShade) Cover(float64)             { s.clear, s.covers = false, s.covers+1 }
func (s *fakeShade) Wipe(x, y, _ float64)      { s.clear, s.wipes = true, append(s.wipes, [2]float64{x, y}) }
func (s *fakeShade) Fade(float64)              { s.clear = true }
func (s *fakeShade) Here() bool {
	return s.h == nil || s.h.wins[s.id] != nil && !s.h.wins[s.id].otherSpace
}
func (s *fakeShade) Close() { s.Hide(); s.gone = true }
func (s *fakeShade) Hide() {
	if s.clear = true; s.h != nil {
		delete(s.h.wins, s.id)
		s.h.order = slices.DeleteFunc(s.h.order, func(id uint32) bool { return id == s.id })
	}
}
func (s *fakeShade) Place(r macos.Rect) {
	if s.r = r; s.h != nil && s.h.wins[s.id] != nil {
		s.h.wins[s.id].win.Frame = r
	}
}

// Order：同真的窗口——紧贴在 other 的上面或下面，层高的总在层低的上面。
func (s *fakeShade) Order(level int, above bool, other uint32) {
	if s.h == nil {
		return
	}
	if s.h.wins[s.id] == nil {
		s.clear = true // 刚显示时是全透明的
	}
	s.h.wins[s.id] = &fakeWin{win: macos.Win{ID: s.id, PID: shadeTestSelf, Frame: s.r}, layer: int32(level)}
	order := slices.DeleteFunc(s.h.order, func(id uint32) bool { return id == s.id })
	i := slices.Index(order, other)
	switch {
	case i < 0:
		i = 0
	case !above:
		i++
	}
	order = slices.Insert(order, i, s.id)
	slices.SortStableFunc(order, func(a, b uint32) int { return int(s.h.wins[b].layer - s.h.wins[a].layer) })
	s.h.order = order
}

var shadeTestSelf = int32(nopSys{}.SelfPID()) // 假桌面上 Toskr 自己的窗口

// fakeShades：融合的用例都不碰真的蒙层窗口，也不看这台机器的键盘、屏幕。
func fakeShades(t *testing.T) {
	t.Helper()
	o1, o2, o3, o4, o5, o6, o7 := newShade, shadeIdleSec, shadeKeySec, shadeWatched, shadeScreens, shadeThrough, shadeScreenName
	newShade = func(click func(x, y float64, button bool)) shadeView { return &fakeShade{click: click} }
	shadeIdleSec, shadeKeySec = func() float64 { return 0 }, func() float64 { return 99 }
	shadeWatched = func() bool { return false }
	shadeScreens = func() []macos.Screen { return []macos.Screen{{ID: 1, UUID: "自带", Builtin: true}} }
	shadeThrough = func(uint32) bool { return false }
	shadeScreenName = func(uint32) string { return "会议室投影" }
	t.Cleanup(func() {
		newShade, shadeIdleSec, shadeKeySec, shadeWatched, shadeScreens, shadeThrough, shadeScreenName = o1, o2, o3, o4, o5, o6, o7
	})
}

// shadeDesk：一张假桌面，时间由用例推。
type shadeDesk struct {
	*app
	t       *testing.T
	h       *fakeFuseHost
	now     *time.Time
	at      mygo.Point // 光标
	down    bool       // 按着鼠标
	idle    float64
	keys    float64
	watched bool
	screens []macos.Screen
	made    []*fakeShade
	front   *frontSys
}

const shadeChatID, shadeFrameID = 9, 900

var shadeChatAt = macos.Rect{X: 200, Y: 150, W: 600, H: 500}

// shadeTestApp：屏上有 7 Cursor（不私密）和 9 Chat（私密），Chat 在上面。光标在两扇外面。
func shadeTestApp(t *testing.T) *shadeDesk {
	t.Helper()
	a, _, h, now := fuseTestApp(t)
	d := &shadeDesk{app: a, t: t, h: h, now: now, at: mygo.Point{X: 5, Y: 5}, keys: 99,
		screens: []macos.Screen{{ID: 1, UUID: "自带", Builtin: true}, {ID: 2, UUID: "工位"}}}
	fuseAddWin(a, h, shadeChatID, 44, "Chat", shadeChatAt)
	h.order = []uint32{shadeChatID, 7}
	oMain := fuseQuietMain
	fuseQuietMain = func(fn func()) { fn() }
	t.Cleanup(func() { fuseQuietMain = oMain })
	next := uint32(5000)
	newShade = func(click func(x, y float64, button bool)) shadeView {
		next++
		s := &fakeShade{h: h, id: next, click: click, clear: true}
		d.made = append(d.made, s)
		return s
	}
	fuseCursor = func() mygo.Point { return d.at }
	fuseMouseDown = func() bool { return d.down }
	shadeIdleSec, shadeKeySec = func() float64 { return d.idle }, func() float64 { return d.keys }
	shadeWatched = func() bool { return d.watched }
	shadeScreens = func() []macos.Screen { return d.screens }
	d.front = &frontSys{front: macos.FrontApp{PID: 42, BundleID: "com.example.cursor"}}
	a.sys = d.front
	a.patchSettings(func(s *store.Settings) { s.PrivateApps = []string{bossChat} })
	return d
}

// run：过了 dur，监督循环每 0.1 秒一拍。
func (d *shadeDesk) run(dur time.Duration) {
	for ; dur > 0; dur -= edgeTick {
		*d.now = d.now.Add(edgeTick)
		d.fuseSupervise()
		d.shadeSupervise()
	}
}

// fuse：Cursor 和 Chat 摆进融合，外框也在叠放顺序里。当前窗口是最后一个。
func (d *shadeDesk) fuse2(first, last uint32) *fusion {
	d.t.Helper()
	for _, id := range []uint32{first, last} {
		w := d.h.wins[id].win
		d.target = macos.FrontApp{PID: w.PID, BundleID: w.Bundle, Name: w.App}
		d.fuseEnterTarget()
	}
	f := d.app.fuse
	d.h.add(macos.Win{ID: shadeFrameID, PID: shadeTestSelf, Frame: fuseRectOf(f.frame)})
	d.h.wins[shadeFrameID].layer = 1
	d.h.order = append([]uint32{shadeFrameID}, slices.DeleteFunc(d.h.order, func(id uint32) bool { return id == shadeFrameID })...)
	f.frameID = shadeFrameID
	d.run(time.Second)
	if f.cur.ID != last {
		d.t.Fatalf("当前窗口应是 %d", last)
	}
	return f
}

// bare：窗口 id 在屏上有没有露出来的地方（按叠放顺序看九个点）。
func (d *shadeDesk) bare(id uint32) bool {
	d.t.Helper()
	w := d.h.wins[id]
	if w == nil {
		d.t.Fatalf("没有窗口 %d", id)
	}
	for _, kx := range []float64{.03, .5, .97} {
		for _, ky := range []float64{.03, .5, .97} {
			x, y := w.win.Frame.X+w.win.Frame.W*kx, w.win.Frame.Y+w.win.Frame.H*ky
			for _, o := range d.h.Stack() {
				if x < o.Frame.X || x >= o.Frame.X+o.Frame.W || y < o.Frame.Y || y >= o.Frame.Y+o.Frame.H || o.ID == shadeFrameID {
					continue
				}
				if o.ID == id {
					return true
				}
				if i := slices.IndexFunc(d.made, func(s *fakeShade) bool { return s.id == o.ID }); i < 0 || !d.made[i].clear {
					break
				}
			}
		}
	}
	return false
}

func (d *shadeDesk) want(bare bool, id uint32, when string) {
	d.t.Helper()
	if d.bare(id) != bare {
		d.t.Fatalf("%s：窗口 %d 露着=%v，应为 %v；叠放 %v", when, id, !bare, bare, d.h.order)
	}
}

// chat：Chat 的蒙层。
func (d *shadeDesk) chat() *fakeShade {
	d.t.Helper()
	w := d.shade.wins[shadeChatID]
	if w == nil || w.view == nil {
		d.t.Fatal("Chat 应有蒙层")
	}
	return w.view.(*fakeShade)
}

var shadeInChat = mygo.Point{X: 300, Y: 260}

// 融合外：一看到就蒙上；鼠标停 0.2 秒从光标处擦开，路过不揭；移开 3 秒盖回。别的应用的窗口不碰。
func TestShadeHover(t *testing.T) {
	d := shadeTestApp(t)
	d.run(edgeTick)
	d.want(false, shadeChatID, "刚看到")
	d.want(true, 7, "不在名单里的")

	d.at = shadeInChat
	d.run(edgeTick)
	d.at = mygo.Point{X: 5, Y: 5}
	d.run(time.Second)
	d.want(false, shadeChatID, "只是路过")

	d.at = shadeInChat
	d.run(400 * time.Millisecond)
	d.want(true, shadeChatID, "停够了")
	if w := d.chat().wipes; len(w) != 1 || w[0] != [2]float64{300, 260} {
		t.Fatalf("应从光标处擦开：%v", w)
	}
	d.run(time.Second)
	if slices.Contains(d.h.order, d.chat().id) {
		t.Fatal("擦完后蒙层窗口应收起")
	}

	d.at = mygo.Point{X: 5, Y: 5}
	d.run(2800 * time.Millisecond)
	d.want(true, shadeChatID, "移开不到 3 秒")
	d.at = shadeInChat
	d.run(300 * time.Millisecond)
	d.at = mygo.Point{X: 5, Y: 5}
	d.run(2800 * time.Millisecond)
	d.want(true, shadeChatID, "中途回来过，重新数")
	d.run(500 * time.Millisecond)
	d.want(false, shadeChatID, "移开 3 秒")

	d.chat().click(400, 300, false)
	d.want(true, shadeChatID, "点一下")
	if len(d.made) != 1 {
		t.Fatalf("同一扇窗口应一直用同一扇蒙层，建了 %d 扇", len(d.made))
	}
}

// 正在里面打字、按着鼠标拖东西时不盖；蒙着时打字不会揭开。
func TestShadeTyping(t *testing.T) {
	d := shadeTestApp(t)
	d.front.front = macos.FrontApp{PID: 44, BundleID: bossChat}
	d.keys = 1
	d.run(time.Second)
	d.want(false, shadeChatID, "蒙着时打字")
	d.at = shadeInChat
	d.run(400 * time.Millisecond)
	d.at = mygo.Point{X: 5, Y: 5}
	d.run(6 * time.Second)
	d.want(true, shadeChatID, "正在里面打字")
	d.keys, d.down = 10, true
	d.run(6 * time.Second)
	d.want(true, shadeChatID, "按着鼠标")
	d.down = false
	d.run(3200 * time.Millisecond)
	d.want(false, shadeChatID, "停手 3 秒")
	d.keys, d.front.front = 1, macos.FrontApp{PID: 42}
	d.at = shadeInChat
	d.run(400 * time.Millisecond)
	d.at = mygo.Point{X: 5, Y: 5}
	d.run(3200 * time.Millisecond)
	d.want(false, shadeChatID, "是在别的应用里打字")
}

// 1 分钟没动键盘鼠标：鼠标停在上面也蒙上；回来一动就揭开。
func TestShadeAway(t *testing.T) {
	d := shadeTestApp(t)
	d.at = shadeInChat
	d.run(time.Second)
	d.idle = 59
	d.run(time.Second)
	d.want(true, shadeChatID, "59 秒")
	d.idle = 60
	d.run(200 * time.Millisecond)
	d.want(false, shadeChatID, "离开座位")
	d.idle = 90
	d.run(3 * time.Second)
	d.want(false, shadeChatID, "一直没人")
	d.idle = 0
	d.run(1400 * time.Millisecond) // 没人时 1 秒才看一次
	d.want(true, shadeChatID, "回来动了鼠标")
}

// 有程序在看屏幕：停上去不揭，点别处不揭，「仍要揭开」只放开这个应用、只管这一次。截一张图不算。
func TestShadeShared(t *testing.T) {
	d := shadeTestApp(t)
	d.at = shadeInChat
	d.run(time.Second)
	d.watched = true
	d.run(200 * time.Millisecond)
	d.watched = false
	d.run(time.Second)
	d.want(true, shadeChatID, "只看了一眼")
	d.watched = true
	d.run(time.Second)
	d.want(false, shadeChatID, "正在共享")
	s := d.chat()
	if s.look.Title != "正在共享屏幕" || s.look.Button != "仍要揭开" || s.look.Sub == "" {
		t.Fatalf("牌子：%+v", s.look)
	}
	s.click(300, 260, false)
	d.run(2 * time.Second)
	d.want(false, shadeChatID, "停在上面、点别处")
	s.click(300, 260, true)
	d.want(true, shadeChatID, "点了仍要揭开")
	d.at = mygo.Point{X: 5, Y: 5}
	d.run(4 * time.Second)
	d.want(false, shadeChatID, "放开后仍按平常的规矩盖回")
	if s.look.Title != "私密窗口" || s.look.Button != "" {
		t.Fatalf("放开后的牌子：%+v", s.look)
	}
	d.watched = false
	d.run(2 * time.Second)
	d.watched = true
	d.run(time.Second)
	d.at = shadeInChat
	d.run(time.Second)
	d.want(false, shadeChatID, "下一次共享重新锁")
	d.watched = false
	d.run(2 * time.Second)
	d.want(true, shadeChatID, "共享结束")
}

// 头一次用时接着的屏幕都信任；之后接上没见过的先蒙上，点「信任这块屏」记住，拔掉也放开。
func TestShadeStrangeScreen(t *testing.T) {
	d := shadeTestApp(t)
	d.at = shadeInChat
	d.run(time.Second)
	d.want(true, shadeChatID, "接着的都见过")
	room := macos.Screen{ID: 3, UUID: "会议室"}
	d.screens = append(d.screens, room)
	d.run(2500 * time.Millisecond)
	d.want(false, shadeChatID, "接上没见过的")
	s := d.chat()
	if s.look.Title != "接上了新屏幕" || s.look.Sub != "会议室投影" || s.look.Button != "信任这块屏" {
		t.Fatalf("牌子：%+v", s.look)
	}
	d.screens = d.screens[:2]
	d.run(2500 * time.Millisecond)
	d.want(true, shadeChatID, "拔掉了")
	d.screens = append(d.screens, room)
	d.run(2500 * time.Millisecond)
	d.want(false, shadeChatID, "又接上")
	s.click(300, 260, true)
	d.want(true, shadeChatID, "信任了")
	d.run(3 * time.Second)
	d.want(true, shadeChatID, "信任之后")
	raw, err := os.ReadFile(shadeScreensPath())
	var kept []string
	if err != nil || json.Unmarshal(raw, &kept) != nil || !slices.Equal(kept, []string{"自带", "工位", "会议室"}) {
		t.Fatalf("信任的屏幕应记住：%s %v", raw, err)
	}
	d.shade = shades{} // 重启应用
	d.run(time.Second)
	if d.shade.strange.UUID != "" {
		t.Fatal("重启后仍应信任")
	}
}

// 擦到一半又该蒙上（开始共享）：重新盖好，先前排着的「擦完收起」不能把它收走。
func TestShadeCoverDuringWipe(t *testing.T) {
	d := shadeTestApp(t)
	d.run(100 * time.Millisecond)
	d.at = shadeInChat
	d.run(400 * time.Millisecond)
	if d.shade.wins[shadeChatID].doneAt.IsZero() {
		t.Fatal("应正在擦开")
	}
	d.idle = 60
	d.run(100 * time.Millisecond)
	d.want(false, shadeChatID, "擦到一半离开座位")
	d.run(2 * time.Second)
	d.want(false, shadeChatID, "过了原来擦完的时刻")
}

// 融合里：换到私密窗口时，它从露面的第一刻就盖着；换走后它的蒙层留在它自己上面，不盖新的那扇。
func TestShadeFusionSwitch(t *testing.T) {
	d := shadeTestApp(t)
	f := d.fuse2(shadeChatID, 7)
	d.want(true, 7, "不私密的当前窗口")
	d.fuseSwitch(f.slots[0])
	d.want(false, shadeChatID, "换过去的当下")
	if s := d.chat(); s.r != f.stage || d.h.wins[s.id].layer != 1 {
		t.Fatalf("蒙层应盖满舞台、排在外框正下方：%+v", s.r)
	}
	d.run(time.Second)
	d.want(false, shadeChatID, "鼠标在外面")
	if d.h.Raise(shadeChatID); d.bare(shadeChatID) {
		t.Fatal("应用自己把窗口叫到最前，也不该越过蒙层")
	}
	d.at = mygo.Point{X: int(f.stage.X) + 200, Y: int(f.stage.Y) + 200}
	d.run(400 * time.Millisecond)
	d.want(true, shadeChatID, "停在舞台上")

	d.at = mygo.Point{X: 5, Y: 5}
	d.run(3500 * time.Millisecond)
	d.want(false, shadeChatID, "移开")
	d.fuseSwitch(f.slots[1])
	d.want(true, 7, "换回不私密的")
	d.run(time.Second)
	d.want(true, 7, "换回以后")
	d.want(false, shadeChatID, "换到后面以后")
}

// 光标在外框自己的边、浮层上时不算停在窗口上。
func TestShadeFrameTakesMouse(t *testing.T) {
	d := shadeTestApp(t)
	f := d.fuse2(7, shadeChatID)
	d.at = mygo.Point{X: f.frame.X + 20, Y: f.frame.Y + f.frame.Height/2} // 左栏
	d.run(time.Second)
	d.want(false, shadeChatID, "光标在左栏上")
	in := mygo.Point{X: int(f.stage.X) + 200, Y: int(f.stage.Y) + 200}
	f.scenePop = &fuseScenePop{rect: mygo.Rectangle{X: in.X - f.frame.X - 50, Y: in.Y - f.frame.Y - 50, Width: 200, Height: 200}, half: 10}
	d.at = in
	if !f.takesMouse(in) {
		t.Fatal("浮层应接着鼠标")
	}
	f.scenePop = nil
	d.run(400 * time.Millisecond)
	d.want(true, shadeChatID, "光标在洞里")
}

// 整个融合挪走、改大小时蒙层当场跟着，不等下一拍；退出融合时跟着窗口回原位。
func TestShadeFollowsFusion(t *testing.T) {
	d := shadeTestApp(t)
	f := d.fuse2(7, shadeChatID)
	d.want(false, shadeChatID, "融合里")
	fr := f.frame
	fr.X, fr.Width = fr.X+40, fr.Width-60
	d.fuseMoveTo(fr)
	if s := d.chat(); s.r != f.stage {
		t.Fatalf("蒙层应跟着舞台：%+v ≠ %+v", s.r, f.stage)
	}
	d.run(time.Second)
	d.fuseExit("测试")
	d.want(false, shadeChatID, "刚退出")
	if s := d.chat(); s.r != shadeChatAt {
		t.Fatalf("蒙层应在原位等着：%+v", s.r)
	}
	d.h.order = slices.DeleteFunc(d.h.order, func(id uint32) bool { return id == shadeFrameID })
	d.run(time.Second)
	d.want(false, shadeChatID, "退出以后")
	d.want(true, 7, "不私密的")
}

// 别的应用的窗口压在私密窗口上面：蒙层退到它下面，不把人家也蒙了；走开后又回到高一层。
func TestShadeUnderOtherWindow(t *testing.T) {
	d := shadeTestApp(t)
	f := d.fuse2(7, shadeChatID)
	box := macos.Rect{X: f.stage.X + 200, Y: f.stage.Y + 200, W: 300, H: 200}
	d.h.add(macos.Win{ID: 60, PID: 77, App: "Finder", Bundle: "com.apple.finder", Frame: box})
	d.h.order = append([]uint32{60}, slices.DeleteFunc(d.h.order, func(id uint32) bool { return id == 60 })...)
	slices.SortStableFunc(d.h.order, func(a, b uint32) int { return int(d.h.wins[b].layer - d.h.wins[a].layer) })
	d.run(300 * time.Millisecond)
	d.want(true, 60, "压在上面的窗口")
	d.want(false, shadeChatID, "它底下的私密窗口")
	d.h.wins[60].hidden = true
	d.run(300 * time.Millisecond)
	if s := d.chat(); d.h.wins[s.id].layer != 1 {
		t.Fatal("走开后应回到外框正下方")
	}
}

// 揭开着的窗口弹出自己的面板（表情、图片）：不再蒙一次；单独出现的新窗口先蒙上。
func TestShadePopup(t *testing.T) {
	d := shadeTestApp(t)
	d.at = shadeInChat
	d.run(time.Second)
	d.h.add(macos.Win{ID: 61, PID: 44, App: "Chat", Bundle: bossChat, Frame: macos.Rect{X: 260, Y: 220, W: 300, H: 260}})
	d.h.add(macos.Win{ID: 62, PID: 44, App: "Chat", Bundle: bossChat, Frame: macos.Rect{X: 1200, Y: 100, W: 300, H: 260}})
	d.h.add(macos.Win{ID: 63, PID: 44, App: "Chat", Bundle: bossChat, Frame: macos.Rect{X: 1200, Y: 500, W: 100, H: 60}})
	d.h.order = []uint32{61, shadeChatID, 62, 63, 7}
	d.run(time.Second)
	d.want(true, 61, "自己弹出的面板")
	d.want(true, shadeChatID, "光标在它的面板上，底下这扇")
	d.want(false, 62, "别处新开的一扇")
	d.want(true, 63, "太小的不管")
	d.at = mygo.Point{X: 5, Y: 5}
	d.run(3500 * time.Millisecond)
	d.want(false, 61, "移开后")
	d.want(false, shadeChatID, "移开后")
}

// 换到别的桌面：蒙层留在原来的桌面上和窗口一起回来；窗口被隐藏时蒙层当场收起，再出现时先盖好。
func TestShadeSpaces(t *testing.T) {
	d := shadeTestApp(t)
	d.run(time.Second)
	s := d.chat()
	d.h.wins[shadeChatID].otherSpace, d.h.wins[s.id].otherSpace = true, true
	d.run(8 * time.Second)
	if d.h.wins[s.id] == nil {
		t.Fatal("在别的桌面时蒙层不该收起")
	}
	d.h.wins[shadeChatID].otherSpace, d.h.wins[s.id].otherSpace = false, false
	d.want(false, shadeChatID, "刚回到这个桌面")
	d.run(time.Second)
	if d.chat() != s || s.covers != 1 {
		t.Fatalf("应还是原来那扇、没有重盖，盖了 %d 次", s.covers)
	}
	d.h.wins[shadeChatID].hidden = true
	d.run(600 * time.Millisecond)
	if d.h.wins[s.id] != nil {
		t.Fatal("窗口藏起后蒙层应收起")
	}
	d.h.wins[shadeChatID].hidden = false
	d.run(600 * time.Millisecond)
	d.want(false, shadeChatID, "又出现")
	d.h.setHidden(44, true)
	d.h.wins[shadeChatID].hidden = true
	d.run(time.Minute)
	if len(d.shade.wins) != 0 || !s.gone {
		t.Fatal("很久不在屏上就忘掉、销毁蒙层")
	}
}

// 「全部蒙上」：融合里台上的窗口不管私不私密都蒙；再按一下，不私密的当场擦开，私密的照平常的规矩；退出融合就作废。
func TestShadeAll(t *testing.T) {
	d := shadeTestApp(t)
	f := d.fuse2(shadeChatID, 7)
	d.shadeAllKey()
	d.want(false, 7, "全部蒙上")
	s := d.shade.wins[7].view.(*fakeShade)
	if s.look.Title != "已全部蒙上" || s.look.Sub != "再按 ⌃⌥M 放开" || s.look.Button != "" {
		t.Fatalf("牌子：%+v", s.look)
	}
	d.at = mygo.Point{X: int(f.stage.X) + 200, Y: int(f.stage.Y) + 200}
	d.run(2 * time.Second)
	d.want(false, 7, "停上去不揭")
	d.fuseSwitch(f.slots[0])
	d.want(false, shadeChatID, "蒙着时换窗口")
	d.fuseSwitch(f.slots[1])
	d.run(500 * time.Millisecond)
	d.want(false, 7, "换回来")
	d.shadeAllKey()
	d.want(true, 7, "放开")
	d.run(300 * time.Millisecond)
	if !slices.Contains(d.h.order, s.id) {
		t.Fatal("放开时应擦完再收")
	}
	d.run(time.Second)
	if slices.Contains(d.h.order, s.id) {
		t.Fatal("擦完应收起")
	}
	d.shadeAllKey()
	s.click(500, 400, false)
	d.want(true, 7, "点一下放开")
	d.shadeAllKey()
	d.fuseExit("测试")
	d.want(true, 7, "退出融合")
	if d.shade.all {
		t.Fatal("退出融合后不再是全部蒙上")
	}
	d.shadeAllKey()
	if d.shade.all {
		t.Fatal("没开融合时按了不算")
	}
}

// 关掉总开关、清空名单：全部撤掉，之后什么都不问。
func TestShadeOff(t *testing.T) {
	d := shadeTestApp(t)
	d.run(time.Second)
	s := d.chat()
	d.patchSettings(func(st *store.Settings) { st.ShadeOff = true })
	d.run(time.Second)
	d.want(true, shadeChatID, "关掉后")
	if !s.gone || len(d.shade.wins) != 0 || d.shadeAsk() != nil {
		t.Fatal("关掉后应撤掉蒙层、不再问")
	}
	d.patchSettings(func(st *store.Settings) { st.ShadeOff = false })
	d.run(time.Second)
	d.want(false, shadeChatID, "又打开")
	d.patchSettings(func(st *store.Settings) { st.PrivateApps = nil })
	d.run(time.Second)
	d.want(true, shadeChatID, "名单清空")
}
