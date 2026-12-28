// Toskr Native：用 mygo 原生 UI 重写的 Toskr（菜单栏划词队列）。
package main

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "add" { // 命令行投递：放完就退出，不启动应用（cli_add.go）
		addMain()
	}
	if out := os.Getenv("TOSKR_SHARE_CHECK"); out != "" && !released() { // 开发用：核对认不认得出共享屏幕（fusion_shade_check.go）
		runShareCheck(out)
		return
	}
	macos.WebFontSmoothing() // 同 Tauri -webkit-font-smoothing: antialiased：关掉字体平滑，字不发粗
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.OnWindowAllClosed(func() {})
	var a *app
	mygo.App.OnSecondInstance(func([]string, string) {
		if a != nil {
			a.showPanel()
		}
	})
	link := ""                            // 还没读好数据时点开的，读好了再打开；连着点几条只认最后一条
	mygo.App.OnOpenURL(func(raw string) { // 要在 Run 之前注册，才收得到把应用拉起来的那一条
		if a == nil {
			link = raw
			return
		}
		a.openLink(raw)
	})
	mygo.App.WhenReady(func() {
		// 读到设置之前先跟随系统：打不开数据这类提示也按用户的语言说
		setLanguage("system", mygo.App.PreferredLanguages())
		if out := os.Getenv("TOSKR_ADOPT_CHECK"); out != "" { // 接续预检：只读，报告写到文件后退出（legacy_adopt.go）
			runAdoptCheck(out)
			mygo.App.Quit()
			return
		}
		if os.Getenv(handoffEnv) == "1" { // 把迭代期的数据交接给正式版后退出（handoff.go）
			msg, err := runHandoff()
			if err != nil {
				msg = tr("交接没有完成：") + errText(err)
			}
			log.Print(msg)
			_, _ = mygo.Dialog.Message(mygo.MessageOptions{Title: appName(), Message: trMsg(msg)})
			mygo.App.Quit()
			return
		}
		dir, missing, err := openDataDir()
		if err != nil {
			startFailed(err)
			return
		}
		var open func(string)
		open = func(old string) { // old：刚救回来时，旧文件挪去的文件夹
			st, key, err := openStore(dir)
			if err != nil {
				if r := newRescue(dir, key, err); r != nil && missing == "" { // 认得的原因给出路（rescue_ui.go）
					diag.Push("启动失败，等用户选: %v", err)
					r.reopen = open
					r.ask("")
					return
				}
				startFailed(err)
				return
			}
			if a = start(st, missing); old != "" {
				a.rescued(old)
			}
			if link != "" {
				a.openLink(link)
			}
		}
		open("")
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func startFailed(err error) {
	diag.Push("启动失败: %v", err) // 弹窗之外日志里也留一行：用户只截弹窗时，诊断日志能对上原因
	_, _ = mygo.Dialog.Message(mygo.MessageOptions{Title: appName() + tr(" 无法启动"), Message: errText(err)})
	mygo.App.Quit()
}

// openDataDir 定下这次用哪个数据目录并占住写者锁，只做一次。missing：指针指向的自定义目录没接上。
func openDataDir() (dir, missing string, err error) {
	if err := os.MkdirAll(dataDir(), 0o700); err != nil {
		return "", "", err
	}
	diag.Init(dataDir()) // 诊断日志与目录指针始终在默认目录
	diag.Push("启动 v%s pid=%d", mygo.App.Version(), os.Getpid())
	diag.CaptureCrash()
	dir, missing = activeDataDir()
	if missing != "" {
		diag.Push("自定义数据目录不可用: %s，本次使用默认目录", missing)
	} else if dir != dataDir() {
		diag.Push("数据目录: %s", dir)
	}
	_, err = lockDataDir(dir)               // 两种身份可能指到同一份数据：同一时刻只让一个进程打开
	for i := 0; err != nil && i < 15; i++ { // 自己重启时上一个进程可能还没退干净：等最多 3 秒
		time.Sleep(200 * time.Millisecond)
		_, err = lockDataDir(dir)
	}
	if err != nil {
		diag.Push("数据目录被占用: %v", err)
	}
	return dir, missing, err
}

// openStore 取密钥、读数据。读不开时把密钥一起带回去，恢复点要用它。
func openStore(dir string) (*store.Store, []byte, error) {
	_, statErr := os.Stat(filepath.Join(dir, store.DataFile))
	fresh := errors.Is(statErr, os.ErrNotExist)
	store.ReleaseDefaults = released()
	key, err := dataKey(fresh)
	if err != nil {
		return nil, nil, err
	}
	st, err := store.OpenDir(dir, key)
	return st, key, err
}

func start(st *store.Store, missing string) *app {
	if missing != "" { // 自定义目录没接上：默认目录只读打开，不让两份数据分叉（设置里可明确改用默认目录）
		st.SetHold(store.ErrDirMissing)
	}
	seedIfRequested(st)
	var adopted *store.TauriReport
	var adoptErr error
	if released() { // 旧版点「更新」后的第一次启动：把旧版数据静默接过来（没成功的话下次启动再试，成功后不再做）
		adopted, adoptErr = adoptLegacyData(st)
	}
	setLanguage(st.Settings().Language, mygo.App.PreferredLanguages())
	setClock(mygo.App.Region())
	setRegion(mygo.App.Region())
	appLive = true
	applyAppearance(st.Settings())
	a := newApp(core.Mac{}, st)
	a.dataDirMissing = missing
	total := len(st.Notes())
	diag.Push("数据水合完成 笔记=%d 剪贴板=%d（全部 %d 条 · 分组 %d · 任务 %d · 收件箱未完成 %d）",
		total-a.counts[store.SectionClipboard], a.counts[store.SectionClipboard], total, len(st.Sections()), len(st.Tasks()), a.counts[store.SectionInbox])

	withBundle, nameOnly := 0, 0
	for _, n := range st.Notes() {
		switch {
		case n.BundleID != "":
			withBundle++
		case n.SourceApp != "":
			nameOnly++
		}
	}
	diag.Push("来源: 有 bundle %d · 只有应用名 %d", withBundle, nameOnly)

	a.panel = mygo.NewWindow(mygo.WindowOptions{
		Title: "Toskr", Panel: true, Hidden: true, Frameless: true, Transparent: true,
		Vibrancy: vibrancyFor(st.Settings().Glass), CornerRadius: 18,
		Width: 380, Height: 720, MinWidth: panelMinW, MaxWidth: panelMaxW, MinHeight: panelMinH, // 拖边调宽高（同 Tauri），尺寸记进设置
		Content: ui.View(a.panelView),
	})
	a.panelCorner = 18 // 与上面的 CornerRadius 一致；之后随主题改（panelView）
	a.panel.SetActiveAppearance(true)
	a.initLocalOCR()
	a.panel.SetAlwaysOnTop(!st.Settings().PanelNotOnTop)
	mygo.App.SetMenu(a.quitMenu())
	// 退出时 mygo 先逐个关窗，任何一个 PreventDefault 都会取消退出；只在非退出时把「关闭」改成隐藏
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.quitting = true; a.workFlush() })
	mygo.App.OnQuitCanceled(func() { a.hides.stay = false }) // 自动重启没走成：之后用户自己退出时照旧把藏着的应用放出来
	// 二次启动（再次 open / 从启动台点开）且没有可见窗口时唤出面板，同 Tauri single_instance → request_show_panel
	mygo.App.OnActivate(func(visible bool) {
		if !visible && !a.quitting {
			diag.Push("二次启动：唤出面板")
			a.showPanel()
		}
	})
	mygo.App.OnRegionChanged(func(r mygo.Region) { // 系统里改了 24 小时制或地区
		setClock(r)
		setRegion(r)
		a.refreshTray()
		a.invalidateAll()
	})
	a.panel.OnClose(func(e *mygo.CloseEvent) {
		if !a.quitting {
			e.PreventDefault()
			a.hidePanel()
		}
	})
	a.panel.OnResize(a.rememberPanelFrame)
	a.panel.OnMove(func() {
		if a.edgeHidden || time.Now().Before(a.edgeMachineUntil) {
			return // 贴边滑动 / 吸平是机器移动：不记位置、不清锚点
		}
		a.rememberPanelFrame()
		a.panelMovedByUser()
	})
	a.startEdgeSupervisor()
	a.startCompanionTracker()
	a.panel.OnFocus(func() {
		a.yieldUntil = time.Time{} // 再次获焦后，上一次主动让出键盘的保护不能吞掉新的失焦。
		diag.Push("面板获焦")
	}) // 与「面板失焦」成对：点了面板有没有拿到键盘，看这两行
	// 面板不激活应用：发送后以不取焦点的方式重新显示，之后点窗内输入框偶发没拿到键盘，键入进了目标应用（用户 2026-11-27）。
	// 点击派发前补成键盘窗口，覆盖面板里所有输入框
	macos.KeyOnClick(a.panel.NativeHandle(), func() bool { return a.fuse != nil && a.deliverBusy }, func() { diag.Push("面板: 点击时不是键盘窗口，补取焦点") })
	// 应用不在前台时也跟踪悬停：发送后焦点交回目标应用 / 点去别的应用后，钉住的面板上悬停照样出操作行与侧边速览
	diag.Push("面板: 悬停跟踪改为始终 %d 处", macos.HoverAlways(a.panel.NativeHandle()))
	a.panel.OnBlur(func() {
		diag.Push("面板失焦 pinned=%v", a.pinned)
		a.remaskAll()       // 秘文失焦即回遮罩（钉住时也一样，与 Tauri 一致）
		if a.gp.sec != "" { // 分组速览开着（焦点可能是进了弹框）：收起裁决推迟到弹框关掉
			a.gp.blurred = true
			return
		}
		if a.cp.id != "" { // 剪贴速览开着：焦点可能进了速览窗，稍等看焦点去了哪
			time.AfterFunc(120*time.Millisecond, func() { a.panel.Update(a.clipPeekBlur) })
			return
		}
		if time.Now().Before(a.yieldUntil) || a.cmpWin != nil { // 发送时主动让出焦点 / 正在对比窗里核对预检：都不是用户点走
			return
		}
		a.blurHide()
	})
	a.createHUD()
	st.OnChange(func() {
		a.panel.Update(func() {
			a.reload()
			a.refreshTray()
			a.panel.SetOpacity(a.store.Settings().WindowAlpha()) // 窗口整体不透明度
			if a.cp.id != "" && a.cp.win != nil {                // 剪贴速览开着：内容跟着改（置顶、改标题、收下等）
				a.cp.win.Invalidate()
			}
		})
	})
	a.panel.SetOpacity(st.Settings().WindowAlpha())
	core.OnLateCopy = func() { diag.Push("捕获: 目标应用迟到的复制已还原（未入库）") }
	diag.OnPush(func() { // 设置 → 诊断页开着时随新事件重绘
		if w := diagWin.Load(); w != nil {
			w.Invalidate()
		}
	})
	st.OnChange(a.remindersChanged) // 任务变了 1.5s 后推提醒事项（关着时直接返回）
	if st.Settings().RemindersOn {
		a.scheduleReminderSync(3 * time.Second) // 启动先对账一轮（含导入列表里新建的提醒）
	}
	st.OnConflict, st.OnError = a.storeConflict, a.storeError
	mygo.App.OnQuit(func() {
		a.fuseQuit()     // 融合开着：把别的应用的窗口放回原位
		a.miniQuit()     // 小窗开着：同上
		a.fuseHideQuit() // 替用户隐藏的应用显示回来
		a.fuseBossQuit() // 替用户静的音还原
		a.saveDraftState()
		a.shutdownIM()()
		if err := st.Flush(); err != nil {
			diag.Push("退出前落盘失败: %v", err)
		}
	})

	a.replayIMLedger()
	time.AfterFunc(4*time.Second, func() { a.onMain(a.imRemindStopped) }) // 等面板和启动时的提示先出来
	a.registerHotkeys()
	a.setUpTray()
	a.startBackground()
	useTestUpdateDir()
	a.startUpdateChecks()
	diag.Push("辅助功能授权=%v", macos.AXTrusted(false))
	guideOpen = func(pane string) { a.onMain(func() { a.guideStart(pane) }) }
	a.watchPermission()
	a.startTap()
	a.watchClipboard()
	a.watchDrops()
	a.pinned = os.Getenv("TOSKR_PIN") != "0" // 默认保持面板展开（用户 2026-11-12 指定）；TOSKR_PIN=0 关闭
	a.adoptLegacyAutostart()
	if adopted != nil {
		kind, msg := adoptSummary(adopted)
		a.showHUDForce(kind, msg)
		if kind == "warn" {
			a.hudOfferAction(trAs("看诊断", "Diagnostics"), "settings-2", func() { a.openSettingsRow("诊断", "", false) })
		}
	}
	if adoptErr != nil { // 旧数据没接上：面板顶部常驻横幅（带重试），并立刻唤出面板让用户看到
		a.adoptErr = adoptReason(adoptErr)
		a.showPanel()
	}
	if r := takeIdleRestart(); r.on { // 更新后的空闲自动重启：用户不在电脑前，不弹面板、不抢键盘
		a.afterIdleRestart(r)
	} else if !mygo.App.WasOpenedAtLogin() {
		a.showPanel()
	}
	agentTrimEvents()
	fuseMuteRecover()
	a.fuseHideRecover(a.fuseRecoverAtStart) // 先把上次藏着的应用显示回来，窗口归位和恢复上次融合才认得到它们
	a.runFuseCheckIfAsked()
	a.watchMemProbe()
	return a
}
