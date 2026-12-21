package main

import (
	"errors"
	"fmt"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 秒切工作台的全局快捷键：默认 ⇧⌘G，设置 › 快捷键 里可以重录，⌫ 恢复默认，不想用就关总开关。
// 全局快捷键先于前台应用拿到按键（⇧⌘G 在访达里是「前往文件夹」），所以只在用得上时占着：总开关开着，并且指定了工作组合或要隐藏的应用。

const bossKeyDefault = "Shift+Cmd+G" // 设置里存空

var ( // 测试替换：无 App 运行时不能注册
	hotkeyOn  = func(acc string, fn func()) error { return mygo.GlobalShortcut.Register(acc, fn) }
	hotkeyOff = func(acc string) { mygo.GlobalShortcut.Unregister(acc) }
)

// bossKeyOf：老板键现在是什么。没录过用默认；默认和用户录给别的动作的撞了就当没有（同 fuseKeyOf）。
func bossKeyOf(st store.Settings) string {
	if st.BossKey != "" {
		return st.BossKey
	}
	used := []string{st.PanelHotkey, st.ScreenshotKey, st.NewNoteKey, st.FuseToggleKey, st.FuseAddKey, st.FuseDetachKey, st.FuseZoomKey, st.SceneSaveKey}
	for _, v := range []*string{st.FuseNextKey, st.FusePrevKey} {
		if v != nil {
			used = append(used, *v)
		}
	}
	if slices.Contains(used, bossKeyDefault) {
		return ""
	}
	return bossKeyDefault
}

func setBossKey(st *store.Settings, acc string) {
	if acc == bossKeyDefault {
		acc = ""
	}
	st.BossKey = acc
}

// bossReady：指定了工作组合，或者有要隐藏的应用。
func (a *app) bossReady() bool {
	return len(a.store.Settings().PrivateApps) > 0 || a.fuseRoleSet(fuseRoleWork) != nil
}

// bossKeyWant：此刻该占用的组合键，空 = 不占。人在工作台上时总占着，否则没有键切回。
func (a *app) bossKeyWant() string {
	st := a.store.Settings()
	if a.boss == nil && (st.BossOff || !a.bossReady()) {
		return ""
	}
	return bossKeyOf(st)
}

// bossKeySync：总开关、工作组合、要隐藏的应用变了之后，注册或让出组合键。界面线程。
func (a *app) bossKeySync() {
	want := a.bossKeyWant()
	if want == a.bossHeld {
		a.bossFailed = ""
		return
	}
	if want != "" && want == a.bossFailed { // 改任何一项设置都会走到这里：同一个键注册不上只试一次、说一次，关开一次总开关再试
		return
	}
	_ = a.bossKeyHold("")
	a.bossFailed = ""
	if a.bossKeyHold(want) != nil {
		a.bossFailed = want
		a.showHUD("warn", fmt.Sprintf(tr("%s 用不了，可能被别的应用占用"), keyLabel(want)))
	}
}

// bossKeyHold：把占用的组合键换成 acc（空 = 都不占）；注册不上就把原来的注册回来。
func (a *app) bossKeyHold(acc string) error {
	old := a.bossHeld
	if acc == old {
		return nil
	}
	if old != "" {
		hotkeyOff(old)
		a.bossHeld = ""
		diag.Push("秒切工作台快捷键 %s 已注销", old)
	}
	if acc == "" {
		return nil
	}
	on := func(acc string) error {
		err := hotkeyOn(acc, func() {
			diag.Push("秒切工作台快捷键 %s 触发", acc)
			a.fuseBossKey()
		})
		if err != nil {
			diag.Push("秒切工作台快捷键 %s 注册失败: %v", acc, err)
			return err
		}
		a.bossHeld = acc
		diag.Push("秒切工作台快捷键 %s 已注册", acc)
		return nil
	}
	err := on(acc)
	if err != nil && old != "" {
		_ = on(old)
	}
	return err
}

// bossKeyRebind：换绑。先注册一次，注册不上就不改；还用不上时存好就让出来。
func (a *app) bossKeyRebind(acc string) error {
	if a.bossKeyHold(acc) != nil {
		return errors.New(tr("可能已被其他应用占用"))
	}
	st := a.store.Settings()
	setBossKey(&st, acc)
	err := a.store.SetSettings(st)
	a.bossKeySync()
	return err
}

// bossKeyHint：设置 › 快捷键 里这一行的说明。
func (a *app) bossKeyHint() string {
	if a.bossReady() {
		return trAs("没开融合时也能用", "Works outside Fusion too")
	}
	return trAs("指定工作组合或要隐藏的应用后生效", "Choose a work set or apps to hide first")
}

// bossAction：命令面板和融合菜单里这一项现在叫什么；空 = 总开关关着，不出。
func (a *app) bossAction() string {
	switch b := a.boss; {
	case b != nil && b.away:
		return trAs("切回原现场", "Switch back")
	case a.store.Settings().BossOff:
		return ""
	}
	return tr("秒切工作台")
}

// bossMenu：融合选项菜单里的一项。要换窗口、收面板：等这一帧画完。
func (a *app) bossMenu(m *ui.Menu) {
	label := a.bossAction()
	if label == "" {
		return
	}
	it := m.Item(label).ID("boss")
	if key := a.bossKeyWant(); key != "" { // 原生菜单不画 Trailing，快捷键写在副标题
		it.Subtitle(keyLabel(key))
	}
	if it.Chosen() {
		a.sceneSoon(a.fuseBossKey)
	}
}
