package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func kbClips(t *testing.T, n int) (*app, *ui.Tester, *recSys) {
	a, tt := testApp(t)
	sys := &recSys{}
	a.sys = sys
	a.target = macos.FrontApp{PID: 42, Name: "Cursor"}
	tt.SetSize(360, 760)
	for i := n - 1; i >= 0; i-- {
		a.store.Add(store.Note{Section: store.SectionClipboard, Text: fmt.Sprintf("剪贴第%02d条", i+1), SourceApp: "Safari"})
	}
	a.switchPage(pageClip)
	tt.Frame()
	return a, tt, sys
}

func (r *recSys) wrote(s string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.ContainsFunc(r.writes, func(w string) bool { return strings.Contains(w, s) })
}

// 剪3：没勾选时 ⌘⏎ / ⌘C 处理键盘选中的那条（搜索框有焦点时 ⌘⏎ 也行）；没有高亮就什么都不做。
func TestCmdEnterSendsKeyboardPick(t *testing.T) {
	a, tt, sys := kbClips(t, 5)
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	if a.deliverBusy || len(sys.writes) != 0 {
		t.Fatal("没有选中的条目时 ⌘⏎ 不该发送")
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyC)
	tt.Frame()
	if !sys.wrote("剪贴第02条") {
		t.Fatalf("⌘C 应复制选中的那条 %v", sys.writes)
	}
	sys.mu.Lock()
	sys.writes = nil
	sys.mu.Unlock()
	a.query, a.searchOpen = "第0", true
	a.selected = 0
	a.reload()
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	want := a.notes[a.selected].Text
	if hs := a.keyHints(); !slices.ContainsFunc(hs, func(h [2]string) bool { return h[0] == "⌘⏎" }) {
		t.Fatalf("搜索时的提示行要写 ⌘⏎ %v", hs)
	}
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	waitFor(t, func() bool { return sys.wrote(want) })
}

// 剪3 的误发：上面插进新剪贴时选中跟着原来那条；换页、收起面板再回来后，⌘⏎ 不发上次停着的那条。
func TestKeyboardPickNeverStale(t *testing.T) {
	a, tt, sys := kbClips(t, 5)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	want := a.notes[a.selected].ID
	a.store.Add(store.Note{Section: store.SectionClipboard, Text: "刚复制的", SourceApp: "Safari"})
	a.reload()
	tt.Frame()
	if ns := a.keyNotes(); len(ns) != 1 || ns[0].ID != want || a.notes[0].Text != "刚复制的" {
		t.Fatalf("选中应跟着原来那条：%v", ns)
	}
	for name, leave := range map[string]func(){
		"换页": func() { a.switchPage(pageNotes); a.switchPage(pageClip) },
		"收起": func() { a.hidePanelNow() },
	} {
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if len(a.keyNotes()) != 1 {
			t.Fatal("前提：键盘选中了一条")
		}
		leave()
		tt.Frame()
		tt.Key(ui.Cmd, ui.KeyEnter)
		tt.Frame()
		if a.deliverBusy || len(sys.writes) != 0 {
			t.Fatalf("%s后 ⌘⏎ 不该发送", name)
		}
	}
}

// 剪4：从 ⌘K、气泡定位到折叠段里的一条：展开那一段并选中。
func TestFocusNoteOpensFoldedBand(t *testing.T) {
	a, tt, _ := kbClips(t, 3)
	n := a.notes[1]
	a.toggleClipBand(a.clipBandAt(n, newBandClock(a.now())))
	tt.Frame()
	if len(a.notes) != 0 {
		t.Fatalf("前提：整段收起 %d", len(a.notes))
	}
	a.focusNote(n)
	tt.Frame()
	if a.focusID() != n.ID || !tt.HasText(n.Text) {
		t.Fatalf("应展开并选中 %q：%v", n.Text, tt.Texts())
	}
}

// 剪4：连按 ↓ 时列表跟着滚，选中行一直在可视区里。
func TestClipListFollowsKeyboard(t *testing.T) {
	a, tt, _ := kbClips(t, 60)
	for range 30 {
		tt.Key(0, ui.KeyDown)
		tt.Frame()
	}
	tt.Frame()
	see := func(when string) {
		s := a.notes[a.selected].Text
		if r, ok := tt.Find(s); !ok || r.Y < 100 || r.Y+r.H > 740 {
			t.Fatalf("%s：选中的「%s」要在可视区里 %+v（滚动 %.0f）", when, s, r, a.clipScroll.Y)
		}
	}
	if a.selected != 29 {
		t.Fatal(a.selected)
	}
	see("往下")
	for range 25 {
		tt.Key(0, ui.KeyUp)
		tt.Frame()
	}
	tt.Frame()
	see("往上")
}

// 剪4：折叠的分段不参与 ↑↓、⌘1–9、⌘A。
func TestFoldedClipBandSkipped(t *testing.T) {
	a, tt, sys := kbClips(t, 3)
	_ = a.store.SetKept(a.notes[2].ID, true)
	tt.Frame()
	if a.notes[0].Text != "剪贴第03条" {
		t.Fatalf("置顶的排最前：%s", a.notes[0].Text)
	}
	if err := tt.Click("置顶"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if a.notes[a.selected].Text != "剪贴第01条" {
		t.Fatalf("↓ 落到第一条看得见的，got %s", a.notes[a.selected].Text)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Frame()
	if a.chosen.Len() != 2 {
		t.Fatalf("⌘A 只选看得见的 2 条，got %d", a.chosen.Len())
	}
	a.chosen.Clear()
	tt.Key(ui.Cmd, ui.Key1)
	tt.Frame()
	waitFor(t, func() bool { return sys.wrote("剪贴第01条") })
}

// 剪4：图片墙里 ↑↓ 换排，不是换到右边一张。
func TestClipWallMovesByRow(t *testing.T) {
	for _, c := range []struct{ sel, d, want int }{
		{0, 1, 3}, {1, 1, 4}, {2, 1, 4}, {4, 1, 6}, {6, 1, 6}, {6, -1, 4}, {5, -1, 3}, {3, -1, 0}, {1, -1, 1},
	} { // 两段：5 张、2 张；3 列
		if got := wallStep([]int{5, 2}, 3, c.sel, c.d); got != c.want {
			t.Errorf("从 %d 走 %d：got %d want %d", c.sel, c.d, got, c.want)
		}
	}
}

// 剪4 + 笔11：笔记页同样跟着滚；组头能停，→ / ⏎ 打开收起的分组，← 收起；⌥⌘← / → 换组并打开。
func TestNoteGroupsByKeyboard(t *testing.T) {
	a, tt := testApp(t)
	tt.SetSize(360, 760)
	one, two := a.store.AddSection("甲组"), a.store.AddSection("乙组")
	for i := 20; i >= 1; i-- {
		a.store.Add(store.Note{Section: one, Text: fmt.Sprintf("甲%02d", i)})
	}
	a.store.Add(store.Note{Section: two, Text: "乙01"})
	for _, s := range a.store.Sections() {
		s.Collapsed = true
		_ = a.store.UpdateSection(s)
	}
	a.reload()
	settle := func() {
		for range 4 {
			tt.Frame()
			tt.Advance(300 * time.Millisecond)
		}
		tt.Frame()
	}
	settle()
	press := func(m ui.Modifiers, k ui.Key) { tt.Key(m, k); settle() }
	collapsed := func(id string) bool {
		for _, s := range a.store.Sections() {
			if s.ID == id {
				return s.Collapsed
			}
		}
		return false
	}
	for range 5 {
		if a.headOn() == one {
			break
		}
		press(0, ui.KeyDown)
	}
	if a.headOn() != one {
		t.Fatalf("全部收起时 ↓ 能停到组头 %q", a.headOn())
	}
	press(ui.Cmd, ui.KeyBackspace)
	if len(a.store.Notes()) != 21 {
		t.Fatal("停在组头上时 ⌘⌫ 不能删卡")
	}
	shotLD(t, a, tt, "kb-head")
	press(0, ui.KeyRight)
	if collapsed(one) || a.headOn() != "" || a.notes[a.selected].Text != "甲01" {
		t.Fatalf("→ 展开并选中第一张 collapsed=%v head=%q", collapsed(one), a.headOn())
	}
	for range 19 {
		tt.Key(0, ui.KeyDown)
		tt.Frame()
	}
	settle()
	if r, ok := tt.Find("甲20"); a.notes[a.selected].Text != "甲20" || !ok || r.Y+r.H > 700 || r.Y < 100 {
		t.Fatalf("选中的要在可视区里：%s %+v", a.notes[a.selected].Text, r)
	}
	press(0, ui.KeyDown)
	if a.headOn() != two {
		t.Fatalf("过了最后一张停到下一个组头 %q", a.headOn())
	}
	press(0, ui.KeyEnter)
	if collapsed(two) || a.notes[a.selected].Text != "乙01" {
		t.Fatal("⏎ 也能展开")
	}
	press(0, ui.KeyUp)
	press(0, ui.KeyLeft)
	if !collapsed(two) || a.headOn() != two {
		t.Fatal("组头上 ← 收起，焦点留在组头")
	}
	a.section = two
	press(ui.Cmd|ui.Alt, ui.KeyLeft)
	if a.section != one || collapsed(one) || a.notes[a.selected].Section != one {
		t.Fatalf("⌥⌘← 打开上一组并换目标 %q", a.section)
	}
	for range 4 {
		press(ui.Cmd|ui.Alt, ui.KeyRight)
		if a.section == store.SectionClipboard {
			t.Fatal("跳过「剪贴板」")
		}
	}
}
