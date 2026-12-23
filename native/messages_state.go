package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 消息监听的状态：设置页和「内容 → 消息」共用 imStat；断开和重启后停掉时各提醒一次，带「重新接入」，不自动重启 IM。

type imKind int

const (
	imOff imKind = iota
	imWait
	imOn
	imLost
)

type imStat struct {
	kind       imKind
	label, why string
}

// imQuiet：粘贴的脚本多久没有回应算断开（窗口在后台时浏览器内核会把定时器放慢到一分钟一次）。
const imQuiet = 90_000

var imRunning = macos.RunningPIDs // 测试替换

func (a *app) imApp() string {
	if p := a.store.Settings().IMProfile; p != nil {
		return p.AppName
	}
	return "IM"
}

func (a *app) imStat() imStat {
	st, now := a.imBridge().Status(), a.now().UnixMilli()
	switch {
	case a.im.stopping:
		return imStat{imWait, trAs("正在断开…", "Disconnecting…"), ""}
	case a.im.mode == "cdp" && st.CDPConnected:
		return imStat{imOn, trAs("监听中", "Watching"), ""}
	case a.im.mode == "cdp" || a.im.busy:
		return imStat{imWait, tr("正在接入…"), ""}
	case a.im.mode == "http" && st.LastSeenAtMs == 0:
		return imStat{imWait, tr("等待粘贴脚本"), ""}
	case a.im.mode == "http" && now-st.LastSeenAtMs < imQuiet:
		return imStat{imOn, trAs("监听中", "Watching"), ""}
	case a.im.mode == "http":
		return imStat{imLost, trAs("已断开", "Disconnected"), fmt.Sprintf(trAs("脚本没有回应，%s 重启过的话要再贴一次", "The script stopped responding. If %s restarted, paste it again"), a.imApp())}
	case a.im.lost != "":
		return imStat{imLost, trAs("已断开", "Disconnected"), a.im.lost}
	}
	return imStat{imOff, trAs("没在监听", "Not watching"), ""}
}

func (s imStat) color(k tokens) ui.Color {
	switch s.kind {
	case imOn:
		return k.ok
	case imWait:
		return k.amberBar
	case imLost:
		return k.danger
	}
	return k.muted.Alpha(0.4)
}

// imDropped：自动接入的连接断了（主线程）。只提醒，重启 IM 由用户点。
func (a *app) imDropped(err error) {
	if errors.Is(err, context.Canceled) { // 自己关的
		return
	}
	if a.im.busy { // 接入还没收尾就断了：等收尾后再报
		a.im.early = err
		return
	}
	if a.im.mode != "cdp" {
		return
	}
	a.im.mode, a.im.lastErr = "", err.Error()
	why := trAs("和 %s 的连接断开了", "Lost the connection to %s")
	if p := a.store.Settings().IMProfile; p != nil && len(imRunning(p.BundleID)) == 0 {
		why = trAs("%s 已经退出", "%s has quit")
	}
	a.im.lost = fmt.Sprintf(why, a.imApp())
	a.redrawSettings()
	a.showHUD("warn", trAs("消息监听断开了", "Message watch disconnected"))
	a.offerIMReconnect()
}

func (a *app) offerIMReconnect() {
	a.hudSub = fmt.Sprintf(trAs("重新接入会重启 %s", "Reconnecting restarts %s"), a.imApp())
	a.hudOfferAction(trAs("重新接入", "Reconnect"), "refresh-cw", func() { a.setIMAuto(true) })
}

// 上次监听开着的方式记在小文件里：退出或重启 Toskr 后监听不会自己接上，下次启动提醒一次。

func (a *app) imKeepPath() string { return filepath.Join(a.store.Dir(), "toskr-im-watch") }

func (a *app) imRemember(mode string) {
	if mode == "" {
		_ = os.Remove(a.imKeepPath())
		return
	}
	if err := os.WriteFile(a.imKeepPath(), []byte(mode), 0o600); err != nil {
		diag.Push("消息监听: 没能记下开着的状态：%v", err)
	}
}

func (a *app) imRemindStopped() {
	if st := a.store.Settings(); !st.MessagesEnabled || st.IMProfile == nil || a.im.mode != "" || a.im.busy {
		return
	}
	mode, err := os.ReadFile(a.imKeepPath())
	if err != nil {
		return
	}
	a.imRemember("")
	a.showHUD("warn", trAs("Toskr 重启后，消息监听停了", "Message watch stopped when Toskr restarted"))
	if string(mode) == "cdp" {
		a.offerIMReconnect()
		return
	}
	a.hudSub = trAs("脚本要再贴一次", "Paste the script again")
	a.hudOfferAction(trAs("去开启", "Turn on"), "arrow-right", a.openIMSettings)
}

func (a *app) openIMSettings() {
	a.setJump = "消息监听"
	a.openSettings()
}

// imPill：消息页筛选行右端的状态，点了去那一页设置；窄面板只留圆点。
func (a *app) imPill(c *ui.Context, k tokens) {
	st := a.imStat()
	tip := st.label
	if p := a.store.Settings().IMProfile; p != nil {
		tip = p.AppName
		if st.why != "" {
			tip = st.why
		}
		if at := a.lastIMAt(); at > 0 {
			tip += trAs(" · 最近一条 ", " · latest ") + msgTime(at, a.now())
		}
	}
	b := ui.Row(c).Height(24).Padding(0, 6).Gap(5).Radius(rr(6)).AlignItems(ui.Center).Shrink(0).Key("im-pill").Role(ui.RoleButton).Label(st.label)
	col := k.muted
	if b.Hovered() {
		b.Background(k.hoverBg)
		col = k.fg
	}
	b.Children(func() {
		ui.Box(c).Size(6, 6).Radius(3).Background(st.color(k))
		if w, _ := c.Size(); w >= 340 {
			text(c, st.label, 11, 16, 400, col).SingleLine()
		}
	})
	tipOf(c, b, tip)
	if b.Clicked() {
		a.openIMSettings()
	}
	if st.kind == imWait && a.panel != nil && !a.im.pageTick { // 接上时没有别的事件会让面板重绘
		a.im.pageTick = true
		time.AfterFunc(time.Second, func() { a.onMain(func() { a.im.pageTick = false }) })
	}
}

func (a *app) lastIMAt() int64 {
	at := a.imBridge().Status().LastAcceptedAtMs
	for _, m := range a.messages {
		at = max(at, m.ReceivedAtMs)
	}
	return at
}

// messagesEmpty：没有卡片时的标题、说明和要不要给主按钮。
func (a *app) messagesEmpty() (title, hint, act string) {
	if q := strings.TrimSpace(a.query); q != "" {
		return fmt.Sprintf(tr("没有匹配「%s」的消息"), q), "", ""
	}
	switch a.msgFilter {
	case "waiting":
		return tr("没有等待回复的消息"), "", ""
	case "done":
		return tr("还没有已处理消息"), "", ""
	}
	st := a.imStat()
	switch st.kind {
	case imOff:
		return trAs("还没开始监听", "Not watching yet"), trAs("开始后，@你、特别关注和命中规则的群消息会出现在这里", "Then group messages that @you, come from people you follow, or match your rules show up here"), trAs("去开启", "Turn on")
	case imLost:
		return trAs("消息监听断开了", "Message watch disconnected"), st.why, trAs("去看看", "Open settings")
	case imWait:
		return tr("没有待处理消息"), st.label, ""
	}
	return tr("没有待处理消息"), fmt.Sprintf(trAs("正在监听 %s", "Watching %s"), a.imApp()), ""
}

// messageNote：把一条消息拼成要发的内容——有字时文字加图，只有图时按图片卡；都没有返回 false。
func messageNote(m store.Message) (store.Note, bool) {
	switch {
	case strings.TrimSpace(m.Text) != "":
		return store.Note{ID: m.ID, Text: m.Text, Attachments: m.Images}, true
	case len(m.Images) > 0:
		return store.Note{ID: m.ID, Kind: "image", ImageFile: m.Images[0], Attachments: m.Images[1:]}, true
	}
	return store.Note{}, false
}

func (a *app) setMessageStatus(m store.Message, status, say string) {
	a.store.SetMessagesStatus([]string{m.ID}, status)
	a.showHUDStep("ok", say, func() { a.store.SetMessagesStatus([]string{m.ID}, m.Status) })
}

// ---- 设置 → 消息监听 → 接入方式：两张卡 ----

type imWay struct {
	mode, icon, title, badge string
	points                   [3][2]string // 图标、短句
}

func (a *app) imWays() []imWay {
	im := a.imApp()
	return []imWay{
		{"cdp", "refresh-cw", trAs("自动接入", "Connect automatically"), trAs("实验", "Beta"), [3][2]string{
			{"refresh-cw", fmt.Sprintf(trAs("会重启 %s", "Restarts %s"), im)},
			{"shield-alert", trAs("本机其他程序可能读到会话", "Other apps on this Mac may read chats")},
			{"clock", trAs("退出 Toskr 就停", "Stops when Toskr quits")},
		}},
		{"http", "clipboard-list", trAs("粘贴脚本", "Paste a script"), "", [3][2]string{
			{"circle-check", fmt.Sprintf(trAs("不用重启 %s", "No need to restart %s"), im)},
			{"eye", trAs("要打开开发者工具，当前会话可能标为已读", "Opening dev tools may mark the chat as read")},
			{"clock", fmt.Sprintf(trAs("%s 重启后要再贴一次", "Paste again after %s restarts"), im)},
		}},
	}
}

// imWayRows：两张卡自己画，这些行只给「搜索设置」用。
func (a *app) imWayRows() []setRow {
	var rows []setRow
	for _, w := range a.imWays() {
		rows = append(rows, setRow{title: w.title, hint: w.points[0][1] + trAs("，", ", ") + w.points[1][1]})
	}
	return rows
}

func (a *app) imWayCards(c *ui.Context, k tokens, s settingsTokens) {
	st := a.imStat()
	ui.Column(c).Gap(8).Children(func() {
		ui.Row(c).Wrap().Gap(10).AlignItems(ui.Stretch).Children(func() {
			for _, w := range a.imWays() {
				a.imWayCard(c, k, s, w)
			}
		})
		br := a.imBridge().Status()
		line := st.label
		if a.im.mode != "" {
			line += trn(" · 已完整落盘 %d 条", br.Accepted)
		}
		if at := br.LastAcceptedAtMs; at > 0 {
			line += trAs(" · 最近一条 ", " · latest ") + msgTime(at, a.now())
		}
		ui.Row(c).Padding(4, 2, 0, 2).Gap(8).AlignItems(ui.Start).Children(func() {
			ui.Box(c).Size(6, 6).Radius(3).Margin(5, 0, 0, 0).Background(st.color(k)).Shrink(0)
			ui.Column(c).Grow(1).Basis(0).Gap(2).Children(func() {
				t := text(c, line, 12, 17, 500, k.fg).Wrap()
				raw := cmpOr(br.LastError, a.im.lastErr)
				if st.why != "" {
					t = text(c, st.why, 11, 16, 400, k.muted).Wrap()
				} else if raw != "" {
					t = text(c, fmt.Sprintf(tr("最近错误：%s"), trMsg(raw)), 11, 16, 400, k.muted).Wrap()
				}
				if raw != "" {
					tipOf(c, t, trMsg(raw))
				}
			})
		})
	})
}

func (a *app) imWayCard(c *ui.Context, k tokens, s settingsTokens, w imWay) {
	on := a.im.mode == w.mode
	other := !on && (a.im.mode != "" || a.im.busy && w.mode != "cdp")
	box := ui.Column(c).Grow(1).Basis(230).Padding(14).Gap(10).Radius(rr(14)).Background(s.card).Border(1, s.cardBorder).Key("im-way-" + w.mode)
	if on {
		box.Border(1.5, s.primary)
	}
	if other {
		box.Opacity(0.55)
		tipOf(c, box, trAs("先停止当前监听", "Stop the current watch first"))
	}
	box.Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(28, 28).Radius(rr(8)).Background(k.track).Center().Children(func() { licon(c, w.icon, 14, k.fg.Alpha(0.75)) })
			text(c, w.title, 13, 18, 600, k.fg).SingleLine()
			if w.badge != "" {
				ui.Box(c).Height(16).Padding(0, 4).Radius(3).Background(k.track).Center().Children(func() { text(c, w.badge, 10, 14, 500, k.muted).SingleLine() })
			}
		})
		ui.Column(c).Grow(1).Gap(6).Children(func() {
			for _, p := range w.points {
				ui.Row(c).Gap(7).AlignItems(ui.Start).Children(func() {
					licon(c, p[0], 13, k.muted).Margin(2, 0, 0, 0)
					text(c, p[1], 12, 17, 400, k.muted).Wrap().Grow(1).Basis(0)
				})
			}
		})
		ui.Row(c).Gap(8).Children(func() {
			start := trAs("开始监听", "Start watching")
			switch {
			case a.im.busy && w.mode == "cdp":
				imWayButton(c, k, s, "im-busy", a.imStat().label, false, true)
			case on && w.mode == "http":
				if imWayButton(c, k, s, "im-copy", tr("复制脚本"), true, false) {
					a.copyIMScript()
				}
				if imWayButton(c, k, s, "im-stop", trAs("停止", "Stop"), false, false) {
					a.setIMManual(false)
				}
			case on:
				if imWayButton(c, k, s, "im-stop", trAs("停止", "Stop"), false, false) {
					a.setIMAuto(false)
				}
			case w.mode == "cdp":
				if imWayButton(c, k, s, "im-start-cdp", start, !other, other) {
					a.askIMAuto()
				}
			default:
				if imWayButton(c, k, s, "im-start-http", start, false, other) {
					a.setIMManual(true)
				}
			}
		})
	})
}

func imWayButton(c *ui.Context, k tokens, s settingsTokens, key, label string, primary, off bool) bool {
	b := ui.Row(c).Grow(1).Basis(0).Height(28).Padding(0, 10).Radius(rr(8)).Justify(ui.Center).AlignItems(ui.Center).Key(key).Role(ui.RoleButton).Label(label)
	fg, w, themed := k.th.PushButton(b)
	switch {
	case themed:
	case primary:
		bg := s.primary
		if b.Hovered() {
			bg = bg.Alpha(0.88)
		}
		b.Background(bg)
		fg, w = colWhite, 600
	default:
		bg := s.btn
		if b.Hovered() && !off {
			bg = s.btnHover
		}
		b.Background(bg).Border(1, s.btnBorder)
		fg, w = s.btnFg, 500
	}
	b.Children(func() { text(c, label, 12, 17, w, fg).SingleLine() })
	return b.Clicked() && !off
}

// askIMAuto：自动接入会重启 IM，先问。
func (a *app) askIMAuto() {
	im := a.imApp()
	spec := confirmSpec{icon: "refresh-cw", title: fmt.Sprintf(trAs("要重启 %s 吗", "Restart %s?"), im),
		body: trAs("没发出去的内容先存好。重启约 10 秒，之后开始监听。", "Save anything you haven't sent. It takes about 10 seconds, then watching starts."),
		note: fmt.Sprintf(trAs("监听时，本机其他程序可能读到 %s 的会话。", "While watching, other apps on this Mac may be able to read %s chats."), im),
		ok:   trAs("重启并监听", "Restart and watch")}
	go func() {
		if imAsk(spec) {
			a.panelUpdate(func() { a.setIMAuto(true) })
		}
	}()
}

var imAsk = func(s confirmSpec) bool { return confirmAsk(s) } // 测试替换

// imCmdAlive：断开后，当初用调试端口开起来的 IM 还开着（关监听、退出时要把它恢复成正常启动）。
func (a *app) imCmdAlive(bundle string) bool {
	return a.im.cmd != nil && a.im.cmd.Process != nil && slices.Contains(imRunning(bundle), int32(a.im.cmd.Process.Pid))
}
