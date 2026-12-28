package main

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// dockedNotes：融合里一个应用旁边横排停着每条文字各一扇笔记，每扇一个 Tester。
func dockedNotes(t *testing.T, w, h int, texts ...string) (*app, []*detailPane, []*ui.Tester) {
	t.Helper()
	a, _, host, _ := fuseTestApp(t, texts...)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	var ps []*detailPane
	var ts []*ui.Tester
	for i, text := range texts {
		n := a.store.Notes()[slices.IndexFunc(a.store.Notes(), func(n store.Note) bool { return n.Text == text })]
		p := &detailPane{st: &detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, text: n.Text}, docked: true}
		a.panes = append(a.panes, p)
		id := uint32(60 + i)
		if !a.fuseDockOwn(ownTestWin(a, host, id), id, text, p, ownTestOrigin, nil) {
			t.Fatal("应停得进去", text)
		}
		fuseTicks(a, fuseSettleTicks)
		ps = append(ps, p)
		ts = append(ts, ui.NewTester(a.paneView(p), w, h))
	}
	return a, ps, ts
}

// 停靠的笔记（用户 2026-12-27）：标题栏一直在——把手、「标题 / 来源」靠左，暂存和关闭在最右；底部操作坞仍是光标进窗才出。
// 最窄 300、长标题、中英文、按钮最多时都不叠、不出界。
func TestDockedHeaderAlwaysShown(t *testing.T) {
	defer setLanguage("zh", nil)
	a, ps, ts := dockedNotes(t, 560, 540, "正文第一行")
	p, dt := ps[0], ts[0]
	n := a.store.Notes()[0]
	if err := a.store.SetTitle(n.ID, "评审纪要"); err != nil {
		t.Fatal(err)
	}
	p.st.chromeHidden = true
	settled(dt, false)
	x, ok := dt.Find("关闭（⌘W）")
	hold, ok2 := dt.Find("暂存")
	head, ok3 := dt.Find("评审纪要")
	grip, ok4 := dt.Find("拖动换位置")
	if !ok || !ok2 || !ok3 || !ok4 || grip.X+grip.W > head.X || head.X > 60 || head.X+head.W > hold.X || hold.X+hold.W > x.X || x.X+x.W < 540 {
		t.Fatalf("光标不在窗里也应有标题栏：把手 %v 标题 %v 暂存 %v 关闭 %v", grip, head, hold, x)
	}
	if _, ok := dt.Find("复制"); ok {
		t.Fatal("底部操作坞光标进窗才出", dt.Texts())
	}
	dt.Move(280, 300)
	settled(dt, false)
	if _, ok := dt.Find("复制"); !ok {
		t.Fatal("光标进窗应出操作坞", dt.Texts())
	}
	tourShot(t, dt, "docked-header")

	if err := a.store.SetTitle(n.ID, "一条特别特别长的标题用来看标题栏放不下的时候怎么截断还有没有叠在一起"); err != nil {
		t.Fatal(err)
	}
	if err := a.store.SetTags(n.ID, []string{"评审"}); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"zh", "en"} {
		setLanguage(lang, nil)
		for w := fuseOwnMinW; w <= 700; w += 25 {
			dt.SetSize(w, 540)
			dt.Frame()
			dt.Frame()
			meta, ok := dt.Find("一条特别特别长的标题用来看标题栏放不下的时候怎么截断还有没有叠在一起")
			tag, ok2 := dt.Find(tr("标签"))
			x, ok3 := dt.Find(tr("关闭（⌘W）"))
			if !ok || !ok2 || !ok3 || meta.X+meta.W > tag.X+1 || x.X+x.W > float32(w) || meta.W < 40 {
				t.Fatalf("%s 宽 %d：标题 %v 标签 %v 关闭 %v", lang, w, meta, tag, x)
			}
		}
	}
	setLanguage("zh", nil)
	dt.SetSize(300, 540)
	tourShot(t, dt, "docked-header-narrow")
}

// 台上有两条笔记时，不是最近操作的那条标题变浅；另一条去了暂存，留下的恢复深色。
func TestDockedHeaderKeyTitle(t *testing.T) {
	a, ps, ts := dockedNotes(t, 420, 540, "甲的正文", "乙的正文")
	for i, title := range []string{"甲甲甲甲", "乙乙乙乙"} {
		if err := a.store.SetTitle(ps[i].st.id, title); err != nil {
			t.Fatal(err)
		}
	}
	darkest := func(i int, title string) uint8 { // 标题那一块里最深的像素
		t.Helper()
		settled(ts[i], false)
		ts[i].Advance(time.Second)
		ts[i].Frame()
		r, ok := ts[i].Find(title)
		if !ok {
			t.Fatal("找不到标题", title, ts[i].Texts())
		}
		img, low := ts[i].Image(), uint8(255)
		z := float32(img.Bounds().Dx()) / 420
		for y := int(r.Y * z); y < int((r.Y+r.H)*z); y++ {
			for x := int(r.X * z); x < int((r.X+r.W)*z); x++ {
				low = min(low, img.RGBAAt(x, y).R)
			}
		}
		return low
	}
	a.keyPane = ps[1]
	if d0, d1 := darkest(0, "甲甲甲甲"), darkest(1, "乙乙乙乙"); d1 > 60 || d0 < d1+50 {
		t.Fatalf("最近操作的是乙：甲应变浅（最深 %d），乙是深色（最深 %d）", d0, d1)
	}
	a.keyPane = ps[0]
	if d0, d1 := darkest(0, "甲甲甲甲"), darkest(1, "乙乙乙乙"); d0 > 60 || d1 < d0+50 {
		t.Fatalf("换到甲：甲 %d 乙 %d", d0, d1)
	}
	a.fuseStash(a.fuseOwnSlot(ps[0]))
	fuseTicks(a, fuseSettleTicks)
	if d1 := darkest(1, "乙乙乙乙"); d1 > 60 {
		t.Fatal("台上只剩乙：标题应是深色", d1)
	}
}

// 停靠的笔记进了编辑，还是和旁边应用同一个平底色：不罩蓝底、不描边，底部操作坞后面也不露出另一种颜色（用户 2026-12-28）。
// 独立窗口照旧有那层浅蓝。
func TestDockedEditKeepsGround(t *testing.T) {
	const W, H = 420, 540
	a, ps, _ := dockedNotes(t, W, H, "正文第一行")
	p := ps[0]
	a.fuseSetTint(a.fuse.split.slots[0], fuseTints{key: ui.RGB(255, 255, 255)})
	dt := ui.NewTester(a.paneView(p), W, H)
	settled(dt, false)
	dt.Move(W/2, H/2)
	dt.Key(0, ui.KeyE)
	settled(dt, false)
	settled(dt, false)
	if !dt.HasText("编辑中") {
		t.Fatal("应在编辑", dt.Texts())
	}
	g, _, ok := a.fuseNoteGround(a.fuseOwnSlot(p))
	if !ok {
		t.Fatal("应跟着旁边的应用")
	}
	spots := [][2]int{{0, 100}, {W - 1, 100}, {W / 2, 0}, {W / 2, 300}, {3, H - 2}, {3, H - 60}}
	for _, at := range spots {
		if got := pxAt(dt, W, at[0], at[1]); !fuseColorNear(got, g, 1) {
			t.Errorf("(%d,%d) 应是 %v，实际 %v", at[0], at[1], g, got)
		}
	}
	p.docked = false
	a.fuse.slots = slices.DeleteFunc(a.fuse.slots, func(s *fuseSlot) bool { return s == a.fuseOwnSlot(p) })
	alone := ui.NewTester(a.paneView(p), W, H)
	settled(alone, false)
	if got := pxAt(alone, W, W/2, 300); fuseColorNear(got, setSchemed(lightSet, false).bg, 1) {
		t.Error("独立窗口编辑时照旧有浅蓝底", got)
	}
}
