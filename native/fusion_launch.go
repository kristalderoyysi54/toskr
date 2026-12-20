package main

import "github.com/toskr/native/internal/diag"

// fuseRestoreAtLaunch：设置里开了「启动时恢复上次融合」且存着一份时，启动后恢复它（同点「融合」：没开着的成员应用会被打开）。
// 默认关。排在上次没放回的窗口放完之后（fuseRecoverAtStart）。没存着的时候什么都不做——不替用户打开选窗。
func (a *app) fuseRestoreAtLaunch() {
	if !a.store.Settings().FuseRestoreOnLaunch || a.fuse != nil || a.fuseSwapped() {
		return
	}
	set := a.fuseLastSet()
	if len(set.Members) == 0 {
		return
	}
	diag.Push("融合: 启动时恢复上次融合（%d 个窗口）", len(set.Members))
	if a.panel != nil && !a.panel.IsVisible() {
		a.showPanel() // 恢复进度画在面板里
	}
	a.fuseStartBatch(set)
}
