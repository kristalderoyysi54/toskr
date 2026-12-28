package main

import (
	"fmt"
	"image"
	"image/draw"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

// 笔记窗停进融合：整扇是当前配色方案的底色，外框挨着它的带子同色，看不出接缝（用户 2026-12-27：和主配色统一，是软件里的一块，
// 不强调它）——没有分组色晕光，几扇笔记并存、键盘在它上面时也没有主色细线，正文滚上来顶部也不变色。
// 比的是笔记窗真画出来的像素；浅色、深色和换了配色方案都比。独立窗口照旧有晕光。
func TestFuseOwnRimMatchesNote(t *testing.T) {
	old := curScheme
	t.Cleanup(func() { curScheme = old })
	a, _, h, _ := fuseTestApp(t, edgeLong+"\n\n"+edgeLong+"\n\n"+edgeLong)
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
	pane := func() *detailPane {
		return &detailPane{st: &detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, text: n.Text}}
	}
	p := pane()
	p.docked = true
	a.panes = []*detailPane{p, pane()}
	a.keyPane = p
	if !a.fuseDockOwn(ownTestWin(a, h, 60), 60, "周会纪要", p, ownTestOrigin, nil) {
		t.Fatal("应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	if f.split == nil || f.split.slots[len(f.split.slots)-1].own == nil {
		t.Fatal("笔记应停在并排的最右一扇", f.split)
	}
	fr := f.split.frames[len(f.split.frames)-1]
	W, H := int(fr.W), int(fr.H)
	for _, scheme := range []string{"default", "fog"} {
		curScheme = scheme
		dt := ui.NewTester(a.paneView(p), W, H)
		for _, dark := range []bool{false, true} {
			name := fmt.Sprintf("%s 深色=%v", scheme, dark)
			settled(dt, dark)
			k, bg := schemed(lightTokens), setSchemed(lightSet, false).bg
			if dark {
				k, bg = schemed(darkTokens), setSchemed(darkSet, true).bg
			}
			if rim := p.st.rim; !rim.flat() || rim.key != bg {
				t.Fatalf("%s：外框挨着笔记的带子应整条是底色 %v，实际 %v", name, bg, rim)
			}
			same := func(when string, top int) {
				t.Helper()
				for _, at := range [][2]int{{W / 2, top}, {W - 2, top}, {W - 2, 16}, {W - 2, 60}, {W - 2, 150}, {W - 2, H - 3}, {3, top}, {3, 60}, {3, H - 1}} {
					if got := pxAt(dt, W, at[0], at[1]); !fuseColorNear(got, bg, 2) {
						t.Errorf("%s %s：(%d, %d) 应是底色 %v，实际 %v", name, when, at[0], at[1], bg, got)
					}
				}
			}
			same("停着", 1)
			ft := a.fuseTintsOf(k) // 外框整套颜色（并排按位置拼）
			if got := fuseSideAt(ft, fuseEdgeRight, float32(H), 60); !fuseColorNear(got, bg, 2) {
				t.Errorf("%s：外框右边应跟笔记 %v，实际 %v", name, bg, got)
			}
			if got := fuseStopAt(ft.edge[fuseEdgeTop], 0.97); !fuseColorNear(got, bg, 2) {
				t.Errorf("%s：外框上沿右段应跟笔记 %v，实际 %v", name, bg, got)
			}
			if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
				save(t, filepath.Join(dir, fmt.Sprintf("own-rim-%s-%v.png", scheme, dark)), ownRimShot(a, dt, fr, dark))
			}
			dt.Scroll(float32(W)/2, float32(H)/2, 0, 200)
			settled(dt, dark)
			same("滚动后", 3) // 最上面 1.5 是阅读进度线
			dt.Scroll(float32(W)/2, float32(H)/2, 0, -400)
		}
	}
	p.docked = false // 回成独立窗口：晕光还在
	dt := ui.NewTester(a.paneView(p), W, H)
	settled(dt, false)
	if got := pxAt(dt, W, W-2, 1); fuseColorNear(got, setSchemed(lightSet, false).bg, 8) {
		t.Error("独立窗口顶部应有分组色晕光", got)
	}
}

// 笔记的底色跟着旁边的应用走（用户 2026-12-27）：近白、深色、中灰、彩色四种邻居，系统浅色和深色下都是一个平底色、
// 外框同色、正文看得清；深底用浅字，浅底用深字，和系统外观无关。应用换了颜色跟着换；没有应用在旁边、Platinum 时用方案的底色。
func TestFuseNoteGround(t *testing.T) {
	old := curScheme
	t.Cleanup(func() { curScheme = old })
	md := "## 方案\n\n先定结构，再定**视觉**，见 `detail.go`。\n\n- [ ] 标题栏\n- [x] 底色\n\n> 引用一行\n\n```go\nfunc main() {}\n```\n\n| 列 | 值 |\n|---|---|\n| 甲 | 1 |"
	a, ps, _ := dockedNotes(t, 560, 540, md)
	p, f := ps[0], a.fuse
	app := f.split.slots[0]
	fr := f.split.frames[1]
	W, H := int(fr.W), int(fr.H)
	shots := os.Getenv("TOSKR_SHOT_DIR")
	for _, v := range []struct {
		name string
		tint ui.Color
		dark bool
		same bool // 对比度够，原样用应用的颜色
	}{
		{"near-white", ui.RGB(253, 253, 253), false, true},
		{"pale-blue", ui.RGB(201, 217, 234), false, true},
		{"terminal", ui.RGB(29, 43, 38), true, true},
		{"mid-gray", ui.RGB(128, 128, 128), false, false},
		{"blue", ui.RGB(47, 95, 170), true, false},
	} {
		a.fuseSetTint(app, fuseTints{key: v.tint})
		for _, sys := range []bool{false, true} {
			dt := ui.NewTester(a.paneView(p), W, H)
			settled(dt, sys)
			g, dark, ok := a.fuseNoteGround(a.fuseOwnSlot(p))
			if !ok || dark != v.dark || (g == v.tint) != v.same {
				t.Fatalf("%s 系统深色=%v：底色 %v 深=%v ok=%v", v.name, sys, g, dark, ok)
			}
			if rim := p.st.rim; !rim.flat() || rim.key != g {
				t.Fatalf("%s：外框应跟笔记的底色 %v，实际 %v", v.name, g, rim)
			}
			for _, at := range [][2]int{{W / 2, 1}, {W - 2, 60}, {3, H - 1}} {
				if got := pxAt(dt, W, at[0], at[1]); !fuseColorNear(got, g, 2) {
					t.Errorf("%s 系统深色=%v：(%d,%d) 应是 %v，实际 %v", v.name, sys, at[0], at[1], g, got)
				}
			}
			r, ok := dt.Find("方案")
			if !ok {
				t.Fatal("找不到标题", dt.Texts())
			}
			img, best := dt.Image(), 0.0
			z := img.Bounds().Dx() / W
			for y := int(r.Y) * z; y < int(r.Y+r.H)*z; y++ {
				for x := int(r.X) * z; x < int(r.X+r.W)*z; x++ {
					q := img.RGBAAt(x, y)
					best = max(best, contrast(ui.RGB(q.R, q.G, q.B), g))
				}
			}
			if best < 6.5 {
				t.Errorf("%s 系统深色=%v：正文对比度只有 %.1f", v.name, sys, best)
			}
			if shots != "" {
				save(t, filepath.Join(shots, fmt.Sprintf("ground-%s-%v.png", v.name, sys)), dt.Image())
			}
		}
	}
	// 次要文字、链接在每种底色上都够 4.5
	for _, g := range []ui.Color{ui.RGB(201, 217, 234), ui.RGB(29, 43, 38), ui.RGB(165, 165, 165), ui.RGB(43, 78, 132)} {
		k, s := schemed(lightTokens), setSchemed(lightSet, false)
		if fuseInkOn(g).fg.R == 255 {
			k, s = schemed(darkTokens), setSchemed(darkSet, true)
		}
		for _, ink := range []ui.Color{k.muted, s.primary} {
			if got := contrast(inkOn(ink, k.fg, g), g); got < 4.5 {
				t.Errorf("底色 %v 上的 %v：对比度 %.1f", g, ink, got)
			}
		}
	}
	// 换了邻居跟着换：左边的应用优先，左边没有就看右边
	note := a.fuseOwnSlot(p)
	other := &fuseSlot{fuseDock: fuseDock{ID: 99}, tint: ui.RGB(29, 43, 38), tinted: true}
	was := f.split
	a.fuseSetTint(app, fuseTints{key: ui.RGB(253, 253, 253)})
	for _, v := range []struct {
		slots []*fuseSlot
		want  ui.Color
	}{{[]*fuseSlot{app, note, other}, app.tint}, {[]*fuseSlot{other, note, app}, other.tint}, {[]*fuseSlot{note, other}, other.tint}} {
		f.split = &fuseSplit{slots: v.slots}
		if g, _, _ := a.fuseNoteGround(note); g != v.want {
			t.Errorf("邻居换了：底色 %v，应是 %v", g, v.want)
		}
	}
	f.split = was
	curScheme = "platinum"
	if _, _, ok := a.fuseNoteGround(a.fuseOwnSlot(p)); ok {
		t.Error("主题自绘窗框时用主题自己的底色")
	}
	curScheme = old
	app.tinted = false
	if _, _, ok := a.fuseNoteGround(a.fuseOwnSlot(p)); ok {
		t.Error("应用没取到色时用方案的底色")
	}
}

// ownRimShot：把底板、左边一扇白色的应用、笔记窗和外框按真机的前后叠成一张图。
func ownRimShot(a *app, note *ui.Tester, fr macos.Rect, dark bool) *image.RGBA {
	f := a.fuse
	shot := func(v func(*ui.Context), w, h int) *image.RGBA {
		tt := ui.NewTester(v, w, h)
		settled(tt, dark)
		return tt.Image()
	}
	frame := shot(a.fuseFrameView, f.frame.Width, f.frame.Height)
	z := frame.Bounds().Dx() / f.frame.Width
	out := image.NewRGBA(frame.Bounds())
	put := func(img image.Image, x, y float64) {
		at := image.Pt(int(x)*z, int(y)*z)
		draw.Draw(out, img.Bounds().Add(at), img, image.Point{}, draw.Over)
	}
	x0, y0 := float64(f.frame.X), float64(f.frame.Y)
	put(shot(a.fuseMatView, int(f.stage.W), int(f.stage.H)), f.stage.X-x0, f.stage.Y-y0)
	left := f.split.frames[0]
	draw.Draw(out, image.Rect(0, 0, int(left.W)*z, int(left.H)*z).Add(image.Pt(int(left.X-x0)*z, int(left.Y-y0)*z)), image.White, image.Point{}, draw.Src)
	put(note.Image(), fr.X-x0, fr.Y-y0)
	put(frame, 0, 0)
	return out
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
