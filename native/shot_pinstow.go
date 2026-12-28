package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/diag"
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

// pinThruAlpha：点穿时最多这么浓（%）。
const pinThruAlpha = 45

// look：把透明度、接不接鼠标设到窗口上。
func (p *pinWin) look() {
	alpha := p.alpha
	if p.thru {
		alpha = min(alpha, pinThruAlpha)
	}
	p.frame.SetOpacity(float64(alpha) / 100)
	p.frame.SetIgnoreMouseEvents(p.thru)
}

// pinThru：点穿这张钉图。它从此收不到右键，取消只能走气泡、菜单栏菜单和 ⌘K。
func (a *app) pinThru(p *pinWin) {
	p.thru = true
	p.look()
	pinsChanged(a)
	diag.Push("钉图: 点穿，共 %d 张", a.pinsThru())
	a.showHUD("info", trAs("已点穿，点击落到下面的应用", "Clicks pass through now"))
	a.hudSub = trAs("菜单栏和 ⌘K 里也能取消", "Also in the menu bar and ⌘K")
	a.hudOfferAction(trAs("取消点穿", "Stop Click-Through"), "mouse-pointer-2", a.pinSolid)
}

// pinSolid：点穿的钉图全部恢复成能拖、能右键的，透明度回到原来的。
func (a *app) pinSolid() {
	for _, p := range a.pins {
		if p.thru {
			p.thru = false
			p.look()
		}
	}
	pinsChanged(a)
}

func (a *app) pinsThru() (n int) {
	for _, p := range a.pins {
		if p.thru {
			n++
		}
	}
	return n
}

// pinStowItems：菜单栏菜单与 ⌘K 里的收起 / 显示、取消点穿；没有钉图时一条都没有。
func (a *app) pinStowItems() (out []pinStowItem) {
	shown, stowed := a.pinCounts()
	if shown > 0 {
		out = append(out, pinStowItem{trn("收起全部钉图（%d）", shown), a.pinStow})
	}
	if stowed > 0 {
		out = append(out, pinStowItem{trn("显示全部钉图（%d）", stowed), a.pinUnstow})
	}
	if n := a.pinsThru(); n > 0 {
		out = append(out, pinStowItem{fmt.Sprintf(trAs("取消点穿（%d）", "Stop Click-Through (%d)"), n), a.pinSolid})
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
		g := &gonePin{p: &pinWin{img: p.img, w: p.w, h: p.h, factor: p.factor, alpha: p.alpha, thru: p.thru, original: p.original, caption: p.caption, origCaption: p.origCaption}}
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
