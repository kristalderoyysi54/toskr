package main

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 乱编一通：不崩，草稿就是编辑框里的字，键盘不离开编辑框，全部撤销回到开头，存下的就是看见的。
// 「代码卡里按 ↑ 崩溃」「⇧Tab 以后打的字丢了」都是这样查出来的。种子固定，每次跑的都一样；改了编辑框想多查，把 24 调大。
func TestDraftRandomEdits(t *testing.T) {
	pieces := []string{"# 标题", "回调的**超时**是 `5 秒`。", "- 一项", "  - [ ] 下级", "2. 第二", "> 引用", "```go\nx()\n```",
		"| 甲 | 乙 |\n|---|---|\n| 1 | **2** |", "", "😀 é", "\ta", "没收尾 **"}
	typed := []string{"字", " ", "**", "`", "- ", "# ", "|", "> ", "```", "😀"}
	pasted := []string{"两行\n文字", "https://a.b/c", "| 表 | 头 |\n|---|---|\n| 1 | 2 |"}
	keys := []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeyEnter, ui.KeyEnter, ui.KeyTab, ui.KeyTab, ui.KeyBackspace, ui.KeyBackspace, ui.KeyDelete}
	mods := []ui.Modifiers{0, 0, 0, ui.Shift, ui.Shift, ui.Alt, ui.Cmd}
	for seed := range uint64(24) {
		r := rand.New(rand.NewPCG(seed, 0))
		doc := func() string {
			s := "头"
			for range 1 + r.IntN(8) {
				s += "\n" + pieces[r.IntN(len(pieces))]
			}
			return s
		}
		var a *app
		var dt *ui.Tester
		var n store.Note
		mixed := seed%3 == 0
		if mixed {
			a, dt, n = mixedTester(t, 0, 0, doc(), doc())
		} else {
			n = store.Note{Section: store.SectionInbox, Text: doc()}
			if seed%6 == 1 {
				n.Kind, n.CodeLang = "code", "go"
			}
			a, _ = testApp(t)
			n, _, _ = a.store.Add(n)
			dt = editTester(t, a, n)
		}
		drafts := func() string {
			a.syncDraft()
			if mixed {
				return blockTexts(a)
			}
			return a.detail.text
		}
		first := drafts()
		for step := range 40 {
			switch k := r.IntN(20); {
			case k < 7:
				dt.Type(typed[r.IntN(len(typed))])
			case k < 14:
				if m, key := mods[r.IntN(len(mods))], keys[r.IntN(len(keys))]; m != ui.Cmd || key != ui.KeyEnter { // ⌘⏎ 是保存
					dt.Key(m, key)
				}
			case k < 17:
				dt.Command([]string{"undo", "redo", "cut", "selectAll"}[r.IntN(4)])
			case k < 18:
				dt.SetClipboard(pasted[r.IntN(len(pasted))])
				dt.Command("paste")
			case k < 19:
				dt.Key(ui.Cmd, []ui.Key{ui.KeyB, ui.KeyI}[r.IntN(2)])
			default:
				a.detail.editRaw = !a.detail.editRaw
			}
			dt.Frame()
			var seen []string
			for _, e := range a.draftEds() {
				seen = append(seen, e.st.Buffer.String())
			}
			if got := strings.Join(seen, " / "); got != drafts() {
				t.Fatalf("种子 %d 第 %d 步：草稿 %q，编辑框 %q", seed, step, drafts(), got)
			}
			if a.edFocused() < 0 {
				t.Fatalf("种子 %d 第 %d 步：键盘不在编辑框里", seed, step)
			}
		}
		for _, e := range a.draftEds() {
			for e.st.Buffer.CanUndo() {
				e.st.Buffer.Undo()
			}
		}
		if got := drafts(); got != first {
			t.Errorf("种子 %d：全部撤销后 %q，开头是 %q", seed, got, first)
		}
		for _, e := range a.draftEds() {
			for e.st.Buffer.CanRedo() {
				e.st.Buffer.Redo()
			}
		}
		last := strings.TrimSpace(drafts())
		dt.Key(ui.Cmd, ui.KeyEnter)
		waitPlace(dt)
		if n, _ = a.store.Note(n.ID); !mixed && last != "" && strings.TrimSpace(n.Text) != last { // 图文卡存的时候会去掉空的一段；清空了不存
			t.Errorf("种子 %d：存下 %q，编辑框里是 %q", seed, n.Text, last)
		}
	}
}
