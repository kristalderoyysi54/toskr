package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/ai"
	"github.com/toskr/native/internal/store"
)

// 关窗、换卡时改动照样出「已保存「…」」，撤销恢复到进编辑前（中途静默保存过也一样）；正文删空退回进编辑前。
func TestDetailLeaveUndo(t *testing.T) {
	old := detailAutosave
	detailAutosave = 30 * time.Millisecond
	t.Cleanup(func() { detailAutosave = old })
	a, _ := testApp(t)
	n := addNote(t, a, store.Note{Section: store.SectionInbox, Title: "会议纪要", Text: "原文"})
	dt := detailTester(t, a, n)
	text := func() string { x, _ := a.store.Note(n.ID); return x.Text }
	a.enterDetailEdit(n)
	dt.Frame()
	a.detail.title = n.Title
	dt.Frame()
	a.detail.text = "改了一半"
	dt.Frame()
	waitFor(t, func() bool { return text() == "改了一半" })
	if a.hudUndo != nil || !a.detail.edit {
		t.Fatal("静默保存不出气泡、不退出编辑")
	}
	a.detail.text = "改完了"
	a.leaveDetail()
	if text() != "改完了" || a.hudText != "已保存「会议纪要」" || a.hudUndo == nil {
		t.Fatalf("%q %q", text(), a.hudText)
	}
	a.hudUndo()
	if text() != "原文" {
		t.Fatalf("撤销恢复到进编辑前 %q", text())
	}
	n, _ = a.store.Note(n.ID)
	a.hudUndo, a.hudText = nil, ""
	a.enterDetailEdit(n)
	dt.Frame()
	a.detail.text = "又改"
	dt.Frame()
	waitFor(t, func() bool { return text() == "又改" })
	a.detail.text = " "
	a.leaveDetail()
	if text() != "原文" || a.hudUndo != nil {
		t.Fatalf("删空 = 放弃 %q", text())
	}
}

// 阅读时 ↓ 先滚正文，到底停一下再按才换下一张；短的直接换；↑ 往回。固定的窗口、编辑中不换。面板 ↑↓ 带着详情换。
func TestDetailArrowsSwitch(t *testing.T) {
	a, tt := testApp(t)
	short := addNote(t, a, store.Note{Section: store.SectionInbox, Text: "短的一张"})
	long := addNote(t, a, store.Note{Section: store.SectionInbox, Text: strings.Repeat("很长的一段正文，要滚着看。\n\n", 60)})
	first := addNote(t, a, store.Note{Section: store.SectionInbox, Text: "第一张"})
	a.switchPage(pageNotes)
	tt.Frame()
	dt := detailTester(t, a, first)
	key := func(k ui.Key) {
		dt.Key(0, k)
		dt.Frame()
		dt.Advance(time.Second)
		dt.Frame()
		dt.Frame()
	}
	key(ui.KeyDown)
	if a.detail.id != long.ID || a.notes[a.selected].ID != long.ID {
		t.Fatalf("短的直接换到下一张，列表选中也跟着 %s", a.detail.id)
	}
	key(ui.KeyDown)
	if a.detail.id != long.ID || a.detail.scroll.Y < 40 {
		t.Fatalf("先滚正文 %v", a.detail.scroll.Y)
	}
	for range 40 { // 一路按着滚到底：不会顺手翻过去
		dt.Key(0, ui.KeyDown)
		dt.Frame()
		dt.Advance(60 * time.Millisecond)
	}
	if y, end := a.detail.scroll.Y, a.detail.scroll.MaxY; a.detail.id != long.ID || y < end-1 {
		t.Fatalf("应滚到底、还是这一张 %v / %v", y, end)
	}
	dt.Advance(time.Second)
	key(ui.KeyDown)
	if a.detail.id != short.ID {
		t.Fatal("停一下再按才换")
	}
	key(ui.KeyUp)
	if a.detail.id != long.ID {
		t.Fatal("↑ 往回")
	}
	a.detail.pinned = true
	key(ui.KeyUp)
	if a.detail.id != long.ID {
		t.Fatal("固定的不换")
	}

	p := &detailPane{st: a.detail}
	a.panes, a.curPane, a.keyPane = []*detailPane{p}, p, p
	a.detail.pinned = false
	a.focusAt(a.noteIdx[short.ID])
	a.followDetail()
	waitFor(t, func() bool { return p.st.id == short.ID })
	a.enterDetailEdit(short)
	a.focusAt(a.noteIdx[first.ID])
	a.followDetail()
	time.Sleep(100 * time.Millisecond)
	drainHeadless()
	if p.st.id != short.ID {
		t.Fatal("编辑中不跟")
	}
}

// AI 断在半路：核对页留住已收到的部分，只能另存或重试；正在跑时再点有提示；离开这张卡时停掉请求。
func TestAIReviewCut(t *testing.T) {
	origStream, origOpen := aiRewriteStream, openDetailFn
	t.Cleanup(func() { aiRewriteStream, openDetailFn = origStream, origOpen })
	openDetailFn = func(a *app, n store.Note) {
		*a.detail = detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, text: n.Text}
	}
	var out string
	var err error
	hold := make(chan struct{})
	aiRewriteStream = func(ctx context.Context, _ ai.Config, _, _ string, _ func(string)) (string, error) {
		select {
		case <-hold:
			return out, err
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	a, _ := testApp(t, "原来的一段话")
	n := a.store.Notes()[0]
	out, err = "收到的前半", ai.ErrCut
	a.runAI(n, aiActions[0])
	a.runAI(n, aiActions[1])
	if a.hudText != "上一个还在生成" {
		t.Fatal(a.hudText)
	}
	rv := a.detail.review
	hold <- struct{}{}
	waitFor(t, func() bool { return rv.done })
	dt := ui.NewTester(a.detailView, 520, 420)
	dt.Frame()
	for _, s := range []string{"和 AI 服务的连接断了", "收到的前半", "另存为新卡", "重试 ⌘⏎", "放弃"} {
		if !dt.HasText(s) {
			t.Fatalf("缺「%s」%v", s, dt.Texts())
		}
	}
	shotLD(t, a, dt, "ai-cut")
	out, err = "", errors.New("x")
	dt.Key(ui.Cmd, ui.KeyEnter) // 重试，不是替换原文
	dt.Frame()
	if x, _ := a.store.Note(n.ID); x.Text != "原来的一段话" || a.aiBusy != n.ID {
		t.Fatal("⌘⏎ 应重试")
	}
	a.leaveDetail()
	if a.aiBusy != "" || a.aiCancel != nil {
		t.Fatal("离开时应停掉请求")
	}
	out, err = "收到的前半", ai.ErrIdle
	a.runAI(n, aiActions[0])
	rv = a.detail.review
	hold <- struct{}{}
	waitFor(t, func() bool { return rv.done })
	dt.Frame()
	mustClick(t, dt, "另存为新卡")
	dt.Frame()
	if ns := a.store.Notes(); len(ns) != 2 || noteByText(a, "收到的前半").ID == "" {
		t.Fatalf("%d", len(ns))
	}
}
