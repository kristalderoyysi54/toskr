package main

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// ---- 剪贴页顶部状态条（F3 暂停记录、A3 采集中） ----

// stripLink：状态条右端的文字链接。
type stripLink struct {
	key, label string
	run        func()
}

// clipStrip：列表上方一行细条——状态色只落在图标上，底色是中性浅底；右端是文字链接。放在滚动区外，不影响行的定高占位。
func (a *app) clipStrip(c *ui.Context, k tokens, key, icon string, tone ui.Color, msg string, links ...stripLink) {
	ui.Row(c).Margin(0, clipPadR(k), 4, 14).Height(30).Padding(0, 4, 0, 10).Gap(6).Radius(rr(8)).AlignItems(ui.Center).
		Background(k.fg.Alpha(0.045)).Key(key).Label(msg).
		Transition(ui.ElementTransition{Duration: 160 * time.Millisecond, Ease: easeStandard, Enter: &ui.Motion{Y: -4}, Exit: &ui.Motion{Y: -4}}).
		Children(func() {
			licon(c, icon, 13, tone)
			text(c, msg, 11, 16, 500, k.fg).SingleLine().Shrink(1)
			ui.Box(c).Grow(1)
			for _, l := range links {
				if linkButton(c, k, key+"-"+l.key, l.label) {
					l.run()
				}
			}
		})
}

// clipStrips：剪贴页顶部的状态条（采集中在上，暂停记录在下；两者可同时存在）。
func (a *app) clipStrips(c *ui.Context, k tokens) {
	a.collectStrip(c, k)
	st := a.store.Settings()
	if !st.ClipboardWatch || !a.now().Before(st.ClipPauseUntil) {
		return
	}
	a.clipStrip(c, k, "clip-paused", "circle-pause", k.amberText, pauseLeft(st.ClipPauseUntil, a.now()),
		stripLink{"resume", tr("恢复"), func() { a.pauseClipboard(0); a.showHUD("ok", tr("已恢复剪贴板收集")) }})
}

// clipTick：每 30 秒一次（主线程）。先删到点的含密钥剪贴（A4）；剪贴页开着且有暂停条或密钥倒计时时重绘，剩余分钟走、到点消失。
func (a *app) clipTick() {
	pending := a.secretSweep(a.now())
	st := a.store.Settings()
	if a.page == pageClip && (!st.ClipPauseUntil.IsZero() || pending) && a.panel != nil {
		a.panel.Invalidate()
	}
}

// pauseLeft：「暂停记录中 · 还剩 N 分钟」，不足 1 分钟按 1 分钟，超过 1 小时写「到 15:04」。
func pauseLeft(until, now time.Time) string {
	m := int(math.Ceil(until.Sub(now).Minutes()))
	if m > 60 {
		return fmt.Sprintf(tr("暂停记录中 · 到 %s"), clockText(until, "15:04"))
	}
	return fmt.Sprintf(tr("暂停记录中 · 还剩 %d 分钟"), max(m, 1))
}

func init() {
	for k, v := range map[string]string{
		"恢复":               "Resume",
		"暂停记录中 · 到 %s":     "Recording paused · until %s",
		"暂停记录中 · 还剩 %d 分钟": "Recording paused · %d min left",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
