package main

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
)

func TestErasePatchKeepsBackground(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for i := range img.Pix {
		img.Pix[i] = 240
	}
	for x := 10; x < 30; x++ { // 一道黑色笔画
		o := 10*img.Stride + x*4
		img.Pix[o], img.Pix[o+1], img.Pix[o+2] = 0, 0, 0
	}
	patch, bg := erasePatch(img, 5, 5, 30, 10, 2)
	if bg != [3]uint8{240, 240, 240} || patch.Rect.Dx() != 34 || patch.Rect.Dy() != 14 {
		t.Fatalf("背景 %v 尺寸 %v", bg, patch.Rect)
	}
	for i := 0; i < len(patch.Pix); i += 4 {
		if patch.Pix[i] != 240 {
			t.Fatalf("笔画应抹成背景色，第 %d 像素 %v", i/4, patch.Pix[i:i+4])
		}
	}
}

func TestParseTranslatedLines(t *testing.T) {
	got, err := parseLines("```json\n[\"你好\", \"世界\"]\n```", 2)
	if err != nil || got[1] != "世界" {
		t.Fatal(got, err)
	}
	if _, err := parseLines(`["只有一行"]`, 2); err == nil {
		t.Fatal("行数不符应报错")
	}
}

func TestShotApplyTranslation(t *testing.T) {
	a, d, tt := shotTest(t)
	shotSelect(t, tt, d)
	d.ed.translated = &shotTranslateJob{
		lines: []macos.OCRLine{{Text: "Hello", X: 20, Y: 20, W: 120, H: 30}},
		out:   []string{"你好"}, pr: shot.Rect{X: 40, Y: 40, W: 400, H: 300}, sel: *d.ed.sel,
	}
	tt.Frame()
	if len(d.ed.hist.Shapes) != 1 || d.ed.hist.Shapes[0].Kind != shot.Translate {
		t.Fatalf("译文入历史 %+v", d.ed.hist.Shapes)
	}
	it := d.ed.hist.Shapes[0].Items[0]
	if it.X != 30 || it.Y != 30 || it.W != 60 || it.FontSize < 8 || it.Patch == nil || it.Text != "你好" {
		t.Fatalf("覆盖项 %+v", it)
	}
	// 再点一次去掉（测试窗比工具条窄，直接调用按钮动作）
	a.shotTranslate(nil, d)
	tt.Frame()
	if len(d.ed.hist.Shapes) != 0 {
		t.Fatal("再点去掉译文")
	}
}

func TestShotOCRPanelEsc(t *testing.T) {
	_, d, tt := shotTest(t)
	shotSelect(t, tt, d)
	d.ed.ocr = &shotOCR{text: "识别出的文字"}
	tt.Frame()
	if !tt.HasText("识别结果") || !tt.HasText("存入「剪贴」") || !tt.HasText("发回对话") {
		t.Fatalf("文字面板 %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if d.ed.ocr != nil || d.ed.sel == nil {
		t.Fatal("Esc 先关文字面板，选区保留")
	}
}

// Vision 逐行识别带位置（真机框架；验证 boundingBox 结构体返回与坐标换算）。
func TestOCRLinesFindsText(t *testing.T) {
	img := ui.Render(func(c *ui.Context) {
		c.Root().Background(colWhite)
		ui.Box(c).Padding(40, 60).Children(func() {
			text(c, "Hello Toskr 2026", 48, 64, 600, colBlack)
		})
	}, 700, 160, 1)
	f, _ := os.CreateTemp("", "ocr-*.png")
	f.Close()
	defer os.Remove(f.Name())
	lines, err := ocrImage(img)
	if err != nil || len(lines) == 0 {
		t.Fatalf("识别 %v %v", lines, err)
	}
	l := lines[0]
	if !strings.Contains(l.Text, "Toskr") || l.X < 30 || l.X > 120 || l.Y < 20 || l.Y > 80 || l.W < 300 {
		t.Fatalf("行框 %+v", l)
	}
}

func TestPinWheelZoom(t *testing.T) {
	a, _ := testApp(t)
	img := image.NewRGBA(image.Rect(0, 0, 200, 100))
	p := &pinWin{img: img, bm: ui.NewBitmap(img), w: 100, h: 50, factor: 1, alpha: 100}
	tt := ui.NewTester(func(c *ui.Context) { a.pinView(c, p) }, 100, 50)
	tt.Frame()
	tt.Wheel(50, 25, 0, -200)
	tt.Frame()
	if p.factor <= 1 || !tt.HasText("140%") {
		t.Fatalf("滚轮放大 %v %v", p.factor, tt.Texts())
	}
}

type fakePinFrame struct {
	r            mygo.Rectangle
	hidden, thru bool
	opacity      float64
}

func (f *fakePinFrame) SetOpacity(v float64)        { f.opacity = v }
func (f *fakePinFrame) SetIgnoreMouseEvents(v bool) { f.thru = v }

func (f *fakePinFrame) IsVisible() bool { return !f.hidden }
func (f *fakePinFrame) Hide()           { f.hidden = true }
func (f *fakePinFrame) ShowInactive()   { f.hidden = false }

func (f *fakePinFrame) Bounds() mygo.Rectangle     { return f.r }
func (f *fakePinFrame) SetBounds(r mygo.Rectangle) { f.r = r }

// pinTest：100×50 的钉图挂在屏幕 (300, 200) 的假窗口上，屏幕指针由 *cur 决定。
func pinTest(t *testing.T) (*pinWin, *fakePinFrame, *mygo.Point, *ui.Tester) {
	a, _ := testApp(t)
	img := image.NewRGBA(image.Rect(0, 0, 200, 100))
	fr := &fakePinFrame{r: mygo.Rectangle{X: 300, Y: 200, Width: 100, Height: 50}}
	p := &pinWin{img: img, bm: ui.NewBitmap(img), w: 100, h: 50, factor: 1, alpha: 100, frame: fr}
	cur := &mygo.Point{}
	old := pinCursor
	pinCursor = func() mygo.Point { return *cur }
	t.Cleanup(func() { pinCursor = old })
	tt := ui.NewTester(func(c *ui.Context) { a.pinView(c, p) }, 100, 50)
	tt.Frame()
	return p, fr, cur, tt
}

// 滚轮缩放以指针为锚：指针在右下角（落在角把手上）放大，右下角在屏幕上不动。
func TestPinWheelZoomAroundPointer(t *testing.T) {
	p, fr, cur, tt := pinTest(t)
	*cur = mygo.Point{X: 400, Y: 250}
	tt.Wheel(99, 49, 0, -200)
	tt.Frame()
	if want := (mygo.Rectangle{X: 260, Y: 180, Width: 140, Height: 70}); fr.r != want || p.factor != 1.4 {
		t.Fatalf("右下角为锚放大 → %+v（%.2f），应 %+v", fr.r, p.factor, want)
	}
}

// 拖动：按下接管指针，按屏幕位移平移；松手后再移指针不动；拖右下角等比放大、左上角不动。
func TestPinDragMoveAndResize(t *testing.T) {
	p, fr, cur, tt := pinTest(t)
	*cur = mygo.Point{X: 350, Y: 225}
	tt.Press(50, 25)
	tt.Frame()
	*cur = mygo.Point{X: 380, Y: 245}
	tt.Move(52, 27)
	tt.Frame()
	*cur = mygo.Point{X: 390, Y: 255}
	tt.Release(52, 27)
	tt.Frame()
	if want := (mygo.Rectangle{X: 340, Y: 230, Width: 100, Height: 50}); fr.r != want {
		t.Fatalf("平移 → %+v，应 %+v", fr.r, want)
	}
	*cur = mygo.Point{X: 600, Y: 600}
	tt.Move(60, 30)
	tt.Frame()
	if fr.r.X != 340 || fr.r.Y != 230 {
		t.Fatalf("松手后不应再跟随指针：%+v", fr.r)
	}

	*cur = mygo.Point{X: 438, Y: 278}
	tt.Press(98, 48) // 右下角把手
	tt.Frame()
	*cur = mygo.Point{X: 538, Y: 328}
	tt.Move(98, 48)
	tt.Frame()
	tt.Release(98, 48)
	tt.Frame()
	if want := (mygo.Rectangle{X: 340, Y: 230, Width: 200, Height: 100}); fr.r != want || p.factor != 2 {
		t.Fatalf("拖右下角 → %+v（%.2f），应 %+v", fr.r, p.factor, want)
	}
	if p.rs.edge != "" {
		t.Fatalf("松手后应结束拖动：%q", p.rs.edge)
	}
}

// 拖边框缩放：等比、对边 / 对角固定，单边拖动时另一轴居中，越界钳在 [minW, maxW]。
func TestPinResizeRect(t *testing.T) {
	r := mygo.Rectangle{X: 100, Y: 100, Width: 200, Height: 100}
	for _, tc := range []struct {
		edge   string
		dx, dy int
		want   mygo.Rectangle
	}{
		{"se", 100, 50, mygo.Rectangle{X: 100, Y: 100, Width: 300, Height: 150}}, // 沿对角线
		{"se", 100, 0, mygo.Rectangle{X: 100, Y: 100, Width: 280, Height: 140}},  // 投影到对角线
		{"nw", -100, -50, mygo.Rectangle{X: 0, Y: 50, Width: 300, Height: 150}},  // 右下角不动
		{"e", 100, 0, mygo.Rectangle{X: 100, Y: 75, Width: 300, Height: 150}},    // 竖直居中
		{"n", 0, -50, mygo.Rectangle{X: 50, Y: 50, Width: 300, Height: 150}},     // 下边不动、水平居中
		{"w", 190, 0, mygo.Rectangle{X: 260, Y: 140, Width: 40, Height: 20}},     // 钳到最小宽 40
		{"se", 2000, 0, mygo.Rectangle{X: 100, Y: 100, Width: 800, Height: 400}}, // 钳到最大宽 800
	} {
		if got := pinResizeRect(tc.edge, r, tc.dx, tc.dy, 2, 40, 800); got != tc.want {
			t.Errorf("%s %d,%d → %+v，应 %+v", tc.edge, tc.dx, tc.dy, got, tc.want)
		}
	}
	// 斜拖经过原大小附近（两轴可能反号）：宽度变化不超过指针位移，不跳变
	for _, e := range []string{"se", "nw", "ne", "sw"} {
		for dx := -3; dx <= 3; dx++ {
			for dy := -3; dy <= 3; dy++ {
				if got := pinResizeRect(e, r, dx, dy, 2, 40, 800); got.Width < 196 || got.Width > 204 { // 旧算法在 (-1, 3) 处给 206
					t.Errorf("%s %d,%d 宽 %d 跳变", e, dx, dy, got.Width)
				}
			}
		}
	}
}

// 点「复制」：只写剪贴板、不入库，结束截图并用气泡回报字数（不再靠按钮上的「已复制」小字）。
func TestShotOCRCopyCloses(t *testing.T) {
	a, d, tt := shotTest(t)
	rec := &recSys{}
	a.sys = rec
	shotSelect(t, tt, d)
	d.ed.ocr = &shotOCR{text: "识别出的文字", anchor: -1}
	tt.Frame()
	before := len(a.store.Notes())
	if err := tt.Click("复制"); err != nil {
		t.Fatal(err)
	}
	if len(rec.writes) != 1 || rec.writes[0] != "识别出的文字" {
		t.Fatalf("剪贴板 %v", rec.writes)
	}
	if a.shot != nil || a.hudText != "已复制 6 字" {
		t.Fatalf("应结束截图并回报 shot=%v hud=%q", a.shot != nil, a.hudText)
	}
	if len(a.store.Notes()) != before {
		t.Fatal("只复制不入库")
	}
}

// 拖动选区时不画全屏十字线（放大镜仍在）；圆角 / 阴影滑块默认收起，点按钮展开。
func TestShotCrossAndFrameToggle(t *testing.T) {
	a, d, tt := shotTest(t)
	tt.Move(100, 100)
	if !d.ed.showCross() {
		t.Fatal("没有选区时画十字线")
	}
	tt.Press(20, 20)
	tt.Move(120, 100)
	if !d.ed.dragging || d.ed.showCross() || !d.ed.showLoupe() {
		t.Fatalf("拖动中：不画十字线、放大镜保留 dragging=%v", d.ed.dragging)
	}
	tt.Move(220, 170)
	tt.Release(220, 170)
	tt.Frame()
	if _, ok := tt.Find("fs-layers-2"); ok || a.shotFrameOpen {
		t.Fatal("滑块默认收起")
	}
	if err := tt.Click("圆角与阴影"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.shotFrameOpen {
		t.Fatal("点按钮展开滑块")
	}
}

// 尺寸条与选框的间隔同工具条（8），且任何位置都不与工具条、选框边重叠。
func TestShotFrameBarTop(t *testing.T) {
	const th = 44.0
	for _, tc := range []struct {
		name          string
		sel           shot.Rect
		toolbarTop, w float64
	}{
		{"工具条在下、上方放得下", shot.Rect{X: 20, Y: 100, W: 200, H: 80}, 188, 54},
		{"工具条在下、上方放不下", shot.Rect{X: 20, Y: 20, W: 200, H: 80}, 108, 28},
		{"工具条被挤到上方", shot.Rect{X: 20, Y: 150, W: 200, H: 140}, 98, 158},
		{"全屏选区、工具条在内侧底部", shot.Rect{X: 0, Y: 0, W: 400, H: 300}, 248, 8},
	} {
		if top, _ := shotToolbarPlace(tc.sel, 300); top != tc.toolbarTop {
			t.Fatalf("%s：工具条在 %v", tc.name, top)
		}
		got := shotFrameBarTop(tc.sel, tc.toolbarTop)
		if got != tc.w {
			t.Fatalf("%s：%v，应为 %v", tc.name, got, tc.w)
		}
		if got < tc.toolbarTop+th && got+shotFrameBarH > tc.toolbarTop {
			t.Fatalf("%s：与工具条重叠", tc.name)
		}
		if got < tc.sel.Y && got+shotFrameBarH > tc.sel.Y {
			t.Fatalf("%s：压住选框上沿", tc.name)
		}
	}
}

// 识别面板与选框间隔同工具条，且不与工具条相交（工具条贴左、盖进选区等位置）。
func TestShotOCRPanelPlace(t *testing.T) {
	const dW, dH, th, h = 1200.0, 600.0, 44.0, 240.0
	for _, tc := range []struct {
		name       string
		sel        shot.Rect
		toolbarTop float64
		left, top  float64
	}{
		{"右侧放得下、工具条贴选区右缘", shot.Rect{X: 300, Y: 200, W: 500, H: 300}, 508, 808, 200},
		{"选区靠左且矮：工具条贴左伸到面板下面，面板收到工具条上方", shot.Rect{X: 40, Y: 300, W: 300, H: 100}, 408, 348, 160},
		{"选区靠右：面板换到左侧", shot.Rect{X: 700, Y: 100, W: 480, H: 300}, 408, 372, 100},
		{"全屏选区：进内侧右上，收在工具条上面", shot.Rect{X: 0, Y: 0, W: 1200, H: 600}, 548, 872, 8},
	} {
		left, top := shotOCRPanelPlace(tc.sel, dW, dH, tc.toolbarTop, th, h)
		if left != tc.left || top != tc.top {
			t.Fatalf("%s：%v,%v，应为 %v,%v", tc.name, left, top, tc.left, tc.top)
		}
		tl := tc.sel.X + tc.sel.W - shotToolbarWEst
		if tc.sel.X+tc.sel.W < shotToolbarWEst {
			tl = 4
		}
		if left < tl+shotToolbarWEst && left+shotOCRPanelW > tl && top < tc.toolbarTop+th && top+h > tc.toolbarTop {
			t.Fatalf("%s：与工具条重叠", tc.name)
		}
	}
}

// TestShotOverlayShots：截图遮罩浮层（尺寸条 / 工具条 / 识别面板 / 操作提示）在居中、贴顶、贴底、靠左、全屏五种选区位置下的浅深色整屏截图，
// 供改浮条后目检间隔与重叠（TOSKR_SHOT_DIR 未设时跳过）。
func TestShotOverlayShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	cases := []struct {
		name           string
		x0, y0, x1, y1 float32
	}{{"center", 300, 200, 900, 400}, {"top", 300, 20, 900, 300}, {"bottom", 300, 380, 900, 590}, {"left", 40, 300, 340, 400}, {"full", 4, 4, 1196, 596}}
	for _, dark := range []bool{false, true} {
		for i, tc := range cases {
			a, _ := testApp(t)
			img := image.NewRGBA(image.Rect(0, 0, 2400, 1200))
			for y := range 1200 {
				for x := range 2400 {
					o := y*img.Stride + x*4
					img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3] = uint8(120+x/40), uint8(140+y/20), 170, 255
				}
			}
			d := &shotDisplay{W: 1200, H: 600, pxW: 2400, pxH: 1200, sx: 2, sy: 2, img: img, bm: ui.NewBitmap(img)}
			a.shot = &shotSession{displays: []*shotDisplay{d}, done: make(chan struct{}), front: "Safari"}
			tt := ui.NewTester(func(c *ui.Context) { a.shotView(c, d) }, 1200, 600)
			tt.SetDark(dark)
			tt.Frame()
			a.shotFrameOpen = i%2 == 1
			dragOn(tt, tc.x0, tc.y0, tc.x1, tc.y1)
			mode := map[bool]string{false: "light", true: "dark"}[dark]
			d.ed.notice, d.ed.noticeAt = "已切换到矩形", tt.Now()
			tt.Move(600, 598)
			tt.Frame()
			save(t, filepath.Join(dir, "shot-overlay-"+tc.name+"-bar-"+mode+".png"), tt.Image()) // 尺寸条 + 工具条 + 操作提示
			d.ed.ocr = &shotOCR{text: "第一行文字\n第二行文字\n第三行文字", anchor: -1}
			tt.Frame()
			tt.Frame()
			save(t, filepath.Join(dir, "shot-overlay-"+tc.name+"-ocr-"+mode+".png"), tt.Image()) // 识别面板开着：尺寸条收起
		}
	}
}

// 圈选前不等鼠标移动事件：每帧现读光标，十字线和悬停窗口跟着走；光标去了别的屏就收起；按下之后以事件为准。
func TestShotFollowsCursor(t *testing.T) {
	_, d, tt := shotTest(t)
	at := shot.Point{X: 10, Y: 10}
	d.cursorAt = func() shot.Point { return at }
	d.ed.cursor = &shot.Point{X: 10, Y: 10}
	tt.Frame()
	at = shot.Point{X: 100.5, Y: 80}
	tt.Frame()
	if d.ed.cursor == nil || *d.ed.cursor != at || !tt.HasText("400 × 240") {
		t.Fatalf("没有跟上光标 %v %v", d.ed.cursor, tt.Texts())
	}
	if d.ed.walk.n == 0 {
		t.Fatal("没有记下跟随的帧")
	}
	at = shot.Point{X: -5, Y: 80}
	tt.Frame()
	if d.ed.cursor != nil {
		t.Fatalf("光标出了这块屏还画着 %v", *d.ed.cursor)
	}
	at = shot.Point{X: 300, Y: 200}
	dragOn(tt, 60, 60, 160, 130)
	if d.ed.sel == nil || *d.ed.sel != (shot.Rect{X: 60, Y: 60, W: 100, H: 70}) {
		t.Fatalf("拖出的选区应以事件为准 %+v", d.ed.sel)
	}
	if d.ed.cursor == nil || *d.ed.cursor != (shot.Point{X: 160, Y: 130}) {
		t.Fatalf("有选区后仍在现读光标 %v", d.ed.cursor)
	}
}
