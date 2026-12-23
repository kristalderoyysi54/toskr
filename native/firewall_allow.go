package main

import (
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/store"
)

// 误报的值不再提醒：预检里加，设置 › 隐私保护里看和删。只给提示级（邮箱、手机号、证件、银行卡、IP）。

func (a *app) pfAllow(category, value string) {
	var added store.AllowedValue
	a.patchSettings(func(x *store.Settings) { added = x.Allow(category, value, a.now()) })
	a.pfRecheck()
	a.showHUDUndo("ok", trAs("以后不再提醒 ", "Won't ask again: ")+added.Masked, func() {
		a.dropAllowed(added.Hash)
		a.pfRecheck()
	})
}

func (a *app) pfRecheck() {
	if len(a.pending) > 0 {
		a.pfScan()
	}
}

func (a *app) dropAllowed(hash string) {
	a.patchSettings(func(x *store.Settings) {
		x.FirewallAllowed = slices.DeleteFunc(slices.Clone(x.FirewallAllowed), func(y store.AllowedValue) bool { return y.Hash == hash })
	})
}

func (a *app) firewallAllowed(c *ui.Context, k tokens, st store.Settings) {
	ui.Column(c).Gap(6).Margin(6, 0, 0, 0).Children(func() {
		text(c, trAs("发送预检里点命中的那一处，选「以后不再提醒这个值」就会加到这里。只存遮过的样子和校验值，不存原值。",
			"In the send check, click a match and choose “Don't ask about this value again”. Only a masked form and a hash are stored."), 11, 16, 400, k.muted).Wrap()
		for _, x := range slices.Backward(st.FirewallAllowed) {
			ui.Row(c).Gap(8).Padding(2, 4, 2, 8).Radius(rr(6)).Background(k.track).AlignItems(ui.Center).Key("fw-al-" + x.Hash[:12]).Children(func() {
				text(c, x.Masked, 12, 17, 400, k.fg).Font(fontMono).SingleLine()
				text(c, tr(core.CategoryLabel[x.Category]), 11, 16, 400, k.muted).SingleLine().Grow(1).Basis(0)
				if ghostIconButton(c, k, "del", "trash-2", trAs("恢复提醒", "Ask about it again"), 22, 13, true, true).Clicked() {
					a.dropAllowed(x.Hash)
				}
			})
		}
	})
}
