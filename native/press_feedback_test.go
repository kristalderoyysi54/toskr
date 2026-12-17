package main

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 按下要立刻有反馈：设置导航、消息卡原来只有悬停变色，按住不动画面不变。
// 先悬停到位（排除悬停底色的变化），再按下，按住期间那一横条的画面必须变（按下微缩）。
func TestPressFeedbackOnRowsAndNav(t *testing.T) {
	pressChanges := func(t *testing.T, tt *ui.Tester, winW float32, label string) {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("找不到「%s」 %v", label, tt.Texts())
		}
		x, y := r.X+r.W/2, r.Y+r.H/2
		band := func() *image.RGBA { // 只取这一行上下 12pt 的横条（bandOf 按 380 宽换算，这里先折算）
			return bandOf(tt.Image(), (r.Y-12)*380/winW, (r.Y+r.H+12)*380/winW)
		}
		tt.Move(x, y)
		settle(tt)
		before := band()
		tt.Press(x, y)
		tt.Frame()
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		held := band()
		tt.Release(x, y)
		settle(tt)
		if samePix(before, held) {
			t.Fatalf("按住「%s」画面没有变化", label)
		}
	}
	t.Run("设置导航", func(t *testing.T) {
		stubPermissions(t)
		a, _ := testApp(t)
		a.openSettingsState()
		tt := ui.NewTester(a.settingsView, 1040, 700)
		settle(tt)
		pressChanges(t, tt, 1040, "数据与备份")
	})
	t.Run("消息卡", func(t *testing.T) {
		a, tt := testApp(t)
		a.patchSettings(func(x *store.Settings) { x.MessagesEnabled = true })
		a.store.IngestMessages([]store.Message{{MessageID: "m1", ConversationID: "c1", ConversationName: "项目群", SenderName: "小王", Text: "看一下这个", MentionedSelf: true, OccurredAtMs: time.Now().UnixMilli(), SourceApp: "Chat", SourceBundle: "com.example.im"}}, false)
		a.reload()
		tt.SetSize(380, 560)
		a.switchPage(pageNotes)
		a.noteSub = subMessages
		settle(tt)
		pressChanges(t, tt, 380, "看一下这个")
	})
}
