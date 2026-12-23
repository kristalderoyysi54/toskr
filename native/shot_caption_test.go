package main

import (
	"image"
	"image/color"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

const (
	capOne = "图上的标注（序号对应图中区域）：\n① 这里要改成蓝色"
	capTwo = "图上的标注（序号对应图中区域）：\n① 字号调大"
)

func TestWithCallouts(t *testing.T) {
	for _, c := range [][3]string{
		{"图片 800×600", capOne, capOne},
		{"", capOne, capOne},
		{"登录页", capOne, "登录页\n\n" + capOne},
		{"登录页\n\n" + capOne, capOne, "登录页\n\n" + capOne},
		{"登录页\n\n" + capOne, capTwo, "登录页\n\n" + capOne + "\n① 字号调大"},
		{"登录页", "", "登录页"},
	} {
		if got := withCallouts(c[0], c[1]); got != c[2] {
			t.Errorf("%q + %q = %q", c[0], c[1], got)
		}
	}
}

// 编辑窗里加了批注再出图：卡片、草稿、钉图、另存为都带上说明。
func TestCalloutsFollowEveryOutput(t *testing.T) {
	finish := func(a *app, le *longEditor, o longOrigin, act shotAction) {
		le.closed, le.origin = false, o
		le.d.ed.hist.Shapes = []*shot.Shape{{Kind: shot.Callout, X1: 20, Y1: 20, X2: 120, Y2: 90, Note: "这里要改成蓝色"}}
		a.longFinishNow(le, act, "")
	}
	a, le, tt := longTest(t, nil)

	// 卡片图：正文接上说明，和换图一起撤销
	im, _ := a.savePNG(colorPNG(t, 800, 3000, color.RGBA{9, 90, 160, 255}))
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Kind: "image", ImageFile: im.file, ImageW: 800, ImageH: 3000, Text: "登录页"})
	finish(a, le, longOrigin{note: &n, file: im.file}, shotSave)
	got := mustNote(t, a, n.ID)
	if got.Text != "登录页\n\n"+capOne || got.ImageFile == im.file || !strings.Contains(a.hudText, "说明已加到正文") {
		t.Fatalf("%q %q", got.Text, a.hudText)
	}
	a.hudUndo()
	if got = mustNote(t, a, n.ID); got.Text != "登录页" || got.ImageFile != im.file {
		t.Fatalf("撤销要连正文一起还原 %+v", got)
	}

	// 草稿图
	a.draftImgs, a.draft = []pastedImage{im}, "看看这张"
	finish(a, le, longOrigin{draft: im.file}, shotSave)
	if a.draft != "看看这张\n\n"+capOne || a.draftImgs[0].file == im.file {
		t.Fatalf("%q", a.draft)
	}

	// 钉图：记住说明，还原原图时一起回去
	p := &pinWin{img: image.NewRGBA(image.Rect(0, 0, 800, 3000)), w: 400, h: 1500, factor: 1, alpha: 100}
	finish(a, le, longOrigin{pin: p}, shotSave)
	if p.caption != capOne {
		t.Fatalf("%q", p.caption)
	}
	a.pinRestore(p)
	if p.caption != "" {
		t.Fatal("还原原图后不该还有说明")
	}

	// 另存为：气泡给「复制说明」
	orig := saveShotDialog
	t.Cleanup(func() { saveShotDialog = orig })
	saveShotDialog = func(mygo.SaveDialogOptions) (string, error) { return filepath.Join(t.TempDir(), "x.png"), nil }
	finish(a, le, longOrigin{}, shotSaveAs)
	waitFor(t, func() bool { a.drainUpdates(); return a.hudAct != nil && a.hudActLabel == "复制说明" })
	shotHUD(t, a, "saveas-caption")
	tt.Frame()
}
