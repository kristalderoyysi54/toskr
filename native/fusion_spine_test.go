package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

func TestFuseSpineLeaveAfterClick(t *testing.T) {
	a, _, _, now := fuseTestApp(t)
	a.fuseEnterTarget()
	click := func() {
		t.Helper()
		tt := ui.NewTester(a.panelView, fuseSpineW, 560)
		tt.Frame()
		tt.Frame()
		if err := tt.Click("打开 Toskr"); err != nil {
			t.Fatal(err)
		}
	}
	// 在下一次监督循环之前已经把鼠标移出了窗口。
	away := func() bool {
		a.fuseTick()
		*now = now.Add(fuseLeaveGrace)
		a.fuseTick()
		return a.fuse.open
	}
	click()
	if !a.fuse.open || away() {
		t.Fatal("点击完整并立即移开，应在宽限时间过后收回")
	}
	click()
	a.chosen.Add("图一")
	a.chosen.Add("图二")
	if !away() {
		t.Fatal("正多选图片时不应收回")
	}
	a.blurHide()
	click()
	if away() || a.chosen.Len() != 2 {
		t.Fatal("再次浏览不应被上次多选锁定，也不应丢失选择")
	}
	a.deliverBusy = true
	click()
	if a.fuse.open {
		t.Fatal("投递期间不应被窄栏点击重新展开")
	}
}

func TestFuseSpineEditing(t *testing.T) {
	a, tt, _, now := fuseTestApp(t)
	a.fuseEnterTarget()
	a.fuseSetOpen(true)
	a.fuse.armed = true
	tt.Frame()
	tt.Frame()
	if a.fuse.editing {
		t.Fatal("仅浏览完整面板不应当作输入")
	}
	a.draftIn.Focus()
	tt.Frame()
	tt.Type("保留草稿")
	tt.Frame()
	a.fuseTick()
	*now = now.Add(time.Second)
	a.fuseTick()
	if !a.fuse.editing || !a.fuse.open || a.draft != "保留草稿" {
		t.Fatal("编辑时光标移出不应中断输入")
	}
	a.blurHide()
	if a.fuse.open || a.draft != "保留草稿" {
		t.Fatal("点去别处应收回并保留草稿")
	}
}

func TestFuseConfirmLifetime(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	a.fuseSetOpen(true)
	a.pending = []store.Note{{ID: "图"}}
	a.blurHide()
	if !a.fuse.open {
		t.Fatal("预检期间应保持展开")
	}
	a.cancelPending()
	a.blurHide()
	if a.fuse.open {
		t.Fatal("取消预检后应能失焦收回")
	}
	a.fuseSetOpen(true)
	a.enterAsk = []store.Note{{ID: "图"}}
	a.blurHide()
	if !a.fuse.open {
		t.Fatal("待确认回车时应保持展开")
	}
	a.cancelEnterAsk()
	a.blurHide()
	if a.fuse.open {
		t.Fatal("取消回车确认后应能失焦收回")
	}
}

func TestFuseSendHoverRearm(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	slot := a.fusePanelBounds()
	over := mygo.Point{X: slot.X + slot.Width/2, Y: slot.Y + 20}
	away := mygo.Point{X: slot.X - 500, Y: slot.Y + 20}
	cursor := over
	fuseCursor = func() mygo.Point { return cursor }
	a.fuseSetOpen(true)
	a.holdOpen = true // 快捷键唤出，投递后这次展开已结束
	a.yieldPanelFocus()
	fuseTicks(a, fuseHoverTicks+1)
	if a.fuse.open || a.holdOpen {
		t.Fatal("收回后鼠标原地停留不应重开或残留快捷键保护")
	}
	cursor = away
	a.fuseTick()
	a.deliverBusy = true
	cursor = over
	fuseTicks(a, fuseHoverTicks+1)
	if a.fuse.open {
		t.Fatal("投递期间不应悬停展开")
	}
	a.deliverBusy = false
	fuseTicks(a, fuseHoverTicks+1)
	if a.fuse.open {
		t.Fatal("投递结束不应在原地重开")
	}
	cursor = away
	a.fuseTick()
	cursor = over
	fuseTicks(a, fuseHoverTicks)
	if !a.fuse.open {
		t.Fatal("离开再悬停应可正常展开")
	}
}

func TestFuseSpineActions(t *testing.T) {
	a, _, _, _ := fuseTestApp(t, "待整理")
	a.fuseEnterTarget()
	a.patchSettings(func(s *store.Settings) { s.ClipboardWatch = true })
	click := func(label string) {
		t.Helper()
		a.fuseSetOpen(false)
		a.fuseCardClose("测试")
		tt := ui.NewTester(a.panelView, fuseSpineW, 560)
		tt.Frame()
		tt.Frame()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		if page := label != "打开 Toskr" && label != "当前窗口的融合工具"; a.fuse.cardOn() != page || a.fuse.open == page {
			t.Fatalf("点 %s：各页的格子出单页卡片，其余展开面板；卡片=%v 展开=%v", label, a.fuse.cardOn(), a.fuse.open)
		}
	}
	click("打开剪贴板")
	if a.page != pageClip {
		t.Fatal("剪贴入口没有定位到剪贴板")
	}
	click("打开 Toskr")
	if a.page != pageClip {
		t.Fatal("完整面板应保留上次页签")
	}
	a.noteSub = subMessages
	click("打开笔记")
	if a.page != pageNotes || a.noteSub != subNotes {
		t.Fatal("笔记入口应从消息子页回到笔记")
	}
	a.taskSub = 2
	click("打开任务")
	if a.page != pageTasks || a.taskSub == 2 {
		t.Fatal("任务入口不应停在订阅页")
	}
	for _, s := range a.store.Sections() {
		if s.ID == store.SectionInbox {
			s.Collapsed = true
			if err := a.store.UpdateSection(s); err != nil {
				t.Fatal(err)
			}
		}
	}
	a.query, a.noteFilter = "无匹配", "another"
	click("打开收件箱")
	if a.page != pageNotes || a.query != "" || len(a.notes) != 1 || a.notes[0].Text != "待整理" {
		t.Fatalf("收件箱入口应跳出搜索和分组筛选，得到 %v", a.notes)
	}
	click("打开笔记")
	if a.noteFilter != "" {
		t.Fatal("从收件箱返回笔记应能看到其他组")
	}
	old := inboxDrawer
	inboxDrawer = true
	t.Cleanup(func() { inboxDrawer = old })
	a.store.AddSection("项目")
	click("打开收件箱")
	if a.drawerMode() || a.noteFilter != store.SectionInbox {
		t.Fatal("收件箱卡片应只筛出收件箱，不借抽屉")
	}
	a.fuseCardClose("测试")
	a.fuseShowMain(pageNotes, true)
	if !a.drawerMode() || !a.inboxDrawerOpen() {
		t.Fatal("放不下卡片时，完整面板里收件箱应打开笔记页的现有抽屉")
	}
	click("当前窗口的融合工具")
	if !a.fuse.tools.visible {
		t.Fatal("融合入口未进入专属页")
	}
	click("打开 Toskr")
	if a.fuse.tools.visible {
		t.Fatal("完整入口应离开专属页")
	}
	a.fuseSetOpen(false)
	tt := ui.NewTester(a.panelView, fuseSpineW, 560)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("新建触发器"); ok {
		t.Fatal("新建已并入融合入口，侧栏不应再有单独一格")
	}
}

func TestFuseSpineReturnToNotes(t *testing.T) {
	a, _, _, _ := fuseTestApp(t, "主面板原笔记")
	a.fuseEnterTarget()
	a.fuse.cur.App, a.fuse.cur.Bundle = "Claude", "com.anthropic.claudefordesktop"
	tt := ui.NewTester(a.panelView, fuseSpineW, 680)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("当前窗口的融合工具"); err != nil {
		t.Fatal(err)
	}
	tt.SetSize(380, 680)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if !tt.HasText("窗口里出现指定内容时提醒你") || tt.HasText("提问补全") || tt.HasText("记住约定") || tt.HasText("跨 AI 续接") || tt.HasText("主面板原笔记") {
		t.Fatalf("展开后应显示区域提醒，隐藏三个低频入口，得到 %v", tt.Texts())
	}
	toolsMenu(t, tt, "打开 Toskr")
	tt.Advance(time.Second)
	tt.Frame()
	if !tt.HasText("主面板原笔记") || a.fuse.tools.visible || !a.fuse.open {
		t.Fatalf("切回完整 Toskr 应直接见到笔记，得到 %v", tt.Texts())
	}
}

func TestFuseSpinePending(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	f.tools.runs = map[string]*fuseRunState{
		"term":   {source: f.cur, target: f.cur, primed: true, rule: store.FusionRule{Kind: fuseTerm}, pending: &fuseSuggestion{hits: 3}},
		"answer": {source: f.cur, target: f.cur, primed: true, rule: store.FusionRule{Kind: fuseAnswer}, pending: &fuseSuggestion{hits: 1}},
	}
	a.patchSettings(func(s *store.Settings) { s.UIZoom = 125 })
	for _, dark := range []bool{false, true} {
		tt := ui.NewTester(a.panelView, fuseSpineW, 560)
		tt.SetDark(dark)
		tt.Frame()
		a.counts[store.SectionInbox] = 121 // 首帧处理设置变化、刷新列表后模拟三位数角标。
		tt.Advance(time.Second)
		tt.Frame()
		if !tt.HasText("监听") || tt.HasText("待看") || !tt.HasText("2") || !tt.HasText("99+") || tt.HasText("新建") {
			t.Fatalf("待看数是监听格的角标，仅计有建议的规则，收件数另计，得到 %v", tt.Texts())
		}
		if r, ok := tt.Find("查看待处理建议"); !ok || !spineAmberBadge(tt, r) {
			t.Fatalf("待看角标应为琥珀色（dark=%v）", dark)
		}
		if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
			save(t, filepath.Join(dir, "fuse-spine-pending-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
		}
		if err := tt.Click("查看待处理建议"); err != nil {
			t.Fatal(err)
		}
		if !f.open || !f.tools.visible || f.tools.creating {
			t.Fatal("待看入口未打开建议")
		}
		a.fuseSetOpen(false)
	}
}

// 角标不能挤偏或遮住原来的图标。用双倍像素比较加入计数前后的实际笔画。
func TestFuseSpineBadgeAlignment(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	for _, zoom := range store.ZoomLevels {
		a.patchSettings(func(s *store.Settings) { s.UIZoom = zoom; s.ClipboardWatch = true })
		firstLabel := 34 + 6*((36*zoom+99)/100) // 刚好显示文字的窗口高度
		for _, h := range []int{220, 342, firstLabel, 560} {
			f.tools.runs = map[string]*fuseRunState{"0": {target: f.cur, pending: &fuseSuggestion{hits: 1}}}
			tt := ui.NewTester(a.panelView, fuseSpineW, h)
			tt.SetScale(2)
			tt.Frame()
			a.tasks, a.counts[store.SectionInbox] = nil, 0
			settled(tt, false)
			base := tt.Image()
			for _, tc := range []struct {
				tasks, inbox int
				want         string
			}{{1, 5, "5"}, {28, 28, "28"}, {120, 120, "99+"}} {
				n, want := tc.inbox, tc.want
				a.tasks = make([]store.Task, tc.tasks)
				for i := range a.tasks {
					a.tasks[i].DueAt = a.now().Add(-time.Hour)
					f.tools.runs[itoa(i)] = &fuseRunState{target: f.cur, pending: &fuseSuggestion{hits: 1}}
				}
				a.counts[store.SectionInbox] = n
				settled(tt, false)
				if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
					name := "spine-" + itoa(zoom) + "-" + itoa(h) + "-" + itoa(n)
					save(t, filepath.Join(dir, name+"-light.png"), tt.Image())
					settled(tt, true)
					save(t, filepath.Join(dir, name+"-dark.png"), tt.Image())
					settled(tt, false)
				}
				got := tt.Image()
				for _, tip := range []string{"打开任务", "打开收件箱", "查看待处理建议"} {
					r, ok := tt.Find(tip)
					if !ok || !tt.HasText(want) {
						t.Fatalf("未画出 %s 或计数 %d，实际 %v", tip, n, tt.Texts())
					}
					changed := 0
					for y := int(r.Y * 2); y < int((r.Y+r.H)*2); y++ {
						bg := base.RGBAAt(0, y)
						for x := fuseSpineW - 20; x < fuseSpineW+20; x++ {
							p := base.RGBAAt(x, y)
							if p != bg && p != got.RGBAAt(x, y) {
								changed++
							}
						}
					}
					if changed > 0 {
						t.Errorf("缩放 %d 高度 %d 收件数 %d，%s 原有笔画改变 %d 像素", zoom, h, n, tip, changed)
					}
				}
			}
		}
	}
}

func TestFuseSpineClosing(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	a.fuse.slide.active, a.fuse.slide.opacity = true, 0.5
	for _, w := range []int{380, 212, fuseSpineW} {
		tt := ui.NewTester(a.panelView, w, 560)
		tt.Frame()
		tt.Frame()
		r, ok := tt.Find("Toskr")
		if center := r.X + r.W/2; !ok || center < float32(w)-fuseSpineW/2-1 || center > float32(w)-fuseSpineW/2+1 {
			t.Fatalf("收起到宽 %d 时按钮中心应距右侧 %d，得到 %+v", w, fuseSpineW/2, r)
		}
	}
}

func TestFuseSpineDelayedClick(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	a.patchSettings(func(s *store.Settings) { s.ClipboardWatch = false })
	tt := ui.NewTester(a.panelView, fuseSpineW, 560)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("打开剪贴板"); ok {
		t.Fatal("原页签已隐藏剪贴板，侧脊不应另开入口")
	}
	var run func()
	fuseAsync = func(fn func()) { run = fn }
	if err := tt.Click("当前窗口的融合工具"); err != nil || run == nil {
		t.Fatalf("未收到侧脊点击 %v", err)
	}
	a.fuse.cur = &fuseSlot{}
	run()
	if a.fuse.open || a.fuse.tools.visible {
		t.Fatal("切换窗口后不应打开上一窗口的融合工具")
	}
}

// 直接量界面元素，验证各缩放档和最短窗口都能点到，悬停区域与第一个按钮一致。
func TestFuseSpineAdaptive(t *testing.T) {
	a, _, _, _ := fuseTestApp(t, "一", "二", "三")
	a.fuseEnterTarget()
	for _, zoom := range store.ZoomLevels {
		a.patchSettings(func(s *store.Settings) { s.UIZoom = zoom; s.ClipboardWatch = true })
		for _, h := range []int{fuseFloorH - 2*fusePad, 342, 560} {
			tt := ui.NewTester(a.panelView, fuseSpineW, h)
			tt.Frame()
			tt.Frame()
			var bottom float32
			for i, label := range []string{"打开 Toskr", "当前窗口的融合工具", "打开封存的现场", "打开剪贴板", "打开笔记", "打开任务", "打开收件箱"} {
				r, ok := tt.Find(label)
				if !ok || r.Y < bottom-0.5 || r.Y+r.H > float32(h) || r.X < 0 || r.X+r.W > fuseSpineW+0.5 || r.H < 20 {
					t.Fatalf("缩放 %d 高度 %d 入口 %s 越界或重叠 %+v，上个入口底部 %v", zoom, h, label, r, bottom)
				}
				bottom = r.Y + r.H
				if fuseSpineHover(int(r.Y+r.H/2), h) != (i == 0) {
					t.Fatalf("%s 的悬停判定错误", label)
				}
			}
			if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" && zoom == 125 && h == 220 {
				for _, dark := range []bool{false, true} {
					tt.SetDark(dark)
					tt.Frame()
					tt.Advance(time.Second)
					tt.Frame()
					save(t, filepath.Join(dir, "fuse-spine-short-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
				}
			}
		}
	}
}

// 已经在发送中时，再次双击多选不能抢在 deliver 的防重入之前弹出第二个预检。
func TestSendBusySkipsBatchPreflight(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	images := addColorImages(t, a, 2)
	var notes []store.Note
	for _, file := range images {
		note, _, err := a.store.Add(store.Note{Section: store.SectionClipboard, Kind: "image", ImageFile: file, Text: "图片 40×30"})
		if err != nil {
			t.Fatal(err)
		}
		notes = append(notes, note)
	}
	a.deliverBusy = true
	a.send(notes)
	if len(a.pending) != 0 || a.fuse.open || a.draftTarget.pid != 0 {
		t.Fatal("在途重复发送留下预检或重新拉起面板")
	}
	a.deliverBusy = false
	a.send(notes)
	if len(a.pending) != 2 {
		t.Fatal("发送结束后必须可以重新发起多图预检")
	}
}

// 收回时鼠标刚好进入完整入口，动画结束不能把这次停留当成新的悬停。
func TestFuseCloseDuringHover(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	slot := a.fusePanelBounds()
	a.fuseSetOpen(true)
	a.fuseSetOpen(false)
	a.fuse.slide.active = true
	p := mygo.Point{X: slot.X + slot.Width/2, Y: slot.Y + 20}
	fuseCursor = func() mygo.Point { return p }
	a.fuseTick()
	a.fuse.slide.active = false
	fuseTicks(a, fuseHoverTicks+1)
	if a.fuse.open {
		t.Fatal("收回动画期间进入入口导致原地重开")
	}
	p.X -= 400
	a.fuseTick()
	p.X += 400
	fuseTicks(a, fuseHoverTicks)
	if !a.fuse.open {
		t.Fatal("移出后重新悬停应能展开")
	}
}

func TestFuseReceiveNoStalePopup(t *testing.T) {
	a, _, _, now := fuseTestApp(t)
	a.fuseEnterTarget()
	a.fuseSetOpen(true)
	a.quickOpen, a.secMenuOpen = true, "group"
	a.blurHide()
	a.fuseShowMain(pageTasks, false)
	a.fuse.armed = true
	a.fuseTick()
	*now = now.Add(time.Second)
	a.fuseTick()
	if a.fuse.open {
		t.Fatal("上一次的菜单不应阻止这一次移出收回")
	}
}

// 气泡最右侧是关闭和撤销，不能与「完整」的悬停热区重叠。附加操作行在弹出后才加高窗口。
func TestFuseSpineHUD(t *testing.T) {
	for _, work := range []mygo.Rectangle{fuseTestWork, {X: -1440, Y: -820, Width: 1440, Height: 820}} {
		frame, _ := fuseFrameRect(work)
		spine := fusePanelRect(frame, panelW, false)
		normal := mygo.Rectangle{X: work.X + work.Width - hudW - 8, Y: work.Y + 8, Width: hudW, Height: hudH}
		for _, panel := range []mygo.Rectangle{spine, fusePanelRect(frame, panelW, true), {X: spine.X, Y: normal.Y + hudH + 1, Width: spine.Width, Height: spine.Height}} {
			b, above := hudBounds(work, panel)
			b.Height += 28
			if above || !fuseInside(b, work) || rectsOverlap(b, panel) || b.Y != normal.Y || b.X+b.Width != panel.X-8 {
				t.Fatalf("气泡应在面板左侧并留出操作空间，气泡 %v 面板 %v", b, panel)
			}
		}
		for _, panel := range []mygo.Rectangle{{}, {X: work.X + work.Width, Y: spine.Y, Width: spine.Width, Height: spine.Height}, {X: spine.X, Y: normal.Y + hudH + 28, Width: spine.Width, Height: spine.Height}} {
			if b, above := hudBounds(work, panel); b != normal || above {
				t.Fatalf("面板隐藏、在另一屏或不相交时应留在右上角，得到 %v", b)
			}
		}
	}
	work := mygo.Rectangle{Width: 800, Height: 600}
	panel := mygo.Rectangle{X: 100, Y: 20, Width: 680, Height: 560}
	if b, above := hudBounds(work, panel); !above || !fuseInside(b, work) {
		t.Fatalf("面板过宽时气泡应留在当前屏并高于面板，得到 %v", b)
	}
}

// 鼠标在主屏，融合在左屏。移动后即使气泡与侧栏互不相交，也应跟着图标走。
func TestFuseHUDAnchor(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	fuseCursor = func() mygo.Point { return mygo.Point{X: 100, Y: 80} }
	left := mygo.Rectangle{X: -1600, Y: -200, Width: 1600, Height: 980}
	fuseWorkArea = func(p mygo.Point) mygo.Rectangle {
		if p.X < 0 {
			return left
		}
		return fuseTestWork
	}
	for _, z := range store.ZoomLevels {
		a.patchSettings(func(s *store.Settings) { s.UIZoom = z })
		for _, height := range []int{220, 342, 560} {
			panel := mygo.Rectangle{X: -510, Y: -105, Width: fuseSpineW, Height: height}
			tt := ui.NewTester(a.panelView, fuseSpineW, height)
			tt.Frame()
			tt.Frame()
			cell, ok := tt.Find("打开 Toskr")
			if !ok {
				t.Fatal("缺少图标")
			}
			center := cell.Y + cell.H/2
			if label, shown := tt.Find("Toskr"); shown {
				center = label.Y - 12*float32(z)/100
			}
			check := func(w mygo.Rectangle) {
				t.Helper()
				b, side, above := a.hudLayout(panel)
				b.Height += 28
				dy := float32(b.Y+24-panel.Y) - center
				if !side || above || !fuseInside(b, w) || b.X+b.Width != panel.X || dy < -1.5 || dy > 1.5 {
					t.Fatalf("缩放 %d 高 %d，气泡 %v 应对齐右栏 %v，图标中心 %.1f", z, height, b, panel, center)
				}
			}
			check(left)
			panel.X += 924
			panel.Y += 366
			check(fuseTestWork)
		}
	}
	b, side, above := a.hudLayout(mygo.Rectangle{})
	want, _ := hudBounds(fuseTestWork, mygo.Rectangle{})
	if side || above || b != want {
		t.Fatalf("侧栏不可见应恢复鼠标屏默认位置 %v，实际 %v", want, b)
	}
}

func TestFuseHUDMotion(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	a.showHUDUndo("added", "整理产品需求", func() {})
	a.hudDock, a.hudSide = a.fusePanelBounds(), true
	a.hud = &mygo.Window{} // 用测试时钟推进 HUD 的进出场，不创建原生窗口。
	reduced := reduceMotionPref
	t.Cleanup(func() { reduceMotionPref = reduced; a.hud = nil })
	for _, reduce := range []bool{false, true} {
		reduceMotionPref = reduce
		a.hudAt, a.hudLeaveAt, a.hudLeaving = time.Time{}, time.Time{}, false
		tt := ui.NewTester(a.hudView, hudW, hudH)
		tick := func(ms int) {
			tt.Advance(time.Duration(ms) * time.Millisecond)
			tt.Frame()
		}
		// 展开和收回的途中，右端尖角仍贴着图标；减弱动态效果时只淡入淡出。
		check := func() {
			t.Helper()
			if left, right := pxAt(tt, hudW, 24, hudTipY), pxAt(tt, hudW, hudW-6, hudTipY); right.A < 12 || (left.A >= 12) != reduce {
				t.Fatalf("减弱动态 %v，离场 %v，左端和尖角透明度 %d / %d", reduce, a.hudLeaving, left.A, right.A)
			}
		}
		tt.Frame()
		tick(42)
		check()
		tick(250)
		if pxAt(tt, hudW, 24, hudTipY).A < 220 || pxAt(tt, hudW, hudW-36, 80).A > 40 {
			t.Fatal("入场后气泡未完整展开或下方又出现了吉祥物")
		}
		a.hudLeaving = true
		tt.Frame()
		tick(38)
		check()
	}
}

// 融合状态固定在完整入口下面，规则命中后不挪动按钮。
func TestFuseSpineStatus(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	f := a.fuse
	a.patchSettings(func(s *store.Settings) { s.ClipboardWatch = true })
	tt := ui.NewTester(a.panelView, fuseSpineW, 780)
	tt.SetScale(2)
	settled(tt, false)
	idle, _ := tt.Find("当前窗口的融合工具")
	flowShot(t, tt, "spine-idle")
	r := &fuseRunState{source: f.cur, target: f.cur, primed: true, rule: store.FusionRule{Kind: fuseArea}}
	f.tools.runs = map[string]*fuseRunState{"area": r}
	settled(tt, false)
	live, ok := tt.Find("查看规则")
	flowShot(t, tt, "spine-live")
	r.pending = &fuseSuggestion{hits: 1}
	settled(tt, false)
	flowShot(t, tt, "spine-watch")
	full, _ := tt.Find("打开 Toskr")
	view, found := tt.Find("查看待处理建议")
	clips, _ := tt.Find("打开剪贴板")
	if !ok || !found || live != idle || view != idle || live.Y < full.Y+full.H || live.Y > full.Y+full.H+12 || view.Y+view.H > clips.Y {
		t.Errorf("融合状态未紧跟完整入口或发生位移 %v %v %v %v", full, live, view, clips)
	}
	pan, ok := tt.Find("移动融合窗口")
	inbox, _ := tt.Find("打开收件箱")
	if !ok || pan.Y < inbox.Y+inbox.H || pan.Y+pan.H < 770 {
		t.Fatal("下方留白未保留拖动区域", pan)
	}
	defer langEN.Store(langEN.Load())
	langEN.Store(true)
	flowShot(t, tt, "spine-english")
	langEN.Store(false)
	settled(tt, false)
	if err := tt.Click("查看待处理建议"); err != nil || !f.open || !f.tools.visible || f.tools.creating {
		t.Fatal("监听未进入当前窗口的规则列表", err)
	}
}

func TestFuseSpineFolder(t *testing.T) {
	a, _, _, _ := fuseTestApp(t, "待整理")
	a.fuseEnterTarget()
	f := a.fuse
	id := a.store.AddSection("Codex")
	if !a.fuseSetFolder(f.cur.Bundle, id) {
		t.Fatal("绑定失败")
	}
	const folder = "打开笔记文件夹 · Codex"
	for _, zoom := range store.ZoomLevels {
		a.patchSettings(func(s *store.Settings) { s.UIZoom = zoom; s.ClipboardWatch = true })
		for _, h := range []int{220, 342, 440, 560} {
			tt := ui.NewTester(a.panelView, fuseSpineW, h)
			settled(tt, false)
			var bottom float32
			for i, label := range []string{"打开 Toskr", "当前窗口的融合工具", "打开封存的现场", "打开剪贴板", "打开笔记", "打开任务", "打开收件箱", folder} {
				r, ok := tt.Find(label)
				if !ok || r.Y < bottom-.5 || r.Y+r.H > float32(h) || r.H < 19.99 || fuseSpineHover(int(r.Y+r.H/2), h) != (i == 0) {
					t.Errorf("%d%% 高 %d，%s 位置不对 %v 上一项底部 %v", zoom, h, label, r, bottom)
					break
				}
				if label == folder && r.Y-bottom < 7.99 {
					t.Error("文件夹和收件之间缺少独立分隔", r.Y-bottom)
				}
				bottom = r.Y + r.H
			}
			if h >= 440 {
				if name, ok := tt.Find("Codex"); !ok || name.X < 0 || name.X+name.W > fuseSpineW {
					t.Error("能完整放下的名称不应提前截短", tt.Texts())
				}
				pan, ok := tt.Find("移动融合窗口")
				if !ok && bottom < float32(h-fuseSpinePad)-.01 || ok && pan.Y < bottom-.01 {
					t.Fatal("空白拖动区与绑定文件夹重叠", pan, bottom)
				}
			}
			if h == 560 && zoom == 100 || h == 220 && zoom == 125 {
				cell, _ := tt.Find(folder)
				y := int(cell.Y+.5) - 4
				img := tt.Image()
				if img.At(fuseSpineW/2, y) == img.At(1, y) {
					t.Error("收件和绑定文件夹之间没有横线")
				}
				flowShot(t, tt, "folder-rail-"+itoa(h))
			}
		}
	}
	a.patchSettings(func(s *store.Settings) { s.UIZoom = 100 })
	tt := ui.NewTester(a.panelView, fuseSpineW, 560)
	settled(tt, false)
	if err := tt.Click(folder); err != nil || f.card.icon != "folder" || a.noteFilter != id {
		t.Fatal("文件夹未打开绑定分组", err, a.noteFilter)
	}
	settled(tt, false)
	if err := tt.Click("打开笔记"); err != nil || a.noteFilter != "" || a.page != pageNotes {
		t.Fatal("笔记入口需要能返回全部笔记", err, a.noteFilter)
	}
	a.fuseCardClose("测试")
	a.fuseSetFolder(f.cur.Bundle, "")
	settled(tt, false)
	inbox, _ := tt.Find("打开收件箱")
	pan, ok := tt.Find("移动融合窗口")
	if tt.HasText(folder) || !ok || pan.Y != inbox.Y+inbox.H {
		t.Fatal("解绑后不应保留文件夹或分隔线", pan, inbox)
	}
}

func TestFuseSpineFolderTip(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	const name = "Codex 项目记录与常用操作"
	const tip = "打开笔记文件夹 · " + name
	if !a.fuseSetFolder(a.fuse.cur.Bundle, a.store.AddSection(name)) {
		t.Fatal("绑定失败")
	}
	a.fuse.age = fuseFreshTicks + 1
	tt := ui.NewTester(a.panelView, fuseSpineW, 460)
	frame := ui.NewTester(a.fuseFrameView, 490, 460+2*fusePad)
	for _, dark := range []bool{false, true} {
		settled(tt, dark)
		cell, ok := tt.Find(tip)
		if !ok {
			t.Fatal(tt.Texts())
		}
		tt.Move(22, cell.Y+cell.H/2)
		settled(tt, dark)
		settled(frame, dark)
		if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
			mode := map[bool]string{false: "light", true: "dark"}[dark]
			save(t, filepath.Join(dir, "folder-tip-"+mode+".png"), tt.Image())
			save(t, filepath.Join(dir, "folder-frame-"+mode+".png"), frame.Image())
		}
		r, ok := frame.Find(tip)
		dy := r.Y + r.H/2 - (fusePad + cell.Y + cell.H/2)
		if !ok || r.X < fuseRailW || r.X+r.W > 490-fusePad-fuseSpineW || r.W <= fuseSpineW || dy < -1 || dy > 1 {
			t.Errorf("悬停提示要在文件夹左侧完整显示 %v", r)
		}
		tt.Move(2, 2)
		settled(tt, dark)
		frame.Frame()
		if frame.HasText(tip) {
			t.Fatal("移开鼠标后提示残留")
		}
	}
}

// spineAmberBadge：按钮右上角有琥珀色像素（待看角标），用来区分收件、任务的灰色计数。
func spineAmberBadge(tt *ui.Tester, r ui.Rect) bool {
	img := tt.Image()
	scale := float32(img.Bounds().Dx()) / fuseSpineW
	for y := int((r.Y - 6) * scale); y < int((r.Y+16)*scale); y++ {
		for x := int((r.X + r.W/2) * scale); x < img.Bounds().Dx(); x++ {
			p := img.RGBAAt(x, y)
			if int(p.R)-int(p.B) > 90 && p.G > p.B && p.R > p.G {
				return true
			}
		}
	}
	return false
}
