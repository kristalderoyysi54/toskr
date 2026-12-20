package main

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// 退出融合时外框和侧脊一起淡出（用户 2026-12-15：融合里的切换都要有动效）。
// 融合的状态当场清掉（a.fuse = nil、窗口放回原位、撤销气泡照旧），只有外框窗口和面板晚一点收：
// 这 fuseByeFor 里两扇窗照退出前的样子画（轨道上的窗口、侧脊的按钮），淡到透明后关外框、面板回进融合前的位置。
var (
	fuseByeOut = tw(180, easeStandard)
	fuseByeFor = 200 * time.Millisecond
	// 侧脊跟外框一起淡出（fuseFormOut 90ms），淡完再藏窗口
	fuseSpineHideAfter = 110 * time.Millisecond
)

// fuseByeArm：退出前记下轨道上的窗口，外框淡出时照着画。无头测试、减弱动态效果、外框没显示时不淡，照旧当场关。
func (a *app) fuseByeArm(f *fusion) {
	if a.panel == nil || f.win == nil || reduceMotionPref || a.fuseBossBusy() || f.shot || f.adrift || !f.win.IsVisible() {
		return
	}
	f.bye = append([]*fuseSlot(nil), f.slots...)
}

// fuseByeStart：fuseClose 里，外框要淡出时接管关窗和面板复位；返回 false = 照旧当场关。
func (a *app) fuseByeStart(f *fusion) bool {
	if f.bye == nil || f.win == nil {
		return false
	}
	a.fuseByeNow() // 上一份还没淡完：先收掉
	a.fuseBye = f
	f.win.SetIgnoreMouseEvents(true) // 淡出的外框不接鼠标
	if a.panel != nil {
		a.panel.SetIgnoreMouseEvents(true)
		a.panel.Invalidate()
	}
	f.win.Invalidate()
	time.AfterFunc(fuseByeFor, func() {
		mygo.RunOnMain(func() {
			if a.fuseBye == f {
				a.fuseByeNow()
			}
		})
	})
	return true
}

// fuseByeNow：淡完了（或要开新的融合）：关外框，面板回原位。
func (a *app) fuseByeNow() {
	f := a.fuseBye
	if f == nil {
		return
	}
	a.fuseBye, f.bye = nil, nil
	if f.win != nil {
		f.win.Close()
	}
	if a.panel != nil {
		a.panel.SetIgnoreMouseEvents(false)
	}
	a.fuseReleasePanel(f)
}

// fuseByeDraw：退出后淡出期间按 f 画一帧（fuseFrameOf / panelView 用）。a.fuse 已经清空，画的时候临时指回去、
// 轨道照退出前的窗口画，画完复原。新开了融合时不画（fuseTakePanel 会先收掉这一份）。
func (a *app) fuseByeDraw(f *fusion, draw func()) {
	if f == nil || f.bye == nil || a.fuse != nil {
		return
	}
	a.fuse, f.slots = f, f.bye
	defer func() { a.fuse, f.slots = nil, nil }()
	draw()
}

// fuseFrameOf：外框窗口按它自己那份融合画。
func (a *app) fuseFrameOf(c *ui.Context, f *fusion) {
	if a.fuse == f {
		a.fuseFrameView(c)
		return
	}
	a.fuseByeDraw(f, func() { a.fuseFrameView(c) })
}

// fuseFadeSpine：侧脊跟外框一起淡出（fuseSpineView 按 hidesSpine 画），淡完再藏窗口；中途回来就不藏。
func (a *app) fuseFadeSpine(f *fusion) {
	if !a.panel.IsVisible() {
		return
	}
	if reduceMotionPref {
		a.panel.Hide()
		return
	}
	a.panel.Invalidate()
	n := f.spineOut
	time.AfterFunc(fuseSpineHideAfter, func() {
		mygo.RunOnMain(func() {
			if a.fuse == f && f.spineOut == n && f.hidesSpine() && !f.shot {
				a.panel.Hide()
			}
		})
	})
}
