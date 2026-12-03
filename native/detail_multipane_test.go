package main

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// twoPanes：两张卡各开一扇详情窗（p1 固定后另开 p2），各自一个 Tester，界面函数同生产（paneView）。
func twoPanes(t *testing.T) (a *app, p1, p2 *detailPane, t1, t2 *ui.Tester) {
	t.Helper()
	a, _ = testApp(t, "第一张卡的正文内容", "第二张卡的正文内容")
	ns := a.store.Notes()
	open := func(i int) (*detailPane, *ui.Tester) {
		p, _ := a.pickPane(ns[i].ID)
		a.usePane(p)
		*a.detail = detailState{id: ns[i].ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
		a.detail.text = ns[i].Text
		a.detail.pinned = true
		tt := ui.NewTester(a.paneView(p), 560, 540)
		tt.Frame()
		return p, tt
	}
	p1, t1 = open(0)
	p2, t2 = open(1)
	return
}

// 多窗并存时在 A 窗打字：B 窗刚画过一帧（帧间 a.detail.text 若停在 B），A 窗打的字不能丢、也不能串进 B。
func TestDetailMultiPaneTypingStaysInPane(t *testing.T) {
	a, p1, p2, t1, t2 := twoPanes(t)
	ns := a.store.Notes()
	a.usePane(p1)
	a.enterDetailEdit(ns[0])
	a.keyPane = p1
	t1.Frame()
	t1.Frame()
	t2.Frame() // B 窗（动画 / 计时器）最后画了一帧
	t1.Type("甲")
	t1.Frame()
	t2.Frame()
	t1.Type("乙")
	t1.Frame()
	a.usePane(p1)
	if !strings.HasSuffix(a.detail.text, "甲乙") {
		t.Fatalf("A 窗打的字丢了：%q", a.detail.text)
	}
	a.usePane(p2)
	if a.detail.text != "第二张卡的正文内容" {
		t.Fatalf("B 窗正文被串改：%q", a.detail.text)
	}
}

// 两窗都有选区时，只有最近获得焦点的窗出划词工具条；换焦点后跟着换。
func TestDetailMultiPaneSelectionBarOnlyInKeyPane(t *testing.T) {
	a, p1, p2, t1, t2 := twoPanes(t)
	for _, p := range []*detailPane{p1, p2} {
		a.usePane(p)
		a.detail.pickAnchor, a.detail.pickEnd, a.detail.pick = 0, 0, true // 选词态：首个词即选区
	}
	a.keyPane = p1
	t1.Frame()
	t2.Frame()
	if !t1.HasText("复制选中片段") {
		t.Fatalf("焦点窗应出工具条 %v", t1.Texts())
	}
	if t2.HasText("复制选中片段") {
		t.Fatal("非焦点窗不应出工具条")
	}
	a.keyPane = p2
	t1.Frame()
	t2.Frame()
	if t1.HasText("复制选中片段") || !t2.HasText("复制选中片段") {
		t.Fatal("换焦点后工具条应跟到新窗")
	}
}

func px(img *image.RGBA, x, y int) color.RGBA { return img.RGBAAt(x, y) }

// 多窗并存：焦点窗顶缘有主色细线、选词选区是主色；非焦点窗没有细线、选中键帽转灰。只剩一扇时细线撤掉。
func TestDetailMultiPaneKeyMarkAndDimSelection(t *testing.T) {
	a, p1, p2, t1, t2 := twoPanes(t)
	ns := a.store.Notes()
	seg1, seg2 := a.segments(ns[0].Text)[0].text, a.segments(ns[1].Text)[0].text
	for _, p := range []*detailPane{p1, p2} {
		a.usePane(p)
		a.detail.pick, a.detail.pickAnchor, a.detail.pickEnd = true, 0, 0
	}
	a.keyPane = p1
	for _, tt := range []*ui.Tester{t1, t2} {
		tt.Frame()
		tt.Advance(time.Second) // 等细线淡入、正文进场走完
		tt.Frame()
	}
	i1, i2 := t1.Image(), t2.Image()
	mid := i1.Bounds().Dx() / 2
	if px(i1, mid, 1) == px(i1, 4, 1) {
		t.Fatal("焦点窗顶缘应有细线")
	}
	if px(i2, mid, 1) != px(i2, 4, 1) {
		t.Fatal("非焦点窗不应有细线")
	}
	r1, ok1 := t1.Find(seg1)
	r2, ok2 := t2.Find(seg2)
	if !ok1 || !ok2 {
		t.Fatalf("找不到首个键帽 %q %q", seg1, seg2)
	}
	c1 := px(i1, int(r1.X)-3, int(r1.Y+r1.H/2))
	c2 := px(i2, int(r2.X)-3, int(r2.Y+r2.H/2))
	if c1 == c2 {
		t.Fatalf("两窗选中键帽颜色应不同 %v", c1)
	}
	if d := max(c2.R, c2.G, c2.B) - min(c2.R, c2.G, c2.B); d > 12 {
		t.Fatalf("非焦点窗选中键帽应为灰色 %v", c2)
	}
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		for _, dark := range []bool{false, true} {
			for i, tt := range []*ui.Tester{t1, t2} {
				tt.SetDark(dark)
				tt.Frame()
				tt.Frame()
				save(t, filepath.Join(dir, fmt.Sprintf("multipane-%d-%s.png", i+1, map[bool]string{false: "light", true: "dark"}[dark])), tt.Image())
			}
		}
		t1.SetDark(false)
		t2.SetDark(false)
	}
	a.panes = a.panes[:1] // p2 关掉
	t1.Frame()
	t1.Advance(time.Second)
	t1.Frame()
	if i1 := t1.Image(); px(i1, mid, 1) != px(i1, 4, 1) {
		t.Fatal("只剩一扇时不画细线")
	}
}
