package main

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 融合入口挪到目标行、只剩图标后，升级上来的用户第一次看到面板时，在目标行下面出一张新功能卡。
// 点「知道了」、点卡上的主按钮或直接点融合按钮都记为看过，以后不再出。
// 新装用户从首启导览开始，看完导览时一并记为看过（leaveTour），不会在导览之后又冒出这张卡。

// fuseEntryOpen：融合按钮的主操作。有默认组合就打开它，没有就恢复上次组合，都没有就打开多选窗口。
// 没在融合时（新进融合）接入后先开窗口总览；已在融合中仍是加窗口，不开总览。
func (a *app) fuseEntryOpen() {
	if a.fuse == nil {
		a.fuseStartBatchFrom(a.fuseOpenSet(), true) // 默认组合优先，其次上次融合，都没有就选窗
		return
	}
	a.fuseStartBatchFrom(nil, true)
}

// fuseEntryOverviewMax：接入后等外框淡进来、窗口摆好的上限。超时就不再自动开，免得过一阵突然盖住正在用的窗口。
const fuseEntryOverviewMax = 3 * time.Second

// fuseEntryOverviewTick：fuseTick 每拍调。外框淡进来、没藏着（前台是融合里的窗口）、没有选窗或别的操作挡着时开一次窗口总览。
func (a *app) fuseEntryOverviewTick(f *fusion) {
	if f.enterOverview.IsZero() {
		return
	}
	if fuseNow().Sub(f.enterOverview) > fuseEntryOverviewMax {
		f.enterOverview = time.Time{}
		diag.Push("融合: 进入后没开窗口总览：%v 内一直有操作挡着", fuseEntryOverviewMax)
		return
	}
	if f.age < fuseFreshTicks || f.parked || a.batch != nil || f.overview != nil || a.fuseOverviewBlocked(f) {
		return
	}
	f.enterOverview = time.Time{}
	diag.Push("融合: 点融合按钮进入，先开窗口总览")
	a.fuseToggleOverview(f)
}

func (a *app) fuseEntryTipOn() bool {
	st := a.store.Settings()
	return !st.FuseEntryTipSeen && st.WelcomeTourSeen && !a.tourOpen && a.fuse == nil && !a.coachVisible()
}

func (a *app) fuseEntryTipDone(how string) {
	if a.store.Settings().FuseEntryTipSeen {
		return
	}
	a.patchSettings(func(s *store.Settings) { s.FuseEntryTipSeen = true })
	diag.Push("融合: 入口新功能卡已看（%s）", how)
}

// fuseEntryTip：画在目标行下面。compact 用于横栏（高度有限，只放一行）。
func (a *app) fuseEntryTip(c *ui.Context, k tokens, compact bool) {
	if !a.fuseEntryTipOn() {
		return
	}
	action := trAs("选择窗口", "Choose windows")
	if set := a.fuseOpenSet(); set == a.defaultSet && set != nil {
		action = trAs("打开默认组合", "Open default set")
	} else if set != nil {
		action = trAs("恢复上次融合", "Restore Fusion")
	}
	title := trAs("新功能：融合", "New: Fusion")
	line := trAs("把几个窗口收进一个框", "Gather windows into one frame")
	dismiss := func() {
		if linkButton(c, k, "fuse-tip-dismiss", trAs("知道了", "Got it")) {
			a.fuseEntryTipDone("知道了")
		}
	}
	if compact {
		box := ui.Row(c).Margin(4, 0, 0, 0).Padding(6, 8).Gap(8).Radius(rr(10)).Background(k.card).Border(1, k.inputBorder).
			AlignItems(ui.Center).Key("fuse-entry-tip")
		box.Children(func() {
			licon(c, "blend", 14, stok(c).primary)
			text(c, title, 12, 17, 600, k.fg).SingleLine()
			text(c, line, 11, 16, 400, k.muted).SingleLine().Grow(1).Basis(0)
			if primaryButton(c, k, "fuse-tip-open", action) {
				a.fuseEntryTipDone(action)
				a.fuseEntryOpen()
			}
			dismiss()
		})
		return
	}
	// 标题行 + 一句话 + 主按钮（用户 2026-12-16：不要卡里套三格步骤、不要入口位置的说明）
	coachBox(c, k, "fuse-entry-tip").Margin(6, 0, 2, 0).Children(func() {
		coachHead(c, k, "blend", title, nil, dismiss)
		text(c, line, 12, 17, 400, k.fg).Wrap()
		if fuseConfirm(c, k, action) {
			a.fuseEntryTipDone(action)
			a.fuseEntryOpen()
		}
	})
}
