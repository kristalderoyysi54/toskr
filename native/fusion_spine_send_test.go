package main

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// spineTester：融合里收起的侧脊（面板窗口）。
func spineTester(a *app) (*ui.Tester, func()) {
	tt := ui.NewTester(a.panelView, fuseSpineW, a.fuse.frame.Height)
	if os.Getenv("TOSKR_SHOT_DIR") != "" {
		tt.SetScale(2) // 侧脊只有 46 点宽，截图按 2 倍出才看得清
	}
	frame := func() {
		tt.Advance(time.Second)
		tt.Frame()
	}
	frame()
	return tt, frame
}

// hoverLabel：光标移到 label 那一格的中间。
func hoverLabel(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("没找到 %q：%v", label, tt.Texts())
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
}

// 侧脊笔记格悬停出纸飞机（用户 2026-12-16 做法 1）：点它把整条发给当前发送目标，不在融合里打开、不切换；
// 发出去后格子上留回执（标签带结果）。
func TestFuseSpineTabSend(t *testing.T) {
	a, _, _, _ := fuseTestApp(t, "周会纪要：下周一前交方案")
	sys := &recSys{}
	a.sys = sys
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	n := a.store.Notes()[0]
	a.patchSettings(func(s *store.Settings) { s.FusePinnedNotes = []string{n.ID} })
	tt, frame := spineTester(a)
	tip := preview(n.Text, 24) + " · 已钉住"
	if _, ok := tt.Find("发送到 Cursor"); ok {
		t.Fatal("没悬停时不出发送钮", tt.Texts())
	}
	hoverLabel(t, tt, tip)
	frame()
	tourShot(t, tt, "fuse-spine-send-hover")
	if err := tt.Click("发送到 Cursor"); err != nil {
		t.Fatal(err, tt.Texts())
	}
	frame()
	waitFor(t, func() bool { frame(); return len(sys.sent()) == 1 })
	if got := sys.sent(); got[0] != n.Text {
		t.Fatalf("发出的内容不对：%v", got)
	}
	if len(a.panes) != 0 || len(a.fuse.slots) != 1 {
		t.Fatalf("点发送钮不应在融合里打开笔记：窗口 %d 格 %d", len(a.panes), len(a.fuse.slots))
	}
	waitFor(t, func() bool { frame(); b := a.bandFor(n.ID); return b != nil && b.phase != "sending" })
	_, label, _, _, _ := fuseTabBand(a.bandFor(n.ID), false)
	if _, ok := tt.Find(tip + " · " + label); !ok {
		t.Fatalf("发完格子上应带回执「%s」：%v", label, tt.Texts())
	}
	tt.Move(-50, -50)
	frame()
	tourShot(t, tt, "fuse-spine-send-receipt")
}

// 连点发送钮只发一次；发送中按钮照样留着、点了不动，第二下不会落到格子上（在舞台上的笔记点格子 = 收回侧脊）。
func TestFuseSpineTabSendTwice(t *testing.T) {
	a, _, h, _ := fuseTestApp(t, "周会纪要：下周一前交方案")
	sys := &recSys{}
	a.sys = sys
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	n := a.store.Notes()[0]
	p := &detailPane{st: &detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, text: n.Text}}
	a.panes = []*detailPane{p}
	if !a.fuseDockOwn(ownTestWin(a, h, 60), 60, "周会纪要", p, ownTestOrigin, nil) {
		t.Fatal("应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	tt, frame := spineTester(a)
	hoverLabel(t, tt, "周会纪要 · 在外框里")
	r, ok := tt.Find("发送到 Cursor")
	if !ok {
		t.Fatal("悬停应出发送钮", tt.Texts())
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	// 发送中：按钮还在，点了不发、不收回
	a.beginBand([]string{n.ID})
	tt.Frame()
	tt.ClickAt(x, y)
	tt.Frame()
	if len(sys.sent()) != 0 || len(f.stash) != 0 {
		t.Fatalf("发送中点发送钮不该再发、也不该收回：写入 %d 暂存 %d", len(sys.sent()), len(f.stash))
	}
	a.band = nil
	tt.Frame()
	// 连点两下：发完一次后紧跟着的第二下不发
	tt.ClickAt(x, y)
	tt.Frame()
	waitFor(t, func() bool { tt.Frame(); b := a.bandFor(n.ID); return len(sys.sent()) == 1 && b != nil && b.phase != "sending" })
	tt.ClickAt(x, y)
	tt.Frame()
	frame()
	if len(sys.sent()) != 1 || len(f.stash) != 0 || len(f.slots) != 2 {
		t.Fatalf("连点只发一次、不收回：写入 %d 暂存 %d 格 %d", len(sys.sent()), len(f.stash), len(f.slots))
	}
}

// 右键第一项「发送到 <目标>」；「发到 ▸」只列应用的格子——停进来的笔记窗是 Toskr 自己，发不进去（以前列出来、选了静默不发）。
func TestFuseSpineTabMenuSend(t *testing.T) {
	a, _, h, _ := fuseTestApp(t, "周会纪要：下周一前交方案")
	sys := &recSys{}
	a.sys = sys
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	n := a.store.Notes()[0]
	p := &detailPane{st: &detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, text: n.Text}}
	a.panes = []*detailPane{p}
	if !a.fuseDockOwn(ownTestWin(a, h, 60), 60, "周会纪要", p, ownTestOrigin, nil) {
		t.Fatal("应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	tt, frame := spineTester(a)
	tip := "周会纪要 · 在外框里"
	if err := tt.RightClick(tip); err != nil {
		t.Fatal(err, tt.Texts())
	}
	if menu := tt.Menu(); !slices.Contains(menu, "发送到 Cursor") || slices.Contains(menu, "发到") {
		t.Fatalf("只有一个应用时：有「发送到 Cursor」、没有「发到」：%v", menu)
	}
	if err := tt.ChooseMenuItem("发送到 Cursor"); err != nil {
		t.Fatal(err)
	}
	frame()
	waitFor(t, func() bool { frame(); return len(sys.sent()) == 1 })
	f := a.fuse
	if f.cur.own == nil || !slices.Contains(f.slots, f.cur) {
		t.Fatal("右键发送不该把笔记收回侧脊或切走")
	}
	// 再加一个应用：「发到 ▸」列两个应用，不列笔记窗
	fuseAddWin(a, h, 9, 44, "Ghostty", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	frame()
	openMenu := func() {
		t.Helper()
		for _, l := range tt.Texts() { // 格子标签随状态变（在不在舞台、回执），按标题找
			if strings.HasPrefix(l, "周会纪要 · ") && tt.RightClick(l) == nil {
				return
			}
		}
		t.Fatal("没找到笔记格", tt.Texts())
	}
	openMenu()
	if !slices.Contains(tt.Menu(), "发到") {
		t.Fatalf("两个应用时应有「发到」：%v", tt.Menu())
	}
	own := slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s.own != nil })
	if err := tt.ChooseMenuItem("发到", itoa(own+1)+" · "+f.slots[own].App); err == nil {
		t.Fatal("「发到」不该列笔记窗")
	}
	tt.CloseMenu()
	openMenu()
	cursor := slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s.ID == 7 })
	if err := tt.ChooseMenuItem("发到", itoa(cursor+1)+" · Cursor"); err != nil {
		t.Fatal(err)
	}
	frame()
	waitFor(t, func() bool { frame(); return len(sys.sent()) == 2 })
	if f.cur.ID != 7 || a.target.PID != 42 {
		t.Fatalf("发到 Cursor：应切到它并以它为目标：当前 %d 目标 %d", f.cur.ID, a.target.PID)
	}
}

// 笔记窗开着、正在编辑：发送钮发的是正在编辑的这一版（先存下），不是存着的旧内容。
func TestFuseSpineTabSendEditing(t *testing.T) {
	a, _, h, _ := fuseTestApp(t, "旧内容")
	sys := &recSys{}
	a.sys = sys
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	n := a.store.Notes()[0]
	p := &detailPane{st: &detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, text: "改过的新内容", edit: true}}
	a.panes = []*detailPane{p}
	if !a.fuseDockOwn(ownTestWin(a, h, 60), 60, "旧内容", p, ownTestOrigin, nil) {
		t.Fatal("应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	s := a.fuseOwnSlot(p)
	pinned, kept, docked, held := a.fuseSpineTabs(a.fuse)
	if len(pinned)+len(kept)+len(held) != 0 || len(docked) != 1 || docked[0].s != s {
		t.Fatalf("应只有停着的这一格：%v %v %v %v", pinned, kept, docked, held)
	}
	a.fuseTabSend(docked[0])
	waitFor(t, func() bool { return len(sys.sent()) == 1 })
	if got := sys.sent()[0]; got != "改过的新内容" {
		t.Fatalf("应发正在编辑的内容：%q", got)
	}
	if got, _ := a.store.Note(n.ID); got.Text != "改过的新内容" || !p.st.edit {
		t.Fatalf("先存下编辑内容、仍在编辑：%q edit=%v", got.Text, p.st.edit)
	}
	// 正文删空了：不发存着的旧内容，提示不能为空
	p.st.text = "  " // 空草稿先于「有发送在进行」判断
	a.hudText = ""
	a.fuseTabSend(docked[0])
	if len(sys.sent()) != 1 || !strings.Contains(a.hudText, "笔记内容不能为空") {
		t.Fatalf("正文为空时不发并提示：写入 %v 气泡 %q", sys.sent(), a.hudText)
	}
	if got, _ := a.store.Note(n.ID); got.Text != "改过的新内容" {
		t.Fatalf("空草稿不该存进去：%q", got.Text)
	}
}

// 常用笔记（★）列在侧脊上钉住的下面（用户 2026-12-16）：按常用区的手动顺序、最多 6 条；钉住又常用的只出一次；
// 放不下时先让给钉住、停着、暂存的；右键「取消常用」。
func TestFuseSpineKept(t *testing.T) {
	texts := []string{"甲：提示词一", "乙：提示词二", "丙：提示词三", "丁：提示词四", "戊：提示词五", "己：提示词六", "庚：提示词七", "辛：提示词八"}
	a, _, h, _ := fuseTestApp(t, append(slices.Clone(texts), "壬：停着的笔记")...)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	byText := map[string]store.Note{}
	for _, n := range a.store.Notes() {
		byText[n.Text] = n
		if n.Text != "壬：停着的笔记" {
			_ = a.store.SetKept(n.ID, true)
		}
	}
	var order []string
	for _, s := range texts {
		order = append(order, byText[s].ID)
	}
	a.setQuickOrder(order)
	a.patchSettings(func(s *store.Settings) { s.FusePinnedNotes = []string{byText["乙：提示词二"].ID} })
	pinned, kept, _, _ := a.fuseSpineTabs(a.fuse)
	if len(pinned) != 1 || len(kept) != fuseSpineTabMax {
		t.Fatalf("钉住 1 条、常用最多 %d 条：%d %d", fuseSpineTabMax, len(pinned), len(kept))
	}
	var got []string
	for _, k := range kept {
		got = append(got, k.title)
	}
	want := []string{"甲：提示词一", "丙：提示词三", "丁：提示词四", "戊：提示词五", "己：提示词六", "庚：提示词七"}
	if !slices.Equal(got, want) {
		t.Fatalf("常用按手动顺序、跳过已钉住的：%v", got)
	}
	// 模糊分组的常用笔记：没起标题时不露正文（同列表）
	a.quickBase[0].Blur = true
	if _, kb, _, _ := a.fuseSpineTabs(a.fuse); strings.Contains(kb[0].title, "提示词一") {
		t.Fatalf("模糊的常用笔记不该在侧脊上露正文：%q", kb[0].title)
	}
	a.quickBase[0].Blur = false
	tt, frame := spineTester(a)
	keptTip := "甲：提示词一 · 常用"
	if _, ok := tt.Find(keptTip); !ok {
		t.Fatalf("侧脊上应有常用笔记：%v", tt.Texts())
	}
	if n := len(slices.DeleteFunc(tt.Texts(), func(x string) bool { return x != "乙：提示词二" })); n != 1 {
		t.Fatalf("钉住又常用的只出一次：%d", n)
	}
	tourShot(t, tt, "fuse-spine-kept")
	// 放不下时：钉住的、停着的先于常用的。从矮到高找第一个放得下常用笔记的高度，那时钉住的和停着的都已经在
	other := byText["壬：停着的笔记"]
	p := &detailPane{st: &detailState{id: other.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, text: other.Text}}
	a.panes = []*detailPane{p}
	if !a.fuseDockOwn(ownTestWin(a, h, 60), 60, "壬：停着的笔记", p, ownTestOrigin, nil) {
		t.Fatal("应停得进去")
	}
	fuseTicks(a, fuseSettleTicks)
	firstKept := "甲：提示词一 · 常用"
	found := false
	for height := 300; height <= 1000 && !found; height += 10 {
		short := ui.NewTester(a.panelView, fuseSpineW, height)
		short.Advance(time.Second)
		short.Frame()
		if _, ok := short.Find(firstKept); ok {
			found = true
			if !short.HasText("乙：提示词二 · 已钉住") || !short.HasText("壬：停着的笔记 · 在外框里") {
				t.Fatalf("高 %d 时常用笔记出来了，钉住的和停着的应该已经在：%v", height, short.Texts())
			}
		}
	}
	if !found {
		t.Fatal("够高时应放得下常用笔记")
	}
	// 右键取消常用
	if err := tt.RightClick(keptTip); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("取消常用"); err != nil {
		t.Fatal(err, tt.Menu())
	}
	frame()
	frame()
	if n, _ := a.store.Note(byText["甲：提示词一"].ID); n.Kept || tt.HasText("甲：提示词一") {
		t.Fatalf("取消常用后不再常用、侧脊上没有它：kept=%v %v", n.Kept, tt.Texts())
	}
	if !tt.HasText("辛：提示词八") {
		t.Fatalf("空出的名额给下一条常用：%v", tt.Texts())
	}
}

// 笔记格：标题排两行（一格 8 个字），发送结果出现时整格换成结果；暂存着的带箭头角标，又钉住又暂存时提示写暂存。
func TestFuseSpineNoteFaces(t *testing.T) {
	a, _, h, _ := fuseTestApp(t, "甲：提示词一\n正文", "甲：提示词二\n正文", "Release checklist for v1.2", "Internationalization")
	a.sys = &recSys{}
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	f := a.fuse
	notes := a.store.Notes()
	for i, n := range notes[:3] {
		p := &detailPane{st: &detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}, text: n.Text}}
		a.panes = append(a.panes, p)
		id := uint32(60 + i)
		if !a.fuseDockOwn(ownTestWin(a, h, id), id, preview(n.Text, 24), p, ownTestOrigin, nil) {
			t.Fatal("应停得进去")
		}
		fuseTicks(a, fuseSettleTicks)
		a.fuseStash(a.fuseOwnSlot(p))
		fuseTicks(a, fuseSettleTicks)
	}
	a.patchSettings(func(s *store.Settings) { s.FusePinnedNotes = []string{notes[0].ID, notes[3].ID} })
	if len(f.stash) != 3 {
		t.Fatal("准备：三条暂存着", len(f.stash))
	}
	tt, frame := spineTester(a)
	for _, want := range []string{" · 已暂存", " · 已钉住"} {
		if !tt.HasText(want) {
			t.Fatal("没有", want, tt.Texts())
		}
	}
	if tt.HasText(preview(notes[0].Text, 24) + " · 已钉住") {
		t.Fatal("又钉住又暂存时先写暂存", tt.Texts())
	}
	tourShot(t, tt, "spine-notes")
	a.band = &deliveryBand{ids: []string{notes[1].ID}, phase: "failed"}
	frame()
	failed := tt.HasText("没发出")
	tourShot(t, tt, "spine-notes-failed")
	a.band = &deliveryBand{ids: []string{notes[2].ID}, phase: "sent"}
	frame()
	if !failed || !tt.HasText("已发送") {
		t.Fatal("整格应换成结果", tt.Texts())
	}
	tourShot(t, tt, "spine-notes-sent")
}
