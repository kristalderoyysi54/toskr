package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
)

// 检查更新的结果一直写在关于页：查成的时间、从什么时候起一直没查成。
// 两个时间存小文件（和「跳过此版本」同一种做法），重启后还在。

const updStaleDays = 7 // 连续这么多天没查成，左栏出琥珀小点

type updCheck struct {
	ok, bad time.Time // 上次查成；从那以后第一次没查成（零 = 最近一次查成了）
	offline bool      // 最近一次没查成是连不上
	loaded  bool
}

func checkFile() string { return filepath.Join(filepath.Dir(skipFile()), "toskr-update-check.txt") }

func (a *app) updChecked() *updCheck {
	u := &a.upd.check
	if u.loaded {
		return u
	}
	u.loaded = true
	raw, err := os.ReadFile(checkFile())
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			diag.Push("更新: 读检查记录失败 %v", err)
		}
		return u
	}
	for i, f := range strings.Fields(string(raw)) {
		if ms, err := strconv.ParseInt(f, 10, 64); err == nil && ms > 0 {
			switch i {
			case 0:
				u.ok = time.UnixMilli(ms)
			case 1:
				u.bad = time.UnixMilli(ms)
			}
		}
	}
	return u
}

// noteCheck 记下一次检查的结果（主线程）；err 为空 = 查成了。
func (a *app) noteCheck(err error) {
	u, now := a.updChecked(), a.clock()
	if err == nil {
		u.ok, u.bad, u.offline = now, time.Time{}, false
	} else {
		var ne net.Error
		var ue *url.Error
		u.offline = errors.As(err, &ne) || errors.As(err, &ue)
		if u.bad.IsZero() {
			u.bad = now
		}
	}
	ms := func(t time.Time) int64 {
		if t.IsZero() {
			return 0
		}
		return t.UnixMilli()
	}
	if err := os.WriteFile(checkFile(), fmt.Appendf(nil, "%d %d\n", ms(u.ok), ms(u.bad)), 0o600); err != nil {
		diag.Push("更新: 写检查记录失败 %v", err)
	}
	a.redrawSettings()
}

// updStale：自动检查开着，却连续 7 天没查成。
func (a *app) updStale() bool {
	bad := a.updChecked().bad
	return !bad.IsZero() && a.store.Settings().AutoCheckOn() && a.clock().Sub(bad) >= updStaleDays*24*time.Hour
}

func (a *app) updStaleText() string {
	if !a.updStale() {
		return ""
	}
	return trAs("一周没查成更新了", "Updates haven't been checked for a week")
}

// checkText：没有新版本时版本号下面那一行；failed = 最近一次没查成。
func (a *app) checkText() (s string, failed bool) {
	u, now := a.updChecked(), a.clock()
	switch {
	case a.upd.checking:
		return tr("检查中…"), false
	case a.updateMsg != "":
		return a.updateMsg, false
	case !u.bad.IsZero():
		s = trAs("没查成", "Couldn't check")
		if u.offline {
			s = trAs("连不上 GitHub", "Can't reach GitHub")
		}
		if u.ok.IsZero() {
			return s + trAs(" · 还没查成过", " · Never checked"), true
		}
		return s + fmt.Sprintf(trAs(" · 上次查成是 %s", " · Last checked %s"), shortDay(u.ok, now)), true
	case !u.ok.IsZero():
		return fmt.Sprintf(trAs("已是最新 · %s 检查过", "Up to date · Checked %s"), shortDay(u.ok, now)), false
	}
	return trAs("还没检查过更新", "Not checked yet"), false
}

// updateAction：版本卡（和设置搜索结果）右侧的主按钮。
func (a *app) updateAction() (label string, do func()) {
	switch {
	case a.upd.avail != nil && a.updReady():
		return trAs("重启并更新", "Restart and update"), a.installUpdate
	case a.upd.avail != nil:
		return tr("下载并安装"), a.installUpdate
	case a.upd.checking:
		return tr("检查中…"), nil
	}
	if _, failed := a.checkText(); failed {
		return tr("重试"), a.checkUpdate
	}
	return tr("检查更新"), a.checkUpdate
}

// versionCard：关于页顶部——图标、版本、检查结果、主按钮，底下一行文字链接。
func (a *app) versionCard(c *ui.Context, k tokens, s settingsTokens) {
	hint, failed := a.checkText()
	if up := a.upd.avail; up != nil && !a.upd.installing && !strings.HasPrefix(a.updateMsg, tr("安装失败：")) {
		hint, failed = fmt.Sprintf(tr("发现新版本 v%s"), up.Version), false // 后台静默发现时 updateMsg 为空
		if a.updReady() {
			hint = fmt.Sprintf(trAs("v%s 已下载，重启后生效", "v%s downloaded. Restart to apply"), up.Version)
		} else if a.updRetrying() {
			hint = fmt.Sprintf(trAs("v%s 没下载成，稍后自动再试", "v%s didn't download. Toskr will try again soon"), up.Version)
		} else if size := a.updSizeText(false); size != "" {
			hint += " · " + size
		}
	}
	ui.Column(c).Radius(rr(14)).Background(s.card).Border(1, s.cardBorder).Key("about-card").Children(func() {
		ui.Row(c).Wrap().Padding(16).GapX(14).GapY(12).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(48, 48).Shrink(0).Children(func() {
				if img := a.appIcon(bundleID()); img != nil {
					ui.Image(c, img).Size(48, 48)
					return
				}
				ui.Box(c).Fill().Radius(rr(11)).Background(s.primary.Alpha(0.12)).Center().Children(func() { licon(c, "clipboard-list", 24, s.primary) })
			})
			ui.Column(c).Grow(1).Basis(setLabelMinW).Gap(3).Children(func() {
				text(c, appName()+" "+currentVersion(), 16, 22, 600, k.fg).FontFeatures("tnum")
				if a.upd.installing {
					line := cmpOr(a.updBytesText(), fmt.Sprintf("%d%%", a.upd.progress)) + tr(" · 完成后自动重启")
					if a.upd.canceled {
						line = a.downloadText()
					}
					text(c, line, 12, 17, 400, k.muted).FontFeatures("tnum")
					ui.Box(c).Height(4).Radius(2).Margin(4, 0, 0, 0).Background(k.track).Children(func() {
						ui.Box(c).Absolute().Left(0).Top(0).Height(4).WidthPercent(float32(a.upd.progress)).Radius(2).Background(s.primary)
					})
					return
				}
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					if failed {
						ui.Box(c).Size(6, 6).Radius(3).Shrink(0).Background(k.amberText)
					}
					text(c, hint, 12, 17, 400, k.muted).Wrap().Shrink(1).FontFeatures("tnum")
				})
			})
			if failed && linkButton(c, k, "about-dl", trAs("打开下载页", "Open downloads")) {
				openLink(repoURL + "/releases/latest")
			}
			if a.upd.installing {
				if !a.upd.canceled && linkButton(c, k, "about-cancel", tr("取消")) {
					a.cancelInstall()
				}
				return
			}
			label, do := a.updateAction()
			ui.Row(c).Width(max(112, textW(c, label, 12, 600)+36)).Shrink(0).Children(func() {
				if imWayButton(c, k, s, "about-act", label, true, do == nil) && do != nil {
					do()
				}
			})
		})
		if a.upd.avail != nil {
			ui.Row(c).Padding(0, 10, 12, 16).Gap(8).AlignItems(ui.Center).Children(func() {
				text(c, a.notesHint(), 12, 17, 400, k.fg.Alpha(0.85)).Wrap().Grow(1).Basis(0)
				if linkButton(c, k, "about-notes", trAs("看更新内容", "See what's new")) {
					a.openUpdate()
				}
			})
		}
		ui.Row(c).Wrap().Padding(8, 10).GapX(10).GapY(2).BorderWidth(1, 0, 0, 0).BorderColor(s.rowBorder).Children(func() {
			if linkButton(c, k, "about-log", tr("更新日志")) {
				openLink(repoURL + "/releases")
			}
			if linkButton(c, k, "about-home", tr("项目主页")) {
				openLink(repoURL)
			}
			if linkButton(c, k, "about-bug", trAs("报告问题", "Report a problem")) {
				a.reportBug()
			}
			if linkButton(c, k, "about-privacy", tr("隐私与安全")) {
				a.aboutPrivacy = !a.aboutPrivacy
			}
		})
		if a.aboutPrivacy {
			ui.Column(c).Padding(4, 16, 14, 16).Key("about-facts").Transition(foldTransition).Children(func() { privacyList(c, k) })
		}
	})
}

// aboutSearchRows：版本卡里的几项在设置搜索里仍各是一行，旧词（报告 Bug、更新日志）照样搜得到。
func (a *app) aboutSearchRows(c *ui.Context, s settingsTokens) []setRow {
	act := func(title, label string, do func()) setRow {
		return setRow{title: title, control: func() {
			if button(c, s, label) && do != nil {
				do()
			}
		}}
	}
	open := trAs("打开", "Open")
	label, do := a.updateAction()
	hint, _ := a.checkText()
	check := act(tr("检查更新"), label, do)
	check.hint = hint
	return []setRow{
		check,
		act(tr("更新日志"), open, func() { openLink(repoURL + "/releases") }),
		act(tr("项目主页"), open, func() { openLink(repoURL) }),
		act(trAs("报告问题（报告 Bug）", "Report a problem (bug report)"), open, a.reportBug),
		a.privacyRow(c, s),
	}
}

// ---- 下载 ----

func (a *app) downloadText() string {
	switch {
	case a.upd.canceled:
		return trAs("正在取消…", "Canceling…")
	case a.upd.dlFellBack:
		return tr("增量包不可用，改下完整包")
	}
	return tr("下载中，完成后自动重启")
}

// cancelInstall：停止下载，回到「下载并安装」。
func (a *app) cancelInstall() {
	if a.upd.installing && a.upd.cancel != nil {
		a.upd.canceled = true
		a.upd.cancel()
	}
}

// finishInstall：下载、校验、安装走完（主线程）。
func (a *app) finishInstall(version string, err error) {
	canceled := a.upd.canceled
	a.upd.installing, a.upd.canceled, a.upd.cancel = false, false, nil
	defer a.redrawSettings()
	switch {
	case err != nil && canceled && errors.Is(err, context.Canceled):
		diag.Push("更新: v%s 下载已取消", version)
		return
	case err != nil:
		diag.Push("更新: 安装失败 %v", err)
		a.updateMsg = tr("安装失败：") + errText(err)
		a.showHUD("warn", a.updateMsg)
		return
	}
	a.upd.ready = version // 取消得太晚、已经装好了也算：重启就换上
	if why := a.unsavedWork(); why != "" || canceled {
		diag.Push("更新: v%s 已就绪，%s，先不重启", version, cmpOr(why, "点过取消"))
		a.upd.dialogOpen = false
		a.showHUD("ok", fmt.Sprintf(trAs("v%s 已下载 · 重启后生效", "v%s downloaded · Restart to apply"), version))
		a.hudOfferAction(trAs("重启更新", "Restart to update"), "refresh-cw", a.installUpdate)
		return
	}
	diag.Push("更新: v%s 已就绪，重启", version)
	relaunch()
}
