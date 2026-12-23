package main

import (
	"image"
	"image/color"
	"image/draw"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

// miniFakePicture：假的窗口画面，900×600 的编辑器：标题栏、左栏、几行「代码」。
func miniFakePicture() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 1800, 1200))
	fill := func(x, y, w, h int, c color.RGBA) {
		draw.Draw(img, image.Rect(x, y, x+w, y+h), image.NewUniform(c), image.Point{}, draw.Src)
	}
	fill(0, 0, 1800, 1200, color.RGBA{250, 250, 248, 255})
	fill(0, 0, 1800, 76, color.RGBA{232, 232, 229, 255})
	for i, c := range []color.RGBA{{255, 95, 87, 255}, {254, 188, 46, 255}, {40, 200, 64, 255}} {
		fill(30+i*40, 26, 24, 24, c)
	}
	fill(0, 76, 360, 1124, color.RGBA{240, 240, 236, 255})
	for i := range 14 {
		fill(40, 130+i*66, 120+i*37%180, 18, color.RGBA{170, 172, 168, 255})
	}
	for i := range 26 {
		c := []color.RGBA{{63, 111, 176, 255}, {120, 124, 130, 255}, {176, 94, 63, 255}, {74, 132, 92, 255}}[i%4]
		fill(420+(i%3)*60, 130+i*40, 260+i*173%760, 16, c)
	}
	return img
}

// miniViewOf：小窗的界面，按它现在的大小画。
func miniViewOf(d *miniDesk) *ui.Tester {
	m := d.mini
	tt := ui.NewTester(func(c *ui.Context) { d.miniView(c, m) }, m.box.Width, m.box.Height)
	tt.Frame()
	return tt
}

// hover：鼠标移到画面中间，等工具条淡入。
func miniHover(d *miniDesk, tt *ui.Tester) {
	tt.Move(float32(d.mini.box.Width)/2, float32(d.mini.box.Height)/2)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
}

// miniBarsShown：按钮露没露出来——露着时画面顶上压着一条黑色渐变。
func miniBarsShown(tt *ui.Tester) bool { return tt.Image().RGBAAt(200, 2).R < 130 }

// 平时只有画面；鼠标移上来按钮才出现，移开又没了。点每个按钮，真窗口摆到对应的地方。
func TestMiniViewButtons(t *testing.T) {
	d := miniTestApp(t)
	d.open(7)
	tt := miniViewOf(d)
	if miniBarsShown(tt) {
		t.Error("鼠标没上来就露出了按钮")
	}
	miniHover(d, tt)
	if !miniBarsShown(tt) || !tt.HasText("Cursor") || !tt.HasText("主窗口") {
		t.Errorf("鼠标上来应有按钮：%v", tt.Texts())
	}
	shotLD(t, d.app, tt, "mini-hover")
	tt.Move(-50, -50)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if miniBarsShown(tt) {
		t.Error("鼠标走了按钮还在")
	}
	shotLD(t, d.app, tt, "mini-rest")

	for label, want := range map[string]macos.Rect{
		"主窗口": fuseTestOrigin,
		"全屏":  fuseTestOrigin,
		"左半屏": {X: 0, Y: 25, W: 756, H: 920},
		"右半屏": {X: 756, Y: 25, W: 756, H: 920},
		"上半屏": {X: 0, Y: 25, W: 1512, H: 460},
		"下半屏": {X: 0, Y: 485, W: 1512, H: 460},
	} {
		d.h.wins[7].win.Frame = fuseTestOrigin
		d.open(7)
		tt := miniViewOf(d)
		miniHover(d, tt)
		if err := miniPress(tt, label); err != nil {
			t.Fatal(err)
		}
		if d.mini != nil || d.win(7) != want {
			t.Errorf("点「%s」后窗口在 %+v，应在 %+v", label, d.win(7), want)
		}
	}

	d.h.wins[7].win.Frame = fuseTestOrigin
	d.open(7)
	tt = miniViewOf(d)
	miniHover(d, tt)
	if err := miniPress(tt, "收起小窗"); err != nil {
		t.Fatal(err)
	}
	if d.mini != nil || d.win(7) != fuseTestOrigin || !strings.Contains(d.hudText, "小窗已收起") {
		t.Errorf("✕：%+v %q", d.win(7), d.hudText)
	}
}

// miniPress：点名字叫 label 的按钮。
func miniPress(tt *ui.Tester, label string) error {
	in, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		return errNoButton(label)
	}
	tt.ClickAt(in.Bounds.X+in.Bounds.W/2, in.Bounds.Y+in.Bounds.H/2)
	tt.Frame()
	return nil
}

type errNoButton string

func (e errNoButton) Error() string { return "没有按钮「" + string(e) + "」" }

// − ＋：一档一档缩放，记下来；到头了不再变。
func TestMiniViewStep(t *testing.T) {
	d := miniTestApp(t)
	b := d.open(7).box
	press := func(label string) mygo.Rectangle {
		t.Helper()
		tt := miniViewOf(d)
		miniHover(d, tt)
		if err := miniPress(tt, label); err != nil {
			t.Fatal(err)
		}
		return d.frame.r
	}
	if r := press("放大"); r.Width < b.Width*115/100 || r.X+r.Width != b.X+b.Width || miniPref().Size != 504 {
		t.Errorf("放大一档 %+v → %+v，记着 %d", b, r, miniPref().Size)
	}
	for range 9 {
		press("放大")
	}
	if r := d.frame.r; r.Height > 828 || r.Width > 1361 || r != miniKeepIn(fuseTestWork, r) {
		t.Errorf("最大 %+v", r)
	}
	big := d.frame.r
	if r := press("缩小"); r.Width > big.Width*85/100 {
		t.Errorf("到顶之后缩小一档应马上变小：%+v → %+v", big, r)
	}
}

// 窄的小窗少放几个按钮，剩下的不出界、不叠在一起；没放下的都在「更多」里。
func TestMiniViewNarrow(t *testing.T) {
	all := []string{"主窗口", "全屏", "左半屏", "右半屏", "上半屏", "下半屏", "缩小", "放大", "更多"}
	for _, c := range []struct {
		size int
		win  macos.Rect
		want []string
	}{
		{miniMedium, fuseTestOrigin, all},
		{miniSmall, macos.Rect{X: 9, Y: 40, W: 1280, H: 800}, all},
		{230, macos.Rect{X: 9, Y: 40, W: 1280, H: 800}, []string{"主窗口", "全屏", "左半屏", "右半屏", "更多"}},
		{10, macos.Rect{X: 9, Y: 40, W: 1280, H: 800}, []string{"主窗口", "全屏", "左半屏", "右半屏", "更多"}}, // 最小
		{miniSmall, macos.Rect{X: 9, Y: 40, W: 300, H: 900}, []string{"主窗口", "全屏", "左半屏", "右半屏", "更多"}},
	} {
		for _, en := range []bool{false, true} {
			d := miniTestApp(t)
			p := *miniPref()
			p.Size = c.size
			saveMiniPref(p)
			d.h.wins[7].win.Frame = c.win
			d.open(7)
			langEN.Store(en)
			tt := miniViewOf(d)
			miniHover(d, tt)
			var got []string
			right := float32(0)
			for _, label := range all {
				name := label
				if en {
					name = map[string]string{"主窗口": "Restore", "全屏": "Full Screen", "左半屏": "Left Half", "右半屏": "Right Half", "上半屏": "Top Half", "下半屏": "Bottom Half", "缩小": "Smaller", "放大": "Larger", "更多": "More"}[label]
				}
				in, ok := tt.Access(name)
				if !ok {
					continue
				}
				got = append(got, label)
				if in.Bounds.X < right || in.Bounds.X+in.Bounds.W > float32(d.mini.box.Width) {
					t.Errorf("%d 宽：「%s」在 %+v，叠住了前一个（到 %.0f）或出了界", d.mini.box.Width, name, in.Bounds, right)
				}
				right = in.Bounds.X + in.Bounds.W
			}
			langEN.Store(false)
			if !slices.Equal(got, c.want) {
				t.Errorf("%d 宽（英文=%v）放了 %v，应放 %v", d.mini.box.Width, en, got, c.want)
			}
			if !en {
				shotLD(t, d.app, tt, "mini-w"+itoa(d.mini.box.Width))
			}
		}
	}
}

// 「更多」和右键是同一份菜单：换位置、换大小、换窗口、弹出。
func TestMiniMenu(t *testing.T) {
	d := miniTestApp(t)
	d.open(7)
	choose := func(path ...string) {
		t.Helper()
		tt := miniViewOf(d)
		tt.RightClickAt(float32(d.mini.box.Width)/2, float32(d.mini.box.Height)/2)
		tt.Frame()
		if err := tt.ChooseMenuItem(path...); err != nil {
			t.Fatalf("%v：%v（菜单 %v）", path, err, tt.Menu())
		}
		tt.Frame()
	}
	tt := miniViewOf(d)
	tt.RightClickAt(100, 100)
	tt.Frame()
	if got := slices.DeleteFunc(tt.Menu(), func(s string) bool { return s == "-" }); !slices.Equal(got, []string{"主窗口", "全屏", "左半屏", "右半屏", "上半屏", "下半屏", "设为私密窗口", "停靠位置", "大小", "换一个窗口", "弹出为独立窗口", "收起小窗"}) {
		t.Errorf("菜单 = %v", got)
	}
	b := d.mini.box
	choose("停靠位置", "左上角")
	if r := d.frame.r; r.X != 16 || r.Y != 41 || r.Width != b.Width || miniPref().Spot != miniTL {
		t.Errorf("左上角 %+v", r)
	}
	for _, spot := range miniSpots {
		if spot != "" {
			choose("停靠位置", miniSpotName(spot))
			if want := miniDock(fuseTestWork, spot, b.Width, b.Height); d.frame.r != want {
				t.Errorf("%s：%+v，应在 %+v", miniSpotName(spot), d.frame.r, want)
			}
		}
	}
	choose("大小", "大")
	if miniPref().Size != miniLarge || d.frame.r.Width != 581 {
		t.Errorf("大号 %+v", d.frame.r)
	}
	choose("换一个窗口", "Editor")
	if d.mini == nil || d.mini.dock.ID != 8 || d.win(7) != fuseTestOrigin {
		t.Error("没换成 Editor")
	}
	choose("弹出为独立窗口")
	if d.mini != nil || d.win(8).W > 700 {
		t.Errorf("弹出后 %+v", d.win(8))
	}
}

// 在画面上按住拖：小窗跟着走，中间写会吸到哪；拖四角改大小，中间写宽高。
func TestMiniViewDrag(t *testing.T) {
	d := miniTestApp(t)
	b := d.open(7).box
	d.at = mygo.Point{X: b.X + 200, Y: b.Y + 130}
	tt := miniViewOf(d)
	tt.Press(200, 130)
	tt.Frame()
	d.at.X -= 400
	tt.Move(201, 130)
	tt.Frame()
	if d.frame.r.X != b.X-400 || d.mini.dragLabel() != "" {
		t.Errorf("跟着手走：%+v，中间写着 %q", d.frame.r, d.mini.dragLabel())
	}
	d.at.X += 390
	tt.Move(202, 130)
	tt.Frame()
	if !tt.HasText("右下角") {
		t.Errorf("快到右下角时应写出来：%v", tt.Texts())
	}
	shotLD(t, d.app, tt, "mini-drag")
	tt.Release(202, 130)
	tt.Frame()
	if d.frame.r != b || tt.HasText("右下角") {
		t.Errorf("松手应吸回右下角：%+v", d.frame.r)
	}

	tt.Move(3, 3)
	tt.Frame()
	if tt.Cursor() != ui.CursorResizeNWSE {
		t.Error("左上角应是斜着的缩放光标", tt.Cursor())
	}
	d.at = mygo.Point{X: b.X + 3, Y: b.Y + 3}
	tt.Press(3, 3)
	tt.Frame()
	d.at.X, d.at.Y = d.at.X-90, d.at.Y-60
	tt.Move(4, 4)
	tt.Frame()
	if r := d.frame.r; r.Width != b.Width+90 || !tt.HasText(itoa(r.Width)+" × "+itoa(r.Height)) {
		t.Errorf("缩放时应写宽高：%+v %v", r, tt.Texts())
	}
	tt.Release(4, 4)
	tt.Frame()
	if r := d.frame.r; r.Width != b.Width+90 || r.X+r.Width != b.X+b.Width || miniPref().Spot != miniBR {
		t.Errorf("松手后 %+v", r)
	}
}

// 双击画面回主窗口；单击什么都不做。
func TestMiniViewDoubleClick(t *testing.T) {
	d := miniTestApp(t)
	b := d.open(7).box
	d.at = mygo.Point{X: b.X + 200, Y: b.Y + 130}
	tt := miniViewOf(d)
	tt.ClickAt(200, 130)
	tt.Frame()
	if d.mini == nil || d.frame.r != b {
		t.Fatal("单击不该有动作")
	}
	tt.ClickAt(200, 130)
	tt.Frame()
	if d.mini != nil || d.win(7) != fuseTestOrigin {
		t.Errorf("双击应回主窗口：%+v", d.win(7))
	}
}

// 蒙着时不画画面，也不写应用名；窗口隐藏时盖一句说明。
func TestMiniViewCovers(t *testing.T) {
	d := miniTestApp(t)
	m := d.open(7)
	m.veil.on = true
	tt := miniViewOf(d)
	miniHover(d, tt)
	if tt.HasText("Cursor") || !tt.HasText("私密窗口") {
		t.Errorf("蒙着时不该写应用名：%v", tt.Texts())
	}
	if c := tt.Image().RGBAAt(m.box.Width/2, 60); c.R > 80 {
		t.Errorf("蒙着时还看得见画面：%v", c)
	}
	shotLD(t, d.app, tt, "mini-veil")
	m.veil.on, m.away = false, "窗口已隐藏"
	tt = miniViewOf(d)
	if !tt.HasText("窗口已隐藏") {
		t.Errorf("应说明：%v", tt.Texts())
	}
	shotLD(t, d.app, tt, "mini-away")
}

// 小窗上也能设 / 取消私密（用户 2026-12-23）：顶栏的按钮和右键菜单同一项；设了不马上盖，鼠标走开 3 秒才盖；取消当场揭开。关了总开关就没有。
func TestMiniViewPrivate(t *testing.T) {
	d := miniTestApp(t)
	m := d.open(7)
	const set, unset = "设为私密窗口", "取消私密窗口"
	step := func(over bool, after time.Duration) {
		d.at = mygo.Point{X: 5, Y: 30}
		if over {
			d.at = mygo.Point{X: m.box.X + 50, Y: m.box.Y + 50}
		}
		d.miniTick()
		*d.now = d.now.Add(after)
		d.miniTick()
	}
	is := func(when string, veiled bool, apps ...string) {
		t.Helper()
		if got := d.store.Settings().PrivateApps; !slices.Equal(got, apps) || m.veil.on != veiled || d.mini != m {
			t.Fatalf("%s：名单 %v 蒙着=%v", when, got, m.veil.on)
		}
	}
	press := func(label string) {
		t.Helper()
		tt := miniViewOf(d)
		miniHover(d, tt)
		if err := miniPress(tt, label); err != nil {
			t.Fatal(err, tt.Texts())
		}
	}
	step(true, time.Second)
	press(set)
	step(true, time.Second)
	is("鼠标还在上面", false, "com.example.cursor")
	step(false, 3100*time.Millisecond)
	is("走开 3 秒", true, "com.example.cursor")
	for _, en := range []bool{false, true} {
		langEN.Store(en)
		box := m.box
		m.box.Width = 200
		tt := miniViewOf(d)
		miniHover(d, tt)
		shotLD(t, d.app, tt, "mini-private-"+map[bool]string{false: "zh", true: "en"}[en])
		m.box = box
	}
	langEN.Store(false)
	press(unset)
	d.miniTick()
	is("取消", false)
	if !strings.Contains(d.hudText, "已取消私密") {
		t.Errorf("应说一声：%q", d.hudText)
	}
	d.hudUndo()
	is("撤销", false, "com.example.cursor")

	tt := miniViewOf(d)
	tt.RightClickAt(100, 100)
	tt.Frame()
	if err := tt.ChooseMenuItem(unset); err != nil {
		t.Fatal(err, tt.Menu())
	}
	tt.Frame()
	is("菜单里取消", false)

	d.setShadeEnabled(false)
	tt = miniViewOf(d)
	miniHover(d, tt)
	if _, ok := tt.Access(set); ok {
		t.Error("关了总开关不该有")
	}
}

// 入口：面板菜单、⌘K、设置里的快捷键、融合左栏右键。
func TestMiniEntrances(t *testing.T) {
	d := miniTestApp(t)
	find := func() (cmdItem, bool) {
		acts := d.sharedActions()
		i := slices.IndexFunc(acts, func(c cmdItem) bool { return c.id == "mini" })
		if i < 0 {
			return cmdItem{}, false
		}
		return acts[i], true
	}
	it, ok := find()
	if !ok || it.label != "把前面的窗口收成小窗" {
		t.Fatalf("⌘K 里没有：%+v", it)
	}
	it.run()
	if d.mini == nil {
		t.Fatal("⌘K 没打开小窗")
	}
	if it, _ = find(); it.label != "小窗回主窗口" {
		t.Errorf("开着时应写成回主窗口：%q", it.label)
	}
	it.run()
	if d.mini != nil {
		t.Error("⌘K 没回主窗口")
	}

	tt := ui.NewTester(d.panelView, 360, 720)
	d.menuOpen = true
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if err := tt.Click("把前面的窗口收成小窗"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if d.mini == nil || d.menuOpen {
		t.Error("面板菜单没打开小窗")
	}
}
