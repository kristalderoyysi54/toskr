package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

func TestFuseAreaIndependentReads(t *testing.T) {
	a, tt, now := fuseToolsFixture(t)
	f := a.fuse
	f.cur.Bundle, f.cur.App = "example.browser", "Browser"
	front := macos.FrontApp{PID: f.cur.PID, BundleID: f.cur.Bundle}
	left := store.FusionRect{X: .1, Y: .2, W: .35, H: .4}
	right := store.FusionRect{X: .55, Y: .2, W: .35, H: .4}
	mask := store.FusionRect{X: .6, Y: .5, W: .2, H: .1}
	if _, err := a.fuseMakeRun(store.FusionRule{Bundle: f.cur.Bundle, Kind: fuseArea, Pattern: "FAIL"}, nil, nil); err == nil {
		t.Fatal("空范围不能退回到整窗")
	}
	if _, err := a.fuseMakeRun(store.FusionRule{Bundle: f.cur.Bundle, Kind: fuseAnswer, Area: left}, nil, nil); err == nil {
		t.Fatal("不能为普通应用启用填入")
	}
	l := fuseActivate(t, a, store.FusionRule{Kind: fuseArea, Pattern: "FAIL", Area: left}, nil)
	r := fuseActivate(t, a, store.FusionRule{Kind: fuseArea, Pattern: "^ERR", Regex: true, Area: right, Exclude: []store.FusionRect{mask}}, nil)
	other := fuseActivate(t, a, store.FusionRule{Kind: fuseArea, Pattern: "DONE", Area: right, Exclude: []store.FusionRect{mask}}, nil)
	oldRead, oldOCR := fuseReadAI, fuseReadOCR
	t.Cleanup(func() { fuseReadAI, fuseReadOCR = oldRead, oldOCR })
	ax, ocr := 0, 0
	aText, oText := "FAIL old", "ERR old"
	var fail error
	fuseReadAI = func(pid int32, id uint32, b macos.Rect, _ bool, areas []macos.FusionArea) (string, bool) {
		ax++
		if pid != front.PID || id != f.cur.ID || b != f.seen {
			t.Fatal("错误窗口")
		}
		for i := range areas {
			if areas[i].Limit == macos.Rect(left) {
				areas[i].Lines = []string{aText}
				areas[i].Content = macos.Rect(left)
			}
		}
		return "FAIL/ERR/DONE 私人选文", true
	}
	fuseReadOCR = func(pid int32, id uint32, b, limit macos.Rect, exclude []macos.Rect, _ *macos.FusionOCRState, _ macos.FusionOCRConfig) ([]macos.OCRLine, error) {
		ocr++
		if pid != front.PID || id != f.cur.ID || b != f.seen || limit != macos.Rect(right) || !slices.Equal(exclude, []macos.Rect{macos.Rect(mask)}) {
			t.Fatal("OCR 越界", limit, exclude)
		}
		return []macos.OCRLine{{Text: oText, X: .62, Y: .35, W: .1, H: .04}}, fail
	}
	tick := func() { *now = now.Add(2 * time.Second); a.fuseToolsTick(front) }
	a.fuseToolsTick(macos.FrontApp{PID: 93, BundleID: f.cur.Bundle})
	if ax+ocr != 0 {
		t.Fatal("同名后台窗口不得读取")
	}
	tick()
	if ax != 1 || ocr != 1 || r.pending == nil || !r.pending.noted || l.pending == nil || !l.pending.noted || other.pending != nil {
		t.Fatal("首屏已有的命中各提醒一次，同范围只识别一次", ax, ocr)
	}
	r.pending, l.pending = nil, nil
	aText, oText = "ERROR opposite", "FAIL opposite"
	tick()
	if r.pending != nil || l.pending != nil || other.pending != nil {
		t.Fatal("不同区域串读")
	}
	aText, oText = "FAIL 1", "ERROR 2"
	tick()
	tick()
	if l.pending == nil || r.pending == nil || l.pending.hits != 1 || r.pending.hits != 1 || r.pending.word.X != .62 || other.pending != nil || !r.ocr || l.ocr {
		t.Fatal("未独立匹配或重复提示")
	}
	if live, n := a.fuseToolsBadge(); !live || n != 2 {
		t.Fatal(live, n)
	}
	tt.Frame()
	if tt.HasText("确认填入 Browser") || !tt.HasText("最新命中") || !tt.HasText("规则 #1") || !tt.HasText("规则 #2") {
		t.Fatal(tt.Texts())
	}
	r.pending = nil
	fail = macos.ErrFusionScreenPermission
	tick()
	if r.primed || r.issue == "" || l.issue != "" {
		t.Fatal("无权限时仅中断对应规则")
	}
	fail = nil
	oText = "ERROR 恢复时已存在"
	tick()
	if !r.primed || r.pending != nil {
		t.Fatal("恢复时重放旧内容")
	}
	f.tools.stopRun(r.rule.ID)
	oText = "DONE 3"
	tick()
	if other.pending == nil || r.pending != nil {
		t.Fatal("暂停影响其他区域")
	}
	before := ocr
	fuseReadAI = func(int32, uint32, macos.Rect, bool, []macos.FusionArea) (string, bool) {
		f.tools.stopRun(other.rule.ID)
		return "", false
	}
	tick()
	if ocr != before || f.tools.reading {
		t.Fatal("暂停后仍启动 OCR 或读取未结束")
	}
}

func TestFuseAreaPersistence(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	f := a.fuse
	q := sampleAnswerRule(a)
	q.Area = store.FusionRect{X: .1, Y: .15, W: .6, H: .7}
	q.Exclude = []store.FusionRect{{X: .15, Y: .6, W: .32, H: .15}}
	r := fuseActivate(t, a, q, nil)
	original := r.rule
	a.fuseRuleEdit(r.rule)
	f.tools.edit.Exclude[0].X = .35
	toolsClick(t, tt, "清除范围")
	toolsClick(t, tt, "返回融合工具")
	if r.rule.Area != q.Area || !slices.Equal(q.Exclude, r.rule.Exclude) {
		t.Fatal("取消编辑改变了运行中的规则")
	}
	if err := a.store.Flush(); err != nil {
		t.Fatal(err)
	}
	st, err := store.OpenDir(a.store.Dir(), bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	rules := st.Settings().FusionRules
	if len(rules) != 1 || rules[0].Area != original.Area || !slices.Equal(rules[0].Exclude, q.Exclude) {
		t.Fatal("重开范围变化", rules)
	}
	f.tools.removeWindow(f.cur)
	a.store = st
	f.see(macos.Rect{X: -1000, Y: 30, W: 800, H: 500})
	tt.Frame()
	if !tt.HasText("启用") || len(f.tools.runs) > 0 {
		t.Fatal("重开不得自动授权")
	}
	toolsClick(t, tt, "启用")
	marks := a.fuseMarkers(tokens{}, f)
	if len(marks) != 1 || marks[0].box != (shot.Rect{X: 80, Y: 75, W: 480, H: 350}) || len(marks[0].exclude) != 1 || marks[0].exclude[0].X != 120 {
		t.Fatal(marks)
	}
	for _, bad := range []store.FusionRect{{}, {X: .7, W: .5, H: .1}, {X: -.2, W: 1, H: 1}} {
		if validFuseArea(store.FusionRule{Kind: fuseArea, Area: bad}) {
			t.Fatal("越界区域", bad)
		}
	}
	q.Exclude = []store.FusionRect{{X: .65, Y: .4, W: .2, H: .2}}
	if validFuseArea(q) {
		t.Fatal("排除区越界")
	}
}

func TestFuseAreaInteraction(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a, tt, _ := fuseToolsFixture(t)
		tt.SetDark(dark)
		f := a.fuse
		f.cur.App, f.cur.Bundle, f.cur.Title = "Alma", fuseAlma, "Herdr · 本地开发"
		f.frame = mygo.Rectangle{X: -990, Y: 30, Width: 834, Height: 486}
		f.stage = fuseRectOf(fuseOnScreen(f.frame, fuseStage(f.frame.Width, f.frame.Height)))
		f.see(f.stage)
		b := f.markFrame()
		inner := shot.Rect{X: 28, Y: 92, W: 320, H: 264}
		outer := shot.Rect{X: 14, Y: 66, W: 690, H: 350}
		fuseSnapAreas = func(pid int32, id uint32, r macos.Rect) []*macos.FusionPanel {
			if pid != f.cur.PID || id != f.cur.ID || r != f.stage {
				t.Fatal("吸附取错窗口")
			}
			win := shot.Rect{W: r.W, H: r.H}
			return []*macos.FusionPanel{{Box: macos.Rect(relativeBox(outer, win))}, {Box: macos.Rect(relativeBox(inner, win))}}
		}
		base := f.inputRegions()
		frame := ui.NewTester(func(c *ui.Context) {
			k := tok(c)
			ui.Box(c).Absolute().Fill().Background(k.card)
			x, y := float32(b.X), float32(b.Y)
			text(c, "Alma   /   Herdr", 14, 20, 600, k.fg).Absolute().Left(x + 28).Top(y + 26)
			for j, caption := range []string{"01    build", "02    tests"} {
				l := x + 28 + float32(j*350)
				ui.Box(c).Absolute().Left(l).Top(y+92).Size(320, 264).Background(k.track).Radius(8)
				text(c, caption, 13, 19, 600, k.fg).Absolute().Left(l + 16).Top(y + 110)
				line := "$ go build .\n\nBuild completed in 1.8s"
				if j == 1 {
					line = "$ go test ./...\n\nFAIL   TestLayout\n       got 72, want 80"
				}
				text(c, line, 13, 21, 400, k.fg).Font(fontMono).Absolute().Left(l + 16).Top(y + 149)
				text(c, "❯  ", 14, 20, 500, k.muted).Absolute().Left(l + 16).Top(y + 312)
			}
			ui.Box(c).Absolute().Fill().Children(func() { a.fuseFrameView(c) })
		}, f.frame.Width, f.frame.Height)
		frame.SetDark(dark)
		saveView := func(view *ui.Tester, name string) {
			view.Frame()
			view.Advance(time.Second)
			view.Frame()
			if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
				save(t, filepath.Join(dir, name+"-"+map[bool]string{true: "dark", false: "light"}[dark]+".png"), view.Image())
			}
		}
		drag := func(x, y, u, v float32) {
			frame.Press(x+float32(b.X), y+float32(b.Y))
			frame.Move(u+float32(b.X), v+float32(b.Y))
			frame.Release(u+float32(b.X), v+float32(b.Y))
			frame.Frame()
		}
		saveView(tt, "start")
		if tt.HasText("终端触发器") {
			t.Fatal("Alma 应统一从区域提醒框选")
		}
		toolsClick(t, tt, "框选区域")
		frame.Frame()
		frame.Move(float32(b.X+140), float32(b.Y+150))
		saveView(frame, "snap")
		p := f.tools.picking
		if p == nil || p.hover != inner || p.box.W != 0 {
			t.Fatal("未预览最小面板", p)
		}
		drag(140, 150, 140, 150)
		if p.box != inner {
			t.Fatal("未单击吸附", p.box)
		}
		toolsClick(t, frame, "添加排除")
		drag(35, 295, 370, 345)
		drag(120, 180, 230, 230)
		if len(p.cuts) != 2 || p.cutBox(p.cuts[0]).W != 313 {
			t.Fatal("未裁到主框", p.cuts)
		}
		toolsClick(t, frame, "撤销排除")
		frame.Move(float32(b.X+50), float32(b.Y+260))
		saveView(frame, "exclude")
		toolsClick(t, frame, "完成")
		if !slices.Equal(base, f.inputRegions()) || len(f.tools.edit.Exclude) != 1 || len(f.tools.runs) > 0 {
			t.Fatal("编辑草稿不应开始读取")
		}
		f.tools.edit.Pattern = "Build failed"
		saveView(tt, "editor")
		toolsClick(t, tt, "开始监听")
		first := f.tools.runs[a.store.Settings().FusionRules[0].ID]
		if first.anchor == nil || !first.rule.Follow {
			t.Fatal("吸附后丢失原面板")
		}
		first.primed = true
		toolsClick(t, tt, "新建规则")
		frame.Frame()
		drag(378, 92, 698, 356)
		if f.tools.picking.box.W != 320 {
			t.Fatal("拖动时不能强制吸附")
		}
		toolsClick(t, frame, "完成")
		f.tools.edit.Pattern = "FAIL"
		toolsClick(t, tt, "开始监听")
		second := f.tools.runs[a.store.Settings().FusionRules[1].ID]
		if second.anchor != nil || second.rule.Follow {
			t.Fatal("手动框选不应跟随")
		}
		second.primed, second.ocr = true, true
		a.fuseConsider(second, "FAIL   TestLayout")
		second.pending.word = macos.Rect{X: 392 / f.stage.W, Y: 192 / f.stage.H, W: 145 / f.stage.W, H: 19 / f.stage.H}
		saveView(frame, "multi")
		saveView(tt, "alerts")
		if !frame.HasText("1  ·  正在监听") || !frame.HasText("2  ·  已匹配") || !slices.Equal(base, f.inputRegions()) {
			t.Fatal(frame.Texts())
		}
		toolsClick(t, tt, "标为已读")
		toolsClick(t, tt, "暂停")
		saveView(frame, "paused")
		saveView(tt, "saved")
		if !frame.HasText("1  ·  暂停监听") || !frame.HasText("2  ·  正在监听") {
			t.Fatal(frame.Texts())
		}
	}
}
