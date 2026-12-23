package main

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

type pasteFocusCheck struct {
	target draftTarget
	state  macos.PasteFocus
	at     time.Time
	busy   bool
}

func (a *app) pasteFocusTarget() draftTarget {
	return draftTarget{a.target.PID, a.targetStarted, a.target.Name, a.deliveryWindow(), nil}
}

// 仅在能看到目标条或设置中的目标检查时轮询。辅助功能查询可能要等客户端响应，不能阻塞主线程。
func (a *app) refreshPasteFocus() {
	p := &a.pasteFocus
	if p.busy || a.deliverBusy || a.target.PID == 0 {
		return
	}
	panel := a.panel != nil && !a.edgeHidden && !a.panelHiding && (a.fuse == nil || a.fuse.open && !a.fuse.tools.visible) && a.panel.IsVisible()
	settings := a.paste.targetOpen && a.settingsWin != nil && a.settingsWin.IsVisible() && a.setPage == setPagePaste
	if !panel && !settings {
		p.at = time.Time{}
		return
	}
	key := a.pasteFocusTarget()
	if key == p.target && time.Since(p.at) < 800*time.Millisecond {
		return
	}
	p.busy = true
	target := a.target
	go func() {
		state := macos.CheckPasteFocus(target, key.window)
		mygo.RunOnMain(func() {
			p.busy = false
			if key != a.pasteFocusTarget() || a.deliverBusy {
				return
			}
			changed := p.state != state || p.target != key || p.at.IsZero()
			p.state, p.target, p.at = state, key, time.Now()
			if changed {
				if a.panel != nil {
					a.panel.Invalidate()
				}
				if a.paste.targetOpen && a.settingsWin != nil {
					a.settingsWin.Invalidate()
				}
			}
		})
	}()
}

func (a *app) pasteFocusLabel(k tokens) (string, ui.Color) {
	if a.target.PID == 0 {
		return tr("未识别目标"), k.muted
	}
	if !a.targetReady() {
		return tr("目标应用已失效"), k.danger
	}
	p := &a.pasteFocus
	if p.target != a.pasteFocusTarget() || p.at.IsZero() {
		return trAs("检查中", "Checking"), k.muted
	}
	switch p.state {
	case macos.PasteReady:
		return tr("输入框已就绪"), k.ok
	case macos.PasteUnfocused:
		return tr("请点击输入框"), k.amberText
	case macos.PasteOtherWindow:
		return tr("目标窗口未聚焦"), k.amberText
	default:
		return tr("输入框未确认"), k.muted
	}
}

// pasteFocusHint：目标条展开区里的一句，说发送前要做什么；已就绪、还没查完时没有。读不到输入框在终端里很常见，不用警告色。
func (a *app) pasteFocusHint() string {
	p := &a.pasteFocus
	if !a.targetReady() || p.target != a.pasteFocusTarget() || p.at.IsZero() {
		return ""
	}
	switch p.state {
	case macos.PasteReady:
		return ""
	case macos.PasteUnfocused:
		return trAs("点一下要粘贴的输入框，再发送", "Click the field to paste into, then send")
	case macos.PasteOtherWindow:
		return trAs("先切回要发的那个窗口", "Switch back to the window you’re sending to")
	}
	return trAs("读不到输入框，发送前看一眼光标在哪", "Can’t read the input field. Check where the cursor is before sending")
}

func init() {
	for k, v := range map[string]string{
		"输入框已就绪":       "Input ready",
		"请点击输入框":       "Click the input field",
		"目标窗口未聚焦":      "Window not focused",
		"输入框未确认":       "Input unverified",
		"正在粘贴图片 %d/%d": "Pasting image %d/%d",
		"跟随全局":         "Use global interval",
		"自动":           "Auto",
		"微信":           "WeChat",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}

// 图片按键发出后更新原气泡与卡片状态带，避免重复播放进场动画。最终回执仍需用户核对附件。
func (a *app) imageProgress(b *deliveryBand, current, total int) {
	if b == nil || a.band != b || b.phase != "sending" {
		return
	}
	b.progress = trn("正在粘贴图片 %d/%d", current, total)
	if a.store.Settings().Stealth {
		return
	}
	if b.progressHUD == 0 {
		a.showHUD("info", b.progress)
		b.progressHUD = a.hudGen
	} else if a.hudGen == b.progressHUD {
		a.hudText = b.progress
		if a.hud != nil {
			a.hud.Invalidate()
		}
	}
}
