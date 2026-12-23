package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 权限引导横幅（同 Tauri PermissionBanner + permissionGuard.ts）：
// 1. 辅助功能未授权 / 键盘监听没建起来 → 「需要『辅助功能』权限」+ 打开辅助功能设置；
// 2. 输入监控被扣 → 「键盘事件被系统拦截」+ 重置授权 / 打开设置 / 重启。
// 判 2 只认铁证，不把「启动后没人打字」当故障（老逻辑 12 秒误报，重启后必现）：
// 系统授权查询连续 2 次为否；或面板自己收到过按键而监听连续 4 次（约 12 秒）没有事件。

// permState：ok | ax | stuck | wait（不打扰）。
func (a *app) permState() string {
	switch {
	case !a.permAX || a.tapErr != "":
		return "ax"
	case a.tapReceiving.Load():
		return "ok"
	case a.permNoAuth >= 2 || (a.permStuck >= 4 && a.permKeySeen):
		return "stuck"
	}
	return "wait"
}

// permTick：每 3 秒一次的跨 tick 累计（同 Tauri advancePermissionGuard）。listening 为系统输入监控授权查询结果。
func (a *app) permTick(listening bool) {
	if listening {
		a.permNoAuth = 0
	} else {
		a.permNoAuth++
	}
	installed := a.tapErr == "" && !a.tapStarted.IsZero()
	receiving := a.tapReceiving.Load()
	if listening && installed && !receiving {
		a.permStuck++
	} else {
		a.permStuck = 0
	}
	if receiving {
		a.permKeySeen = false
	}
}

// watchPermission 每 3 秒查一次授权；辅助功能授权后几秒内自动生效（必要时重建键盘监听）。
func (a *app) watchPermission() {
	a.permAX = macos.AXTrusted(false)
	go func() {
		for range time.Tick(3 * time.Second) {
			ok, listening := macos.AXTrusted(false), macos.ListenAuthorized()
			a.panel.Update(func() {
				if ok && !a.permAX {
					diag.Push("辅助功能已授权")
				}
				a.permAX = ok
				if ok && a.tapErr != "" {
					a.startTap()
				}
				a.permTick(listening)
			})
		}
	}()
}

// notePanelKeys：面板自己看到键盘活动（按住修饰键、输入区文字变了）= 键盘确凿在用的证据，监听却没事件才算被拦截。
func (a *app) notePanelKeys(c *ui.Context) {
	if c.Modifiers() != 0 || a.draft != a.permDraft {
		a.permKeySeen = true
	}
	a.permDraft = a.draft
}

func openPrivacy(pane string) {
	_ = exec.Command("open", "x-apple.systempreferences:com.apple.preference.security?"+pane).Start()
}

// resetInputMonitoring：删掉本应用的输入监控旧条目（签名变了旧条目不生效），再打开设置让用户重新勾选。
func (a *app) resetInputMonitoring() {
	out, err := exec.Command("/usr/bin/tccutil", "reset", "ListenEvent", bundleID()).CombinedOutput()
	if err != nil {
		a.showHUD("warn", tr("重置失败：")+strings.TrimSpace(string(out)))
		return
	}
	diag.Push("已重置输入监控授权")
	openPrivacy("Privacy_ListenEvent")
	a.showHUD("ok", tr("已重置，请在设置里重新勾选 Toskr，然后点「重启」"))
}

// restartApp：退出后由 shell 重新打开本 .app。
func (a *app) restartApp() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	bundle := filepath.Dir(filepath.Dir(filepath.Dir(exe))) // …/Toskr Native.app/Contents/MacOS/Toskr Native
	if !strings.HasSuffix(bundle, ".app") {
		a.showHUD("warn", tr("当前不是从 .app 运行，无法自动重启"))
		return
	}
	if err := exec.Command("/bin/sh", "-c", `sleep 1; /usr/bin/open "$0"`, bundle).Start(); err != nil {
		a.showHUD("warn", tr("重启失败：")+errText(err))
		return
	}
	mygo.App.Quit()
}

func (a *app) permissionBanner(c *ui.Context, k tokens) {
	state := a.permState()
	if state == "ok" || state == "wait" || a.coachAsksPerm() {
		return
	}
	if state == "stuck" {
		a.banner(c, k, "perm-banner", topPerm, k.danger, "keyboard-off", tr("键盘事件被系统拦截"),
			tr("「输入监控」授权对当前版本未生效。点「重置授权」后在设置里重新勾选 Toskr，再重启。"), "",
			bannerAct{"重置授权", a.resetInputMonitoring},
			bannerAct{"打开设置", func() { openPrivacy("Privacy_ListenEvent") }},
			bannerAct{"重启", a.restartApp})
		return
	}
	a.banner(c, k, "perm-banner", topPerm, k.amberText, "shield-alert", tr("需要「辅助功能」权限"),
		fmt.Sprintf(tr("双击 %s 捕获选中文本需要此权限。在系统设置里勾选 Toskr，授权后自动生效。"), a.captureKeyLabel()), "",
		bannerAct{"打开辅助功能设置", askAccessibility})
}

// askAccessibility：横幅和教程卡共用。先让系统把本应用加进列表并弹提示，再打开设置。
func askAccessibility() {
	macos.AXTrusted(true)
	openPrivacy("Privacy_Accessibility")
}

// coachAsksPerm：教程卡正停在权限这一步、用户看得见它——同一件事不再出横幅。别的步骤里权限出问题照常出横幅。
func (a *app) coachAsksPerm() bool {
	o := a.onboarding()
	return o.RehearsalStatus == store.RehearsalActive && o.RehearsalStep == store.StepPermissions && a.page == pageNotes && len(a.pending) == 0
}

type bannerAct struct {
	label string
	run   func()
}

// banner：面板顶部常驻的提醒（权限、数据只读、旧版数据没接上共用）。卡片底细描边，状态色只在图标和标题；
// acts 第一个是主按钮，其余是右侧的文字链接。tip 是正文的悬停全文。
func (a *app) banner(c *ui.Context, k tokens, key string, bit int, tone ui.Color, icon, title, body, tip string, acts ...bannerAct) {
	ui.Column(c).Margin(0, 12, 8, 12).Padding(12).Gap(6).Radius(rr(12)).Background(k.card).Border(1, k.inputBorder).
		Label(title).Key(key).Transition(a.topFold(c, bit)).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			licon(c, icon, 14, tone)
			text(c, title, 12, 17, 500, tone)
		})
		t := text(c, body, 11, 16, 400, k.muted).Wrap().MaxLines(3)
		if tip != "" {
			tipOf(c, t, tip)
		}
		if len(acts) == 0 {
			return
		}
		ui.Row(c).Gap(12).Margin(2, 0, 0, 0).AlignItems(ui.Center).Children(func() {
			if bannerButton(c, stok(c), acts[0].label) {
				acts[0].run()
			}
			ui.Spacer(c)
			for _, x := range acts[1:] {
				if footLink(c, k, tr(x.label), key+"-"+x.label) {
					x.run()
				}
			}
		})
	})
}

// bannerButton：横幅里的小按钮（24 高、文字单行不折、不被挤压）。
func bannerButton(c *ui.Context, s settingsTokens, label string) bool {
	if clicked, ok := s.th.TextButton(c, label); ok {
		return clicked
	}
	b := ui.Row(c).Height(24).Padding(0, 8).Radius(rr(8)).Border(1, s.btnBorder).AlignItems(ui.Center).Shrink(0)
	bg := s.btn
	if b.Hovered() {
		bg = s.btnHover
	}
	b.Background(bg).Shadow(0, 1, 2, 0, s.btnShadow).Children(func() { text(c, tr(label), 11, 16, 500, s.btnFg).SingleLine() })
	return b.Clicked()
}

// conflictBanner：数据文件被外部修改后的只读横幅（同 Tauri persistence conflict 提示）——
// 内存里的修改不再落盘，用户选「另存副本后重新加载」或「直接重新加载」解除只读。
func (a *app) conflictBanner(c *ui.Context, k tokens) {
	a.adoptBanner(c, k)  // 旧版数据没接上的横幅与只读横幅同一位置（三种面板布局共用这个入口）
	if a.store.Newer() { // 数据由更新版本写入：只有更新应用才能解除
		a.banner(c, k, "newer-banner", topNewer, k.danger, "triangle-alert", tr("数据只读：由更新版本的 Toskr 写入"),
			tr("这个版本不认识其中的新内容，为免抹掉它们已停止保存。更新应用后恢复。"), "",
			bannerAct{"检查更新", func() { a.openSettingsRow("关于", "", false); a.checkUpdate() }})
		return
	}
	if a.dataDirMissing != "" && a.store.Held() != nil {
		a.banner(c, k, "dirmissing-banner", topDirMissing, k.amberText, "triangle-alert", tr("数据只读：自定义数据目录没接上"),
			fmt.Sprintf(tr("%s 未找到。看到的是默认目录的旧数据，修改和新复制都不保存，免得两份数据分叉。"), shortHome(a.dataDirMissing)), a.dataDirMissing,
			bannerAct{"接上后重试", a.restartApp}, bannerAct{"改用默认目录", a.useDefaultDir})
		return
	}
	if a.store.Conflict() { // 「直接重新加载」会丢掉没保存的改动，所以不是主按钮
		a.banner(c, k, "conflict-banner", topConflict, k.danger, "triangle-alert", tr("数据只读：检测到数据文件被外部修改"),
			tr("为避免覆盖别处的改动，已停止自动保存，此后的修改不会生效。"), "",
			bannerAct{"另存副本后重新加载", func() { a.reloadAfterConflict(true) }},
			bannerAct{"直接重新加载", func() { a.reloadAfterConflict(false) }})
	}
}

func (a *app) reloadAfterConflict(saveCopy bool) {
	if saveCopy {
		p, err := a.store.SaveMemoryAsRecovery(time.Now())
		if err != nil {
			a.showHUD("warn", tr("另存恢复副本失败：")+errText(err))
			return
		}
		diag.Push("冲突：内存数据已另存 %s", filepath.Base(p))
	}
	if err := a.store.ReloadFromDisk(); err != nil {
		a.showHUD("warn", tr("重新加载失败：")+errText(err))
		return
	}
	diag.Push("冲突：已重新加载磁盘版本")
	if saveCopy {
		a.showHUD("ok", tr("已重新加载，没保存的改动另存了一份"))
	} else {
		a.showHUD("ok", tr("已重新加载"))
	}
}

// storeConflict：外部修改 → 只读（横幅由面板按 store.Conflict() 画），记日志 + 提醒一次。
func (a *app) storeConflict() {
	diag.Push("数据文件被外部修改，停止自动覆盖，进入只读")
	a.onMain(func() { a.showHUD("warn", tr("数据在别处被改过，已暂停保存")) })
}

// storeError：后台落盘失败 / 只读期间修改被拒。
func (a *app) storeError(err error) {
	switch {
	case errors.Is(err, store.ErrConflict): // storeConflict 已提醒
	case errors.Is(err, store.ErrDirMissing): // 横幅常驻说明；按键 / 复制被拒时最多每 30 秒提醒一次
		a.onMain(func() {
			if time.Since(a.heldWarnAt) > 30*time.Second {
				a.heldWarnAt = time.Now()
				a.showHUD("warn", tr("数据只读，修改未保存：自定义数据目录没接上"))
			}
		})
	case errors.Is(err, store.ErrReadOnly):
		diag.Push("只读期间修改被拒")
		a.onMain(func() {
			a.showHUD("warn", tr("没保存：先在面板顶部重新加载"))
		})
	default:
		diag.Push("落盘失败: %v", err)
		a.onMain(func() { a.showHUD("warn", tr("保存失败：")+errText(err)) })
	}
}

// fixPermission 同 Tauri tray.rs fix-permission：打开 Toskr 设置 → 权限页，并重试安装键盘监听。
func (a *app) fixPermission() {
	a.setJump = "权限"
	a.openSettings()
	if a.tapErr != "" && macos.AXTrusted(false) {
		a.startTap()
	}
}
