package main

import (
	"slices"
	"time"

	"github.com/egoist/mygo"
)

// 钉图一起收起 / 显示，关掉的 30 秒内能找回。用户收起的单独记着：截图、秒切工作台、现场封存只放回它们自己藏的。

// pinsChanged：钉图多了少了，菜单栏菜单跟着变。在 init 里赋值：菜单一路引用回钉图，写在声明里是初始化环。
var pinsChanged func(a *app)

func init() { pinsChanged = (*app).refreshTray }

// pinCounts：屏上几张、用户收起几张（截图时暂时藏的仍算在屏上）。
func (a *app) pinCounts() (shown, stowed int) {
	for _, p := range a.pins {
		if slices.Contains(a.pinsStowed, p) {
			stowed++
		} else {
			shown++
		}
	}
	return shown, stowed
}

func (a *app) pinStow() {
	a.pinsStowed = append(a.pinsStowed, a.hideAllPins()...)
	pinsChanged(a)
}

func (a *app) pinUnstow() {
	hidden := a.pinsStowed
	a.pinsStowed = nil
	a.restoreHiddenPins(hidden)
	pinsChanged(a)
}

type pinStowItem struct {
	label string
	run   func()
}

// pinStowItems：菜单栏菜单与 ⌘K 里的收起 / 显示；没有钉图时一条都没有。
func (a *app) pinStowItems() (out []pinStowItem) {
	shown, stowed := a.pinCounts()
	if shown > 0 {
		out = append(out, pinStowItem{trn("收起全部钉图（%d）", shown), a.pinStow})
	}
	if stowed > 0 {
		out = append(out, pinStowItem{trn("显示全部钉图（%d）", stowed), a.pinUnstow})
	}
	return out
}

// gonePin：关掉的钉图和它原来的位置。
type gonePin struct {
	p  *pinWin
	at mygo.Rectangle
}

// pinDismiss：用户关钉图——气泡可撤销，30 秒内按原来的位置、大小、透明度放回；过后放掉图，不占着内存。
func (a *app) pinDismiss(pins ...*pinWin) {
	var gone []*gonePin
	for _, p := range pins {
		if p.closing {
			continue
		}
		g := &gonePin{p: &pinWin{img: p.img, w: p.w, h: p.h, factor: p.factor, alpha: p.alpha, original: p.original, caption: p.caption, origCaption: p.origCaption}}
		if p.frame != nil {
			g.at = p.frame.Bounds()
		}
		gone = append(gone, g)
		a.closePin(p)
	}
	if len(gone) == 0 {
		return
	}
	a.pinsGone = gone
	msg := trAs("钉图已关闭", "Pin closed")
	if len(gone) > 1 {
		msg = trn("已关闭 %d 张钉图", len(gone))
	}
	a.pinsGoneGen++
	gen := a.pinsGoneGen // 撤销闭包只经 a.pinsGone 取图
	a.showHUDUndo("ok", msg, func() {
		if a.pinsGoneGen != gen {
			return
		}
		back := a.pinsGone
		a.pinsGone = nil
		for _, g := range back {
			a.pinAdd(g.p, g.at)
		}
	})
	time.AfterFunc(30*time.Second, func() {
		a.onMain(func() {
			if a.pinsGoneGen == gen {
				a.pinsGone = nil
			}
		})
	})
}
