package main

import (
	"slices"
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 融合里卡片的 ⌘1–9 改成了切格，要发给非当前格得先切过去再发。这里在卡片右键菜单里给「发到 ▸ 各格」：
// 切到那一格并照常发送（预检、回车确认、发送方案都照走）。投递按窗口号定向（deliveryWindow），同一个应用的两格分得开。

// fuseSendMenu：卡片右键菜单的「发到」二级菜单。只列应用的格子（停进来的笔记窗是 Toskr 自己，发不进去）；
// 只有一个应用时不出（发送本来就是发给它）。
func (a *app) fuseSendMenu(m *ui.Menu, notes func() []store.Note) {
	f := a.fuse
	if f == nil || a.fuseGiving {
		return
	}
	apps := 0
	for _, s := range f.slots {
		if s.own == nil {
			apps++
		}
	}
	if apps == 0 {
		return
	}
	targets := func(m *ui.Menu, prefix string, choose func(*fuseSlot, []store.Note)) {
		for i, s := range f.slots {
			if s.own != nil {
				continue
			}
			it := m.Item(strconv.Itoa(i+1) + " · " + a.slotName(s)).ID(prefix + strconv.FormatUint(uint64(s.ID), 10)).Checked(s == f.cur)
			if s.Title != "" && s.Title != s.App && !a.shadeHides(s) {
				it.Subtitle(clipRunes(s.Title, 42)) // 同应用的两格靠标题分
			}
			if it.Chosen() {
				choose(s, notes())
			}
		}
	}
	if apps >= 2 {
		m.Submenu(trAs("发到", "Send to"), func(m *ui.Menu) { targets(m, "fuse-send-", a.fuseSendTo) })
	}
	m.Submenu(trAs("放入待发", "Queue for"), func(m *ui.Menu) { targets(m, "fuse-queue-", a.fuseQueueFor) })
}

// fuseSendTo：把 notes 发到 s 那一格——切过去（置前它的窗口）、把它定为发送目标，再照常发送。
func (a *app) fuseSendTo(s *fuseSlot, notes []store.Note) {
	if len(notes) > 0 && a.fuseAimAt(s) {
		a.send(notes) // 指了格子就是要外发：和「输出格式」那几项一样直接发，不走「详情窗开着就进卡片」
	}
}

// fuseAimAt：切到 s 那一格，把它定为发送目标；现在切不过去就提示，返回 false。
func (a *app) fuseAimAt(s *fuseSlot) bool {
	f := a.fuse
	if f == nil || !slices.Contains(f.slots, s) {
		return false
	}
	if f.shot || f.resize != nil || f.railSort.active != "" || a.fuseDropBusy() || s.away {
		a.showHUD("info", tr("这一格现在切不过去，稍后再试"))
		return false
	}
	diag.Push("融合: 发到第 %d 格 %s（窗口 %d）", slices.Index(f.slots, s)+1, s.Bundle, s.ID)
	if s != f.cur {
		a.fuseSwitch(s)
	}
	return a.adoptTarget(macos.AppInfo{PID: s.PID, BundleID: s.Bundle, Name: s.App})
}
