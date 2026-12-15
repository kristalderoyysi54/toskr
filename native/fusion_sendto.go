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

// fuseSendMenu：卡片右键菜单的「发到」二级菜单。只有一格时不出（发送本来就是发给它）。
func (a *app) fuseSendMenu(m *ui.Menu, notes func() []store.Note) {
	f := a.fuse
	if f == nil || len(f.slots) < 2 || a.fuseGiving {
		return
	}
	m.Submenu(trAs("发到", "Send to"), func(m *ui.Menu) {
		for i, s := range f.slots {
			it := m.Item(strconv.Itoa(i+1) + " · " + s.App).ID("fuse-send-" + strconv.FormatUint(uint64(s.ID), 10)).Checked(s == f.cur)
			if s.Title != "" && s.Title != s.App {
				it.Subtitle(clipRunes(s.Title, 42)) // 同应用的两格靠标题分
			}
			if it.Chosen() {
				a.fuseSendTo(s, notes())
			}
		}
	})
}

// fuseSendTo：把 notes 发到 s 那一格——切过去（置前它的窗口）、把它定为发送目标，再照常发送。
func (a *app) fuseSendTo(s *fuseSlot, notes []store.Note) {
	f := a.fuse
	if f == nil || !slices.Contains(f.slots, s) || len(notes) == 0 {
		return
	}
	if f.shot || f.resize != nil || f.railSort.active != "" || a.fuseDropBusy() || s.away {
		a.showHUD("info", tr("这一格现在切不过去，稍后再试"))
		return
	}
	diag.Push("融合: 发到第 %d 格 %s（窗口 %d，%d 条）", slices.Index(f.slots, s)+1, s.Bundle, s.ID, len(notes))
	if s != f.cur {
		a.fuseSwitch(s)
	}
	if !a.adoptTarget(macos.AppInfo{PID: s.PID, BundleID: s.Bundle, Name: s.App}) {
		return
	}
	a.send(notes) // 指了格子就是要外发：和「输出格式」那几项一样直接发，不走「详情窗开着就进卡片」
}
