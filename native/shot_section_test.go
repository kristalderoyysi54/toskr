package main

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/store"
)

// wideShotTest：1200×600 的截图遮罩（工具条完整可见），已拖出选区。
func wideShotTest(t *testing.T, x0, y0, x1, y1 float32) (*app, *shotDisplay, *ui.Tester) {
	t.Helper()
	a, _ := testApp(t)
	img := image.NewRGBA(image.Rect(0, 0, 2400, 1200))
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i-3], img.Pix[i-2], img.Pix[i-1], img.Pix[i] = 120, 150, 170, 255
	}
	d := &shotDisplay{W: 1200, H: 600, pxW: 2400, pxH: 1200, sx: 2, sy: 2, img: img, bm: ui.NewBitmap(img)}
	a.shot = &shotSession{displays: []*shotDisplay{d}, done: make(chan struct{}), front: "Safari"}
	tt := ui.NewTester(func(c *ui.Context) { a.shotView(c, d) }, 1200, 600)
	tt.Frame()
	dragOn(tt, x0, y0, x1, y1)
	if d.ed.sel == nil {
		t.Fatal("未选出选区")
	}
	return a, d, tt
}

// 工具条「存入分组…」按钮：点击弹出分组列表（再点一次收起），选中后截图存进该分组而不是「剪贴」。
func TestShotSectionButton(t *testing.T) {
	a, d, tt := wideShotTest(t, 300, 200, 900, 400)
	sec := a.store.AddSection("设计稿")
	tt.Frame()
	bar, ok := tt.Find("存入分组…")
	if !ok || bar.X < 0 || bar.X+bar.W > 1200 {
		t.Fatalf("工具条缺少「存入分组…」按钮或超出屏幕 %+v", bar)
	}
	if done, _ := tt.Find("完成"); done.X+done.W > 1200 {
		t.Fatalf("加按钮后 ✓ 被挤出屏幕 %+v", done)
	}
	if err := tt.Click("存入分组…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !d.ed.sectionMenu || !tt.HasText("设计稿") {
		t.Fatalf("点击后应弹出分组列表 menu=%v texts=%v", d.ed.sectionMenu, tt.Texts())
	}
	// 菜单开着再点按钮：收起，不存图。
	tt.Press(bar.X+bar.W/2, bar.Y+bar.H/2)
	tt.Release(bar.X+bar.W/2, bar.Y+bar.H/2)
	tt.Frame()
	if d.ed.sectionMenu || a.shot == nil {
		t.Fatalf("再点应收起列表且不结束截图 menu=%v", d.ed.sectionMenu)
	}
	_ = tt.Click("存入分组…")
	tt.Frame()
	if err := tt.Click("设计稿"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	got := a.store.Section(sec)
	if a.shot != nil || len(got) != 1 || got[0].Kind != "image" || got[0].SourceApp != "Safari" || len(a.store.Section(store.SectionClipboard)) != 0 {
		t.Fatalf("应存入指定分组 shot=%v 分组=%+v 剪贴=%d", a.shot != nil, got, len(a.store.Section(store.SectionClipboard)))
	}
	if a.hudText != "截图已复制，存入「设计稿」" {
		t.Fatalf("提示 %q", a.hudText)
	}
}

// 选区贴左时工具条改贴左：估宽不小于实际宽度，否则列表与避让都会算偏。
func TestShotToolbarWidthEstimate(t *testing.T) {
	_, _, tt := wideShotTest(t, 40, 300, 340, 400)
	first, _ := tt.Find("直线")
	done, ok := tt.Find("完成")
	if !ok {
		t.Fatal("没有工具条")
	}
	w := float64(done.X+done.W-first.X) + 16 // 两侧内边距 8
	if w > shotToolbarWEst || shotToolbarWEst-w > 16 {
		t.Fatalf("工具条实际宽 %.0f，估值 %.0f", w, shotToolbarWEst)
	}
}

// 长截屏标注窗同样有「存入分组…」按钮。
func TestLongEditorSectionButton(t *testing.T) {
	a, le, tt := longTest(t, nil)
	sec := a.store.AddSection("设计稿")
	tt.Frame()
	if err := tt.Click("存入分组…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !le.d.ed.sectionMenu {
		t.Fatal("点击后应弹出分组列表")
	}
	if err := tt.Click("设计稿"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.store.Section(sec); !le.closed || len(got) != 1 || got[0].ImageW != 800 || len(a.store.Section(store.SectionClipboard)) != 0 {
		t.Fatalf("应存入指定分组 closed=%v 分组=%+v", le.closed, got)
	}
}

// 浅 / 深色目检（TOSKR_SHOT_DIR）：列表打开态，选区居中 / 贴左 / 贴底，十几个分组 + 超长名。
func TestShotSectionMenuShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("TOSKR_SHOT_DIR 未设置")
	}
	cases := []struct {
		name           string
		x0, y0, x1, y1 float32
	}{{"center", 300, 100, 900, 250}, {"left", 40, 300, 340, 400}, {"bottom", 300, 380, 900, 590}}
	for _, dark := range []bool{false, true} {
		for _, tc := range cases {
			a, d, tt := wideShotTest(t, tc.x0, tc.y0, tc.x1, tc.y1)
			a.store.AddSection("这是一个名字特别特别特别长的分组用来检查单行截断是否生效")
			for i := range 14 {
				a.store.AddSection(fmt.Sprintf("分组 %d", i+1))
			}
			tt.SetDark(dark)
			tt.Frame()
			_ = tt.Click("存入分组…")
			tt.Frame()
			tt.Frame()
			if !d.ed.sectionMenu {
				t.Fatal("列表未打开")
			}
			mode := map[bool]string{false: "light", true: "dark"}[dark]
			save(t, filepath.Join(dir, "shot-section-"+tc.name+"-"+mode+".png"), tt.Image())
		}
	}
}
