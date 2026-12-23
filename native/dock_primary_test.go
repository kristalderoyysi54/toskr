package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 保存、全部采纳和「发送」同一种主按钮；逐处的采纳 / 还原是图标按钮，点得到。浅、深、Platinum 截图目检。
func TestDockPrimary(t *testing.T) {
	old := curScheme
	t.Cleanup(func() { curScheme = old })
	for _, style := range []string{"", "platinum"} {
		a, _ := testApp(t, dockMD)
		a.patchSettings(func(s *store.Settings) { s.DetailTipsOff = true })
		if style != "" {
			a.setStyleTheme(style)
		}
		n := a.store.Notes()[0]
		*a.detail, a.detail.text = detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}, n.Text
		rv := &aiReview{noteID: n.ID, orig: n.Text, act: aiActions[0]}
		rv.finish(strings.Replace(n.Text, "甲项", "甲项（已改）", 1))
		a.detail.review = rv
		dt := ui.NewTester(a.detailView, 520, 420)
		dt.Frame()
		shotLD(t, a, dt, "dockreview"+style)
		mustClick(t, dt, "采纳")
		dt.Frame()
		if _, decided := rv.changes(); decided != 1 {
			t.Fatal("采纳按钮应生效")
		}
		a.detail.review = nil
		a.enterDetailEdit(n)
		dt.Frame()
		dt.Frame()
		shotLD(t, a, dt, "dockedit"+style)
		a.setStyleTheme("")
	}
}
