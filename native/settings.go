package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/secretcodec"
	"github.com/toskr/native/internal/store"
)

var (
	modifierNames  = []string{"shift", "control", "option"}
	modifierLabels = []string{"⇧ Shift", "⌃ Control", "⌥ Option"}
	glassNames     = []string{"glass", "clear", "none"}
	glassLabels    = []string{"液态玻璃", "清透玻璃", "关闭"}
	langNames      = []string{"system", "zh", "en"}
)

// importPreview 是待确认的备份导入（设置窗主线程读写）。
var importPreview *store.Preview

// settingsWinSquare：设置窗建窗时是否按主题去掉了系统标题栏（标题栏样式只能在建窗时定）。
// settingsRebuilding：已排了一次重建，等它跑完（设置窗主线程读写）。
var settingsWinSquare, settingsRebuilding bool

// syncSettingsFrame：主题切换后若「要不要系统标题栏」变了（styleTheme.SquareWindows），原位重建设置窗——
// 自绘标题栏的主题不能再带系统标题栏（同 Tauri 的 setDecorations(false)）；切回去则恢复。
func (a *app) syncSettingsFrame() {
	if a.settingsWin == nil || settingsRebuilding || settingsWinSquare == theme().SquareWindows() {
		return
	}
	settingsRebuilding = true
	a.onMain(func() {
		defer func() { settingsRebuilding = false }()
		old := a.settingsWin
		if old == nil || settingsWinSquare == theme().SquareWindows() {
			return
		}
		x, y := old.Position()
		w, h := old.Size()
		shown := old.IsVisible()
		a.settingsWin = nil
		old.Destroy()
		a.createSettingsWin(func(o *mygo.WindowOptions) { o.X, o.Y, o.Width, o.Height = x, y, w, h })
		if shown {
			a.settingsWin.Show()
			a.settingsWin.Focus()
		}
	})
}

// createSettingsWin 建设置窗（隐藏）；place 可改位置与尺寸（重建时沿用原窗的）。
func (a *app) createSettingsWin(place func(o *mygo.WindowOptions)) {
	opts := mygo.WindowOptions{
		Title: tr("Toskr 设置"), Width: 1040, Height: 720, MinWidth: 560, MinHeight: 420, Hidden: true,
		Vibrancy: mygo.VibrancySidebar, Transparent: true,
		// 不要系统标题栏：侧栏与内容区直通窗顶，顶栏与下方同色（红绿灯叠在侧栏顶部的拖动条上）
		TitleBarStyle: mygo.TitleBarHidden, TrafficLightPosition: &mygo.Point{X: 12, Y: 13},
		Content: ui.View(a.settingsView),
	}
	settingsWinSquare = theme().SquareWindows()
	opts.HideWindowButtons = settingsWinSquare // 标题栏由主题自绘时不要系统红绿灯
	if place != nil {
		place(&opts)
	}
	a.settingsWin = mygo.NewWindow(opts)
	// 界面库 v0.11 起，窗口不是键盘窗口时侧栏材质会褪成不透明的灰。键盘焦点回到主面板是常态：保持材质（同升级前）
	a.settingsWin.SetActiveAppearance(true)
	if settingsWinSquare { // 直角窗（带标题栏的窗口一定是圆角）
		macos.MakeSquare(a.settingsWin.NativeHandle())
	}
	diagWin.Store(a.settingsWin)   // 诊断页实时刷新用（diag.Push 可能在任意 goroutine）
	a.settingsWin.OnFocus(func() { // 回到窗口时重查：可能刚在系统设置里授权，或下完语言包
		a.refreshLocalTranslate(false)
		a.permPolled = time.Time{}
		a.querySysPerms()
		a.queryAIKey()
	})
	a.settingsWin.OnClose(func(e *mygo.CloseEvent) {
		if !a.quitting { // 退出时放行，否则会取消整个退出
			e.PreventDefault()
			a.bark.resetForm()
			a.settingsWin.Hide()
		}
	})
}

func (a *app) openSettings() {
	a.openSettingsState()
	if a.panel == nil {
		return // 视图测试：无 App 运行时建窗会阻塞
	}
	if a.settingsWin != nil && settingsWinSquare != theme().SquareWindows() { // 隐藏期间换过方案：按新方案重建
		old := a.settingsWin
		a.settingsWin = nil
		old.Destroy()
	}
	if a.settingsWin == nil {
		a.createSettingsWin(nil)
	}
	a.refreshLocalTranslate(false)
	a.settingsWin.Invalidate()
	a.settingsWin.Show()
	a.settingsWin.Focus()
}

// openSettingsState 把当前设置载入设置窗编辑态（对照测试也用它准备首屏）。
func (a *app) openSettingsState() {
	st := a.store.Settings()
	a.setModifier = max(0, slices.Index(modifierNames, st.TriggerModifier))
	a.setGap = float64(st.TriggerGapMs)
	a.setClip = st.ClipboardWatch
	a.setGlass = max(0, slices.Index(glassNames, st.Glass))
	a.setExcluded = strings.Join(st.ExcludedApps, "\n")
	a.setClipExcluded = strings.Join(st.ClipExcludedApps, "\n")
	a.setRetain = float64(st.ClipRetainDays)
	a.setLang = max(0, slices.Index(langNames, st.Language))
	a.setAIEnd, a.setAIModel, a.setAIKey = st.AIEndpoint, st.AIModel, ""
	a.setCompan = strings.Join(st.Companion, "\n")
	a.setPrivate = strings.Join(st.PrivateApps, "\n")
	a.setSocial = strings.Join(st.SocialApps, "\n")
	a.axTrusted = macos.AXTrusted(false)
	a.querySysPerms()
	a.queryAIKey()
	a.recovery = a.store.RecoveryPoints()
	a.openAtLogin = a.panel != nil && mygo.App.OpenAtLogin() // 无 App 运行（视图测试）时查询会阻塞
}

func lines(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return out
}

func (a *app) saveSettings() {
	st := a.store.Settings()
	st.TriggerModifier = modifierNames[a.setModifier]
	st.TriggerGapMs = int(a.setGap)
	st.ClipboardWatch = a.setClip
	oldGlass := st.Glass
	st.Glass = glassNames[a.setGlass]
	st.ExcludedApps = lines(a.setExcluded)
	st.ClipExcludedApps = lines(a.setClipExcluded)
	if next := int(a.setRetain); next != st.ClipRetainDays {
		if next > 0 && (st.ClipRetainDays == 0 || next < st.ClipRetainDays) {
			a.askRetention(st.ClipRetainDays, next) // 调短会清理更旧记录：先确认（同 Tauri RetentionSlider commit）
		} else {
			a.retainAskGen++ // 放宽：直接生效，作废待确认的缩短
			st.ClipRetainDays = next
		}
	}
	st.Language = langNames[a.setLang]
	st.AIEndpoint, st.AIModel = strings.TrimSpace(a.setAIEnd), strings.TrimSpace(a.setAIModel)
	st.Companion = lines(a.setCompan)
	st.PrivateApps = lines(a.setPrivate)
	st.SocialApps = lines(a.setSocial)
	_ = a.store.SetSettings(st)
	a.bossKeySync()
	a.shadeSync()
	if a.panel == nil { // 无 App 运行（视图测试）时查询系统语言会阻塞，面板也不存在
		return
	}
	setLanguage(st.Language, mygo.App.PreferredLanguages())
	if oldGlass != st.Glass && a.fuse == nil && a.fuseBye == nil { // 融合里玻璃画在底板上，退出时按新设置换回整窗材质
		a.panel.SetVibrancy(vibrancyFor(st.Glass))
	}
	a.panel.Invalidate()
}

func (a *app) settingsView(c *ui.Context) {
	a.applyZoom(c)
	a.zoomKeys(c)
	a.syncSettingsFrame()
	registerFonts()
	k, s := tok(c), stok(c)
	st := a.store.Settings()
	changed := false
	setToggle := func(v bool, set func(*store.Settings, bool)) func() {
		return func() {
			on := v
			if toggle(c, s, &on) {
				cur := a.store.Settings()
				set(&cur, on)
				_ = a.store.SetSettings(cur)
			}
		}
	}
	retainIdx := float64(retentionIndex(int(a.setRetain)))
	retain := retentionLabel(int(a.setRetain))

	pages := []setPage{
		{label: "窗口与外观", icon: "settings-2", subs: []string{"通用", "伴随停靠", "融合", "右键菜单"}, sections: [][]setSection{
			{
				// 外观：主题（界面风格）· 颜色（现代主题下的配色）· 模式（跟随系统 / 浅色 / 深色）三个独立维度，各占一行
				{title: tr("外观"), rows: []setRow{
					// 主题 = 界面风格（现代 + 已注册的 styleTheme）；颜色 = 现代主题下的配色。两者分开选。
					{title: tr("主题"), hint: themeHint(st.ColorScheme), control: func() {
						ids := append([]string{""}, styleThemeOrder...)
						labels := []string{modernTheme.Label()}
						for _, id := range styleThemeOrder {
							labels = append(labels, styleThemes[id].Label())
						}
						i := max(0, slices.Index(ids, st.ColorScheme))
						if segmented(c, k, &i, labels...) {
							a.setStyleTheme(ids[i])
						}
					}},
					{title: tr("颜色"), hint: schemeHint(st.ColorScheme), hidden: isTheme(st.ColorScheme), control: func() {
						schemeSelect(c, k, s, st.ColorScheme, func(name string) {
							v := a.store.Settings()
							v.ColorScheme = name
							_ = a.store.SetSettings(v)
							applyAppearance(v)
							a.invalidateAll()
						})
					}},
					// 只在当前主题 / 颜色支持深色时显示（Platinum、纸墨、抹茶、樱粉固定浅色）
					{title: tr("模式"), hidden: fixedLight(st.ColorScheme), control: func() {
						i := max(0, slices.Index(themeNames, st.Theme))
						if segmented(c, k, &i, "跟随系统", "浅色", "深色") {
							a.setTheme(themeNames[i])
						}
					}},
				}},
				{title: tr("语言与显示"), rows: []setRow{
					{title: tr("语言"), control: func() {
						changed = segmented(c, k, &a.setLang, "跟随系统", "简体中文", "English") || changed
					}},
					{title: tr("卡片密度"), control: func() {
						i := 0
						if st.CardDensity == "compact" {
							i = 1
						}
						if segmented(c, k, &i, "舒适", "紧凑") {
							cur := a.store.Settings()
							cur.CardDensity = []string{"comfortable", "compact"}[i]
							_ = a.store.SetSettings(cur)
							a.invalidateAll()
						}
					}},
					{title: tr("界面缩放"), hint: tr("⌘+ / ⌘− 调整，⌘0 复位"), control: func() {
						i := max(0, slices.Index(store.ZoomLevels, int(st.Zoom()*100+0.5)))
						if segmented(c, k, &i, "90%", "100%", "110%", "125%") {
							a.setZoom(store.ZoomLevels[i])
						}
					}},
					{title: tr("列表字号"), control: func() {
						fs := int(st.ListScale()*12 + 0.5)
						v := float64(fs)
						if sliderValue(c, k, &v, 11, 16, 1, itoa(fs)+"px") {
							a.patchSettings(func(x *store.Settings) {
								x.ListFontSize = int(v)
								if x.ListFontSize == 12 {
									x.ListFontSize = 0
								}
							})
							a.invalidateAll()
						}
					}},
					{title: tr("详情窗字号"), control: func() {
						v := float64(st.DetailFontSize)
						if sliderValue(c, k, &v, 10, 24, 1, itoa(st.DetailFontSize)+"px") {
							cur := a.store.Settings()
							cur.DetailFontSize = int(v)
							_ = a.store.SetSettings(cur)
							if a.detailWin != nil {
								a.detailWin.Invalidate()
							}
						}
					}},
				}},
				{title: tr("窗口与提示"), rows: []setRow{
					{title: tr("开机启动"), control: func() {
						if toggle(c, s, &a.openAtLogin) && a.panel != nil {
							if err := mygo.App.SetOpenAtLogin(a.openAtLogin); err != nil {
								a.openAtLogin = !a.openAtLogin
								a.showHUD("warn", tr("设置失败：")+errText(err))
							}
						}
					}},
					{title: tr("面板置顶"), control: setToggle(!st.PanelNotOnTop, func(s *store.Settings, v bool) {
						s.PanelNotOnTop = !v
						if a.panel != nil && a.fuse == nil { // 融合时侧脊必须在最上层，退出融合后按这个设置恢复
							a.panel.SetAlwaysOnTop(v)
						}
					})},
					{title: tr("失焦自动隐藏"), hint: tr("钉住时除外"), control: setToggle(!st.KeepOnBlur, func(s *store.Settings, v bool) { s.KeepOnBlur = !v })},
					{title: tr("隐身模式"), hint: tr("不弹捕获气泡，失败仍提醒"), control: setToggle(st.Stealth, func(s *store.Settings, v bool) { s.Stealth = v })},
					{title: tr("音效"), control: setToggle(!st.SoundOff, func(s *store.Settings, v bool) { s.SoundOff = !v })},
				}},
				// Tauri 放在折叠的「更多外观与行为」里；整窗不透明的主题（styleTheme.Opaque）原生模糊停用，不展示
				{title: tr("外观细节"), advanced: true, rows: []setRow{
					{title: tr("毛玻璃背景"), hidden: themeFor(st.ColorScheme).Opaque(), control: func() {
						changed = segmented(c, k, &a.setGlass, glassLabels[0], glassLabels[1], trAs(glassLabels[2], "Off")) || changed
					}},
					{title: tr("窗口整体不透明度"), hint: tr("调低能看穿下层窗口"), control: a.pctSlider(c, k, st.WindowAlpha(), 30, 100, 5, func(s *store.Settings, v float64) { s.WindowOpacity = v })},
					{title: tr("内容底色浓度"), hidden: themeFor(st.ColorScheme).Opaque(),
						control: a.pctSlider(c, k, st.PanelAlpha(), 25, 100, 1, func(s *store.Settings, v float64) { s.PanelOpacity = v })},
					{title: tr("卡片彩色通栏"), hint: tr("卡片顶部按分组颜色着色"), hidden: themeFor(st.ColorScheme).Opaque(),
						control: setToggle(!st.CardTintOff, func(s *store.Settings, v bool) { s.CardTintOff = !v })},
					{title: tr("卡片底色不透明度"), hidden: themeFor(st.ColorScheme).Opaque(),
						control: a.pctSlider(c, k, st.CardAlpha(), 30, 100, 5, func(s *store.Settings, v float64) { s.CardOpacity = v })},
					{title: tr("菜单栏显示下一个到期"), hint: tr("图标旁显示下一个任务的到期时间"), tip: tr("图标本身会标出暂停、隐身、逾期与权限状态"),
						control: setToggle(st.TrayNextDue, func(s *store.Settings, v bool) { s.TrayNextDue = v })},
				}},
				{title: tr("提示与动效"), advanced: true, rows: []setRow{
					{title: tr("提示显示时长"), hint: tr("失败提醒至少 4 秒"), control: func() {
						v := st.HUDDuration().Seconds()
						if sliderValue(c, k, &v, 2, 10, 1, fmt.Sprintf(tr("%d 秒"), int(v))) {
							cur := a.store.Settings()
							cur.HUDDurationMs = int(v) * 1000
							_ = a.store.SetSettings(cur)
						}
					}},
					{title: tr("减弱动态效果"), control: func() {
						on := st.ReduceMotion
						if toggle(c, s, &on) {
							a.patchSettings(func(x *store.Settings) { x.ReduceMotion = on })
							a.invalidateAll()
						}
					}},
					{title: tr("详情窗能力提示"), hint: tr("短内容下方列出常用操作"), tip: tr("划词、选词、多投、化名"),
						control: setToggle(!st.DetailTipsOff, func(s *store.Settings, v bool) { s.DetailTipsOff = !v })},
				}},
			},
			{
				{title: tr("伴随停靠"), rows: []setRow{
					{title: tr("与窗口的间隙"), control: func() {
						v := float64(st.Gap())
						if sliderValue(c, k, &v, 0, 40, 1, fmt.Sprintf("%dpx", int(v))) {
							cur := a.store.Settings()
							g := int(v)
							cur.CompanionGap = &g
							_ = a.store.SetSettings(cur)
						}
					}},
					{title: tr("伴随的应用"), hint: tr("这些应用在前台时，面板自动停靠"), tip: tr("加入当前应用前，要先在那个应用里唤出过面板"), below: func() {
						changed = a.appListEditor(c, k, s, "companion-apps", &a.setCompan, tr("加入当前应用")) || changed
					}},
				}},
			},
			{ // 融合布局轨道上的精确状态：把钩子接进 Claude Code / Codex 的配置（agent_hooks.go）
				{title: trAs("进入与外框", "Entering & frame"), rows: []setRow{
					{title: tr("启动时恢复上次融合"), hint: tr("未运行的应用会被打开"), icon: "rotate-ccw",
						control: setToggle(st.FuseRestoreOnLaunch, func(s *store.Settings, v bool) { s.FuseRestoreOnLaunch = v })},
					{title: trAs("进入融合时自动加入当前组", "Add to this set on entering"), hint: trAs("鼠标会自动移动片刻", "The pointer moves briefly"), icon: "layers",
						tip:     trAs("只在台前调度开着时有用", "Only with Stage Manager on"),
						control: setToggle(!st.FuseStageGroupOff, func(s *store.Settings, v bool) { s.FuseStageGroupOff = !v })},
					{title: trAs("节日装饰", "Holiday decorations"), hint: trAs("自动：12 月 1 日至 1 月 6 日", "Auto: Dec 1 – Jan 6"), icon: "sparkles",
						tip: trAs("融合外框的外观：过节时加一点装饰", "Appearance of the Fusion frame around the holidays"), control: func() {
							modes := []string{"off", "", "on"}
							sel := slices.Index(modes, st.FuseHoliday)
							if sel < 0 { // 认不出的值按自动
								sel = 1
							}
							if segmented(c, k, &sel, trAs("关闭", "Off"), trAs("自动", "Auto"), trAs("开启", "On")) {
								a.patchSettings(func(s *store.Settings) { s.FuseHoliday = modes[sel] })
								if a.fuse != nil {
									a.fuseRepaint()
								}
							}
						}},
				}},
				{title: tr("应用状态"), intro: tr("接入后，左栏图标显示任务状态"), footer: tr("不记录对话内容"),
					rows: append(a.agentHookRows(c, k, s), setRow{
						title: trAs("悬停显示最后的回答", "Show last reply on hover"), icon: "message-square-text",
						hint:    trAs("只读本机的会话记录，不保存、不上传", "Reads local session logs. Nothing is saved or sent"),
						tip:     trAs("支持 Claude Code、Codex 和 Antigravity。正在看的窗口不显示", "Works with Claude Code, Codex and Antigravity. The window you're viewing is skipped"),
						control: setToggle(st.FuseLastWords, func(s *store.Settings, v bool) { s.FuseLastWords = v })})},
				// 规则用到的两样：命中后推到手机、框选区域的文字识别。框选区域那里会跳过来，不能排到页底
				{title: tr("规则"), rows: []setRow{a.barkRow(c, k, s), a.localOCRRow(c, k, s)}},
				{title: trAs("工作台与专注", "Work & focus"), rows: slices.Concat(a.bossRows(c, k, s), a.focusLockRows(c, k, s, st, &changed), a.offworkRows(c, k, s, st))},
				a.shadeSection(c, k, s, st, &changed),
				a.localOCRFiles(c, k, s),
			},
			{ // 低频定制，不占「通用」首屏；卡片右键菜单底部的「自定义此菜单…」直接跳到这里
				{title: tr("卡片右键菜单"), rows: []setRow{
					{title: tr("各区显隐与顺序"), hint: tr("合并、回复关联与删除始终显示"),
						below: func() { a.menuSettings(c, k, s) }},
				}},
			},
		}},
		// 快捷键页只放按键录制（用户 2026-12-01）：划词捕获、截图、排除名单搬到「捕获」页；双击触发键留一行只读入口
		{label: "快捷键", icon: "keyboard", sections: [][]setSection{{
			{title: tr("全局快捷键"), rows: []setRow{
				{title: tr("开关面板"), hint: tr("点一下再按新组合，⌫ 清除"), control: func() { a.hotkeyField(c, k, hotkeySlots[0]) }},
				{title: tr("截图"), hidden: st.ScreenshotOff, control: func() { a.hotkeyField(c, k, hotkeySlots[1]) }},
				{title: tr("新建笔记"), control: func() { a.hotkeyField(c, k, hotkeySlots[2]) }},
				{title: tr("回一句进度"), hint: trAs("挑一句粘贴到聊天里，不按回车", "Pastes a one-line update. You press Return"), control: func() { a.hotkeyField(c, k, hotkeySlots[hotkeyProgress]) }},
				{title: tr("收成小窗"), hint: trAs("收起最前面的窗口，再按一次放回", "Shrinks the front window. Press again to restore it"), control: func() { a.hotkeyField(c, k, hotkeySlots[hotkeyMini]) }},
				{title: tr("双击触发键"), hint: tr("在「捕获 › 划词捕获」里改"), control: func() {
					if disclosure(c, k, "jump-trigger", fmt.Sprintf(tr("%s 连按两次"), modifierLabels[a.setModifier]), false) {
						a.setJump = "划词捕获"
					}
				}},
			}},
			// 分组标题已是「融合」，行上不再写说明；没有说明的行把「融合：…」放进 tip，搜「融合」仍能搜到（tip 只在有说明时显示）
			{title: tr("融合"), footer: trAs("固定：⌘1–9 切换窗口，⌘0 总览", "Fixed: ⌘1–9 switch windows, ⌘0 all windows"), rows: []setRow{
				{title: tr("进入 / 退出"), tip: tr(hotkeySlots[5].label), control: func() { a.hotkeyField(c, k, hotkeySlots[5]) }},
				{title: tr("加入前台窗口"), tip: tr(hotkeySlots[6].label), control: func() { a.hotkeyField(c, k, hotkeySlots[6]) }},
				{title: tr("移除当前窗口"), tip: tr(hotkeySlots[7].label), control: func() { a.hotkeyField(c, k, hotkeySlots[7]) }},
				{title: trAs("上一个 / 下一个应用", "Previous / next app"), hint: tr("融合开着时占用此组合键"), tip: tr(hotkeySlots[4].label) + " · " + tr(hotkeySlots[3].label), control: func() {
					ui.Row(c).Gap(6).Children(func() {
						a.hotkeyField(c, k, hotkeySlots[4])
						a.hotkeyField(c, k, hotkeySlots[3])
					})
				}},
				{title: trAs("最大化 / 还原", "Maximize / restore"), tip: tr(hotkeySlots[8].label), control: func() { a.hotkeyField(c, k, hotkeySlots[8]) }},
				{title: trAs("下一份组合", "Next set"), hint: trAs("融合开着时，按组合列表的顺序换", "Cycles saved sets while Fusion is on"), control: func() { a.hotkeyField(c, k, hotkeySlots[hotkeyNextSet]) }},
				{title: trAs("上一份组合", "Previous set"), tip: tr(hotkeySlots[hotkeyPrevSet].label), control: func() { a.hotkeyField(c, k, hotkeySlots[hotkeyPrevSet]) }},
				{title: trAs("数字键直达组合", "Jump to set by number"), hint: a.fuseDigitsHint(), tip: tr(hotkeySlots[hotkeySetDigits].label), control: func() { a.hotkeyField(c, k, hotkeySlots[hotkeySetDigits]) }},
				{title: trAs("全部蒙上 / 放开", "Cover / show all"), hint: trAs("给融合里的窗口都盖上磨砂", "Frosts every window in Fusion"), hidden: st.ShadeOff, control: func() { a.hotkeyField(c, k, hotkeySlots[hotkeyShade]) }},
				{title: tr("秒切工作台"), hint: a.bossKeyHint(), hidden: st.BossOff, control: func() { a.hotkeyField(c, k, hotkeySlots[hotkeyBoss]) }},
				{title: tr("封存当前现场"), hint: trAs("收起窗口、笔记和钉图，之后点卡片恢复", "Puts away windows, notes and pins until you restore them"), control: func() { a.hotkeyField(c, k, hotkeySlots[hotkeyScene]) }},
			}},
			{title: tr("面板内快捷键"), rows: []setRow{
				{title: tr("面板内快捷键"), hint: trn("%d 项 · 面板里长按 ⌥ 也能速查", len(settingsShortcuts())), control: func() {
					label := "展开"
					if a.setShortcutsOpen {
						label = "收起"
					}
					if button(c, s, label) {
						a.setShortcutsOpen = !a.setShortcutsOpen
					}
				}, below: func() {
					if !a.setShortcutsOpen {
						return
					}
					ui.Column(c).Gap(6).Margin(6, 0, 0, 0).Children(func() {
						for _, r := range settingsShortcuts() {
							ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
								text(c, tr(r.full), 12, 17, 400, k.fg).SingleLine().Grow(1).Basis(0)
								keycap(c, k, r.key, 0)
							})
						}
					})
				}},
			}},
		}}},
		// 捕获：把内容收进来的三种方式（划词 / 剪贴板 / 截图），截图子页签随「区域截图」开关出现
		{label: "捕获", icon: "scan-text", subs: captureSubs(st), sections: append([][]setSection{
			{
				{title: tr("双击捕获"), rows: []setRow{
					{title: tr("双击修饰键"), control: func() {
						changed = segmented(c, k, &a.setModifier, modifierLabels...) || changed
					}},
					{title: tr("双击行为"), control: func() {
						i := 0
						if st.DoubleTapCaptureOnly {
							i = 1
						}
						if segmented(c, k, &i, "划词或开关面板", "只划词") {
							cur := a.store.Settings()
							cur.DoubleTapCaptureOnly = i == 1
							_ = a.store.SetSettings(cur)
						}
					}},
					{title: tr("捕获存入"), control: func() {
						name := tr("收件箱")
						for _, sec := range a.noteSections() {
							if sec.ID == st.CaptureSection {
								name = sectionName(sec)
							}
						}
						ui.PopoverMenuButton(c, name, func(m *ui.Menu) {
							for _, sec := range a.noteSections() {
								id := sec.ID
								if id == store.SectionInbox {
									id = ""
								}
								if m.Item(sectionName(sec)).Checked(id == st.CaptureSection).Chosen() {
									cur := a.store.Settings()
									cur.CaptureSection = id
									_ = a.store.SetSettings(cur)
								}
							}
						})
					}},
				}},
				{title: tr("捕获排除"), rows: []setRow{
					{title: tr("在这些应用中不读取选区"), hint: tr("双击只开关面板"), below: func() {
						changed = a.appListEditor(c, k, s, "excluded-apps", &a.setExcluded, tr("加入当前应用")) || changed
					}},
				}},
				{title: tr("双击判定"), advanced: true, rows: []setRow{
					{title: tr("两击最大间隔"), control: func() {
						changed = sliderValue(c, k, &a.setGap, 150, 1000, 50, itoa(int(a.setGap))+"ms") || changed
					}},
				}},
				{title: tr("收件箱归类规则"), advanced: true, rows: a.fileRuleRows(c, s, st),
					footer: tr("归类满 3 次后自动记成规则")},
			},
			{
				{title: tr("剪贴板历史"), rows: []setRow{
					{title: tr("记录剪贴板历史"), control: func() {
						changed = toggle(c, s, &a.setClip) || changed
					}},
					{title: tr("暂停记录"), hint: a.clipPauseHint(st), hidden: !st.ClipboardWatch, control: func() {
						if a.now().Before(st.ClipPauseUntil) {
							if button(c, s, "立即恢复") {
								a.pauseClipboard(0)
							}
							return
						}
						ui.Row(c).Wrap().Gap(4).Children(func() {
							for _, m := range clipPauseMinutes {
								label := fmt.Sprintf(tr("%d 分"), m)
								if m >= 60 {
									label = fmt.Sprintf(tr("%d 小时"), m/60)
								}
								if button(c, s, label) {
									a.pauseClipboard(m)
								}
							}
						})
					}},
					{title: tr("保留时长"), hint: tr("置顶和已收下的不清理"), control: func() {
						if sliderValue(c, k, &retainIdx, 0, float64(len(retentionSteps)-1), 1, retain) {
							a.setRetain, changed = float64(retentionSteps[int(retainIdx)]), true
						}
					}},
					{title: trAs("单独设置", "Exceptions"), hint: trAs("这些应用按自己的时长保留", "Kept for their own duration"), hidden: len(st.ClipAppRetention) == 0, below: func() { a.retentionChips(c, k) }},
					{title: tr("含密钥的条目"), hint: secretTTLHint(st.ClipSecretTTL), control: func() {
						i := max(0, slices.Index(secretTTLModes, st.ClipSecretTTL))
						if segmented(c, k, &i, "用一次就删", "10 分钟后删", "按保留时长") {
							a.setSecretTTL(secretTTLModes[i])
						}
					}},
					{title: tr("删除历史"), hint: tr("只清未置顶的，可撤销"), control: func() {
						if button(c, s, "清除…") {
							a.confirmClearClipboard()
						}
					}},
				}},
				{title: tr("忽略的应用"), rows: []setRow{
					{title: tr("不保存这些应用的复制"), below: func() {
						changed = a.appListEditor(c, k, s, "clip-excluded-apps", &a.setClipExcluded, tr("加入当前应用")) || changed
					}},
				}},
				{title: tr("收集规则"), advanced: true, rows: []setRow{
					{title: tr("连续复制两次自动置顶"), hint: tr("10 秒内同一内容"), hidden: !st.ClipboardWatch,
						control: setToggle(!st.ClipDoubleCopyOff, func(s *store.Settings, v bool) { s.ClipDoubleCopyOff = !v })},
					{title: tr("忽略密码管理器与隐藏内容"), hidden: !st.ClipboardWatch,
						control: setToggle(!st.ClipKeepConcealed, func(s *store.Settings, v bool) { s.ClipKeepConcealed = !v })},
					{title: tr("忽略瞬时内容"), hint: tr("应用标为临时的复制"), hidden: !st.ClipboardWatch,
						control: setToggle(!st.ClipKeepTransient, func(s *store.Settings, v bool) { s.ClipKeepTransient = !v })},
				}},
			},
		}, func() [][]setSection {
			if st.ScreenshotOff { // 与 captureSubs 同源：子页签与分组同时少一项
				return nil
			}
			return [][]setSection{{
				{title: tr("截图"), rows: []setRow{
					{title: tr("截图快捷键"), control: func() { // 只跳转：录制都在「快捷键」页（用户 2026-12-01）
						key := keyLabel(st.ScreenshotKey)
						if key == "" {
							key = trAs("未设置", "Not set")
						}
						if disclosure(c, k, "jump-shot-key", key, false) {
							a.setJump = "快捷键"
						}
					}},
					{title: tr("截图时隐藏 Toskr"), hint: tr("截图里不出现 Toskr 的面板和钉图"),
						control: setToggle(st.ShotHideSelf, func(s *store.Settings, v bool) { s.ShotHideSelf = v })},
					{title: tr("截图线条颜色"), control: func() { a.crosshairControl(c, k) }},
					{title: tr("本机翻译"), hint: a.localTranslateHint(), control: func() { a.localTranslateButton(c, s) }},
				}},
			}}
		}()...)},
		// 同 Tauri TargetSection：粘贴规则 · 隐私保护 · 提示词模板（最近发送在主面板抽屉里，不在设置）
		{label: "粘贴与隐私", icon: "crosshair", subs: pasteSubs, sections: [][]setSection{
			a.pasteRuleSections(c, k, s, st),
			a.privacySections(c, k, s, st),
			a.templateSections(c, k, s),
		}},
		{label: "更多功能", icon: "blocks", subs: featureSubs(st), sections: append([][]setSection{
			{a.featureSwitches(c, k, s, st)},
			{{title: tr("AI 智能"), rows: a.aiSettingsRows(c, k, s, st, &changed)}},
			{
				{title: tr("提醒"), rows: []setRow{
					{title: tr("任务到期与账单提醒"), hint: tr("Toskr 没开时不提醒，下次打开补上"), control: setToggle(st.DueReminders, func(s *store.Settings, v bool) { s.DueReminders = v })},
					{title: tr("任务提醒方式"), hint: tr("系统通知在锁屏时也能看到"), control: func() {
						sel := max(0, slices.Index([]string{"hud", "system", "both"}, cmpOr(st.ReminderVia, "hud")))
						if segmented(c, k, &sel, tr("气泡"), tr("系统通知"), tr("两者")) {
							cur := a.store.Settings()
							cur.ReminderVia = []string{"hud", "system", "both"}[sel]
							_ = a.store.SetSettings(cur)
						}
					}},
					{title: tr("账单默认提醒"), hint: tr("不影响已有账单"), hidden: !st.SubscriptionsEnabled, control: func() {
						cur := st.BillDefaultRemind()
						ui.Row(c).Wrap().Gap(6).Children(func() {
							for _, o := range []struct {
								d     int
								label string
							}{{7, "提前 7 天"}, {3, "提前 3 天"}, {1, "提前 1 天"}, {0, "当天"}} {
								on := slices.Contains(cur, o.d)
								ch := ui.Row(c).Height(24).Padding(0, 10).Radius(12).AlignItems(ui.Center).Shrink(0).Key("bill-remind-" + itoa(o.d)).
									Role(ui.RoleCheckBox).Label(tr(o.label)).Selected(on)
								fg := k.muted
								switch {
								case on:
									ch.Background(s.primary)
									fg = gray(0.985, 1)
								case ch.Hovered():
									ch.Background(k.track)
									fg = k.fg
								default:
									ch.Background(k.track)
								}
								ch.Children(func() { text(c, tr(o.label), 11, 16, 500, fg).SingleLine() })
								if ch.Clicked() {
									next := slices.DeleteFunc(slices.Clone(cur), func(x int) bool { return x == o.d })
									if !on {
										next = append(next, o.d)
									}
									if next == nil {
										next = []int{}
									}
									a.patchSettings(func(x *store.Settings) { x.BillRemind = next })
								}
							}
						})
					}},
					{title: tr("货币符号"), control: func() {
						cur := st.Currency
						if textField(c, k, s, &cur, 64, "¥", false) {
							ns := a.store.Settings()
							ns.Currency = cur
							_ = a.store.SetSettings(ns)
						}
					}},
				}},
				{title: tr("到期快捷档"), rows: a.duePresetRows(c, k, s, st)},
			},
			{
				{title: tr("苹果日历"), rows: a.calendarSettings(c, k, s, st)},
				{title: tr("苹果提醒事项"), rows: a.remindersSettings(c, k, s, st)},
			},
		}, featureDomainSections(st, func() []setSection { return a.messageWatchSections(c, k, s, st) }, func() []setSection { return a.secretSections(c, k, s, st) })...)},
		{label: "数据与备份", icon: "database", sections: [][]setSection{a.dataSections(c, k, s)}},
		{label: "权限", icon: "shield-check", sections: [][]setSection{a.permissionSections(c, k, s, st)}},
		// 同 Tauri settingsChildSections("outcome")：使用概览 · 关于 · 诊断
		{label: "帮助与更新", icon: "info", subs: []string{"使用概览", "关于", "诊断"}, sections: [][]setSection{
			append(a.outcomeSections(c, k, s, st), a.learningSection(c, s, st)),
			a.aboutRows(c, s),
			a.diagSections(c, k, s),
		}},
	}
	// 主题自己的设置行（styleTheme.SettingsRows）排在「颜色」行之后
	if extra := themeFor(st.ColorScheme).SettingsRows(a, c, k, st); len(extra) > 0 {
		rows := &pages[0].sections[0][0].rows
		at := 1 + slices.IndexFunc(*rows, func(r setRow) bool { return r.title == tr("颜色") })
		*rows = slices.Insert(*rows, at, extra...)
	}
	a.settingsShell(c, pages)
	if changed {
		a.saveSettings()
	}
}

func (a *app) dataSections(c *ui.Context, k tokens, s settingsTokens) []setSection {
	backup := append(a.dataDirRows(c, k, s), []setRow{
		{title: tr("导出备份"), hint: tr("换电脑时用"), tip: tr("备份文件是加密的"), control: func() {
			if button(c, s, "导出…") {
				if a.store.HasBackupPassword() {
					a.exportBackup()
				} else {
					a.askBackupPassword(true)
				}
			}
		}},
		a.backupPasswordRow(c, k, s),
		a.legacyMigrationRow(c, k, s),
		{title: tr("从备份导入"), hint: tr("合并，或整份恢复"), tip: tr("合并：两边都有的保留本机的。整份恢复：换成备份里的数据，设置保留。导入前会先存一个恢复点。"), control: func() {
			if button(c, s, "选择文件…") {
				a.inspectBackup(c)
			}
		}},
	}...)
	if !released() { // 迭代期才有：排在「从旧版迁移」后面
		at := 1 + slices.IndexFunc(backup, func(r setRow) bool { return r.title == tr("从旧版迁移") })
		backup = slices.Insert(backup, at, a.mergeReleaseRow(c, s))
	}
	if p := importPreview; p != nil {
		legacy := p.Manifest.Format == store.LegacyJSONFormat
		when := clockText(p.Manifest.CreatedAt, "2006-01-02 15:04")
		snap := p.Manifest.Format == store.TauriSnapshotFormat
		switch {
		case snap:
			legacy = true // 同样只能合并
			when = tr("旧版迁移备份，只能合并")
		case legacy:
			when = tr("旧 JSON 备份（只能合并，本机已有的条目跳过）")
		default:
			when = tr("备份时间 ") + when
		}
		hint := trn("%s · 笔记 %d（新增 %d / 已有 %d）· 任务 %d · 账单 %d · 秘文 %d",
			when, p.Manifest.Counts["notes"], p.New, p.Overlap,
			p.Manifest.Counts["tasks"], p.Manifest.Counts["bills"], p.Manifest.Counts["secrets"])
		if p.MissingMedia > 0 {
			hint += trn(" · %d 张图片校验失败，将跳过", p.MissingMedia)
		}
		backup = append(backup, setRow{title: tr("待导入的备份"), hint: hint, control: func() {
			ui.Row(c).Gap(6).Children(func() {
				if !legacy && button(c, s, "整份恢复") {
					a.askReplaceBackup(p)
				}
				if button(c, s, "合并导入") {
					n, err := a.store.ImportBackup(p)
					importPreview = nil
					if err != nil {
						a.showHUD("warn", tr("导入失败：")+errText(err))
					} else {
						a.showHUD("ok", trn("已导入 %d 条笔记（导入前已写恢复点）", n))
						a.recovery = a.store.RecoveryPoints()
					}
				}
				if button(c, s, "取消") {
					importPreview = nil
				}
			})
		}})
	}
	var points []setRow
	for i := len(a.recovery) - 1; i >= 0; i-- {
		p := a.recovery[i]
		points = append(points, setRow{title: recoveryLabel(p), control: func() {
			if button(c, s, "恢复到此") {
				if err := a.store.RestoreRecoveryPoint(p); err != nil {
					a.showHUD("warn", tr("恢复失败：")+errText(err))
				} else {
					if _, _, missing := a.store.MediaStats(); missing > 0 {
						a.showHUD("warn", trn("已恢复，有 %d 张图片找不到了", missing))
					} else {
						a.showHUD("ok", tr("已恢复（恢复前的数据也存了一个恢复点）"))
					}
					a.recovery = a.store.RecoveryPoints()
				}
			}
		}})
	}
	if len(points) == 0 {
		points = []setRow{{title: tr("暂无恢复点")}}
	}
	health := cmpOr(a.health, tr("只报告，不改数据"))
	return []setSection{
		{title: tr("备份与导入"), rows: backup},
		{title: tr("定期自动备份"), rows: a.autoBackupRows(c, k, s)},
		{title: tr("恢复点"), rows: points},
		{title: tr("维护"), rows: []setRow{{title: tr("数据健康检查"), hint: health, control: func() {
			if button(c, s, "检查") {
				h := a.store.CheckHealth()
				a.health = trn("笔记 %d · 缺失图片 %d · 孤立图片 %d · 分组失联 %d", h.Notes, h.MissingMedia, h.OrphanMedia, h.OrphanSectionRefs)
			}
		}}}},
	}
}

func recoveryLabel(path string) string {
	base := filepath.Base(path) // pre-launch-<13位毫秒>-<tag>.bak
	parts := strings.SplitN(strings.TrimSuffix(strings.TrimPrefix(base, "pre-launch-"), ".bak"), "-", 2)
	var ms int64
	_, _ = fmt.Sscan(parts[0], &ms)
	tag := map[string]string{"launch": "启动", "pre-import": "导入前", "pre-restore": "恢复前"}
	label := clockText(time.UnixMilli(ms), "01-02 15:04:05")
	if len(parts) == 2 {
		label += " · " + tr(cmpOr(tag[parts[1]], parts[1]))
	}
	return label
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func (a *app) inspectBackup(c *ui.Context) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.settingsWin, Title: tr("选择备份"),
		Filters: []mygo.FileFilter{{Name: tr("Toskr 备份 / 旧 JSON"), Extensions: []string{"toskr-backup", "json", "bak"}}}})
	if err != nil || len(paths) == 0 {
		return
	}
	if head, _ := readHead(paths[0], 8); store.Sealed(head) { // TSK1 信封：Tauri 迁移保险档，要用 Tauri 的数据密钥解
		a.inspectTauriSnapshot(paths[0])
		return
	}
	a.openBackup(paths[0])
}

// inspectTauriSnapshot：解 Tauri 迁移保险档（recovery/pre-encrypt-*.bak）。取钥匙串可能弹授权，放后台。
func (a *app) inspectTauriSnapshot(path string) {
	mediaDir := store.TauriDataDir()
	if d := filepath.Dir(path); filepath.Base(d) == "recovery" {
		mediaDir = filepath.Dir(d)
	}
	go func() {
		key, err := tauriKey()
		var p *store.Preview
		if err == nil {
			p, err = a.store.InspectTauriSnapshot(path, mediaDir, key)
			clear(key)
		}
		a.onMain(func() {
			if err != nil {
				a.showHUD("warn", tr("保险档无法使用：")+errText(err))
				return
			}
			importPreview = p
		})
	}()
}

func readHead(path string, n int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b := make([]byte, n)
	k, _ := io.ReadFull(f, b)
	return b[:k], nil
}

func keyLabel(s string) string {
	return strings.NewReplacer("Cmd+", "⌘", "CmdOrCtrl+", "⌘", "Shift+", "⇧", "Alt+", "⌥", "Ctrl+", "⌃").Replace(s)
}

// secretSections 是设置「秘文」：共享密钥增删、默认密钥、密文格式、显现时长。
func (a *app) secretSections(c *ui.Context, k tokens, s settingsTokens, st store.Settings) []setSection {
	save := func(fn func(*store.Settings)) {
		cur := a.store.Settings()
		fn(&cur)
		_ = a.store.SetSettings(cur)
	}
	var keys []setRow
	for _, key := range st.SecretKeys {
		hint := tr("创建于 ") + key.CreatedAt.Format("2006-01-02")
		if key.Note != "" {
			hint = key.Note + " · " + hint
		}
		if key.ID == st.SecretDefaultKeyID {
			hint = tr("默认 · ") + hint
		}
		keys = append(keys, setRow{title: cmpOr(key.Label, tr("未命名密钥")), hint: hint, control: func() {
			ui.Row(c).Gap(6).Children(func() {
				if key.ID != st.SecretDefaultKeyID && button(c, s, "设为默认") {
					save(func(x *store.Settings) { x.SecretDefaultKeyID = key.ID })
				}
				if button(c, s, "删除") {
					a.confirmRemoveSecretKey(key)
				}
			})
		}})
	}
	keys = append(keys, setRow{title: tr("添加共享密钥"), hint: tr("和对方用同一个暗号"), below: func() {
		ui.Row(c).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
			textField(c, k, s, &a.newKeyLabel, 120, tr("给谁 / 场景"), false)
			textField(c, k, s, &a.newKeyPass, 200, trAs("共享密钥", "Shared key"), true)
			textField(c, k, s, &a.newKeyNote, 160, tr("备注（可选）"), false)
			if button(c, s, "添加") {
				if strings.TrimSpace(a.newKeyPass) == "" {
					a.showHUD("ok", tr("密钥不能为空"))
					return
				}
				key := store.SecretKey{ID: fmt.Sprintf("k%d", time.Now().UnixNano()), Label: strings.TrimSpace(a.newKeyLabel),
					Passphrase: a.newKeyPass, Note: strings.TrimSpace(a.newKeyNote), CreatedAt: time.Now()}
				save(func(x *store.Settings) {
					x.SecretKeys = append(x.SecretKeys, key)
					if x.SecretDefaultKeyID == "" {
						x.SecretDefaultKeyID = key.ID
					}
				})
				a.newKeyLabel, a.newKeyPass, a.newKeyNote = "", "", ""
			}
		})
	}})
	style := 0
	for i, o := range secretcodec.StyleOptions {
		if string(o.Value) == st.SecretCipherStyle {
			style = i
		}
	}
	var styleLabels []string
	for _, o := range secretcodec.StyleOptions {
		styleLabels = append(styleLabels, o.ShortLabel)
	}
	reveal := float64(st.SecretRevealMs) / 1000
	revealLabel := tr("不自动")
	if reveal > 0 {
		revealLabel = fmt.Sprintf("%ds", int(reveal))
	}
	return []setSection{
		{title: tr("共享密钥"), rows: keys},
		{title: tr("收发"), rows: []setRow{
			{title: tr("默认密文格式"), hint: tr("对方自动识别"), control: func() {
				if segmented(c, k, &style, styleLabels...) {
					save(func(x *store.Settings) { x.SecretCipherStyle = string(secretcodec.StyleOptions[style].Value) })
				}
			}},
			{title: tr("显现时长"), hint: tr("到时自动遮回"), control: func() {
				if sliderValue(c, k, &reveal, 0, 60, 1, revealLabel) {
					save(func(x *store.Settings) { x.SecretRevealMs = int(reveal) * 1000 })
				}
			}},
		}},
	}
}

var themeNames = []string{"system", "light", "dark"}

// playCaptureSound 捕获成功的提示音（系统 Tink；音效关闭或隐身时不响）。
func (a *app) playCaptureSound() {
	if st := a.store.Settings(); st.SoundOff || st.Stealth || a.panel == nil {
		return
	}
	_ = exec.Command("/usr/bin/afplay", "-v", "0.4", "/System/Library/Sounds/Tink.aiff").Start()
}

// themeHint：「主题」行的说明。
func themeHint(scheme string) string {
	if isTheme(scheme) {
		return tr(themeFor(scheme).Hint())
	}
	return tr("Platinum 为 Mac OS 9 经典外观")
}

// schemeHint：「颜色」行的说明（各颜色都跟随「模式」，目前无需说明）。
func schemeHint(string) string { return "" }

// setStyleTheme 切换界面风格：id 是主题 ID，"" = 现代。离开现代前记下当前颜色，切回现代时恢复。
func (a *app) setStyleTheme(id string) {
	v := a.store.Settings()
	cur := ""
	if isTheme(v.ColorScheme) {
		cur = v.ColorScheme
	}
	if id == cur || (id != "" && !isTheme(id)) {
		return
	}
	if cur == "" {
		v.LastColorScheme = v.ColorScheme
	}
	if id == "" {
		v.ColorScheme, v.LastColorScheme = v.LastColorScheme, ""
	} else {
		v.ColorScheme = id
	}
	_ = a.store.SetSettings(v)
	applyAppearance(v)
	a.invalidateAll()
}

// invalidateAll 让所有已开窗口按新外观重绘（配色方案 / 卡片密度）。
// captureSubs：「捕获」页的子页签；「截图」只在开启区域截图时有。settingsView 的分组与命令面板的跳转表都按它生成，不各写一份。
func captureSubs(st store.Settings) []string {
	subs := []string{"划词捕获", "剪贴板"}
	if !st.ScreenshotOff {
		subs = append(subs, "截图")
	}
	return subs
}

// setZoom：换界面缩放档位（百分比）。先存设置，面板按新的窗口宽重摆（宽按内容宽记，见 panelSize）。
func (a *app) setZoom(pct int) {
	a.patchSettings(func(x *store.Settings) {
		x.UIZoom = pct
		if pct == 100 {
			x.UIZoom = 0
		}
	})
	diag.Push("界面缩放: %d%%", pct)
	if a.panel != nil && !a.edgeHidden {
		st := a.store.Settings()
		if a.fuse != nil { // 融合时面板宽度由融合框按新的缩放重算
			a.fuseApplyPanel()
		} else if a.panel.IsVisible() && (!st.FreeMove || a.docked) {
			a.placePanel()
		} else if !a.hbar() { // 自由移动 / 隐藏着：位置不动，只换宽；隐藏着的非自由面板唤出时会重摆
			w, _ := panelSize(st)
			b := a.panel.Bounds()
			a.applySizeLimits()
			a.edgeMachineUntil = time.Now().Add(250 * time.Millisecond)
			a.panel.SetBounds(mygo.Rectangle{X: b.X, Y: b.Y, Width: w, Height: b.Height})
		}
	}
	for _, p := range a.panes {
		if p.win != nil {
			p.win.Invalidate()
		}
	}
	a.invalidateAll()
}

// zoomKeys：面板和设置窗内 ⌘+ / ⌘− 沿界面缩放档位走一档，⌘0 复位 100%，HUD 报当前档。
// 详情窗不接：那里 ⌘+ / ⌘− 是详情字号（看图层里是图片缩放）。
func (a *app) zoomKeys(c *ui.Context) {
	dir := 0
	switch {
	case c.Shortcut(ui.Cmd, ui.KeyEqual):
		dir = 1
	case c.Shortcut(ui.Cmd, ui.KeyMinus):
		dir = -1
	case c.Shortcut(ui.Cmd, ui.Key0):
	default:
		return
	}
	cur := int(a.store.Settings().Zoom()*100 + 0.5)
	next := 100
	if dir != 0 {
		i := max(0, slices.Index(store.ZoomLevels, cur))
		next = store.ZoomLevels[min(max(i+dir, 0), len(store.ZoomLevels)-1)]
	}
	if next != cur {
		a.setZoom(next)
	}
	a.showHUD("info", tr("界面缩放")+" "+itoa(next)+"%")
}

func (a *app) invalidateAll() {
	for _, w := range []*mygo.Window{a.panel, a.hud, a.detailWin, a.settingsWin} {
		if w != nil {
			w.Invalidate()
		}
	}
}

func (a *app) clipPauseHint(st store.Settings) string {
	if a.now().Before(st.ClipPauseUntil) {
		return fmt.Sprintf(tr("已暂停，%s 恢复"), clockText(st.ClipPauseUntil, "15:04"))
	}
	return tr("到点自动恢复")
}

// pctSlider：0–1 的比例设置用百分比滑块编辑；改卡片不透明度后重新应用外观。
func (a *app) pctSlider(c *ui.Context, k tokens, cur float64, lo, hi, step float64, set func(*store.Settings, float64)) func() {
	return func() {
		v := math.Round(cur * 100)
		if sliderValue(c, k, &v, lo, hi, step, fmt.Sprintf("%d%%", int(v))) {
			st := a.store.Settings()
			set(&st, v/100)
			_ = a.store.SetSettings(st)
			applyAppearance(st)
			a.invalidateAll()
		}
	}
}

func shotHint(st store.Settings) string {
	if st.ScreenshotOff {
		return tr("截图后可标注、钉住、识别文字")
	}
	return tr("需要「屏幕录制」权限")
}

var secretKeyAsk = func(title, msg string) bool { // 测试替换；Dialog.Message 阻塞，调用方在后台 goroutine
	return confirmAsk(confirmSpec{icon: "key-round", danger: true, title: title, body: msg, ok: tr("删除")})
}

// confirmRemoveSecretKey 同 Tauri removeKey：先说明会锁住几条秘文，确认后删；默认密钥被删则改用剩下的第一把。
func (a *app) confirmRemoveSecretKey(key store.SecretKey) {
	n := 0
	for _, x := range a.store.Secrets() {
		if x.KeyID == key.ID {
			n++
		}
	}
	name := cmpOr(key.Label, tr("未命名"))
	msg := fmt.Sprintf(tr("确定删除密钥「%s」？"), name)
	if n > 0 {
		msg = trn("有 %d 条秘文用「%s」加解密，删除后这些卡片将变为锁定态（用相同密钥文本重新添加可救回）。确定删除？", n, name)
	}
	win := a.settingsWin // 先取出：确认框开着时换配色会重建设置窗
	go func() {
		if !secretKeyAsk(tr("删除秘文密钥"), msg) {
			return
		}
		do := func() {
			cur := a.store.Settings()
			cur.SecretKeys = slices.DeleteFunc(slices.Clone(cur.SecretKeys), func(y store.SecretKey) bool { return y.ID == key.ID })
			if cur.SecretDefaultKeyID == key.ID {
				cur.SecretDefaultKeyID = ""
				if len(cur.SecretKeys) > 0 {
					cur.SecretDefaultKeyID = cur.SecretKeys[0].ID
				}
			}
			_ = a.store.SetSettings(cur)
			a.redrawSettings()
		}
		if win != nil {
			win.Update(do)
		} else {
			a.onMain(do)
		}
	}()
}

// 默认间隔和按应用记忆的间隔共用档位。应用跟随全局时，修改默认值会即时生效。
func (a *app) pasteStepRows(c *ui.Context, k tokens, s settingsTokens, st store.Settings) []setRow {
	var rows []setRow
	for _, app := range []struct{ bundle, name string }{
		{"", "多段粘贴间隔"},
		{macos.ClaudeDesktop, "Claude"},
		{"com.openai.codex", "Codex"},
		{"com.tencent.xinWeChat", "微信"},
	} {
		ms, fallback := st.PasteStepByApp[app.bundle], "跟随全局"
		row := setRow{title: tr(app.name)}
		if app.bundle == "" {
			ms, fallback = st.PasteStepMs, "自动"
			row.hint = tr("多图默认间隔 0.6 秒")
			row.tip = tr("文字与每张图分别粘贴，段与段之间等待这段时间让目标应用接收上一段。图片在目标里顺序错乱或缺图时，换成更慢的一档。")
		}
		row.control = func() {
			opts := []opt{{"0", fallback}}
			for i, label := range []string{"快 0.2 秒", "标准 0.35 秒", "慢 0.6 秒", "很慢 1 秒"} {
				opts = append(opts, opt{itoa(store.PasteStepOptions[i]), label})
			}
			if !slices.Contains(store.PasteStepOptions, ms) {
				ms = 0
			}
			ruleSelect(c, k, s, "paste-gap-"+app.bundle, opts, itoa(ms), false, func(v string) {
				n, _ := strconv.Atoi(v)
				a.patchSettings(func(x *store.Settings) {
					if app.bundle == "" {
						x.PasteStepMs = n
					} else {
						x.SetPasteStepFor(app.bundle, n)
					}
				})
			})
		}
		rows = append(rows, row)
	}
	return rows
}

// mergeReleaseRow：迭代期才有的「并入正式版」（merge_release.go）。
func (a *app) mergeReleaseRow(c *ui.Context, s settingsTokens) setRow {
	return setRow{title: tr("并入正式版"), hint: tr("把新增内容补进正式版，可反复执行"), control: func() {
		if button(c, s, "并入…") {
			a.mergeToRelease()
		}
	}}
}

// agentHookStates：各工具的接入情况。读的是对方的配置文件（几十 KB），设置页每帧都画，缓存两秒。
var agentStateCache struct {
	at    time.Time
	v     map[string]int
	heard map[string]int64 // 设置页用到时才读，跟着 v 一起过期
}

func agentHookStates() map[string]int {
	if agentStateCache.v == nil || time.Since(agentStateCache.at) > 2*time.Second {
		v := map[string]int{}
		for i := range agentKinds {
			v[agentKinds[i].id] = agentKinds[i].state()
		}
		agentStateCache.v, agentStateCache.heard, agentStateCache.at = v, nil, time.Now()
	}
	return agentStateCache.v
}

// agentHookRows：设置 › 窗口与外观 › 融合 的几行——每个工具一行，接入情况在右侧：
// 没装是灰胶囊，没接是「接入」，接过的旧版是「更新」；配置写好但还没收到过上报是灰胶囊「等第一次上报」，收到过才是绿胶囊「已接入」，都带文字链「移除」。
func (a *app) agentHookRows(c *ui.Context, k tokens, s settingsTokens) []setRow {
	states := agentHookStates()
	if agentStateCache.heard == nil {
		agentStateCache.heard = agentHeard()
	}
	rows := make([]setRow, 0, len(agentKinds))
	for i := range agentKinds {
		ak := &agentKinds[i]
		st := states[ak.id]
		row := setRow{title: ak.name, icon: "bot"}
		if st == agentOff || st == agentOn {
			switch ak.id {
			case "claude":
				row.hint = trAs("悬停图标查看任务和时长", "Hover the icon for tasks and runtime")
			case "codex":
				row.hint = trAs("接入后在 Codex 运行 /hooks 确认", "After connecting, run /hooks in Codex to confirm")
			}
		}
		heard := agentStateCache.heard[ak.id] == agentHeardYes
		if st == agentOn {
			switch {
			case heard:
				row.hint = trAs("悬停图标查看任务和时长", "Hover the icon for tasks and runtime")
			case ak.note != "":
				row.hint = tr(ak.note)
			default:
				row.hint = trAs("新开一个会话，发一句话就会上报", "Start a new session and send a message")
			}
		}
		row.control = func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				switch st {
				case agentAbsent:
					mutedPill(c, k, tr("未安装"))
				case agentOff:
					if button(c, s, "接入") {
						a.agentHookToggle(ak, true)
					}
				case agentStale:
					if button(c, s, "更新") {
						a.agentHookToggle(ak, true)
					}
				case agentOn:
					pill := ui.Box(c)
					tipOf(c, pill, ak.wrote())
					pill.Children(func() {
						if heard {
							grantedPill(c, k, tr("已接入"))
						} else {
							mutedPill(c, k, trAs("等第一次上报", "Waiting for first report"))
						}
					})
					if linkButton(c, k, "agent-remove-"+ak.id, tr("移除")) {
						a.agentHookToggle(ak, false)
					}
				}
			})
		}
		rows = append(rows, row)
	}
	return rows
}

// mutedPill：中性状态胶囊（如「未安装」），与 grantedPill 同尺寸，不带状态色。
func mutedPill(c *ui.Context, k tokens, label string) {
	ui.Row(c).Height(24).Padding(0, 8).Radius(12).Background(k.track).AlignItems(ui.Center).Children(func() {
		text(c, label, 11, 16, 500, k.muted).SingleLine()
	})
}

// agentHookToggle：用户点了接入 / 更新 / 移除。
func (a *app) agentHookToggle(k *agentKind, on bool) {
	var err error
	if on {
		err = k.install()
	} else {
		if err = k.remove(); err == nil {
			agentForget(k.id)
		}
	}
	agentStateCache.v = nil
	switch {
	case err != nil:
		diag.Push("钩子: %s 的配置没能改：%v", k.name, err)
		a.showHUD("warn", fmt.Sprintf(tr("没能改 %s 的配置"), k.name))
	case on:
		diag.Push("钩子: 已接入 %s（%d 个事件）", k.name, len(k.events))
		if k.note != "" {
			a.showHUD("info", fmt.Sprintf(tr("%s 还差一步"), k.name)+"："+tr(k.note))
		} else {
			a.showHUD("ok", fmt.Sprintf(tr("已接入 %s，新开的会话生效"), k.name))
		}
	default:
		diag.Push("钩子: 已移除 %s 的钩子", k.name)
		a.showHUD("ok", fmt.Sprintf(tr("已移除 %s 的钩子"), k.name))
	}
}
