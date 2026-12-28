package main

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// clipIn：从别的应用复制进来一条，走剪贴板监听的同一个入口。
func clipIn(t *testing.T, a *app, ev core.ClipEvent) {
	t.Helper()
	ev.Source = macos.FrontApp{Name: "Safari", BundleID: "com.apple.Safari"}
	if _, err := a.addClip(ev); err != nil {
		t.Fatal(err)
	}
	a.reload()
}

// midOf：写着 s 的那一处的中心。
func midOf(t *testing.T, tt *ui.Tester, s string) (x, y float32) {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Fatalf("找不到 %q：%v", s, tt.Texts())
	}
	return r.X + r.W/2, r.Y + r.H/2
}

// 正要点第二条时从上面插进来一条：0.5 秒内点到的不算，过后照常。四种行都一样，减弱动态时也一样。
func TestPushedRowIgnoresClick(t *testing.T) {
	for name, tc := range map[string]struct {
		set  func(a *app, tt *ui.Tester)
		pics bool
	}{
		"物件行": {},
		"紧凑行": {set: func(a *app, tt *ui.Tester) { a.patchSettings(func(s *store.Settings) { s.CardDensity = "compact" }) }},
		"横栏": {set: func(a *app, tt *ui.Tester) {
			a.patchSettings(func(s *store.Settings) { s.SidebarEdge = "bottom" })
			tt.SetSize(1200, 260)
		}},
		"图片墙":  {set: func(a *app, tt *ui.Tester) { a.clipView = "image" }, pics: true},
		"减弱动态": {set: func(a *app, tt *ui.Tester) { a.patchSettings(func(s *store.Settings) { s.ReduceMotion = true }) }},
	} {
		t.Run(name, func(t *testing.T) {
			a, tt := testApp(t)
			t.Cleanup(func() { reduceMotionPref = false })
			a.page = pageClip
			next := core.ClipEvent{Text: "刚进来的一条"}
			for i, s := range []string{"丁", "丙", "乙", "甲"} {
				n := store.Note{Section: store.SectionClipboard, Text: "内容" + s}
				if tc.pics {
					img, _ := a.store.SaveImage(colorPNG(t, 40+i, 40, color.RGBA{uint8(60 * i), 120, 200, 255}))
					n = store.Note{Section: store.SectionClipboard, Kind: "image", ImageFile: img, ImageW: 40 + i, ImageH: 40, Text: "内容" + s, Title: "内容" + s}
				}
				if _, _, err := a.store.Add(n); err != nil {
					t.Fatal(err)
				}
			}
			if tc.pics {
				next = core.ClipEvent{PNG: colorPNG(t, 60, 40, color.RGBA{10, 200, 90, 255}), W: 60, H: 40}
			}
			if tc.set != nil {
				tc.set(a, tt)
			}
			a.reload()
			tt.Frame()
			tt.Advance(time.Second)
			x, y := midOf(t, tt, "内容乙")
			if tc.pics { // 标题那一行悬停时换成操作按钮：点图片中间
				y -= 40
			}
			tt.Move(x, y)
			tt.Frame()
			clipIn(t, a, next)
			tt.Frame()
			tt.Advance(100 * time.Millisecond)
			tt.ClickAt(x, y)
			tt.ClickAt(x, y)
			tt.Frame()
			if a.chosen.Len() > 0 || len(a.pending) > 0 || a.deliverBusy {
				t.Fatalf("刚推到指针下面的行不该接受点击 选中=%d", a.chosen.Len())
			}
			tt.Advance(time.Second)
			tt.ClickAt(x, y)
			tt.Frame()
			if a.chosen.Len() != 1 {
				t.Fatalf("过后应照常点中 选中=%d", a.chosen.Len())
			}
		})
	}
}

// 瞄着第一条时来了新的一条，占的正是那个位置：也不算。行上的按钮、右键同样。
func TestPushedRowTopAndButtons(t *testing.T) {
	a, tt := testApp(t)
	a.page = pageClip
	for _, s := range []string{"内容乙", "内容甲"} {
		if _, _, err := a.store.Add(store.Note{Section: store.SectionClipboard, Text: s}); err != nil {
			t.Fatal(err)
		}
	}
	a.reload()
	tt.Frame()
	tt.Advance(time.Second)
	x, y := midOf(t, tt, "内容甲")
	tt.Move(x, y)
	tt.Frame()
	tt.Advance(time.Second)
	bx, by := midOf(t, tt, "删除")
	tt.Move(bx, by)
	tt.Frame()
	clipIn(t, a, core.ClipEvent{Text: "刚进来的一条"})
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.ClickAt(bx, by)
	tt.Frame()
	if n := len(a.store.Notes()); n != 3 {
		t.Fatalf("删掉了刚进来的那条，剩 %d 条", n)
	}
	tt.RightClickAt(x, y)
	if m := tt.Menu(); len(m) > 0 {
		t.Fatalf("右键也不该算 %v", m)
	}
	tt.ClickAt(x, y)
	tt.Frame()
	if a.chosen.Len() > 0 {
		t.Fatal("新来的占了第一条的位置，不该接受点击")
	}
	tt.Advance(time.Second)
	tt.ClickAt(bx, by)
	tt.Frame()
	if n := len(a.store.Notes()); n != 2 {
		t.Fatalf("过后应照常能删，剩 %d 条", n)
	}
}

// 自己删掉一条，下面的补上来：接着点不受影响。
func TestOwnDeleteKeepsClicks(t *testing.T) {
	a, tt := testApp(t)
	a.page = pageClip
	for _, s := range []string{"内容丙", "内容乙", "内容甲"} {
		if _, _, err := a.store.Add(store.Note{Section: store.SectionClipboard, Text: s}); err != nil {
			t.Fatal(err)
		}
	}
	a.reload()
	tt.Frame()
	tt.Advance(time.Second)
	x, y := midOf(t, tt, "内容甲")
	tt.Move(x, y)
	tt.Frame()
	tt.Advance(time.Second)
	bx, by := midOf(t, tt, "删除")
	for want := 2; want >= 1; want-- {
		tt.ClickAt(bx, by)
		tt.Frame()
		if n := len(a.store.Notes()); n != want {
			t.Fatalf("应剩 %d 条，实际 %d 条", want, n)
		}
		tt.Advance(300 * time.Millisecond)
	}
}

// 笔记页：发完的卡离开，下面的补上来不算；没挪动的行、指针在面板外面、只是滚动，都照常。
func TestSentCardLeavesShieldsBelow(t *testing.T) {
	sent := func(a *app, n store.Note) {
		a.finishDeliver(macos.FrontApp{Name: "Claude", BundleID: "com.example.chat"}, []string{n.ID}, []string{n.Text}, nil, 0, sendRedaction{}, "默认", core.CheckVerified, nil)
		a.reload()
	}
	start := func(t *testing.T) (*app, *ui.Tester) {
		a, tt := testApp(t, "卡片一", "卡片二", "卡片三", "卡片四")
		tt.Frame()
		tt.Advance(time.Second)
		return a, tt
	}
	t.Run("下面的补上来", func(t *testing.T) {
		a, tt := start(t)
		first := noteByText(a, "卡片一")
		x, y := midOf(t, tt, "卡片二")
		tt.Move(x, y)
		tt.Frame()
		sent(a, first)
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		tt.ClickAt(x, y)
		tt.Frame()
		if a.chosen.Len() > 0 {
			t.Fatal("刚补上来的卡不该接受点击")
		}
		tt.Advance(time.Second)
		tt.ClickAt(x, y)
		tt.Frame()
		if a.chosen.Len() != 1 {
			t.Fatal("过后应照常")
		}
	})
	t.Run("没挪动的行", func(t *testing.T) {
		a, tt := start(t)
		x, y := midOf(t, tt, "卡片一")
		tt.Move(x, y)
		tt.Frame()
		sent(a, noteByText(a, "卡片三"))
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		tt.ClickAt(x, y)
		tt.Frame()
		if !a.chosen.Has(noteByText(a, "卡片一").ID) {
			t.Fatal("没挪动的行应照常点中")
		}
	})
	t.Run("只是滚动", func(t *testing.T) {
		a, tt := start(t)
		for i := range 20 {
			if _, _, err := a.store.Add(store.Note{Section: store.SectionInbox, Text: "更多 " + itoa(i)}); err != nil {
				t.Fatal(err)
			}
		}
		a.reload()
		tt.Frame()
		tt.Advance(time.Second)
		x, y := midOf(t, tt, "更多 15")
		tt.Move(x, y)
		tt.Frame()
		a.rowsPush()
		a.invalidateAll()
		tt.Frame()
		tt.Scroll(x, y, 0, 120)
		tt.Frame()
		tt.ClickAt(x, y)
		tt.Frame()
		if a.chosen.Len() != 1 {
			t.Fatal("自己滚动后应照常点中")
		}
	})
}
