package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// 笔记窗停进融合：外框挨着它的带子和笔记窗边上画出来的颜色一致（用户 2026-12-16：外框顶边是 Toskr 的灰，
// 笔记窗顶部是分组色的晕光，对不上）。比的是笔记窗真画出来的像素，不是公式自己比自己；浅色、深色都比。
func TestFuseOwnRimMatchesNote(t *testing.T) {
	a, _, h, _ := fuseTestApp(t, "周会纪要：下周一前交方案，评审放到周三")
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	n := a.store.Notes()[0]
	for _, sec := range a.store.Sections() {
		if sec.ID == n.Section {
			sec.Color = "#d97757"
			if err := a.store.UpdateSection(sec); err != nil {
				t.Fatal(err)
			}
		}
	}
	p := &detailPane{st: &detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, text: n.Text}, docked: true}
	a.panes = []*detailPane{p}
	if !a.fuseDockOwn(ownTestWin(a, h, 60), 60, "周会纪要", p, ownTestOrigin, nil) {
		t.Fatal("应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	if f.split == nil || f.split.slots[len(f.split.slots)-1].own == nil {
		t.Fatal("笔记应停在并排的最右一扇", f.split)
	}
	const W, H = 560, 540
	dt := ui.NewTester(a.paneView(p), W, H)
	for _, dark := range []bool{false, true} {
		settled(dt, dark)
		rim := p.st.rim
		if rim.key.A == 0 || fuseColorNear(rim.key, fuseBaseTint(dark), 8) {
			t.Fatalf("深色=%v：外框主色应是笔记窗顶部的晕光，不是 Toskr 的灰：%v", dark, rim.key)
		}
		if got := pxAt(dt, W, W-2, 1); !fuseColorNear(got, rim.key, 4) {
			t.Errorf("深色=%v：上沿 笔记窗 %v 外框 %v", dark, got, rim.key)
		}
		if got, want := pxAt(dt, W, 3, H-1), rim.stops(fuseEdgeBottom)[0].c; !fuseColorNear(got, want, 4) {
			t.Errorf("深色=%v：下沿 笔记窗 %v 外框 %v", dark, got, want)
		}
		for _, y := range []int{2, 16, 32, 60, 100, 150, 300, H - 3} {
			note := pxAt(dt, W, W-2, y)
			if got := fuseSideAt(rim, fuseEdgeRight, H, float32(y)); !fuseColorNear(got, note, 4) {
				t.Errorf("深色=%v：右边 y=%d 笔记窗 %v 外框 %v", dark, y, note, got)
			}
		}
		// 外框整套颜色（并排按位置拼）：右边带子跟最右那扇笔记，上沿右段是它的主色
		k := lightTokens
		if dark {
			k = darkTokens
		}
		ft := a.fuseTintsOf(k)
		for _, y := range []float32{8, 60, 300} {
			if got, want := fuseSideAt(ft, fuseEdgeRight, H, y), fuseSideAt(rim, fuseEdgeRight, H, y); !fuseColorNear(got, want, 2) {
				t.Errorf("深色=%v：外框右边 y=%.0f 应跟笔记 %v，实际 %v", dark, y, want, got)
			}
		}
		if got := fuseStopAt(ft.edge[fuseEdgeTop], 0.97); !fuseColorNear(got, rim.key, 2) {
			t.Errorf("深色=%v：外框上沿右段应是笔记的主色 %v，实际 %v", dark, rim.key, got)
		}
	}
}

// fuseOwnRim 的边界：没有晕光整个外框一个颜色；窗口比晕光还矮时左右两边到底也还带着晕光。
func TestFuseOwnRimShapes(t *testing.T) {
	bg, glow := ui.RGB(255, 255, 255), ui.RGB(217, 119, 87).Alpha(detailGlowA)
	if flat := fuseOwnRim(bg, ui.Transparent, 500, detailGlowH); !flat.flat() || flat.key != bg {
		t.Fatal("没有晕光应整个外框是底色", flat)
	}
	tall := fuseOwnRim(bg, glow, 500, detailGlowH)
	if tall.key != glow.Over(bg) || len(tall.edge[fuseEdgeRight]) != 3 || tall.edge[fuseEdgeRight][2].c != bg || tall.edge[fuseEdgeBottom][0].c != bg {
		t.Fatal("高窗口：上沿是晕光最浓处，左右淡到底色，下沿是底色", tall)
	}
	short := fuseOwnRim(bg, glow, 120, detailGlowH)
	if last := short.edge[fuseEdgeLeft][len(short.edge[fuseEdgeLeft])-1].c; last == bg {
		t.Fatal("矮窗口取样段末端仍在晕光里，不该是纯底色", short)
	}
}
