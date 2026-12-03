package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 同 Tauri 编辑态坞：原文/渲染 · 处理 · 粘贴图片 · 保存 ⌘⏎；「处理」改草稿（选区优先），无变化出 info。
func TestDetailEditDock(t *testing.T) {
	a, _ := testApp(t, "hello world")
	n := a.store.Notes()[0]
	dt := detailTester(t, a, n)
	a.enterDetailEdit(n)
	dt.Frame()
	for _, s := range []string{"渲染", "处理", "保存 ⌘⏎"} {
		if !dt.HasText(s) {
			t.Fatalf("编辑态坞缺「%s」%v", s, dt.Texts())
		}
	}
	dt.Click("渲染")
	dt.Frame()
	if !a.detail.editPreview || !dt.HasText("原文") {
		t.Fatalf("点「渲染」应预览草稿 %v", dt.Texts())
	}
	dt.Click("原文")
	dt.Frame()
	if a.detail.editPreview {
		t.Fatal("再点「原文」应回到编辑器")
	}

	upper := textOps[2].apply
	a.applyEditTextOp(n, upper)
	if a.detail.text != "HELLO WORLD" {
		t.Fatalf("整篇处理 %q", a.detail.text)
	}
	if got, _ := a.store.Note(n.ID); got.Text != "hello world" {
		t.Fatalf("处理只改草稿，保存前不落库 %q", got.Text)
	}
	a.applyEditTextOp(n, upper)
	if a.hudText != "内容无变化" {
		t.Fatalf("无变化应提示 %q", a.hudText)
	}

	a.detail.text, a.detail.editRange = "hello world", [2]int{0, 5}
	a.applyEditTextOp(n, upper)
	if a.detail.text != "HELLO world" || a.detail.editSel != [2]int{0, 5} {
		t.Fatalf("选区处理 %q sel=%v", a.detail.text, a.detail.editSel)
	}

	a.detail.blocks = []store.ContentBlock{{Type: "text", Text: "a"}, {Type: "image", File: "x.png"}, {Type: "text", Text: "b"}}
	a.applyEditTextOp(n, upper)
	if a.detail.blocks[0].Text != "A" || a.detail.blocks[2].Text != "B" || a.detail.blocks[1].File != "x.png" {
		t.Fatalf("图文卡逐文字块处理 %+v", a.detail.blocks)
	}
}

// 图片备注：清空 = 清除备注（卡面回到默认标题），可撤销；本来就没备注时清空不出「已保存」。
func TestImageNoteClear(t *testing.T) {
	a, _ := testApp(t)
	n, _, err := a.store.Add(store.Note{Text: "图片 10×20", Kind: "image", ImageFile: "x.png", ImageW: 10, ImageH: 20})
	if err != nil {
		t.Fatal(err)
	}
	*a.detail = detailState{id: n.ID, imgNote: true}
	a.detail.text = "  "
	a.saveImageNote()
	if a.hudText == "已保存" {
		t.Fatal("没备注时清空不该提示已保存")
	}
	_ = a.store.Update(n.ID, "备注")
	a.detail.imgNote, a.detail.text = true, ""
	a.saveImageNote()
	got, _ := a.store.Note(n.ID)
	if imageNoteText(got) != "" || a.hudText != "已保存" || a.hudUndo == nil {
		t.Fatalf("清空备注 %q hud=%q", got.Text, a.hudText)
	}
	a.hudUndo()
	if got, _ := a.store.Note(n.ID); got.Text != "备注" {
		t.Fatalf("撤销 %q", got.Text)
	}
}

// 发送记录多来源：只读合并预览，拼法同多卡发送，不可编辑 / 发送；单卡照旧开原卡。
func TestBatchDetailReadOnly(t *testing.T) {
	a, _ := testApp(t, "甲", "乙")
	ns := a.store.Notes()
	old := openDetailFn
	openDetailFn = func(a *app, n store.Note) {
		*a.detail = detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
	}
	t.Cleanup(func() { openDetailFn = old })
	a.openBatchDetail(ns, 3)
	n, ok := a.detailNote()
	if !ok || a.detail.virt == nil || n.Text != sendText([]string{ns[0].Text, ns[1].Text}) {
		t.Fatalf("合并预览 %q", n.Text)
	}
	if a.detail.subtitle != "2/3 张当前可用来源卡片 · 发送记录不保存正文" {
		t.Fatalf("副标题 %q", a.detail.subtitle)
	}
	dt := ui.NewTester(a.detailView, 560, 540)
	dt.Frame()
	_, titled := dt.Find("合并发送内容") // 标题栏：标题与副标题各是一段文字
	if dt.HasText("编辑") || dt.HasText("处理") || dt.HasText("⌘⏎") || !dt.HasText("复制") || !titled || !dt.HasText(" · 2/3 张当前可用来源卡片") {
		t.Fatalf("只读坞 %v", dt.Texts())
	}
	dt.Key(ui.Cmd, ui.KeyEnter)
	dt.Frame()
	if len(a.pending) != 0 || a.detail.edit {
		t.Fatal("只读预览不响应 ⌘⏎")
	}
}
