package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 几张卡一起发：预检里能换顺序、这次不带、加回来，保留 / 替换跟着卡走，拼法记住；改过正文后不能再调。
func TestPreflightCards(t *testing.T) {
	a, sys := openCheck(t, "丙："+pfMail, "乙的正文", "甲 "+pfMail)
	tt := ui.NewTester(a.panelView, 380, 760)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	first := func() string { return a.pending[0].Text }
	top := first()
	if !tt.HasText("3 张卡") || !tt.HasText("拼法") || !tt.HasText("tokens") {
		t.Fatal(tt.Texts())
	}
	flowShot(t, tt, "pf-cards")
	keepID := a.pf.items[len(a.pf.items)-1].id // 保留最后一张里的那处
	last := a.pending[2].ID
	a.pfKeep(func(it pfItem) bool { return it.id == keepID })

	from, ok1 := tt.Find("拖动排序：" + a.pending[2].Text)
	to, ok2 := tt.Find("拖动排序：" + top)
	if !ok1 || !ok2 {
		t.Fatal(tt.Texts())
	}
	x := from.X + 40
	tt.Press(x, from.Y+13)
	tt.Move(x, from.Y+5)
	tt.Frame()
	tt.Move(x, to.Y+13)
	tt.Frame()
	tt.Move(x, to.Y+12)
	tt.Frame()
	tt.Release(x, to.Y+12)
	tt.Frame()
	tt.Frame()
	if a.pending[0].ID != last || a.pf.preAlias[0].ID != last || first() == top || !strings.HasPrefix(a.pf.final, "1. "+first()) {
		t.Fatalf("最后一张应拖到最前 %q", a.pf.final)
	}
	if n := len(a.pf.kept); n != 1 || !a.pf.kept[pfID(0, a.pf.items[0].f)] {
		t.Fatalf("保留的那处跟着卡走 %v", a.pf.kept)
	}
	tt.Advance(time.Second)
	mustClick(t, tt, "空一行")
	tt.Frame()
	if a.store.Settings().JoinStyle != "blank" || strings.Contains(a.pf.final, "1. ") || strings.Count(a.pf.final, "\n\n") != 2 {
		t.Fatalf("%q", a.pf.final)
	}
	a.pfReplace(func(it pfItem) bool { return it.note != 0 }) // 另一处替换掉
	tt.Frame()
	gone := slices.IndexFunc(a.pending, func(n store.Note) bool { return strings.Contains(n.Text, "[EMAIL_01]") })
	a.pfDropCard(gone)
	tt.Frame()
	tt.Frame()
	if len(a.pending) != 2 || strings.Contains(a.pf.final, "[EMAIL_01]") || !tt.HasText("加回 1 张") {
		t.Fatalf("%q %v", a.pf.final, tt.Texts())
	}
	flowShot(t, tt, "pf-cards-out")
	mustClick(t, tt, "加回 1 张")
	tt.Frame()
	if len(a.pending) != 3 || !strings.Contains(a.pending[2].Text, "[EMAIL_01]") || len(a.pf.items) != 1 {
		t.Fatalf("加回来的仍是替换过的 %+v", a.pending)
	}
	drop := a.pending[1].ID
	a.pfDropCard(1)
	want := a.pf.final
	a.pfSend(pfEval{canSend: true})
	waitFor(t, func() bool { return len(sys.sent()) == 1 })
	if sys.sent()[0] != want {
		t.Fatalf("%q", sys.sent()[0])
	}
	deliverSettled(t, a)
	if ids := a.store.Deliveries()[0].SourceIDs; len(ids) != 2 || slices.Contains(ids, drop) {
		t.Fatalf("没带上的卡不算这次发送的 %v", ids)
	}
	if _, ok := a.store.Note(drop); !ok {
		t.Fatal("只是这次不带，不删卡")
	}
}

func TestSendQueueTopDown(t *testing.T) {
	a, _ := testApp(t, "下", "上")
	a.sys, a.target = &recSys{}, macos.FrontApp{PID: 42, Name: "Cursor"}
	a.sendQueue()
	if len(a.pending) != 2 || a.pending[0].ID != a.notes[0].ID {
		t.Fatalf("%+v", a.pending)
	}
	if tokenEstimate("你好 hello") != 4 || tokenEstimate(strings.Repeat("字", 1234)) != 1200 {
		t.Fatal(tokenEstimate("你好 hello"), tokenEstimate(strings.Repeat("字", 1234)))
	}
}
