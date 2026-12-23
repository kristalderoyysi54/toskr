package main

import (
	"strings"
	"testing"
	"time"

	"github.com/toskr/native/internal/store"
)

// 恢复点写明时间、内容和差异；「查看」列出会回来 / 会消失的；恢复前先确认，恢复后还能退回。
func TestRecoveryPointDetail(t *testing.T) {
	old := recoveryAsync
	recoveryAsync = func(f func()) { f() }
	t.Cleanup(func() { recoveryAsync = old })
	sheet := sheetTester(t)
	a, _ := testApp(t, "一直都在的", "要被删掉的合同条款", "会被改写的")
	a.store.AddTask(store.Task{Text: "旧任务"})
	at := time.Now().AddDate(0, 0, -1)
	if err := a.store.Flush(); err != nil {
		t.Fatal(err)
	}
	if _, err := a.store.WriteRecoveryPoint("launch", at); err != nil {
		t.Fatal(err)
	}
	for _, n := range a.store.Notes() {
		switch n.Text {
		case "要被删掉的合同条款":
			_, _, _ = a.store.Delete(n.ID)
		case "会被改写的":
			_ = a.store.Update(n.ID, "改写过了")
		}
	}
	_, _, _ = a.store.Add(store.Note{Section: store.SectionInbox, Text: "打了码的内容", Blur: true})
	for _, s := range []string{"后来加的一", "后来加的二", "后来加的三", "后来加的四", "后来加的五"} {
		_, _, _ = a.store.Add(store.Note{Section: store.SectionInbox, Text: s})
	}
	tt := settingsAt(t, a, "数据与备份")
	s := aboutText(tt)
	if !strings.Contains(s, "昨天 "+at.Format("15:04")+" · 启动时") || !strings.Contains(s, "笔记 3 · 任务 1 · 比现在少 5 条") {
		t.Fatal(s)
	}
	if err := tt.Click("查看"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	s = aboutText(tt)
	for _, w := range []string{"1 条会回来", "要被删掉的合同条款", "6 条会消失", "还有 1 条", "1 条会退回当时的内容", "恢复到这一份"} {
		if !strings.Contains(s, w) {
			t.Fatalf("缺 %q：%s", w, s)
		}
	}
	if strings.Contains(s, "打了码的内容") {
		t.Fatal("模糊的卡不该写出内容")
	}
	flowShot(t, tt, "recovery-detail")
	if err := tt.Click("恢复到这一份"); err != nil {
		t.Fatal(err)
	}
	w := sheet()
	for _, x := range []string{"8 → 3", "快捷键、共享密钥也退回当时"} {
		if !w.HasText(x) {
			t.Fatalf("确认窗缺 %q：%v", x, w.Texts())
		}
	}
	if len(a.store.Notes()) != 8 {
		t.Fatal("还没确认就恢复了")
	}
	flowShot(t, w, "recovery-confirm")
	sheetClick(t, w, "恢复到这一份")
	if n := len(a.store.Notes()); n != 3 {
		t.Fatalf("恢复后 %d 条", n)
	}
	s = aboutText(tt)
	if !strings.Contains(s, "恢复前") || !strings.Contains(s, "笔记 3 · 任务 1 · 和现在一样") || !strings.Contains(s, "比现在多 5 条") {
		t.Fatal(s)
	}
}
