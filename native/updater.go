package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 应用更新（同 Tauri updater.ts silentUpdateFlow + 设置「关于」）：启动 8 秒后检查一次，之后每 30 分钟；
// 自动安装开着就后台下载、下次启动生效；否则右上角气泡「发现新版本 · 点击查看」并在标题栏亮「更新」。
// 同一版本只处理一次。手动检查走设置页：发现新版先给「下载并安装」，完成后自动重启。

const (
	repoURL         = "https://github.com/kristalderoyysi54/toskr"
	updateFirstWait = 8 * time.Second
	updateEvery     = 30 * time.Minute
)

type updateState struct {
	avail       *mygo.Update // 已发现、尚未安装的新版本
	handled     string       // 已处理过的版本（静默检查去重）
	checking    bool
	installing  bool
	progress    int   // 0–100
	dlDone      int64 // 本次下载已下 / 总字节（mygo 的进度回调；增量包失败改下整包时总数会变、从 0 重来）
	dlTotal     int64
	dlFellBack  bool // 增量包没用上，正在下完整包
	installed   bool
	pendingOpen bool // 新版本气泡可点：点了打开更新对话框
	dialogOpen  bool // 面板内更新对话框（同 Tauri UpdateDialog）

	notes        []relNote // 发版说明（update_notes.go），从新到旧
	notesFor     string    // 已为哪个版本读过说明
	notesLoading bool
	dlDelta      int64  // 本机版本到新版的增量包大小（update_notes.go updateDownload），0 = 没有
	dlFull       int64  // 新版完整包大小，0 = 不知道
	skipped      string // 「跳过此版本」记下的版本
	skipLoaded   bool
	md, mdPrev   markdown.Options // 最新版 / 更早版本说明的 Markdown 视图

	news        []relNote // 更新后首次启动：本版（及跨过的各版）说明，非空即可打开「新版本内容」
	newsFrom    string    // 更新前的版本
	newsOpen    bool      // 「新版本内容」对话框开着（与更新对话框共用一个浮层，优先显示）
	newsPending bool      // 「已更新到 vX」气泡可点：点了打开「新版本内容」
}

// 测试替换
var (
	updaterEnabled = mygo.Updater.Enabled
	updaterCheck   = func(ctx context.Context) (*mygo.Update, error) { return mygo.Updater.Check(ctx) }
	updateInstall  = func(ctx context.Context, up *mygo.Update, progress func(done, total int64)) error {
		return up.Install(ctx, progress)
	}
	relaunch       = mygo.App.Relaunch
	currentVersion = mygo.App.Version
	openLink       = func(u string) { _ = exec.Command("/usr/bin/open", u).Start() }
)

func (a *app) startUpdateChecks() {
	go func() {
		time.Sleep(updateFirstWait)
		if a.checkWhatsNew() { // 刚更新过：先给「新版本内容」气泡，第一次更新检查顺延一轮，不让两条气泡互相顶掉
			time.Sleep(updateEvery)
		}
		for {
			a.silentUpdate()
			time.Sleep(updateEvery)
		}
	}()
}

// silentUpdate 在后台 goroutine 里调用。
func (a *app) silentUpdate() {
	st := a.store.Settings()
	if !st.AutoCheckOn() || !updaterEnabled() {
		return
	}
	up, err := updaterCheck(context.Background())
	if err != nil || up == nil {
		if err != nil {
			diag.Push("更新: 静默检查失败 %v", err)
		}
		return
	}
	done := make(chan bool, 1)
	a.onMain(func() {
		dup := up.Version == a.upd.handled
		a.upd.handled = up.Version
		if !dup && !st.AutoInstallUpdate && up.Version == a.skippedVersion() { // 跳过的版本不提醒（自动安装不受影响）
			diag.Push("更新: v%s 已跳过，不提醒", up.Version)
			dup = true
		}
		done <- dup
	})
	if <-done {
		return
	}
	diag.Push("更新: 发现 v%s auto=%v", up.Version, st.AutoInstallUpdate)
	if st.AutoInstallUpdate {
		err := updateInstall(context.Background(), up, nil)
		a.onMain(func() {
			if err != nil {
				a.showHUD("warn", tr("自动更新失败：")+errText(err))
				return
			}
			a.upd.installed = true
			a.showHUD("ok", fmt.Sprintf(tr("已更新到 v%s · 重启应用后生效"), up.Version))
		})
		return
	}
	a.onMain(func() {
		a.upd.avail = up
		a.loadNotes(up.Version)
		a.showHUD("info", fmt.Sprintf(tr("发现新版本 v%s · 点击查看"), up.Version))
		a.upd.pendingOpen, a.upd.newsPending = true, false // hudOpen 点气泡时打开更新对话框
	})
}

// openUpdate：标题栏「更新」/ 新版本气泡 → 面板内更新对话框（同 Tauri setUpdateDialogOpen）。
func (a *app) openUpdate() {
	a.upd.pendingOpen = false
	if a.upd.avail == nil {
		return
	}
	a.loadNotes(a.upd.avail.Version)
	a.upd.dialogOpen, a.upd.newsOpen = true, false // 两者共用浮层：要看更新就先收起「新版本内容」
	if a.panel != nil && !a.panel.IsVisible() {
		a.showPanel()
	}
}

// checkUpdate：设置里手动检查（不经静默去重）。
func (a *app) checkUpdate() {
	if a.upd.checking || a.upd.installing {
		return
	}
	a.upd.checking, a.updateMsg = true, tr("检查中…")
	go func() {
		up, err := updaterCheck(context.Background())
		a.onMain(func() {
			a.upd.checking = false
			switch {
			case errors.Is(err, mygo.ErrUpdatesDisabled):
				a.updateMsg = tr("此构建未启用自动更新（开发构建或安装位置不可写）")
			case err != nil && strings.Contains(err.Error(), "no release is published"): // mygo internal/update.ErrNotPublished
				a.upd.avail, a.updateMsg = nil, tr("还没有发布原生版更新，当前即最新")
			case err != nil:
				a.updateMsg = tr("检查失败：") + errText(err)
			case up == nil:
				a.upd.avail, a.updateMsg = nil, tr("已是最新版本")
			default:
				a.upd.avail, a.updateMsg = up, fmt.Sprintf(tr("发现新版本 v%s"), up.Version)
				a.loadNotes(up.Version)
			}
			a.redrawSettings()
		})
	}()
}

// installUpdate：下载并安装，完成后自动重启（同 Tauri「n% · 完成后自动重启」）。
func (a *app) installUpdate() {
	up := a.upd.avail
	if up == nil || a.upd.installing {
		return
	}
	a.upd.installing, a.upd.progress = true, 0
	a.upd.dlDone, a.upd.dlTotal, a.upd.dlFellBack = 0, 0, false
	go func() {
		err := updateInstall(context.Background(), up, func(done, total int64) {
			if total > 0 {
				a.onMain(func() {
					if a.upd.dlTotal > 0 && total != a.upd.dlTotal && !a.upd.dlFellBack {
						a.upd.dlFellBack = true
						diag.Push("更新: 增量包没用上，改下完整包 %d 字节", total)
					}
					a.upd.progress, a.upd.dlDone, a.upd.dlTotal = int(done*100/total), done, total
					a.redrawSettings()
				})
			}
		})
		a.onMain(func() {
			a.upd.installing = false
			if err != nil {
				diag.Push("更新: 安装失败 %v", err)
				a.updateMsg = tr("安装失败：") + errText(err)
				a.showHUD("warn", a.updateMsg)
				a.redrawSettings()
				return
			}
			diag.Push("更新: v%s 已就绪，重启", up.Version)
			relaunch()
		})
	}()
}

// updatePill：有新版本时标题栏亮「更新」（同 Tauri 头部 ArrowUpCircle 胶囊），无更新不占位。
func (a *app) updatePill(c *ui.Context, k tokens) {
	if a.upd.avail == nil {
		return
	}
	p := stok(c).primary
	b := ui.Row(c).Height(20).Padding(0, 8).Gap(4).Radius(10).Background(p.Alpha(0.1)).Border(1, p.Alpha(0.4)).AlignItems(ui.Center).
		Role(ui.RoleButton).Label(tr("更新")).Key("update-pill")
	if b.Hovered() {
		b.Background(p.Alpha(0.15))
	}
	b.Children(func() {
		licon(c, "circle-arrow-up", 12, p)
		text(c, tr("更新"), 10, 14, 500, p)
	})
	if b.Clicked() {
		a.openUpdate()
	}
}

// aboutRows：设置「关于」+「链接」（同 Tauri SettingsView About）。
func (a *app) aboutRows(c *ui.Context, s settingsTokens) []setSection {
	st := a.store.Settings()
	save := func(fn func(*store.Settings)) {
		cur := a.store.Settings()
		fn(&cur)
		_ = a.store.SetSettings(cur)
	}
	hint := cmpOr(a.updateMsg, tr("原生界面"))
	if up := a.upd.avail; up != nil && !a.upd.installing && !strings.HasPrefix(a.updateMsg, tr("安装失败：")) {
		hint = fmt.Sprintf(tr("发现新版本 v%s"), up.Version) // 后台静默发现时 updateMsg 为空
		if size := a.updSizeText(false); size != "" {
			hint += " · " + size
		}
	}
	ver := setRow{title: appName() + " " + mygo.App.Version(), hint: hint, control: func() {
		switch {
		case a.upd.installing:
			text(c, cmpOr(a.updBytesText(), fmt.Sprintf("%d%%", a.upd.progress))+tr(" · 完成后自动重启"), 11, 16, 400, tok(c).muted).FontFeatures("tnum")
		case a.upd.avail != nil:
			if button(c, s, "下载并安装") {
				a.installUpdate()
			}
		default:
			label := "检查更新"
			if a.upd.checking {
				label = "检查中…"
			}
			if button(c, s, label) {
				a.checkUpdate()
			}
		}
	}}
	rows := []setRow{ver}
	if a.upd.avail != nil {
		rows = append(rows, setRow{title: tr("本次更新内容"), hint: a.notesHint(), control: func() {
			if button(c, s, "查看") {
				a.openUpdate()
			}
		}})
	}
	auto, inst := st.AutoCheckOn(), st.AutoInstallUpdate
	rows = append(rows,
		setRow{title: tr("自动检查更新"), control: func() {
			if toggle(c, s, &auto) {
				save(func(x *store.Settings) { x.AutoCheckUpdate = &auto })
			}
		}},
		setRow{title: tr("自动安装更新"), hint: tr("下次启动时生效"), control: func() {
			if toggle(c, s, &inst) {
				save(func(x *store.Settings) { x.AutoInstallUpdate = inst })
			}
		}},
		a.linkRow(c, s, "更新日志", "所有版本", repoURL+"/releases"),
	)
	return []setSection{
		{title: tr("关于"), rows: rows},
		{title: tr("链接"), rows: []setRow{a.linkRow(c, s, "项目主页", "GitHub", repoURL), a.linkRow(c, s, "报告 Bug", "提 Issue", repoURL+"/issues/new"), a.privacyRow(c, s)}},
	}
}

// privacyFacts：「隐私与安全」展开后的几条，每条一句。改之前先核对代码：联网的只有 AI、手机推送（Bark）、
// 检查更新、汇率、链接预览；前两项发出用户内容，后三项只取数据。数据文件加密见 store 的 TSK1 信封。
var privacyFacts = [][2]string{
	{"lock", "数据文件是加密的"},
	{"monitor", "Toskr 没有自己的服务器"},
	{"sparkles", "用 AI 或手机推送时，内容只发给你设置的服务"},
	{"refresh-cw", "检查更新、汇率和链接预览会联网，不带你的内容"},
	{"clipboard-list", "剪贴板历史可在「捕获」里关闭"},
}

// privacyRow：关于页「链接」里的「隐私与安全」——设置行里不讲实现，想知道的人在这里一处看完，点开才展开。
func (a *app) privacyRow(c *ui.Context, s settingsTokens) setRow {
	label := "查看"
	if a.aboutPrivacy {
		label = "收起"
	}
	r := setRow{title: tr("隐私与安全"), foldBelow: true, control: func() {
		if button(c, s, label) {
			a.aboutPrivacy = !a.aboutPrivacy
		}
	}}
	if a.aboutPrivacy {
		r.below = func() {
			k := tok(c)
			ui.Column(c).Gap(8).Padding(2, 0, 4, 0).Children(func() {
				for _, f := range privacyFacts {
					ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
						licon(c, f[0], 14, k.muted)
						text(c, tr(f[1]), 12, 18, 400, k.fg).Wrap()
					})
				}
			})
		}
	}
	return r
}

func (a *app) linkRow(c *ui.Context, s settingsTokens, title, value, url string) setRow {
	return setRow{title: tr(title), control: func() {
		if button(c, s, value) {
			openLink(url)
		}
	}}
}

// notesHint：设置「本次更新内容」的一行摘要。
func (a *app) notesHint() string {
	md := ""
	if len(a.upd.notes) > 0 {
		md = a.upd.notes[0].text()
	} else if a.upd.avail != nil {
		md = a.upd.avail.Notes
	}
	if s := notesSummary(md); s != "" {
		return s
	}
	if a.upd.notesLoading {
		return tr("正在读取更新说明…")
	}
	return tr("常规改进与问题修复。")
}

var updNotesMax float32 = 380 // 说明区最高（截图测试放开看全文）

// tlNode：更新对话框时间线上的一个版本。
type tlNode struct {
	version, label, body string
	date                 time.Time
	latest, loading      bool
}

// updateNodes：最新 → 中间各版 → 上一版本 / 当前版本。没读到发版说明时只有「最新」（清单说明）和「当前」。
func (a *app) updateNodes(up *mygo.Update, cur string) (nodes []tlNode, more bool) {
	if len(a.upd.notes) == 0 {
		body := strings.TrimSpace(up.Notes)
		if body == "" && !a.upd.notesLoading {
			body = tr("常规改进与问题修复。")
		}
		nodes = append(nodes, tlNode{version: up.Version, label: tr("最新"), body: body, date: up.Date, latest: true, loading: a.upd.notesLoading})
	}
	for i, n := range a.upd.notes {
		t := tlNode{version: n.Version, body: n.text(), date: n.Date, latest: i == 0}
		switch {
		case i == 0:
			t.label = tr("最新")
		case cmpVer(n.Version, cur) == 0:
			t.label = tr("当前版本")
		case i == 1:
			t.label = tr("上一版本")
		}
		nodes = append(nodes, t)
	}
	last := nodes[len(nodes)-1].version
	more = len(a.upd.notes) == maxNoteVersions && cmpVer(last, cur) > 0
	if cur != "" && cmpVer(last, cur) != 0 {
		nodes = append(nodes, tlNode{version: cur, label: tr("当前版本")})
	}
	return nodes, more
}

// updMD：时间线里说明的 Markdown 外观——12 号字，小节标题降为灰色小标签；更早的版本整体降一级。
func updMD(o *markdown.Options, k tokens, link ui.Color, older bool) *markdown.Options {
	fg, strong := k.fg.Alpha(0.85), k.fg
	if older {
		fg, strong = k.muted, k.fg.Alpha(0.75)
	}
	th := &markdown.Theme{FontSize: 12, Font: fontSans, CodeFont: fontMono, LineHeight: 1.5, Text: fg, Muted: k.muted, Strong: strong, Link: link,
		Code: strong, CodeBackground: k.fg.Alpha(0.06), BlockSpacing: 0.5, ItemSpacing: 0.25, ListIndent: 1.3}
	for i := range th.Headings {
		th.Headings[i] = markdown.HeadingStyle{Size: 0.92, Weight: 600, Color: k.muted, Top: 0.9, Bottom: 0.3}
	}
	o.Theme, o.OnLink = th, openLink
	return o
}

// updateDialog（对比稿 C · 时间线）：标题与「从 vA 更新到 vB」→ 各版本说明串成时间线（最新实心点）→
// 全宽「下载并安装」+ 稍后 · 跳过此版本 · 在 GitHub 查看。下载中不可取消，点遮罩 / 稍后关闭。
func (a *app) updateDialog(c *ui.Context, k tokens) {
	up := a.upd.avail
	news := a.upd.newsOpen && len(a.upd.news) > 0
	if !news && (!a.upd.dialogOpen || up == nil) {
		return
	}
	w, h := c.Size()
	var act func()
	defer func() {
		if act != nil {
			act()
		}
	}()
	closeIt := func() {
		if news {
			a.upd.newsOpen = false
		} else if !a.upd.installing {
			a.upd.dialogOpen = false
		}
	}
	cur := currentVersion()
	p := stok(c).primary
	title, icon := tr("软件更新"), "circle-arrow-up"
	var nodes []tlNode
	var more bool
	var sub string
	if news {
		title, icon = fmt.Sprintf(tr("已更新到 v%s"), cur), "sparkles"
		nodes, more = newsNodes(a.upd.news, a.upd.newsFrom)
		sub = fmt.Sprintf(tr("从 v%s 更新而来，以下是新内容"), a.upd.newsFrom)
	} else {
		nodes, more = a.updateNodes(up, cur)
		newer := 0
		for _, n := range a.upd.notes {
			if cmpVer(n.Version, cur) > 0 {
				newer++
			}
		}
		sub = fmt.Sprintf(tr("将从 v%s 更新到 v%s"), cur, up.Version)
		if newer > 1 {
			sub = trn("将从 v%s 更新到 v%s，包含 %d 个版本", cur, up.Version, newer)
		}
	}
	ui.Overlay(c, func() {
		dim := ui.Box(c).Absolute().Left(0).Top(0).Size(w, h).Background(ui.RGBA(0, 0, 0, 0.3)).Key("update-dim") // token-exception: 浮层遮罩
		if dim.Clicked() {
			act = closeIt
		}
		dw := min(w-32, 340)
		// 居中交给布局（不量上一帧高度：说明读到后高度会变，量高度居中会让对话框跳位、点击落空）
		center := ui.Column(c).Absolute().Left(0).Top(0).Size(w, h).Padding(16, 0).Justify(ui.Center).AlignItems(ui.Center).PassThrough()
		center.Children(func() {
			box := floatSurface(ui.Column(c).Width(dw).Radius(12).
				Role(ui.RoleDialog).Label(title).Key("update-dialog"), k)
			box.Transition(ui.ElementTransition{Animation: &springSnappy, Enter: &ui.Motion{Scale: 0.94, Y: 8}})
			box.Children(func() {
				ui.Column(c).Padding(16, 16, 0, 16).Gap(12).Children(func() {
					ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
						ui.Box(c).Size(32, 32).Radius(rr(8)).Background(p.Alpha(0.1)).Center().Children(func() { licon(c, icon, 16, p) })
						ui.Column(c).Grow(1).Basis(0).Gap(1).Children(func() {
							text(c, title, 13, 18, 600, k.fg)
							text(c, sub, 11, 16, 400, k.muted).Wrap()
							if size := a.updSizeText(true); size != "" && !news {
								ui.Row(c).Gap(4).AlignItems(ui.Center).Key("update-size").Children(func() {
									licon(c, "download", 11, k.muted)
									text(c, size, 11, 16, 400, k.muted).FontFeatures("tnum")
								})
							}
						})
					})
					ui.Scroll(c).MaxHeight(min(max(h-200, 120), updNotesMax)).Scrollbars(false).Key("update-notes").Children(func() {
						ui.Column(c).Padding(0, 0, 4, 0).Children(func() {
							for i, n := range nodes {
								a.timelineNode(c, k, p, n, i == len(nodes)-1)
								if more && i == len(nodes)-2 {
									ui.Row(c).Padding(0, 0, 14, 19).Children(func() {
										if updLink(c, k, "update-older", tr("更早的版本见 GitHub")) {
											openLink(repoURL + "/releases")
										}
									})
								}
							}
						})
					})
				})
				ui.Column(c).Padding(12, 16, 14, 16).Gap(8).Children(func() {
					if news {
						if updPrimary(c, k, tr("好的"), p) {
							act = closeIt
						}
						ui.Row(c).Justify(ui.Center).Children(func() {
							if updLink(c, k, "update-gh", tr("在 GitHub 查看")) {
								act = func() { openLink(repoURL + "/releases/tag/v" + cur) }
							}
						})
						return
					}
					if a.upd.installing {
						ui.Row(c).Children(func() {
							label := tr("下载中，完成后自动重启")
							if a.upd.dlFellBack {
								label = tr("增量包不可用，改下完整包")
							}
							text(c, label, 11, 16, 400, k.muted).Grow(1)
							text(c, cmpOr(a.updBytesText(), fmt.Sprintf("%d%%", a.upd.progress)), 11, 16, 400, k.muted).FontFeatures("tnum")
						})
						ui.Box(c).Height(4).Radius(2).Background(k.track).Children(func() {
							ui.Box(c).Absolute().Left(0).Top(0).Height(4).Width((dw - 32) * float32(a.upd.progress) / 100).Radius(2).Background(p)
						})
						return
					}
					if updPrimary(c, k, fmt.Sprintf(tr("下载并安装 v%s"), up.Version), p) {
						act = a.installUpdate
					}
					ui.Row(c).Gap(14).Justify(ui.Center).Children(func() {
						if updLink(c, k, "update-later", tr("稍后")) {
							act = closeIt
						}
						if updLink(c, k, "update-skip", tr("跳过此版本")) {
							v := up.Version
							act = func() { a.skipUpdate(v) }
						}
						if updLink(c, k, "update-gh", tr("在 GitHub 查看")) {
							act = func() { openLink(repoURL + "/releases/tag/v" + up.Version) }
						}
					})
				})
			})
		})
	})
	if a.upd.installing {
		c.AnimationFrame()
	}
}

// timelineNode：左侧圆点 + 竖线（最后一个没有竖线），右侧版本号、日期与标签、说明。
func (a *app) timelineNode(c *ui.Context, k tokens, p ui.Color, n tlNode, last bool) {
	ui.Row(c).Gap(10).AlignItems(ui.Stretch).Children(func() {
		ui.Column(c).Width(9).AlignItems(ui.Center).Children(func() {
			dot := ui.Box(c).Size(9, 9).Radius(4.5).Margin(5, 0, 0, 0)
			if n.latest {
				dot.Background(p)
			} else {
				dot.Background(k.floatBtn).Border(1.5, k.muted.Alpha(0.6))
			}
			if !last {
				ui.Box(c).Width(1).Grow(1).Margin(3, 0, 0, 0).Background(k.fg.Alpha(0.1))
			}
		})
		var pad float32 = 14
		if last {
			pad = 0
		}
		ui.Column(c).Grow(1).Basis(0).Gap(4).Padding(0, 0, pad, 0).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				col, wt := k.fg, 600
				if !n.latest {
					col, wt = k.fg.Alpha(0.75), 500
				}
				text(c, "v"+n.version, 12, 18, wt, col).Font(fontMono).FontFeatures("tnum")
				meta := noteDate(n.date)
				if n.label != "" {
					meta = strings.TrimPrefix(meta+" · "+n.label, " · ")
				}
				text(c, meta, 11, 16, 400, k.muted).SingleLine()
			})
			switch {
			case n.loading:
				text(c, tr("正在读取更新说明…"), 12, 18, 400, k.muted)
			case n.body != "":
				o := &a.upd.md
				if !n.latest {
					o = &a.upd.mdPrev
				}
				markdown.View(c, n.body, updMD(o, k, p, !n.latest))
			}
		})
	})
}

// updPrimary：全宽主操作（同 confirmButton 的主色实底；主题有推钮就用主题的）。
func updPrimary(c *ui.Context, k tokens, label string, tone ui.Color) bool {
	b := ui.Row(c).Height(32).Radius(rr(8)).AlignItems(ui.Center).Justify(ui.Center).Key("update-install").Role(ui.RoleButton).Label(label)
	if _, _, ok := k.th.PushButton(b); ok {
		b.Children(func() { text(c, label, 12, 17, 600, tone).SingleLine() })
		return b.Clicked()
	}
	bg := tone
	if b.Hovered() {
		bg = tone.Alpha(0.88)
	}
	fadeColor(b, "bg", bg, tweenControl)
	b.AnimatePose(ui.Pose{Y: pressY(b.Pressed())}, tweenControl)
	b.Children(func() { text(c, label, 12, 17, 600, colWhite).SingleLine() })
	return b.Clicked()
}

// updLink：次操作文字链接（悬停变深）。
func updLink(c *ui.Context, k tokens, key, label string) bool {
	b := ui.Row(c).Height(20).Padding(0, 2).AlignItems(ui.Center).Key(key).Role(ui.RoleButton).Label(label)
	col := k.muted
	if b.Hovered() {
		col = k.fg
	}
	b.Children(func() { text(c, label, 11, 16, 400, col).SingleLine() })
	return b.Clicked()
}

// dirSource：实机自动化测试用（TOSKR_UPDATE_DIR=目录）——从本地目录读更新清单与安装包，
// 不发布也能走完「发现 → 下载 → 校验签名 → 安装 → 重启」。签名照常用内置公钥校验。
type dirSource string

func (d dirSource) Manifest(context.Context, bool) (io.ReadCloser, error) {
	return os.Open(filepath.Join(string(d), "update-darwin-arm64.json"))
}

func (d dirSource) Open(_ context.Context, u string) (io.ReadCloser, error) {
	return os.Open(filepath.Join(string(d), path.Base(u)))
}

func useTestUpdateDir() {
	if dir := os.Getenv("TOSKR_UPDATE_DIR"); dir != "" {
		mygo.Updater.SetSource(dirSource(dir))
		diag.Push("更新: 测试源 %s", dir)
	}
}
