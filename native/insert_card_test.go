package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func TestAddClipsToOpenCard(t *testing.T) {
	orig := detailVisible
	t.Cleanup(func() { detailVisible = orig })
	detailVisible = func(*app) bool { return true }
	a, tt := testApp(t)
	sys := &recSys{}
	a.sys = sys
	target, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "目标正文"})
	c1, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Text: "剪贴一"})
	c2, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Text: "剪贴二"})
	img := imageNote(t, a)
	_ = a.store.MoveToAt(img.ID, store.SectionClipboard, 0)
	img, _ = a.store.Note(img.ID)
	*a.detail = detailState{id: target.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
	a.detail.text = target.Text
	a.switchPage(pageClip)
	a.reload()
	a.chosen.Add(c1.ID)
	a.chosen.Add(c2.ID)
	a.chosen.Add(img.ID)
	tt.Frame()
	if tt.HasText("添加到卡片") {
		t.Fatalf("阅读态照常外发，按钮不应显示「添加到卡片」 %v", tt.Texts())
	}
	a.enterDetailEdit(target)
	tt.Frame()
	if !tt.HasText("添加到卡片") {
		t.Fatalf("编辑中按钮应如实显示目的地 %v", tt.Texts())
	}
	a.detail.edit, a.detail.blocks = false, nil
	a.detail.text = target.Text
	a.addToOpenCard(a.chosenNotes()) // 阅读态拖卡片进来（详情窗 Drop）仍走这里：直接写进卡片
	got, _ := a.store.Note(target.ID)
	if got.Text != "目标正文\n\n1. 剪贴二\n2. 剪贴一" {
		t.Fatalf("%q", got.Text)
	}
	if got.ImageFile != img.ImageFile || len(sys.sent()) != 0 {
		t.Fatalf("图片应追加、不外发 %+v %v", got, sys.sent())
	}
	if a.chosen.Len() != 0 {
		t.Fatal("添加后清空选择")
	}
	// 编辑中：进草稿
	a.enterDetailEdit(got)
	a.addToOpenCard([]store.Note{c1})
	if a.detail.text != got.Text+"\n\n剪贴一" {
		t.Fatalf("%q", a.detail.text)
	}
	// 只选了目标自身
	a.detail.edit = false
	a.chosen.Add(target.ID)
	a.addToOpenCard([]store.Note{target})
	tt.Frame()
	_ = ui.KeyEscape
}

func TestAppendPreviewContent(t *testing.T) {
	for _, c := range [][3]string{{"", "x", "x"}, {"a", "x", "a\n\nx"}, {"a\n", "x", "a\n\nx"}, {"a\n\n", "x", "a\n\nx"}, {"a", "  ", "a"}} {
		if got := appendPreviewContent(c[0], c[1]); got != c[2] {
			t.Errorf("%q+%q=%q want %q", c[0], c[1], got, c[2])
		}
	}
}

// 详情窗编辑中：在面板里双击剪贴卡 / 点卡片发送钮 = 追加进编辑草稿（含图片），不外发；笔记卡照常外发。
func TestListSendsIntoEditingDetail(t *testing.T) {
	orig := detailVisible
	t.Cleanup(func() { detailVisible = orig })
	detailVisible = func(*app) bool { return true }
	a, _ := testApp(t)
	sys := &recSys{}
	a.sys = sys
	target, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "目标正文"})
	clip, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Text: "剪贴内容"})
	*a.detail = detailState{id: target.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
	a.enterDetailEdit(target)
	a.cardDoubleClick(clip, 0, true)
	if a.detail.text != "目标正文\n\n剪贴内容" || len(sys.sent()) != 0 {
		t.Fatalf("双击剪贴卡应进草稿不外发 %q sent=%v", a.detail.text, sys.sent())
	}
	if got, _ := a.store.Note(target.ID); got.Text != "目标正文" {
		t.Fatal("编辑中只改草稿，保存时才落库")
	}
	img := imageNote(t, a)
	_ = a.store.MoveToAt(img.ID, store.SectionClipboard, 0)
	img, _ = a.store.Note(img.ID)
	a.sendFromList([]store.Note{img})
	if len(a.detail.blocks) == 0 && len(sys.sent()) != 0 {
		t.Fatalf("剪贴图片也应进卡片 sent=%v", sys.sent())
	}
	if a.insertsIntoOpenCard([]store.Note{target}) {
		t.Fatal("笔记卡不进打开的卡片（照常外发）")
	}
}

// 详情编辑中从面板添加：插在光标处；有选区则替换选区；光标未知追加到末尾。图文卡插进当前文字块，图片紧跟其后。
func TestInsertAtDetailCursor(t *testing.T) {
	orig := detailVisible
	t.Cleanup(func() { detailVisible = orig })
	detailVisible = func(*app) bool { return true }
	a, _ := testApp(t)
	a.sys = &recSys{}
	target, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "第一段\n第二段"})
	clip, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Text: "X"})
	*a.detail = detailState{id: target.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
	a.enterDetailEdit(target)
	a.detail.editSel, a.detail.editRange = [2]int{-1, -1}, [2]int{3, 3} // 光标在「第一段」之后
	a.sendFromList([]store.Note{clip})
	if a.detail.text != "第一段X\n第二段" || a.detail.editSel != [2]int{4, 4} {
		t.Fatalf("应插在光标处、光标落在后面 %q %v", a.detail.text, a.detail.editSel)
	}
	a.detail.editSel, a.detail.editRange = [2]int{-1, -1}, [2]int{5, 8} // 选中「第二段」（反向选也一样）
	a.sendFromList([]store.Note{clip})
	if a.detail.text != "第一段X\nX" {
		t.Fatalf("有选区应替换 %q", a.detail.text)
	}
	// 图文卡：插进当前文字块光标处，图片紧跟该块
	img := imageNote(t, a)
	_ = a.store.MoveToAt(img.ID, store.SectionClipboard, 0)
	img, _ = a.store.Note(img.ID)
	a.detail.blocks = []store.ContentBlock{{Type: "text", Text: "前后"}, {Type: "image", File: "a.png"}}
	a.detail.blkActive, a.detail.blkRange = 1, [2]int{1, 1}
	a.sendFromList([]store.Note{clip})
	if a.detail.blocks[0].Text != "前X后" || a.detail.blkSet != [3]int{1, 2, 2} {
		t.Fatalf("图文卡插在块内光标处 %+v %v", a.detail.blocks, a.detail.blkSet)
	}
	a.insertIntoDraft(target.ID, "", []store.ContentBlock{{Type: "image", File: img.ImageFile}})
	if len(a.detail.blocks) != 3 || a.detail.blocks[1].File != img.ImageFile {
		t.Fatalf("图片紧跟当前文字块 %+v", a.detail.blocks)
	}
}

// 拖进详情编辑器：落点按指针算到字；落在选区内替换选区，否则插在落点。
func TestDropIntoDetailDraft(t *testing.T) {
	for _, x := range []struct {
		text string
		x, y float32
		want int
	}{{"abc中文", 999, 5, 5}, {"abc中文", 0, 5, 0}, {"第一行\n第二行", 0, 30, 4}} { // 行尾右侧、行首、第二行行首
		_, _, e := liveTester(t, x.text, 0)
		if off, _ := e.at(x.x, x.y); runeAt(e.text, off) != x.want {
			t.Fatalf("%q 里点 (%v, %v) 应落在第 %d 个字前面，是 %d", x.text, x.x, x.y, x.want, runeAt(e.text, off))
		}
	}
	a, _ := testApp(t)
	target, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "甲乙丙"})
	src, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "Z"})
	*a.detail = detailState{id: target.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
	a.enterDetailEdit(target)
	a.detail.editRange = [2]int{0, 0}
	a.dropIntoDraft(target, []store.Note{src}, 1, [2]int{0, 0}, -1)
	if a.detail.text != "甲Z乙丙" {
		t.Fatalf("插在落点 %q", a.detail.text)
	}
	a.detail.editSel, a.detail.editRange = [2]int{-1, -1}, [2]int{2, 4} // 选中「乙丙」，落在选区里
	a.dropIntoDraft(target, []store.Note{src}, 3, [2]int{2, 4}, -1)
	if a.detail.text != "甲ZZ" {
		t.Fatalf("落在选区内替换 %q", a.detail.text)
	}
	a.dropIntoDraft(target, []store.Note{target}, 0, [2]int{-1, -1}, -1)
	if a.detail.text != "甲ZZ" {
		t.Fatal("拖自身不改")
	}
}

// 插入可撤销：气泡撤销退回插入前的草稿与选区；替换选区同理。
func TestInsertUndo(t *testing.T) {
	orig := detailVisible
	t.Cleanup(func() { detailVisible = orig })
	detailVisible = func(*app) bool { return true }
	a, _ := testApp(t)
	a.sys = &recSys{}
	target, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "甲乙丙"})
	clip, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Text: "Z"})
	*a.detail = detailState{id: target.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
	a.enterDetailEdit(target)
	a.detail.editSel, a.detail.editRange = [2]int{-1, -1}, [2]int{1, 2}
	a.sendFromList([]store.Note{clip})
	if a.detail.text != "甲Z丙" || a.hudText != tr("已替换选中内容") || a.hudUndo == nil {
		t.Fatalf("替换并给撤销 %q %q", a.detail.text, a.hudText)
	}
	a.hudUndo()
	if a.detail.text != "甲乙丙" || a.detail.editSel != [2]int{1, 2} {
		t.Fatalf("撤销应退回草稿与选区 %q %v", a.detail.text, a.detail.editSel)
	}
}

// 拖出预览：首条摘要 + 多张计数，按组缓存。
func TestCardDragPreview(t *testing.T) {
	registerFonts()
	o := cardDragOptions([]store.Note{{ID: "a", Text: "第一条\n第二行"}, {ID: "b", Text: "x"}}, false)
	img := o.Preview
	if img == nil || img.Bounds().Dx() != dragPreviewW || img.Bounds().Dy() != dragPreviewH {
		t.Fatalf("预览尺寸 %v", img)
	}
	if o2 := cardDragOptions([]store.Note{{ID: "a", Text: "第一条\n第二行"}, {ID: "b", Text: "x"}}, false); o2.Preview != img {
		t.Fatal("同一组应复用缓存")
	}
	if cardDragText([]store.Note{{Text: "一"}, {Text: "二"}}) != "1. 一\n2. 二" {
		t.Fatalf("多张拖出为编号列表 %q", cardDragText([]store.Note{{Text: "一"}, {Text: "二"}}))
	}
}

// 详情窗在阅读态（固定与否）：只是开着看，面板里发剪贴卡照常外发到目标光标处，不进这张卡；进编辑后才添加进卡。
func TestReadingDetailSendsExternally(t *testing.T) {
	orig := detailVisible
	t.Cleanup(func() { detailVisible = orig })
	detailVisible = func(*app) bool { return true }
	a, _ := testApp(t)
	a.sys = &recSys{}
	target, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "目标正文"})
	clip, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Text: "剪贴内容"})
	img := imageNote(t, a)
	_ = a.store.MoveToAt(img.ID, store.SectionClipboard, 0)
	img, _ = a.store.Note(img.ID)
	*a.detail = detailState{id: target.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, pinned: true}
	a.detail.text = target.Text
	notes := []store.Note{clip, img}
	if a.insertsIntoOpenCard(notes) {
		t.Fatal("固定 + 阅读态不应进卡")
	}
	a.sendFromList(notes)
	if got, _ := a.store.Note(target.ID); got.Text != "目标正文" || got.ImageFile != "" || len(got.Attachments) != 0 {
		t.Fatalf("卡片不应被改动 %+v", got)
	}
	a.enterDetailEdit(target)
	if !a.insertsIntoOpenCard(notes) {
		t.Fatal("固定但在编辑中：仍添加到光标处")
	}
	a.detail.edit, a.detail.pinned = false, false
	if a.insertsIntoOpenCard(notes) {
		t.Fatal("未固定的阅读态也照常外发（用户 2026-12-02：目标是 Claude 却进了详情窗）")
	}
	a.sendFromList(notes)
	if got, _ := a.store.Note(target.ID); got.Text != "目标正文" || got.ImageFile != "" || len(got.Attachments) != 0 {
		t.Fatalf("未固定阅读态卡片也不应被改动 %+v", got)
	}
}

// 详情编辑态光标在标题框：面板里「添加到打开的卡片光标处」应插进标题的光标处（多行压成一行），正文不动；可撤销。
func TestAddToOpenCardTitleCaret(t *testing.T) {
	orig := detailVisible
	t.Cleanup(func() { detailVisible = orig })
	detailVisible = func(*app) bool { return true }
	a, _ := testApp(t)
	target, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "正文内容"})
	clip, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Text: "剪贴\n内容"})
	dt := detailTester(t, a, target)
	a.enterDetailEdit(target)
	dt.Frame()
	dt.Frame()
	mustClick(t, dt, "笔记标题")
	dt.Type("周报")
	dt.Frame()
	a.addToOpenCard([]store.Note{clip})
	dt.Frame()
	if a.detail.title != "周报剪贴 内容" || a.detail.text != "正文内容" {
		t.Fatalf("应插进标题 title=%q body=%q", a.detail.title, a.detail.text)
	}
	dt.Type("!")
	dt.Frame()
	if a.detail.title != "周报剪贴 内容!" {
		t.Fatalf("插入后焦点与光标应留在标题末尾 %q", a.detail.title)
	}
	a.hudUndo()
	if a.detail.title != "周报" || a.detail.text != "正文内容" {
		t.Fatalf("撤销应还原标题 title=%q body=%q", a.detail.title, a.detail.text)
	}
}

// 详情窗编辑中用户点去了别的应用（Toskr 没有键盘窗口）：面板里发剪贴卡改回外发；详情窗重新获焦后恢复添加。
func TestDetailAwaySendsExternally(t *testing.T) {
	orig, origKey := detailVisible, ownKeyWindow
	t.Cleanup(func() { detailVisible, ownKeyWindow = orig, origKey })
	detailVisible = func(*app) bool { return true }
	key := true
	ownKeyWindow = func() bool { return key }
	a, _ := testApp(t)
	a.sys = &recSys{}
	target, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "目标正文"})
	clip, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Text: "剪贴内容"})
	*a.detail = detailState{id: target.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
	a.enterDetailEdit(target)
	notes := []store.Note{clip}
	a.watchDetailAway()
	if a.detailAway || !a.insertsIntoOpenCard(notes) {
		t.Fatal("Toskr 仍有键盘窗口：编辑中照常添加进卡")
	}
	key = false
	a.watchDetailAway()
	if !a.detailAway || a.insertsIntoOpenCard(notes) {
		t.Fatal("点去别的应用后应改回外发")
	}
	a.sendFromList(notes)
	if a.detail.text != "目标正文" {
		t.Fatalf("改回外发时草稿不应被改 %q", a.detail.text)
	}
	key = true
	a.watchDetailAway()
	if !a.detailAway {
		t.Fatal("只点回面板（详情窗未获焦）不清除")
	}
	a.detailAway = false // 详情窗 OnFocus
	if !a.insertsIntoOpenCard(notes) {
		t.Fatal("回到详情窗后恢复添加")
	}
}

// 「添加到卡片」气泡上的「改发到 <目标>」：撤销添加，照常外发。
func TestHUDResendUndoesAndSends(t *testing.T) {
	orig := detailVisible
	t.Cleanup(func() { detailVisible = orig })
	detailVisible = func(*app) bool { return true }
	a, _ := testApp(t)
	a.sys = &recSys{}
	target, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "目标正文"})
	clip, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Text: "剪贴内容"})
	*a.detail = detailState{id: target.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
	a.enterDetailEdit(target)
	a.target = macos.FrontApp{PID: 42, Name: "Claude"}
	a.sendFromList([]store.Note{clip})
	if a.detail.text != "目标正文\n\n剪贴内容" || a.hudResendTo != "Claude" || a.hudResend == nil {
		t.Fatalf("应添加进草稿并给出改发 %q to=%q", a.detail.text, a.hudResendTo)
	}
	hud := ui.NewTester(a.hudView, hudW, hudH+28)
	hud.Frame()
	hud.Frame()
	if r, ok := hud.Find("撤销添加，改为发送到 Claude"); !ok || int(r.Y+r.H) >= a.hudBubbleH() {
		t.Fatalf("改发钮要在能点的区域里：%v %d %v", r, a.hudBubbleH(), hud.Texts())
	}
	sent := false
	origSend := a.hudResend
	a.hudResend = func() { origSend(); sent = true }
	a.hudResendNow()
	if !sent || a.detail.text != "目标正文" {
		t.Fatalf("改发应先撤销添加 %q", a.detail.text)
	}
	if a.hudResend != nil || a.hudUndo != nil && a.hudKind == "ok" {
		t.Fatal("改发后旧气泡的撤销 / 改发不再可用")
	}
	// 没有目标：不给改发
	a.target = macos.FrontApp{}
	a.sendFromList([]store.Note{clip})
	if a.hudResendTo != "" {
		t.Fatal("没有目标时不应给改发")
	}
}

// TestHUDResendShots：「已添加到卡片编辑器」气泡 + 改发钮，浅 / 深色截图供目检（TOSKR_SHOT_DIR 未设时跳过）。
func TestHUDResendShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	a, _ := testApp(t)
	for _, dark := range []bool{false, true} {
		a.hudKind, a.hudText, a.hudUndo, a.hudAt = "ok", tr("已添加到卡片编辑器"), func() {}, time.Time{}
		a.hudResendTo, a.hudResend = "Claude", func() {}
		for _, hover := range []bool{false, true} {
			a.hudHover = hover
			hv := ui.NewTester(a.hudView, hudW, hudH+28)
			hv.SetScale(2)
			hv.SetDark(dark)
			for range 4 {
				hv.Frame()
			}
			hv.Advance(400 * time.Millisecond)
			hv.Frame()
			if !hv.HasText("改发到 Claude") {
				t.Fatalf("应显示改发钮 %v", hv.Texts())
			}
			name := fmt.Sprintf("hud-resend-%s-hover%v.png", map[bool]string{false: "light", true: "dark"}[dark], hover)
			save(t, filepath.Join(dir, name), hv.Image())
		}
	}
}
