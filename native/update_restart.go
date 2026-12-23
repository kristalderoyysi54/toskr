package main

import (
	"os"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 自动重启更新（设置 › 帮助与更新 › 关于，默认关）：新版本下载好之后，等用户离开一会儿再重启换上。
// 只在内存里、重启就没了的东西还在时不重启；等不到空闲也没关系，用户自己退出时照样会换上。

const (
	updateIdleSeconds = 5 * 60 // 多久没有键盘鼠标输入算空闲
	idleRestartArg    = "--idle-restart="
)

// 测试替换
var (
	updateIdle  = macos.InputIdleSeconds
	openWindows = mygo.Windows
)

// autoRestart 在后台 goroutine 里调用（每个 updateTick 一次）。
func (a *app) autoRestart() {
	st := a.store.Settings()
	if !st.AutoCheckOn() || !st.AutoInstallUpdate || !st.AutoRestartUpdate || updateIdle() < updateIdleSeconds {
		return
	}
	a.onMain(func() {
		if !a.updReady() || a.upd.ready == a.upd.stuck {
			return
		}
		why := a.restartBusy()
		if why != "" {
			if why != a.upd.waitWhy {
				diag.Push("更新: v%s 等着重启，%s，先不重启", a.upd.ready, why)
			}
			a.upd.waitWhy = why
			return
		}
		if a.taskOpen != "" { // 展开着的任务：改了还没收起的字先写回
			a.commitTaskEdit()
		}
		panel := "hidden"
		if a.panel != nil && a.panel.IsVisible() {
			panel = "shown"
		}
		diag.Push("更新: 空闲，自动重启换上 v%s 面板=%s", a.upd.ready, panel)
		a.hides.stay = true
		relaunch(idleRestartArg + panel + "," + a.upd.ready)
	})
}

// restartBusy：现在重启会打断用户、或丢掉还没存的东西的原因；空 = 可以重启。
func (a *app) restartBusy() string {
	switch {
	case a.fuse != nil, a.fuseBye != nil, a.fuseGiving, a.boss != nil, a.shelf.busy:
		return "融合开着"
	case a.focus != nil, a.flock != nil:
		return "正在专注"
	case a.unsavedWork() != "":
		return a.unsavedWork()
	case a.tourOpen, a.lesson != nil:
		return "教程开着"
	case a.im.mode != "", a.im.busy: // 退出会断开监听，还会把 IM 重启一次
		return "消息监听开着"
	case a.panel != nil && a.panel.IsFocused():
		return "键盘在面板里"
	}
	if len(a.hides.scopes) > 0 && !a.fuseHideOnlyScene() { // 退出时会把它们放回桌面（fuseHideQuit）
		return "有应用替用户藏着"
	}
	for _, w := range openWindows() { // 详情、设置、钉图、标注、对比……：开着就是还在用
		if w != a.panel && w != a.hud && w.IsVisible() {
			return "还有窗口开着"
		}
	}
	return ""
}

// unsavedWork：现在重启会丢掉的内容；用户自己点了更新时只看这几样（finishInstall）。空 = 没有。
func (a *app) unsavedWork() string {
	switch {
	case a.deliverBusy, len(a.pending) > 0, len(a.enterAsk) > 0:
		return "正在发送或等用户确认"
	case a.aiBusy != "", a.aiReviewing != nil, a.taskAIBusy, a.taskAIDraft != nil, a.msgDraftBusy != "":
		return "AI 正在处理"
	case a.shot != nil, a.longCap.Load() != nil:
		return "正在截图"
	case a.longOpen > 0:
		return "标注窗开着"
	case len(a.draftImgs) > 0, strings.TrimSpace(a.taskDraft) != "", a.secretDraft != "", a.headRename != "", a.billForm.open:
		return "有没提交的内容"
	case a.detail.edit && a.detail.id != "":
		return "正在编辑卡片"
	}
	return ""
}

// idleRestart：这次启动是上一个进程「空闲时自动重启」带起来的。
type idleRestart struct {
	on, shown bool   // shown：重启前面板开着
	version   string // 应该换上的版本
}

// takeIdleRestart 取走启动参数：不取走的话，之后再重启会原样带给下一个进程（mygo 的 Relaunch 默认沿用）。
func takeIdleRestart() (r idleRestart) {
	os.Args = slices.DeleteFunc(os.Args, func(s string) bool {
		v, ok := strings.CutPrefix(s, idleRestartArg)
		if ok {
			panel, version, _ := strings.Cut(v, ",")
			r = idleRestart{on: true, shown: panel == "shown", version: version}
		}
		return ok
	})
	return r
}

// afterIdleRestart：面板照重启前的样子，键盘留给用户原来在用的应用；封存的现场藏着的应用接着藏（fuseHideRecover）。
func (a *app) afterIdleRestart(r idleRestart) {
	a.upd.idleBoot, a.hides.stay = true, true
	if cur := currentVersion(); r.version != cur { // 没换上：记下来，不然会一直下载、重启
		a.upd.stuck = r.version
		diag.Push("更新: 自动重启后仍是 v%s，v%s 没换上，这次运行里不再为它重启", cur, r.version)
	}
	if r.shown {
		a.showPanel()
		time.AfterFunc(idleRestartYield, func() { a.panel.Update(a.yieldAfterRestart) })
	}
	diag.Push("更新: 自动重启完成 面板=%v", r.shown)
}

// idleRestartYield：进程刚起来时系统还会激活它一次，把键盘交给面板；等这一下过去再让出才有用（实测当场让出会被拿回来）。
const idleRestartYield = 500 * time.Millisecond

// yieldAfterRestart：面板留在屏上，键盘还给用户原来在用的应用（同 yieldPanelFocus 的藏一下再不取焦点地显示）。
func (a *app) yieldAfterRestart() {
	if !a.panel.IsFocused() {
		return
	}
	a.yieldUntil = time.Now().Add(600 * time.Millisecond) // 主动让出，不算用户点走
	a.panel.Hide()
	a.panel.ShowInactive()
	diag.Push("更新: 自动重启后已让出键盘")
}
