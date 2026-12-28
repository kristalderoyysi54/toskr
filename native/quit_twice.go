package main

import (
	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// ⌘Q 按两次才退出（用户 2026-12-25 选）：按 ⌘W、⌘A 手滑碰到它，剪贴板就不再记录，到期提醒也不响。第一次只提示，提示还在时再按才退。
// 只管 ⌘Q。菜单栏图标里的「退出」、更新后重启、系统关机和注销都不经过这里，照旧立即退。

var quitApp = mygo.App.Quit // 测试替换

// quitKey：按了 ⌘Q。repeat = 按住不放时系统连着发的，不算又按了一次。
func (a *app) quitKey(repeat bool) {
	now := fuseNow()
	switch {
	case repeat:
	case now.Before(a.quitBy):
		diag.Push("退出: 连按两次 ⌘Q")
		quitApp()
	default:
		a.quitBy = now.Add(a.store.Settings().HUDDuration())
		a.showHUDForce("info", trAs("再按一次 ⌘Q 退出", "Press ⌘Q again to quit")) // 隐身模式下也出：不说就不知道为什么没退
	}
}

// quitMenu：和 mygo 的默认菜单一样，只换掉「退出」。菜单栏上看不到它，但 ⌘Q 不管按在哪扇窗口里都先到这里。
func (a *app) quitMenu() *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu, Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout}, mygo.Separator(), {Role: mygo.RoleServices}, mygo.Separator(),
			{Role: mygo.RoleHide}, {Role: mygo.RoleHideOthers}, {Role: mygo.RoleUnhide}, mygo.Separator(),
			{Label: tr("退出 Toskr Native"), Accelerator: "Cmd+Q", Click: func(*mygo.MenuItem, *mygo.Window) { a.quitKey(macos.KeyRepeating()) }},
		}},
		{Role: mygo.RoleFileMenu}, {Role: mygo.RoleEditMenu}, {Role: mygo.RoleViewMenu}, {Role: mygo.RoleWindowMenu},
	})
}
