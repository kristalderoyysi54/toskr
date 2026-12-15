package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 工具条 / 页脚在窗口最小宽 + 最坏数据下一行放下：文字不折行、末端按钮不出窗（用户 2026-12-02 截图：标注窗尺寸标签折成三行）。
// 截图遮罩工具条见 TestShotToolbarWidthEstimate，标注窗见 TestLongEditorToolbarFitsMinWidth。

// 详情窗看图层：最小宽 380，多图「88 / 88」、最大尺寸、放大到 800%、可写说明。
func TestDetailImageViewFitsMinWidth(t *testing.T) {
	a, _ := testApp(t)
	f1, _ := a.store.SaveImage(whitePNG(t, 400, 300))
	f2, _ := a.store.SaveImage(whitePNG(t, 300, 200))
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Kind: "image", Text: "图片 400×300", ImageFile: f1, ImageW: 400, ImageH: 300, Attachments: []string{f2}})
	*a.detail = detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}
	const minW = 380 // 同 detail.go 详情窗 MinWidth
	dt := ui.NewTester(a.detailView, minW, 540)
	a.detailImageAt(n, 1)
	a.detail.imgW, a.detail.imgH = 99999, 99999
	a.detail.view.zoom = maxImgZoom
	dt.Frame()
	inside := func(label string) {
		t.Helper()
		r, ok := dt.Find(label)
		if !ok || r.W == 0 || r.X < 0 || r.X+r.W > minW {
			t.Fatalf("%s 应完整在窗内 %+v %v", label, r, dt.Texts())
		}
	}
	for _, l := range []string{"图片 2/2", "固定窗口：发送后保持打开", "放大（⌘+）", "添加图片说明"} {
		inside(l)
	}
	meta := "2 / 2 · 99999 × 99999 · 800%"
	if r, ok := dt.Find(meta); !ok || r.H != 16 || r.X+r.W > minW {
		t.Fatalf("页脚应单行 %+v %v", r, dt.Texts())
	}
	if r, _ := dt.Find("图片 2/2"); r.H > 17 {
		t.Fatalf("标题应单行 %+v", r)
	}
}

// 系统按钮固定在窗口坐标里，内容缩放时，图片标题和图文预览的返回按钮都要避开它们。
func TestDetailImageTrafficLights(t *testing.T) {
	a, _ := testApp(t)
	file, _ := a.store.SaveImage(whitePNG(t, 100, 80))
	n, _, err := a.store.Add(store.Note{Section: store.SectionInbox, Kind: "image", Text: "图片 100×80", ImageFile: file, ImageW: 100, ImageH: 80})
	if err != nil {
		t.Fatal(err)
	}
	*a.detail = detailState{id: n.ID}
	a.detailImageAt(n, 0)
	for _, zoom := range store.ZoomLevels {
		a.patchSettings(func(s *store.Settings) { s.UIZoom = zoom })
		for _, gallery := range []bool{false, true} {
			a.detail.gallery = gallery
			dt := ui.NewTester(a.detailView, 380, 300)
			dt.SetScale(2)
			dt.Frame()
			leading := "图片"
			if gallery {
				leading = "返回正文（Esc）"
			}
			first, ok := dt.Find(leading)
			title, hasTitle := dt.Find("图片")
			pin, hasPin := dt.Find("固定窗口：发送后保持打开")
			if !ok || !hasTitle || !hasPin || !near(first.X, 84, 0.5) || !near(first.Y+first.H/2, 20, 0.5) ||
				!near(title.Y+title.H/2, 20, 0.5) || title.X+title.W > pin.X || pin.X+pin.W > 380 {
				t.Errorf("缩放 %d%%，%s=%v，标题=%v，固定=%v", zoom, leading, first, title, pin)
			}
		}
	}
}
