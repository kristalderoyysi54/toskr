package main

import (
	"testing"
	"time"

	"github.com/toskr/native/internal/secretcodec"
	"github.com/toskr/native/internal/store"
)

// 消息、秘文、账单列表删一条：被删的原地淡出、下面的平移补位，不是瞬间换成最终画面。
// 删后 60ms 的画面必须和走完后的画面不同（HEAD 上两者一样）。
func TestListDeleteSlidesInsteadOfJumping(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name  string
		setup func(a *app)
		del   func(a *app)
	}{
		{"消息", func(a *app) {
			a.patchSettings(func(x *store.Settings) { x.MessagesEnabled = true })
			for i, s := range []string{"甲", "乙", "丙"} {
				a.store.IngestMessages([]store.Message{{MessageID: "m" + s, ConversationID: "c1", ConversationName: "项目群", SenderName: s, Text: "消息 " + s, MentionedSelf: true, OccurredAtMs: now.Add(time.Duration(-i) * time.Minute).UnixMilli(), SourceApp: "Chat", SourceBundle: "com.example.im"}}, false)
			}
			a.reload()
			a.switchPage(pageNotes)
			a.noteSub = subMessages
		}, func(a *app) { a.store.RemoveMessages([]string{a.messages[1].ID}); a.reload() }},
		{"秘文", func(a *app) {
			a.patchSettings(func(x *store.Settings) { x.SecretEnabled = true })
			for i := range 3 {
				ct, _ := secretcodec.Seal(itoa(i), "k", secretcodec.StyleClassic)
				a.store.AddSecret(store.Secret{Text: ct, Direction: "in", CreatedAt: now.Add(time.Duration(-i) * time.Minute)})
			}
			a.reload()
			a.switchPage(pageNotes)
			a.noteSub = subSecret
		}, func(a *app) { a.store.DeleteSecret(a.secrets[1].ID); a.reload() }},
		{"账单", func(a *app) {
			a.patchSettings(func(x *store.Settings) { x.SubscriptionsEnabled = true })
			for i, n := range []string{"Netflix", "Spotify", "iCloud"} {
				a.store.AddBill(store.Bill{Kind: "subscription", Name: n, Amount: 15, Currency: "US$", Cycle: "monthly", NextDueAt: now.AddDate(0, 0, i+1), Status: "active"})
			}
			a.reload()
			a.switchPage(pageTasks)
			a.taskSub = 2
		}, func(a *app) { a.store.DeleteBill(a.bills[1].ID); a.reload() }},
	}
	for _, cs := range cases {
		t.Run(cs.name, func(t *testing.T) {
			a, tt := testApp(t)
			tt.SetSize(380, 700)
			cs.setup(a)
			settle(tt)
			cs.del(a)
			tt.Frame()
			tt.Advance(60 * time.Millisecond)
			tt.Frame()
			mid := bandOf(tt.Image(), 0, 700)
			settle(tt)
			if samePix(mid, bandOf(tt.Image(), 0, 700)) {
				t.Fatal("删后 60ms 已经是最终画面：被删的卡没有淡出、下面的没有平移")
			}
		})
	}
}
