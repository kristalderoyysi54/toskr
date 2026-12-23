package main

import (
	"context"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/ai"
	"github.com/toskr/native/internal/store"
)

// likeServer：同 ai.prepare 的上限，超出的部分到不了服务端；回来的文字把「旧」改成「新」。
func likeServer(text string) string {
	if r := []rune(text); len(r) > ai.MaxInput {
		text = string(r[:ai.MaxInput])
	}
	return strings.TrimSpace(strings.ReplaceAll(text, "旧", "新"))
}

func longText(paras int) string {
	var ps []string
	for i := range paras {
		ps = append(ps, "第"+itoa(i)+"段旧稿"+strings.Repeat("内容", 60))
	}
	return strings.Join(ps, "\n\n")
}

// 笔3：超过上限的卡只改前一段，后半段原样接回；状态行说清楚改到哪里。
func TestLongCardAIReviewKeepsTail(t *testing.T) {
	origStream, origOpen := aiRewriteStream, openDetailFn
	t.Cleanup(func() { aiRewriteStream, openDetailFn = origStream, origOpen })
	openDetailFn = func(a *app, n store.Note) {
		*a.detail = detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
		a.detail.text = n.Text
	}
	aiRewriteStream = func(_ context.Context, _ ai.Config, _, text string, _ func(string)) (string, error) {
		return likeServer(text), nil
	}
	long := longText(140)
	a, _ := testApp(t, long)
	for _, act := range []aiAction{aiActions[0], aiActions[2]} { // 逐段核对、整篇替换各一次
		n := a.store.Notes()[0]
		a.runAI(n, act)
		rv := a.detail.review
		waitFor(t, func() bool { return rv.done })
		dt := ui.NewTester(a.detailView, 560, 540)
		dt.Frame()
		if !dt.HasText("后面") || !dt.HasText("字保持原样") {
			t.Fatalf("%s：要说明只改了前面 %v", act.label, dt.Texts()[:min(12, len(dt.Texts()))])
		}
		dt.Key(ui.Cmd, ui.KeyEnter)
		dt.Frame()
		got, _ := a.store.Note(n.ID)
		head, tail := ai.Split(long)
		if len([]rune(head)) > ai.MaxInput || head+tail != long || !strings.HasPrefix(tail, "\n\n第") {
			t.Fatal("要在段落之间切开")
		}
		if got.Text != strings.ReplaceAll(head, "旧", "新")+tail {
			t.Fatalf("%s：后半段要原样留着，%d 字 → %d 字", act.label, len([]rune(long)), len([]rune(got.Text)))
		}
		a.hudUndo()
		a.reload()
	}
}

// 笔3：划词改写选中超过上限时，没发出去的部分同样留着。
func TestLongSelectionAIKeepsTail(t *testing.T) {
	orig := aiRewrite
	t.Cleanup(func() { aiRewrite = orig })
	aiRewrite = func(_ context.Context, _ ai.Config, _, text string) (string, error) { return likeServer(text), nil }
	long := longText(140)
	a, _ := testApp(t, long)
	n := a.store.Notes()[0]
	*a.detail = detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, text: n.Text}
	a.runAIOnSelection(n, 0, len([]rune(long)), long, aiActions[0])
	waitFor(t, func() bool { return a.aiBusy == "" && strings.HasPrefix(a.hudText, "已处理选中内容") })
	drainHeadless()
	cur, _ := a.store.Note(n.ID)
	got := a.detailSource(cur)
	head, tail := ai.Split(long)
	if got != strings.ReplaceAll(head, "旧", "新")+tail {
		t.Fatalf("%d 字 → %d 字", len([]rune(long)), len([]rune(got)))
	}
	if !strings.Contains(a.hudSub, "字保持原样") {
		t.Fatalf("气泡要说明：%q / %q", a.hudText, a.hudSub)
	}
}
