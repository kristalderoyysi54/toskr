package main

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 手动选发送目标：目标条没识别到时点「选择应用」，或在快速切换浮层里点标题，列出运行中的应用，选中就改成本次目标。
// 手动选的写明「手动」，期间切换前台应用不改它；面板下次唤出时恢复自动识别。

func (a *app) targetManual() bool { return a.manualFor != "" && a.manualFor == a.targetKey() }

// openTargetPick：列一次运行中的应用，最近发过的 3 个排在前。
func (a *app) openTargetPick() {
	apps := slices.Clone(runningTargets())
	a.pickRecent = 0
	for _, d := range a.store.Deliveries() {
		if a.pickRecent == 3 {
			break
		}
		if i := slices.IndexFunc(apps[a.pickRecent:], func(x macos.AppInfo) bool { return x.BundleID == d.TargetBundle }); i >= 0 && d.TargetBundle != "" {
			x := apps[a.pickRecent+i]
			apps = slices.Insert(slices.Delete(apps, a.pickRecent+i, a.pickRecent+i+1), a.pickRecent, x)
			a.pickRecent++
		}
	}
	a.pickApps, a.pickIdx = apps, -1
}

func (a *app) pickTarget(app macos.AppInfo) {
	a.pickOpen, a.quickPick = false, false
	if !a.adoptTarget(app) {
		a.showHUD("warn", tr("该应用暂不可作为发送目标"))
		return
	}
	a.manualFor = a.targetKey()
	diag.Push("手动选发送目标 → %s pid=%d", app.BundleID, app.PID)
}

// targetPickList：应用列表（图标 + 名称，最近发过的在前）；↑↓ 选、⏎ 用。
func (a *app) targetPickList(c *ui.Context, k tokens) {
	apps := a.pickApps
	if len(apps) == 0 {
		text(c, tr("暂无其他可用应用"), 11, 16, 400, k.muted).Padding(6, 8)
		return
	}
	if c.Shortcut(0, ui.KeyDown) {
		a.pickIdx = (a.pickIdx + 1) % len(apps)
	}
	if c.Shortcut(0, ui.KeyUp) {
		a.pickIdx = (max(a.pickIdx, 0) - 1 + len(apps)) % len(apps)
	}
	if c.Shortcut(0, ui.KeyEnter) && a.pickIdx >= 0 {
		a.pickTarget(apps[a.pickIdx])
		return
	}
	ui.Scroll(c).MaxHeight(280).Scrollbars(false).Children(func() {
		ui.Column(c).Gap(1).Children(func() {
			for i, app := range apps {
				if i == a.pickRecent && i > 0 {
					ui.Box(c).Height(1).Margin(4, 8).Background(k.inputBorder.Alpha(0.6))
				}
				row := ui.Row(c).Height(28).Padding(0, 8).Gap(8).Radius(rr(6)).AlignItems(ui.Center).Key("pick-" + itoa(int(app.PID))).Role(ui.RoleButton).Label(app.Name)
				if row.Hovered() || i == a.pickIdx {
					row.Background(k.hoverBg)
				}
				row.Children(func() {
					a.targetIcon(c, k, macos.FrontApp{BundleID: app.BundleID})
					text(c, app.Name, 12, 17, 400, k.fg).SingleLine().Grow(1).Basis(0)
					if app.PID == a.target.PID {
						licon(c, "check", 12, k.muted)
					}
				})
				if row.Clicked() {
					a.pickTarget(app)
				}
			}
		})
	})
}

// targetPicker：目标条没识别到目标时点开的列表。
func (a *app) targetPicker(c *ui.Context, k tokens) {
	ui.Column(c).Width(240).Gap(6).Key("target-pick").Label(trAs("选择应用", "Choose an app")).Children(func() {
		ui.Row(c).Padding(0, 0, 0, 8).AlignItems(ui.Center).Children(func() {
			text(c, trAs("发送到哪个应用", "Send to which app"), 12, 17, 600, k.fg).Grow(1)
			if a.iconButton(c, k, "refresh-cw", 22, 12, tr("重新识别发送目标")) {
				a.pickOpen = false
				a.refreshTarget()
			}
		})
		a.targetPickList(c, k)
	})
}

// lensState：目标条应用名后面的状态。换了应用、临时方案还没确认时先说这个（这时发不出去）。
func (a *app) lensState(k tokens) (string, ui.Color) {
	if _, stale := a.resolution(); stale && a.target.PID != 0 {
		return trAs("方案待确认", "Confirm profile"), k.amberText
	}
	return a.pasteFocusLabel(k)
}

// manualTag：手动选的目标，名字后面写明。
func (a *app) manualTag(c *ui.Context, k tokens) {
	if a.targetManual() {
		tipOf(c, text(c, trAs("手动", "Manual"), 10, 14, 400, k.muted).SingleLine().Shrink(0), trAs("手动选的目标，下次唤出面板恢复自动识别", "Chosen by hand. Automatic again the next time the panel opens"))
	}
}

// privacyState：「隐私检查」这一行实际会做什么；off = 总开关关着，part = 只关了部分类别。
func (a *app) privacyState() (s string, off bool) {
	st := a.store.Settings()
	if st.FirewallOff {
		return trAs("已关闭", "Off"), true
	}
	on, all := 0, len(core.WarnCategories)
	for _, cat := range core.WarnCategories {
		if !slices.Contains(st.FirewallDisabledWarn, cat) {
			on++
		}
	}
	if on < all {
		return fmt.Sprintf(trAs("发送时执行 · %d/%d 类", "Runs on send · %d/%d types"), on, all), false
	}
	return tr("发送时执行"), false
}
