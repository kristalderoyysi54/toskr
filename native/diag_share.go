package main

import (
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 诊断页顶部：四格概况 + 「复制诊断信息」。复制的文字会贴到公开的地方：
// 日志一律先过 diag.Share（去掉用户目录、分组名、网站名），复制前能看全文。

const diagShareN = 50

func macVersion() string {
	v, _ := syscall.Sysctl("kern.osproductversion")
	return cmpOr(v, "?")
}

// diagPerms：开着的功能要用的系统权限和是否已授权。会查系统，不在绘制时调（页面读 permSys）。
func (a *app) diagPerms(listen, screen bool) (list [][2]string, missing int) {
	add := func(name string, ok bool) {
		mark := "✓"
		if !ok {
			mark = "✗"
			missing++
		}
		list = append(list, [2]string{name, mark})
	}
	add(tr("辅助功能"), macos.AXTrusted(false))
	add(tr("输入监控"), listen)
	if !a.store.Settings().ScreenshotOff {
		add(tr("屏幕录制"), screen)
	}
	return list, missing
}

// diagNames：日志里要换掉的名字。
func (a *app) diagNames() (names []string) {
	for _, s := range append(a.store.Sections(), a.store.TaskSections()...) {
		names = append(names, s.Name)
	}
	names = append(names, a.store.AllTags()...)
	for _, s := range a.fuseNamedSets() {
		names = append(names, s.Name)
	}
	return names
}

// diagReport：「复制诊断信息」的全文。
func (a *app) diagReport(listen, screen bool) string {
	now := a.clock()
	names := a.diagNames()
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s（%s · %s）\nmacOS %s\n", appName(), currentVersion(), bundleID(), runtime.GOARCH, macVersion())
	perms, _ := a.diagPerms(listen, screen)
	var ps []string
	for _, p := range perms {
		ps = append(ps, p[0]+" "+p[1])
	}
	fmt.Fprintf(&b, trAs("权限：%s\n", "Permissions: %s\n"), strings.Join(ps, " · "))
	fmt.Fprintf(&b, trAs("今天失败：%d 次\n", "Failures today: %d\n"), diag.FailedToday(now))
	if at, why, ok := diag.LastCrash(); ok {
		fmt.Fprintf(&b, trAs("最近一次崩溃（%s）：%s\n", "Last crash (%s): %s\n"), at.Format("2006-01-02 15:04"), diag.Share(why, names))
	}
	list := diag.Recent(diagShareN)
	fmt.Fprintf(&b, trAs("\n最近 %d 条日志，新的在前：\n```\n", "\nLast %d log lines, newest first:\n```\n"), len(list))
	for _, e := range list {
		b.WriteString(e.At.Format("01-02 15:04:05 ") + diag.Share(e.Msg, names) + "\n")
	}
	b.WriteString("```\n")
	return b.String()
}

// copyDiag：不进剪贴板历史。全文展开着时复制的就是正看着的那份。
func (a *app) copyDiag() {
	a.copyPrivate(cmpOr(a.diagSee, a.diagReport(listenAllowed(), screenAllowed())))
}

// reportBug：先复制再打开 GitHub，正文由用户自己粘贴、自己过目。
func (a *app) reportBug() {
	a.copyDiag()
	openLink(repoURL + "/issues/new?template=bug_report.md")
	a.showHUD("ok", trAs("诊断信息已复制，粘贴到正文里", "Diagnostics copied. Paste them into the issue"))
}

func (a *app) diagCard(c *ui.Context, k tokens, s settingsTokens) {
	a.pollPermissions()
	_, missing := a.diagPerms(a.permSys.listen, a.permSys.screen)
	perm := trAs("齐全", "All set")
	if !a.permSys.known {
		perm = "…"
	} else if missing > 0 {
		perm = fmt.Sprintf(trAs("缺 %d 项", "%d missing"), missing)
	}
	fails := diag.FailedToday(a.clock())
	ui.Column(c).Padding(14).Gap(14).Radius(rr(14)).Background(s.card).Border(1, s.cardBorder).Key("diag-card").Children(func() {
		ui.Row(c).Wrap().Gap(8).Children(func() {
			for i, t := range []struct {
				value, label string
				warn         bool
			}{
				{currentVersion(), trAs("版本", "Version"), false}, {macVersion(), "macOS", false},
				{perm, tr("权限"), a.permSys.known && missing > 0}, {itoa(fails), trAs("今天失败", "Failed today"), fails > 0},
			} {
				ui.Column(c).Grow(1).Basis(104).Padding(10, 12).Gap(2).Radius(rr(10)).Background(k.track).Key("diag-tile-" + itoa(i)).Children(func() {
					ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
						text(c, t.value, 16, 22, 600, k.fg).SingleLine().FontFeatures("tnum")
						if t.warn {
							ui.Box(c).Size(6, 6).Radius(3).Background(k.amberText)
						}
					})
					text(c, t.label, 11, 16, 400, k.muted).SingleLine()
				})
			}
		})
		ui.Row(c).Children(func() {
			if imWayButton(c, k, s, "diag-copy", copyLabel(c, "diag", trAs("复制诊断信息", "Copy diagnostics")), true, false) {
				copyBy(c, "diag", func() {
					a.copyDiag()
					a.saidCopied(trAs("诊断信息已复制", "Diagnostics copied"))
				})
			}
		})
		ui.Row(c).Wrap().Gap(16).Justify(ui.Center).Children(func() {
			see := trAs("看看会复制什么", "See what's copied")
			if a.diagSee != "" {
				see = tr("收起")
			}
			if linkButton(c, k, "diag-see", see) {
				if a.diagSee != "" {
					a.diagSee = ""
				} else {
					a.diagSee = a.diagReport(listenAllowed(), screenAllowed())
				}
			}
			if linkButton(c, k, "diag-file", tr("打开日志文件")) {
				openLogFile()
			}
		})
		if a.diagSee != "" {
			ui.Scroll(c).MaxHeight(260).Scrollbars(false).Radius(rr(8)).Background(k.track).Key("diag-see-box").Transition(foldTransition).Children(func() {
				text(c, strings.TrimSpace(a.diagSee), 11, 16, 400, k.muted).Font(fontMono).Wrap().Padding(10, 12)
			})
		}
	})
}

// shortDay：今天的只写时间，更早的写日期（检查更新、自动备份的状态行）。
func shortDay(t, now time.Time) string {
	switch days := -daysUntil(t, now); {
	case days == 0:
		return tr("今天 ") + clockText(t, "15:04")
	case langEN.Load() && t.Year() == now.Year():
		return t.Format("Jan 2")
	case langEN.Load():
		return t.Format("Jan 2, 2006")
	case t.Year() != now.Year():
		return t.Format("2006 年 1 月 2 日")
	}
	return t.Format("1 月 2 日")
}
