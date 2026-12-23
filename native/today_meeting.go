package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

// 日程里的线上会议（12-23 清单 任11）：开始前 joinLead 到结束，今天页的卡片、时间块和 ⌘K 都能直接进会，用默认浏览器打开。

const joinLead = 10 * time.Minute

func joinable(e macos.CalendarEvent, now time.Time) bool {
	return e.Meeting != "" && !e.AllDay && !now.Before(time.UnixMilli(e.StartMs).Add(-joinLead)) && now.UnixMilli() < e.EndMs
}

// joinChip：日程块右侧的「加入会议」。
func (a *app) joinChip(c *ui.Context, e macos.CalendarEvent) {
	s := stok(c)
	b := ui.Row(c).Height(18).Padding(0, 7).Radius(9).Background(s.primary.Alpha(0.12)).AlignItems(ui.Center).Shrink(0).Key("evj-" + e.ID).Role(ui.RoleButton).Label(tr("加入会议"))
	if b.Hovered() {
		b.Background(s.primary.Alpha(0.2))
	}
	b.Children(func() { text(c, tr("加入会议"), 10, 14, 600, s.primary).SingleLine() })
	if b.Clicked() {
		openLink(e.Meeting)
	}
}

// joinCommands：⌘K 里此刻能进的会。
func (a *app) joinCommands() []cmdItem {
	now := a.now()
	var out []cmdItem
	for _, e := range a.todayEvents(now) {
		if joinable(e, now) {
			id := "join"
			if len(out) > 0 {
				id = "join-" + itoa(len(out)+1)
			}
			out = append(out, cmdItem{id: id, group: "动作", label: fmt.Sprintf(tr("加入会议：%s"), eventTitle(e)), run: func() { openLink(e.Meeting) }})
		}
	}
	return out
}

func init() {
	for k, v := range map[string]string{"加入会议": "Join", "加入会议：%s": "Join meeting: %s"} {
		en[k] = v
	}
}
