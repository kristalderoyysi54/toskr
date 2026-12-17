package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 点侧脊上钉住、暂存着的笔记放回舞台，当前窗口这一下没在时限内答复（Chromium 系排版时连读回都要等，请求照样排着、稍后照办）：
// 不能整次判失败、笔记弹回暂存——等一下再请一次（实机 2026-12-16 21:55：Alma 报「应用暂时没有响应」，笔记没停进来，
// 用户 2 秒后再点一次才成）。
func TestFuseUnstashBusyCur(t *testing.T) {
	a, _, h, _ := fuseTestApp(t, "周会纪要：下周一前交方案，评审放到周三")
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	cur := f.cur
	n := a.store.Notes()[0]
	p := &detailPane{st: &detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, text: n.Text}}
	a.panes = []*detailPane{p}
	if !a.fuseDockOwn(ownTestWin(a, h, 60), 60, "周会纪要", p, ownTestOrigin, nil) {
		t.Fatal("应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	a.fuseTogglePin(n.ID)
	a.fuseStash(a.fuseOwnSlot(p))
	fuseTicks(a, fuseSettleTicks)
	if f.split != nil || len(f.stash) != 1 || f.cur != cur {
		t.Fatal("准备：笔记应暂存着、当前窗口不变", f.split, f.stash)
	}

	h.wins[cur.ID].lag = 1
	spineT := ui.NewTester(a.panelView, fuseSpineW, f.frame.Height)
	spineT.Advance(time.Second)
	spineT.Frame()
	if err := spineT.Click("周会纪要 · 已暂存"); err != nil {
		t.Fatal(err, spineT.Texts())
	}
	spineT.Frame()
	fuseTicks(a, fuseSettleTicks)
	s := a.fuseOwnSlot(p)
	if len(f.stash) != 0 || s == nil || f.split == nil || !slices.Equal(f.split.slots, []*fuseSlot{cur, s}) {
		t.Fatalf("当前窗口这一下没答复，应再请一次、笔记和它并排：暂存 %v 并排 %v 气泡 %q", f.stash, f.split, a.hudText)
	}
	if got := h.wins[cur.ID].win.Frame; got.W > f.stage.W/2+1 {
		t.Fatalf("当前窗口应缩成并排的一扇：%+v", got)
	}
	if strings.Contains(a.hudText, "无法横排") {
		t.Fatalf("不该提示无法横排：%q", a.hudText)
	}
}
