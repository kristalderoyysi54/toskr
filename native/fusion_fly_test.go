package main

import (
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// flyTestApp：融合里一扇应用窗口 + 停进来的一条笔记（和它并排）；外框当作有窗口（替身、飞行都画），取图给一张浅蓝的图。
func flyTestApp(t *testing.T) (*app, *fakeOwnWin, *detailPane, *fuseSlot) {
	a, _, h, _ := fuseTestApp(t, "周会纪要：下周一前交方案，评审放到周三")
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	n := a.store.Notes()[0]
	p := &detailPane{st: &detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, text: n.Text}}
	a.panes = []*detailPane{p}
	w := ownTestWin(a, h, 60)
	if !a.fuseDockOwn(w, 60, "周会纪要", p, ownTestOrigin, nil) {
		t.Fatal("应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	oLive, oGrab := fusePhotoLive, fusePhotoGrab
	t.Cleanup(func() { fusePhotoLive, fusePhotoGrab = oLive, oGrab })
	fusePhotoLive = func(*fusion) bool { return true }
	fusePhotoGrab = func(_ uint32, _ int32, w, h float64) *image.NRGBA {
		img := image.NewNRGBA(image.Rect(0, 0, int(w), int(h)))
		draw.Draw(img, img.Bounds(), &image.Uniform{color.NRGBA{220, 232, 255, 255}}, image.Point{}, draw.Src)
		return img
	}
	return a, w, p, a.fuseOwnSlot(p)
}

// 单独一扇笔记也能按把手拖（用户 2026-12-16：自己全屏的时候拖不动）：替身缩小跟着光标，原位松手落回去；
// 拖出外框提示「松开变回独立窗口」，松手回成独立窗口、摆在松手的地方，气泡里能撤销。
func TestFuseGripSolo(t *testing.T) {
	a, w, p, note := flyTestApp(t)
	f := a.fuse
	a.fuseEndSplit()
	fuseTicks(a, fuseSettleTicks)
	a.fuseSwitch(note)
	fuseTicks(a, fuseSettleTicks)
	if f.cur != note || f.split.has(note) {
		t.Fatal("笔记应单独一扇在舞台上")
	}
	down, at := true, mygo.Point{X: int(f.stage.X) + 40, Y: int(f.stage.Y) + 12}
	fuseMouseDown = func() bool { return down }
	fuseCursor = func() mygo.Point { return at }
	frameT := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	frame := func() {
		frameT.Advance(200 * time.Millisecond)
		frameT.Frame()
	}
	shows := func(s string) bool { return slices.Contains(frameT.Texts(), s) }

	// 按住、挪一点、原位松手：替身落回舞台
	a.fuseGripStart(p)
	if f.lift == nil || !f.lift.live || f.lift.shots[note] == nil {
		t.Fatal("单独一扇按住把手应有拖动状态和替身的图", f.lift)
	}
	at = mygo.Point{X: at.X + 160, Y: at.Y + 120}
	a.fuseTick()
	frame()
	if !shows("松开放回原位") {
		t.Fatal("单独一扇拖着时应画替身和「松开放回原位」", frameT.Texts())
	}
	tourShot(t, frameT, "fuse-grip-solo")
	down = false
	a.fuseTick()
	if f.lift != nil || f.grip != nil || !slices.Contains(f.slots, note) || f.fly == nil || !f.fly.back {
		t.Fatal("原位松手：拖动状态清掉，笔记留在舞台上，替身落回去", f.lift, f.fly)
	}
	frame()
	frame()
	frame()
	if f.fly != nil {
		t.Fatal("落回去之后替身应撤掉")
	}

	// 拖出外框：提示回成独立窗口；松手回成独立窗口
	down, at = true, mygo.Point{X: int(f.stage.X) + 40, Y: int(f.stage.Y) + 12}
	a.fuseGripStart(p)
	at = mygo.Point{X: f.frame.X - 80, Y: f.frame.Y + 200}
	a.fuseTick()
	frame()
	if !f.lift.out || a.hudText != "松开变回独立窗口" || !shows("松开变回独立窗口") {
		t.Fatal("拖出外框应提示松开变回独立窗口", f.lift.out, a.hudText, frameT.Texts())
	}
	tourShot(t, frameT, "fuse-grip-solo-out")
	down = false
	a.fuseTick()
	if slices.Contains(f.slots, note) || f.lift != nil || w.undock == nil {
		t.Fatal("松手应离开融合、回成独立窗口", f.slots, w.undock)
	}
	u, work := *w.undock, fuseTestWork
	if u.Width != int(ownTestOrigin.W) || u.Height != int(ownTestOrigin.H) || u.X < work.X || u.Y < work.Y || u.X+u.Width > work.X+work.Width {
		t.Fatal("回成独立窗口：大小同停进来之前，摆在松手处、夹在屏内", u)
	}
	if !strings.HasPrefix(a.hudText, "已从融合移除") || a.hudUndo == nil {
		t.Fatal("回成独立窗口应能撤销", a.hudText)
	}
}

// 融合里只剩这一条笔记时拖出外框不算（拖出去融合就空了）。
func TestFuseGripSoloLast(t *testing.T) {
	a, _, p, note := flyTestApp(t)
	f := a.fuse
	for _, s := range slices.Clone(f.slots) { // 应用的几扇都离开：只剩笔记
		if s.own == nil {
			a.fuseDetach(s, "用户分离", true)
			fuseTicks(a, fuseSettleTicks)
		}
	}
	if len(f.slots) != 1 || f.cur != note {
		t.Fatal("应只剩笔记", len(f.slots))
	}
	down, at := true, mygo.Point{X: int(f.stage.X) + 40, Y: int(f.stage.Y) + 12}
	fuseMouseDown = func() bool { return down }
	fuseCursor = func() mygo.Point { return at }
	a.fuseGripStart(p)
	at = mygo.Point{X: f.frame.X - 80, Y: f.frame.Y + 200}
	a.fuseTick()
	if f.lift.out || f.stashHot {
		t.Fatal("只剩一条笔记时拖出外框不算")
	}
	down = false
	a.fuseTick()
	if a.fuse != f || !slices.Contains(f.slots, note) {
		t.Fatal("松手照旧留在融合里")
	}
}

// 收回 / 放回的动画（用户 2026-12-16）：拖到侧脊松手，替身接着缩小飞进侧脊那一格；点暂存的那格放回，小图从侧脊长到舞台上它那一栏，
// 真窗口摆好后淡掉、再取一张新图；点「收纳到右侧」不等取图，拿这张图立即飞（没有图飞色块）。
func TestFuseFlyStashUnstash(t *testing.T) {
	a, _, p, note := flyTestApp(t)
	f := a.fuse
	fr := f.split.frames[f.split.index(note)]
	down, at := true, mygo.Point{X: int(fr.X) + 40, Y: int(fr.Y) + 12}
	fuseMouseDown = func() bool { return down }
	fuseCursor = func() mygo.Point { return at }
	a.fuseGripStart(p)
	spine := fusePanelRect(f.frame, fuseSpineW, false)
	at = mygo.Point{X: spine.X + spine.Width/2, Y: spine.Y + 260}
	a.fuseTick()
	frameT := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	frameT.Advance(time.Second)
	frameT.Frame()
	if !f.stashHot || !slices.Contains(frameT.Texts(), "松开暂存到右栏") {
		t.Fatal("拖到侧脊上应提示暂存", f.stashHot, frameT.Texts())
	}
	down = false
	a.fuseTick()
	fl := f.fly
	if !slices.Contains(f.stash, note) || fl == nil || fl.in || fl.bmp == nil || note.own.thumb == nil {
		t.Fatal("拖到侧脊松手：收回侧脊、接着飞进去，留下小图", f.stash, fl)
	}
	spineT := ui.NewTester(a.panelView, fuseSpineW, f.frame.Height)
	spineT.Advance(time.Second)
	spineT.Frame()
	if note.own.tabY <= 0 {
		t.Fatal("侧脊画格子时应记下那一格的位置")
	}
	flyT := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	flyT.Frame()
	flyT.Advance(fuseFlyOut / 2)
	flyT.Frame()
	flyShot(t, flyT, "fuse-fly-out")
	flyT.Advance(fuseFlyOut)
	flyT.Frame()
	if f.fly != nil {
		t.Fatal("飞进侧脊后应撤掉")
	}

	// 放回：小图从侧脊那一格长出来，摆好后淡掉；摆好后取一张新图，下次收回用
	thumb := note.own.thumb
	a.fuseUnstash(note)
	fl = f.fly
	if fl == nil || !fl.in || fl.bmp != thumb || fl.tabY <= 0 {
		t.Fatal("放回应从侧脊那一格飞出收回时留的小图", fl)
	}
	if back := a.fuseOwnSlot(p); back == nil || back.own.thumb == thumb || back.own.thumb == nil {
		t.Fatal("摆好后应取一张新图")
	}
	fuseTicks(a, fuseSettleTicks)
	if !fl.placed {
		t.Fatal("真窗口摆好后应标记，好淡掉")
	}
	flyT = ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	flyT.Frame()
	flyT.Advance(fuseFlyIn / 2)
	flyT.Frame()
	flyShot(t, flyT, "fuse-fly-in")
	flyT.Advance(fuseFlyIn + fuseFlyFade)
	flyT.Frame()
	flyT.Advance(fuseFlyFade)
	flyT.Frame()
	if f.fly != nil {
		t.Fatal("放回摆好、淡掉后应撤掉")
	}

	// 点「收纳到右侧」：不等取图，拿放回后取的图立即飞
	back := a.fuseOwnSlot(p)
	shot := back.own.thumb
	grabbed := false
	oldGrab := fusePhotoGrab
	fusePhotoGrab = func(id uint32, pid int32, w, h float64) *image.NRGBA { grabbed = true; return oldGrab(id, pid, w, h) }
	a.fuseStash(back)
	fusePhotoGrab = oldGrab
	if !slices.Contains(f.stash, back) || f.fly == nil || shot == nil || f.fly.bmp != shot || grabbed {
		t.Fatal("点按收回应立即飞上次取的图，不再取图", f.stash, f.fly, grabbed)
	}
	// 侧脊上那一格等图飞到了再露出来：飞着时那一格和侧脊底色一样，到了才画出图标和标题
	spineT = ui.NewTester(a.panelView, fuseSpineW, f.frame.Height)
	spineT.Frame()
	spineT.Advance(time.Second)
	spineT.Frame()
	cell, ok := spineT.Find(back.Title)
	if !ok {
		t.Fatal("侧脊上应有这一格", spineT.Texts())
	}
	inked := func() int {
		img, n := spineT.Image(), 0
		bg := img.RGBAAt(int(cell.X)-2, int(cell.Y))
		for y := int(cell.Y) - 18; y < int(cell.Y+cell.H); y++ {
			for x := 4; x < fuseSpineW-4; x++ {
				if p := img.RGBAAt(x, y); absInt(int(p.R)-int(bg.R))+absInt(int(p.G)-int(bg.G))+absInt(int(p.B)-int(bg.B)) > 40 {
					n++
				}
			}
		}
		return n
	}
	if n := inked(); n > 0 {
		t.Fatal("图还在飞：侧脊那一格应先不露", n)
	}
	f.fly = nil
	spineT.Frame()
	spineT.Advance(time.Second)
	spineT.Frame()
	if inked() == 0 {
		t.Fatal("图飞到了：那一格应弹出来")
	}
}

// flyShot：飞到一半时的浅色 / 深色截图（不往前走时间，tourShot 会走 1 秒、飞完了）。
func flyShot(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("TOSKR_SHOT_DIR")
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		tt.Frame()
		if dir != "" {
			save(t, filepath.Join(dir, name+"-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
		}
	}
	tt.SetDark(false)
	tt.Frame()
}

// 并排里的笔记 ⠿ 拖出外框（停进融合的笔记默认和当前窗口并排，最常见）：同样回成独立窗口，应用那扇留在舞台上、并排结束。
func TestFuseGripSplitPopOut(t *testing.T) {
	a, w, p, note := flyTestApp(t)
	f := a.fuse
	app := f.split.slots[1-f.split.index(note)]
	fr := f.split.frames[f.split.index(note)]
	down, at := true, mygo.Point{X: int(fr.X) + 40, Y: int(fr.Y) + 12}
	fuseMouseDown = func() bool { return down }
	fuseCursor = func() mygo.Point { return at }
	a.fuseGripStart(p)
	if f.lift != nil || f.split.dragged != note {
		t.Fatal("并排里按 ⠿ 走并排的拖动")
	}
	at = mygo.Point{X: f.frame.X + f.frame.Width + 60, Y: f.frame.Y + 300}
	a.fuseTick()
	frameT := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	frameT.Advance(time.Second)
	frameT.Frame()
	if !f.split.out || a.hudText != "松开变回独立窗口" || !slices.Contains(frameT.Texts(), "松开变回独立窗口") {
		t.Fatal("并排里拖出外框也应提示变回独立窗口", f.split.out, a.hudText, frameT.Texts())
	}
	tourShot(t, frameT, "fuse-grip-split-out")
	down = false
	a.fuseTick()
	fuseTicks(a, fuseSettleTicks)
	if slices.Contains(f.slots, note) || w.undock == nil || f.cur != app || f.split != nil {
		t.Fatal("松手：笔记离开融合，应用那扇留在舞台上、并排结束", f.slots, f.split)
	}
	if u := *w.undock; u.Width != int(ownTestOrigin.W) || u.Height != int(ownTestOrigin.H) || u.X+u.Width > fuseTestWork.X+fuseTestWork.Width {
		t.Fatal("摆在松手处、大小同停进来之前、夹在屏内", u)
	}
	if !strings.HasPrefix(a.hudText, "已从融合移除") || a.hudUndo == nil {
		t.Fatal("应能撤销", a.hudText)
	}
}

// 没取到图（直接收进暂存、取图还没回来就松手）时飞的是一张卡片 + 文件图标。
func TestFuseFlyNoShot(t *testing.T) {
	a, _, _, note := flyTestApp(t)
	f := a.fuse
	for _, dark := range []bool{false, true} {
		tt := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
		tt.SetDark(dark)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		note.own.tabY = 300
		f.fly = &fuseFly{slot: note, stage: f.stageView(f.split.frames[f.split.index(note)])}
		tt.Frame()
		tt.Advance(fuseFlyOut / 2)
		tt.Frame()
		if f.fly == nil {
			t.Fatal("飞到一半不该撤掉")
		}
		if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
			save(t, filepath.Join(dir, "fuse-fly-card-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
		}
		f.fly = nil
	}
}

// 侧脊上笔记格右键「移出融合，变回独立窗口」（用户 2026-12-16 选 1：外框铺满屏时拖不出外框）：在舞台上的走用户分离、能撤销；
// 暂存着的直接回到停进来之前的位置、露出来。融合里只剩它时不出这一项。
func TestFuseSpinePopOut(t *testing.T) {
	a, w, p, note := flyTestApp(t)
	f := a.fuse
	spineT := ui.NewTester(a.panelView, fuseSpineW, f.frame.Height)
	spineT.Frame()
	if err := spineT.RightClick("周会纪要 · 在外框里"); err != nil {
		t.Fatal(err)
	}
	if err := spineT.ChooseMenuItem("移出融合"); err != nil {
		t.Fatal(err)
	}
	spineT.Frame()
	fuseTicks(a, fuseSettleTicks)
	if slices.Contains(f.slots, note) || w.undock == nil || *w.undock != (mygo.Rectangle{X: 300, Y: 200, Width: 560, Height: 600}) {
		t.Fatal("在舞台上的：离开融合、回到停进来之前的位置", f.slots, w.undock)
	}
	if !strings.HasPrefix(a.hudText, "已从融合移除") || a.hudUndo == nil {
		t.Fatal("应能撤销", a.hudText)
	}

	// 暂存着的
	a.hudUndo()
	fuseTicks(a, fuseSettleTicks)
	back := a.fuseOwnSlot(p)
	if back == nil || !slices.Contains(f.slots, back) {
		t.Fatal("撤销应停回来")
	}
	a.fuseStash(back)
	w.undock = nil
	spineT.Frame()
	if err := spineT.RightClick("周会纪要 · 已暂存"); err != nil {
		t.Fatal(err)
	}
	if err := spineT.ChooseMenuItem("移出融合"); err != nil {
		t.Fatal(err)
	}
	spineT.Frame()
	if slices.Contains(f.stash, back) || a.fuseOwnSlot(p) != nil || w.undock == nil || a.hudText != "已移出融合：周会纪要" {
		t.Fatal("暂存着的：离开暂存、回成独立窗口", f.stash, w.undock, a.hudText)
	}
}

// 拖着笔记出了外框：落点轮廓在松手会落的地方（同 fuseOwnPopOut 的落点），回到外框里就撤。
func TestFusePopGuide(t *testing.T) {
	a, w, p, note := flyTestApp(t)
	f := a.fuse
	fr := f.split.frames[f.split.index(note)]
	down, at := true, mygo.Point{X: int(fr.X) + 40, Y: int(fr.Y) + 12}
	fuseMouseDown = func() bool { return down }
	fuseCursor = func() mygo.Point { return at }
	a.fuseGripStart(p)
	at = mygo.Point{X: f.frame.X - 120, Y: f.frame.Y + 300}
	a.fuseTick()
	pop := f.split.pop
	if pop.Width != 560 || pop.Height != 600 {
		t.Fatal("出了外框应算出落点（大小同停进来之前）", pop)
	}
	at = mygo.Point{X: int(fr.X) + 60, Y: int(fr.Y) + 40}
	a.fuseTick()
	if f.split.pop != (mygo.Rectangle{}) {
		t.Fatal("回到外框里落点应撤掉")
	}
	at = mygo.Point{X: f.frame.X - 120, Y: f.frame.Y + 300}
	a.fuseTick()
	pop = f.split.pop
	down = false
	a.fuseTick()
	if w.undock == nil || *w.undock != pop {
		t.Fatal("松手落在轮廓画的地方", w.undock, pop)
	}
	gt := ui.NewTester(func(c *ui.Context) { fusePopView(c, note) }, 420, 450)
	gt.Frame()
	if _, ok := gt.Find("松开在这里打开"); !ok {
		t.Fatal("轮廓里应说松开在这里打开", gt.Texts())
	}
	tourShot(t, gt, "fuse-pop-guide")
}
