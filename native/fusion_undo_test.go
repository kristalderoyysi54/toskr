package main

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/toskr/native/internal/macos"
)

// 退出融合后的气泡可以撤销：回到同样的窗口、顺序和当前项。
func TestFuseExitUndo(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 9, 44, "Notes", fuseWinC)
	a.fuseEnterTarget()
	f := a.fuse
	a.fuseSwitch(f.slots[1])
	want, frame := fuseIDs(f), f.frame
	a.fuseExitByUser("测试")
	if a.fuse != nil || h.wins[8].win.Frame != fuseWinB {
		t.Fatal("应已退出、窗口放回原位")
	}
	if a.hudUndo == nil || !strings.Contains(a.hudText, "已退出融合") {
		t.Fatalf("退出后应出可撤销的气泡：%q", a.hudText)
	}
	a.hudUndo()
	if f = a.fuse; f == nil || !slices.Equal(fuseIDs(f), want) || f.cur.ID != 8 || f.frame != frame {
		t.Fatalf("撤销后应回到原来的融合：%v", a.fuse)
	}
	// 撤销只管刚退出的那一份：期间又开了别的融合就不动
	a.fuseExitByUser("测试")
	undo := a.hudUndo
	a.target = macos.FrontApp{PID: 44, Name: "Notes"}
	a.fuseEnterTarget()
	if a.fuse == nil || len(a.fuse.slots) != 1 {
		t.Fatal("应新开了一个只有 Notes 的融合")
	}
	undo()
	if len(a.fuse.slots) != 1 {
		t.Fatalf("已经另开融合时撤销不应再加窗口：%v", fuseIDs(a.fuse))
	}
}

// 分离后的气泡可以撤销：窗口回到融合里原来的位置并成为当前项；分掉最后一个时撤销等于恢复整个融合。
// 过了 fuseUndoFor 再撤销（气泡早收了，⌘Z 的入口还留着）：不动窗口，说明原因。
func TestFuseUndoStale(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	a.fuseDetachByUser(a.fuse.cur)
	undo := a.hudUndo
	*now = now.Add(fuseUndoFor + time.Second)
	undo()
	if a.fuse.has(8) || !strings.Contains(a.hudText, "撤销") {
		t.Fatalf("过期的撤销不应把窗口加回来：%v 气泡 %q", fuseIDs(a.fuse), a.hudText)
	}
	a.fuseExitByUser("测试")
	undo = a.hudUndo
	*now = now.Add(fuseUndoFor + time.Second)
	undo()
	if a.fuse != nil || a.batch != nil {
		t.Fatal("过期的撤销不应恢复融合")
	}
}

func TestFuseDetachUndo(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 9, 44, "Notes", fuseWinC)
	a.fuseEnterTarget()
	f := a.fuse
	mid := f.slots[1]
	mid.group = "终端"
	a.fuseSwitch(mid)
	want := fuseIDs(f)
	a.fuseDetachByUser(mid)
	if f.has(mid.ID) || h.wins[mid.ID].win.Frame != mid.Origin {
		t.Fatal("应已分离并放回原位")
	}
	if a.hudUndo == nil || !strings.Contains(a.hudText, "已从融合移除 "+mid.App) {
		t.Fatalf("分离后应出可撤销的气泡：%q", a.hudText)
	}
	a.hudUndo()
	if !slices.Equal(fuseIDs(f), want) || f.cur.ID != mid.ID || f.cur.group != "终端" || h.wins[mid.ID].win.Frame != f.stage {
		t.Fatalf("撤销后应回到原来的位置并成为当前项：%v 当前 %d", fuseIDs(f), f.cur.ID)
	}
	if f.cur.Origin != mid.Origin {
		t.Fatal("原位仍是进融合前的位置")
	}

	// 窗口还在放回途中就点了撤销：等放完再加回来，不能没反应
	var later []func()
	fuseAsync = func(fn func()) { later = append(later, fn) }
	a.fuseDetachByUser(f.cur)
	if !a.fuseGiving {
		t.Fatal("应在放回途中")
	}
	a.hudUndo()
	if f.has(mid.ID) {
		t.Fatal("放回途中不加窗口")
	}
	fuseAsync = func(fn func()) { fn() }
	for _, fn := range later {
		fn()
	}
	if !slices.Equal(fuseIDs(f), want) || f.cur.ID != mid.ID {
		t.Fatalf("放完之后应加回来：%v", fuseIDs(f))
	}

	// 分掉最后一个：融合关了、保存的那份也清了；撤销把它存回去并恢复
	a.fuseDetachByUser(f.slots[0])
	a.fuseDetachByUser(a.fuse.slots[0])
	last := a.fuse.slots[0]
	a.fuseDetachByUser(last)
	if a.fuse != nil {
		t.Fatal("一个都不剩应关掉融合")
	}
	if _, err := os.Stat(fuseSetPath()); !os.IsNotExist(err) {
		t.Fatal("分掉最后一个时保存的那份应清掉")
	}
	a.hudUndo()
	if a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{last.ID}) {
		t.Fatal("撤销应恢复只有这一个窗口的融合")
	}
}
