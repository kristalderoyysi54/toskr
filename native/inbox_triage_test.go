package main

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 图片卡画图、长文能滚；归类、完成、删除、跳过都推动进度，总数不变；「上一条」把刚处理的取回来排在最前。
func TestInboxTriageBackAndProgress(t *testing.T) {
	a, tt := testApp(t)
	s1 := a.store.AddSection("资料")
	img, _ := a.store.SaveImage(colorPNG(t, 400, 260, color.RGBA{90, 150, 220, 255}))
	addNote(t, a, store.Note{Section: store.SectionInbox, Text: "第四张"})
	addNote(t, a, store.Note{Section: store.SectionInbox, Text: "第三张"})
	long := addNote(t, a, store.Note{Section: store.SectionInbox, Text: strings.Repeat("这是一段很长的正文，要在框里往下滚才能看完。\n", 30), SourceApp: "飞书"})
	pic := addNote(t, a, store.Note{Section: store.SectionInbox, Kind: "image", Text: "图片 400×260", ImageFile: img, ImageW: 400, ImageH: 260, SourceApp: "截图"})
	a.switchPage(pageNotes)
	a.startInboxTriage()
	tick := func() { tt.Frame(); tt.Advance(300 * time.Millisecond); tt.Frame() }
	tick()
	at := func(s string) {
		t.Helper()
		if !tt.HasText(s) {
			t.Fatalf("应为 %s：%v", s, tt.Texts())
		}
	}
	at("第 1 / 4 条")
	if tt.HasText("图片 400×260") {
		t.Fatal("图片卡画图，不写尺寸占位")
	}
	shotLD(t, a, tt, "ibx-image")
	tt.Key(0, ui.Key1)
	tick()
	at("第 2 / 4 条")
	shotLD(t, a, tt, "ibx-long")
	tt.Key(0, ui.KeyLeft)
	tick()
	at("第 1 / 4 条")
	if n, _ := a.store.Note(pic.ID); n.Section != store.SectionInbox || a.triageQueue()[0].ID != pic.ID || len(a.undoLog) != 0 {
		t.Fatalf("应取回刚归好的那张 %+v", n)
	}
	tt.Key(0, ui.Key1)
	tick()
	tt.Key(0, ui.KeyBackspace)
	tick()
	at("第 3 / 4 条")
	if _, ok := a.store.Note(long.ID); ok {
		t.Fatal("⌫ 删除")
	}
	a.undoLast() // 在别处撤销回来：重新算进剩余
	tick()
	at("第 2 / 4 条")
	tt.Key(0, ui.KeyBackspace)
	tick()
	tt.Key(0, ui.KeySpace)
	tick()
	at("第 4 / 4 条")
	mustClick(t, tt, "上一条")
	tick()
	at("第 3 / 4 条")
	at("第三张")
	tt.Key(0, ui.KeyD)
	tick()
	tt.Key(0, ui.KeyD)
	tick()
	if a.triageOn || !noteByText(a, "第三张").Done || !noteByText(a, "第四张").Done {
		t.Fatal("全部处理完自动关")
	}
	_ = s1
}

// 第 10 个以后的分组：规则照样给建议、直接摆出来；按 0 输名字能找到；「全部归到」也列全。
func TestInboxTriageManyGroups(t *testing.T) {
	a, tt := testApp(t)
	var ids []string
	for i := range 12 {
		ids = append(ids, a.store.AddSection("组"+string(rune('A'+i))))
	}
	a.patchSettings(func(s *store.Settings) {
		s.FileRules = []store.FileRule{{Bundle: "com.arc", App: "Arc", Kind: "text", Section: ids[11]}}
	})
	other := addNote(t, a, store.Note{Section: store.SectionInbox, Text: "没有建议的"})
	rule := addNote(t, a, store.Note{Section: store.SectionInbox, Text: "有规则的", SourceApp: "Arc", BundleID: "com.arc"})
	a.switchPage(pageNotes)
	a.reload()
	if len(a.allFileTargets()) != 12 || a.inboxSug[rule.ID].section != ids[11] {
		t.Fatalf("%v", a.inboxSug)
	}
	a.startInboxTriage()
	tick := func() { tt.Frame(); tt.Advance(300 * time.Millisecond); tt.Frame() }
	tick()
	if !tt.HasText("建议 ⏎") || !tt.HasText("更多分组…") {
		t.Fatal(tt.Texts())
	}
	shotLD(t, a, tt, "ibx-many")
	tt.Key(0, ui.KeyEnter)
	tick()
	if n, _ := a.store.Note(rule.ID); n.Section != ids[11] {
		t.Fatal("⏎ 归到建议分组")
	}
	tt.Key(0, ui.Key0)
	tick()
	tt.Type("k")
	tick()
	shotLD(t, a, tt, "ibx-search")
	tt.Key(0, ui.KeyEscape)
	tick()
	if a.tri.more || !a.triageOn {
		t.Fatal("Esc 先退出搜索")
	}
	tt.Key(0, ui.Key0)
	tick()
	tt.Type("k")
	tick()
	tt.Key(0, ui.KeyEnter)
	tick()
	if n, _ := a.store.Note(other.ID); n.Section != ids[10] {
		t.Fatalf("搜到的第 11 个分组 %s", n.Section)
	}
}
