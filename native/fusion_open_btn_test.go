package main

import (
	"testing"
	"time"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
)

// 用户 2026-12-16：融合开着时，剪贴页、笔记页卡片的悬停工具条有「在融合里打开」；融合没开时没有。
// 笔记页（和剪贴页紧凑行）是预览那一格换过来（预览本来也停进融合）；剪贴页物件行在复制后面加一格。
func TestOpenInFusionButton(t *testing.T) {
	a, tt, _, _ := fuseTestApp(t, "笔记页的一条")
	if _, err := a.addClip(core.ClipEvent{Text: "剪贴页的一条", Source: macos.FrontApp{Name: "微信"}}); err != nil {
		t.Fatal(err)
	}
	hover := func(page int, text string) bool {
		t.Helper()
		tt.Move(-10, -10)
		tt.Frame()
		a.switchPage(page)
		a.reload()
		tt.Advance(time.Second)
		tt.Frame()
		r, ok := tt.Find(text)
		if !ok {
			t.Fatal("找不到", text, tt.Texts())
		}
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		_, ok = tt.Find("在融合里打开")
		if !ok {
			_, ok = tt.Find("在融合里打开（Space）")
		}
		return ok
	}
	if hover(pageClip, "剪贴页的一条") || hover(pageNotes, "笔记页的一条") {
		t.Fatal("融合没开时不该有「在融合里打开」")
	}
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	a.fuseSetOpen(true) // 从侧脊展开面板
	tt.Advance(time.Second)
	tt.Frame()
	if !hover(pageClip, "剪贴页的一条") {
		t.Fatal("剪贴页工具条应有「在融合里打开」", tt.Texts())
	}
	tourShot(t, tt, "fuse-open-btn-clip")
	if !hover(pageNotes, "笔记页的一条") {
		t.Fatal("笔记页工具条应有「在融合里打开」", tt.Texts())
	}
	tourShot(t, tt, "fuse-open-btn-notes")
	if _, ok := tt.Find("预览（Space）"); ok {
		t.Fatal("融合开着时预览那一格换成「在融合里打开」，不重复")
	}
	a.fuseSetOpen(false) // openInFusion 先收起面板再停进去：收起不能让融合变成「正在调整」
	if why := a.fuseOwnBlock(); why != "" {
		t.Fatal("收起面板后应停得进去：", why)
	}
}
