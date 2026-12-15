package main

import (
	"strings"
	"testing"
)

// 给融合绑定笔记分组：面板切到笔记页只看那一组；随上次融合保存，恢复时带回来；新开的融合没有绑定；分组删了当没绑。
func TestFuseBindSection(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t, "一条笔记")
	sec := a.store.AddSection("发版清单")
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	f := a.fuse
	a.switchPage(pageClip)
	a.fuseSetOpen(true)
	openFuseEntry(t, tt, fuseOpenMenu...)
	if err := tt.ChooseMenuItem("绑定笔记分组", "发版清单"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if f.bind != sec || a.page != pageNotes || a.noteFilter != sec || !strings.Contains(a.hudText, "发版清单") {
		t.Fatalf("应绑定并把面板切过去：bind=%q page=%d filter=%q 气泡 %q", f.bind, a.page, a.noteFilter, a.hudText)
	}
	if got := a.fuseLastSet().Section; got != sec {
		t.Fatalf("绑定应存进这一份融合：%q", got)
	}
	a.fuseExit("测试")
	a.lastSet = nil // 像重新启动：从文件读
	a.pickNoteGroup("")
	a.switchPage(pageClip)
	a.fuseStartBatch(a.fuseLastSet())
	if f = a.fuse; f == nil || f.bind != sec || a.page != pageNotes || a.noteFilter != sec {
		t.Fatalf("恢复上次融合应带回绑定并切过去：%v", f)
	}
	fuseTicks(a, 2)
	if got := a.fuseLastSet().Section; got != sec {
		t.Fatalf("恢复之后保存的那份仍带着绑定：%q", got)
	}
	a.fuseBind("")
	if f.bind != "" || a.fuseLastSet().Section != "" {
		t.Fatal("取消绑定应存下来")
	}
	a.fuseBind(sec)
	a.fuseExit("测试")
	a.store.DeleteSection(sec)
	a.pickNoteGroup("")
	a.fuseStartBatch(a.fuseLastSet())
	if a.fuse == nil || a.fuse.bind != "" || a.noteFilter == sec {
		t.Fatal("绑定的分组删了：照常恢复，当作没绑")
	}
	a.fuseExit("测试")
	a.fuseSaveSet(fuseSet{})
	a.target.PID, a.target.Name = 42, "Cursor"
	a.fuseEnterTarget()
	if a.fuse == nil || a.fuse.bind != "" {
		t.Fatal("新开的融合没有绑定")
	}
}
