package main

import "github.com/toskr/native/internal/macos"

// 融合的三个全局快捷键（默认不绑定，设置 › 快捷键里录制）：进入 / 退出、加入前台窗口、分离当前窗口。

// fuseToggleKey：开着就退出；没开时同「融合」按钮——默认组合优先，其次上次融合，都没有就打开选窗。
func (a *app) fuseToggleKey() {
	if a.fuse != nil {
		a.fuseExitByUser("快捷键")
		return
	}
	if a.panel != nil && !a.panel.IsVisible() {
		a.showPanel() // 选窗和恢复进度画在面板里
	}
	a.fuseStartBatch(a.fuseOpenSet())
}

// fuseAddFrontKey：把按键时前台应用的窗口摆进融合（没开就开一个）。发送目标平时只在唤出面板时更新，这里先对一次。
func (a *app) fuseAddFrontKey() {
	if f, ok := a.sys.Frontmost(); ok && f.PID != a.sys.SelfPID() {
		a.target, a.targetStarted = f, macos.ProcessStartMs(f.PID)
	}
	a.fuseEnterTarget()
}
