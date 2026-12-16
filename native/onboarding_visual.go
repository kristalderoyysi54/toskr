package main

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// 上手教程的图形化步骤（用户 2026-11-07 要求：新手引导少文字、能图形化就图形化）：
// 一行「图标 / 键帽 + 2–4 字标签」的流程条，箭头相连；当前该做的那一格按顺序轮流高亮，提示先后。

type vstep struct {
	icon  string // lucide 图标名；为空时画键帽
	key   string // 键帽文字（如 ⌘V、Shift）
	label string
}

func vi(icon, label string) vstep { return vstep{icon: icon, label: label} }
func vk(key, label string) vstep  { return vstep{key: key, label: label} }

var flowEpoch = time.Now()

// coachNarrow：面板窄到课程卡一行放不下全部内容（默认宽 380，最窄 320）。
func coachNarrow(c *ui.Context) bool { w, _ := c.Size(); return w < 360 }

// flow 画流程条。ReduceMotion 时不轮播高亮。
func flow(c *ui.Context, k tokens, id string, steps ...vstep) {
	hot := -1
	if !reduceMotion(c) && len(steps) > 1 {
		hot = int(time.Since(flowEpoch).Milliseconds()/1100) % len(steps)
		c.AnimationFrame()
	}
	flowTiles(c, k, id, hot, steps...)
}

// flowTiles：不轮播的流程条，hot 为 -1 时没有高亮格（融合介绍画在整块外框上，不逐帧重画）。
func flowTiles(c *ui.Context, k tokens, id string, hot int, steps ...vstep) {
	p := stok(c).primary
	tight := len(steps) > 3 && coachNarrow(c) && k.th.SquareWindows() // 直角窗主题的窗框、列表井与滚动条占掉一截宽：四格带箭头放不下键名
	ui.Row(c).Gap(4).AlignItems(ui.Center).Key("flow-" + id).Children(func() {
		for i, s := range steps {
			if i > 0 && !tight {
				licon(c, "chevron-right", 12, k.muted.Alpha(0.6))
			}
			grow, keyPad := float32(1), float32(6)
			if len([]rune(s.key)) > 5 { // Control / Option 这类长键名：多分一点宽、键帽收窄内边距，最窄面板（320）下键名与旁边的标签都不截断
				grow, keyPad = 1.2, 3
			}
			side := float32(2)
			if tight {
				side = 1
			}
			t := ui.Column(c).Grow(grow).Basis(0).Padding(6, side).Gap(4).Radius(rr(8)).AlignItems(ui.Center).Key(id + "-" + itoa(i)).Label(tr(s.label))
			on := i == hot
			t.Background(t.AnimateColor("bg", map[bool]ui.Color{true: p.Alpha(0.12), false: k.card}[on], tweenTw))
			t.Border(1, t.AnimateColor("bd", map[bool]ui.Color{true: p.Alpha(0.6), false: k.inputBorder}[on], tweenTw))
			t.Children(func() {
				fg := map[bool]ui.Color{true: p, false: k.fg}[on]
				if s.icon == "toskr" {
					hudLogoOnce.Do(loadHUDLogo)
					ui.Box(c).Height(22).Center().Children(func() {
						if hudLogo != nil {
							ui.Image(c, hudLogo).Size(20, 20)
						}
					})
				} else if s.icon != "" {
					ui.Box(c).Height(22).Center().Children(func() { licon(c, s.icon, 18, fg) })
				} else {
					ui.Row(c).Height(22).Padding(0, keyPad).Radius(5).Background(k.window).Border(1, k.inputBorder).AlignItems(ui.Center).Children(func() {
						text(c, s.key, 11, 14, 600, fg).SingleLine()
					})
				}
				text(c, tr(s.label), 10, 14, 400, k.muted).SingleLine()
			})
		}
	})
}

// chipSwap：「原文 → 占位符」这类替换的小图示。
func chipSwap(c *ui.Context, k tokens, from, to string, okTo bool) {
	ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		text(c, from, 11, 16, 500, k.fg).Padding(2, 6).Radius(5).Background(k.card).Border(1, k.inputBorder)
		licon(c, "arrow-right", 12, k.muted)
		col := k.fg
		if okTo {
			col = k.ok
		}
		text(c, to, 11, 16, 600, col).Font(fontMono).Padding(2, 6).Radius(5).Background(col.Alpha(0.12))
	})
}

// noEnterBadge：「不会按回车」图示（⏎ 加禁止号）；窄面板只留图标，说明在悬停提示里。
func noEnterBadge(c *ui.Context, k tokens) {
	tipOf(c, ui.Row(c).Shrink(0).Gap(3).Padding(1, 6).Radius(rr(8)).Background(k.track).AlignItems(ui.Center), tr("不会自动按回车")).Label(tr("不会自动按回车")).Children(func() {
		licon(c, "keyboard-off", 10, k.muted)
		if coachNarrow(c) {
			ui.Box(c).Height(14)
		} else {
			text(c, tr("不回车"), 10, 14, 500, k.muted).SingleLine()
		}
	})
}

// capName：触发键的英文键名（Shift / Control / Option）。键帽写键名不写 ⇧ 这类符号——⇧ 常被看成向上箭头（用户 2026-11-14 指出）。
func (a *app) capName() string {
	_, name, _ := strings.Cut(a.captureKeyLabel(), " ")
	return name
}
