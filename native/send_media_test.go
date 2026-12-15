package main

import (
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// stepSys 记录每次写剪贴板是文字还是图片（多段粘贴的顺序）。
type stepSys struct {
	recSys
	smu   sync.Mutex
	steps []string
}

func (s *stepSys) Write(items []macos.Item, own bool) int {
	s.smu.Lock()
	if len(items) > 0 {
		if t := items[0][macos.TypeString]; len(t) > 0 {
			s.steps = append(s.steps, "T:"+string(t))
		} else if len(items[0][macos.TypePNG]) > 0 {
			s.steps = append(s.steps, "IMG")
		}
	}
	s.smu.Unlock()
	return s.recSys.Write(items, own)
}

func (s *stepSys) got() []string { s.smu.Lock(); defer s.smu.Unlock(); return slices.Clone(s.steps) }

// 输入框能读到粘贴后的文字，但不暴露图片附件。
type textValueSys struct{ recSys }

func (s *textValueSys) FocusedValue() (string, bool) { return strings.Join(s.sent(), ""), true }

type interruptedImageSys struct{ stepSys }

func (s *interruptedImageSys) PostKey(key uint16, flags uint64) {
	if key == macos.KeyV && len(s.got()) == 2 {
		s.Activate(7)
	}
}

func TestImagePasteCountsOnlyAttemptedSteps(t *testing.T) {
	a, _ := testApp(t)
	a.sys = &interruptedImageSys{}
	a.target = macos.FrontApp{PID: 42, Name: "微信", BundleID: "com.tencent.xinWeChat"}
	fs := addColorImages(t, a, 3)
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Kind: "image", Text: "图片 40×30", ImageFile: fs[0], Attachments: fs[1:]})
	a.deliver([]store.Note{n}, false, "")
	waitFor(t, func() bool { a.drainUpdates(); return !a.deliverBusy })
	d := a.store.Deliveries()[0]
	if d.ImageCount != 2 || d.Status != "failed" || d.Unconfirmed || mustNote(t, a, n.ID).Done {
		t.Fatalf("第 2 张后失去前台，历史只记录尝试过的两张，整次标失败 %+v", d)
	}
}

func TestImagePasteUnconfirmedEvenWhenTextChanges(t *testing.T) {
	a, tt := testApp(t)
	sys := &textValueSys{}
	a.sys = sys
	a.target = macos.FrontApp{PID: 42, Name: "微信", BundleID: "com.tencent.xinWeChat"}
	fs := addColorImages(t, a, 3)
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "方案", ImageFile: fs[0], Attachments: fs[1:2]})
	m, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "附录", ImageFile: fs[1], Attachments: fs[2:]})
	a.deliver([]store.Note{n, m}, false, "")
	waitFor(t, func() bool { a.drainUpdates(); return !a.deliverBusy })
	d := a.store.Deliveries()[0]
	if len(sys.sent()) != 4 || d.ImageCount != 3 || d.Status != "unconfirmed" || !d.Unconfirmed {
		t.Fatalf("两张卡去重后应尝试 1 段文字和 3 张图，不能用文字变化确认附件 %+v", d)
	}
	if a.hudKind != "warn" || a.hudText != "已尝试粘贴 3 张图片，请核对" {
		t.Fatalf("提示 %s %q", a.hudKind, a.hudText)
	}
	for _, id := range d.SourceIDs {
		if got := mustNote(t, a, id); got.Done || got.SendCount != 0 || !got.SentAt.IsZero() {
			t.Fatalf("未核实不应标为已发 %+v", got)
		}
	}
	if a.band == nil || a.band.phase != "unconfirmed" || a.band.pasted || len(a.band.undoIDs) != 0 {
		t.Fatalf("未核实不显示成功回执 %+v", a.band)
	}
	tt.Frame()
	if !tt.HasText("粘贴未确认 · 未按回车") {
		t.Fatalf("状态带应提示未确认 %v", tt.Texts())
	}
	a.drawerOpen = true
	tt.Frame()
	if !tt.HasText("需处理") || !tt.HasText("投递结果不确定，请核对目标") || tt.HasText("等待回复") {
		t.Fatalf("未核实应在「需处理」中 %v", tt.Texts())
	}
}

func TestClaudeUnknownDoesNotAdvanceTask(t *testing.T) {
	a, _ := testApp(t)
	a.sys = &recSys{}
	a.target = macos.FrontApp{PID: 42, Name: "Claude", BundleID: "com.anthropic.claudefordesktop"}
	task := a.store.AddTask(store.Task{Text: "整理反馈", Status: "todo"})
	a.deliver([]store.Note{taskAsNote(task)}, false, "")
	waitFor(t, func() bool { a.drainUpdates(); return !a.deliverBusy })
	d := a.store.Deliveries()[0]
	if d.Status != "unconfirmed" || !d.Unconfirmed || a.hudKind != "warn" || !strings.Contains(a.hudText, "Claude") {
		t.Fatalf("Claude 无法核实输入时应提示核对 %+v %s %q", d, a.hudKind, a.hudText)
	}
	if got, ok := a.taskByID(task.ID); !ok || got.Status != "todo" || a.store.Settings().Onboarding.Sent {
		t.Fatalf("不应推进任务和上手进度 %+v", got)
	}
	if m := a.outcomeMetrics(a.store.Settings(), a.store.Outcomes()); m.Attempts != 1 || m.Sent != 0 || len(m.Failed) != 0 {
		t.Fatalf("未核实只计尝试 %+v", m)
	}
}

func sendAndWait(t *testing.T, a *app, sys *stepSys, n store.Note, want int) []string {
	t.Helper()
	a.target = macos.FrontApp{PID: 42, Name: "Cursor"}
	st := a.store.Settings()
	st.FirewallOff = true // 只验证投递顺序，不走 OCR 预检
	_ = a.store.SetSettings(st)
	a.deliver([]store.Note{n}, false, "")
	waitFor(t, func() bool { return len(sys.got()) >= want })
	return sys.got()
}

// 图片卡写了文字备注：发送时文字与图片都发出去（同 Tauri buildDraft noteText = imageCaption），分两段粘贴。
func TestSendImageCardWithCaption(t *testing.T) {
	a, _ := testApp(t)
	sys := &stepSys{}
	a.sys = sys
	fs := addColorImages(t, a, 2)
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Kind: "image", Text: "登录页设计稿", ImageFile: fs[0], Attachments: fs[1:]})
	got := sendAndWait(t, a, sys, n, 3)
	if !slices.Equal(got[:3], []string{"T:登录页设计稿", "IMG", "IMG"}) {
		t.Fatalf("应先文字再两张图 %v", got)
	}
}

// 占位标题不算文字：只发图片。
func TestSendImageCardPlaceholderOnlyImage(t *testing.T) {
	a, _ := testApp(t)
	sys := &stepSys{}
	a.sys = sys
	fs := addColorImages(t, a, 1)
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Kind: "image", Text: "图片 40×30", ImageFile: fs[0]})
	got := sendAndWait(t, a, sys, n, 1)
	if len(got) < 1 || got[0] != "IMG" || slices.ContainsFunc(got, func(s string) bool { return s == "T:图片 40×30" }) {
		t.Fatalf("占位标题不应发出 %v", got)
	}
}

// 图文穿插的卡按块顺序交错粘贴（同 Tauri orderedSourceSegments）。
func TestSendMixedCardInterleaved(t *testing.T) {
	a, _ := testApp(t)
	sys := &stepSys{}
	a.sys = sys
	fs := addColorImages(t, a, 1)
	bs := []store.ContentBlock{{Type: "text", Text: "上文"}, {Type: "image", File: fs[0]}, {Type: "text", Text: "下文"}}
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: store.TextFromBlocks(bs), Blocks: bs})
	got := sendAndWait(t, a, sys, n, 3)
	if !slices.Equal(got[:3], []string{"T:上文", "IMG", "T:下文"}) {
		t.Fatalf("应按块顺序交错 %v", got)
	}
}

// 图片隐私检查覆盖卡里的每一张图（之前只查主图，其余图不经检查就发出去）。
func TestImagePreflightScansEveryImage(t *testing.T) {
	a, _ := testApp(t)
	fs := addColorImages(t, a, 3)
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "三张图", ImageFile: fs[0], Attachments: fs[1:]})
	a.pending = []store.Note{n}
	a.pfScanImages()
	if len(a.pf.images) != 3 {
		t.Fatalf("应逐张检查 %d", len(a.pf.images))
	}
}

// 详情编辑态：点标题框输入，焦点不被正文编辑器抢走（之前正文每帧 Focus，标题写不进去）。
func TestDetailTitleEditable(t *testing.T) {
	a, _ := testApp(t, "正文内容")
	n := a.store.Notes()[0]
	dt := detailTester(t, a, n)
	a.enterDetailEdit(n)
	dt.Frame()
	dt.Frame()
	mustClick(t, dt, "笔记标题")
	dt.Type("周报")
	dt.Frame()
	if a.detail.title != "周报" || a.detail.text != "正文内容" {
		t.Fatalf("标题应可输入 title=%q body=%q", a.detail.title, a.detail.text)
	}
	_ = ui.KeyEnter
}

func TestClipPasteSequence(t *testing.T) {
	a, _ := testApp(t)
	a.target = macos.FrontApp{PID: 42, Name: "Mock"}
	a.sys = &stepSys{}
	for _, f := range addColorImages(t, a, 3) {
		if _, _, err := a.store.Add(store.Note{Section: store.SectionClipboard, Kind: "image", ImageFile: f, Text: "图片 40×30"}); err != nil {
			t.Fatal(err)
		}
	}
	a.switchPage(pageClip)
	a.reload()
	for _, order := range [][]int{{2, 0, 1}, {1, 2, 0}} {
		for _, idx := range order {
			a.cardClick(a.notes[idx].ID, idx, ui.Cmd)
			a.syncChosenOrder()
		}
		selected := a.chosenNotes()
		i := order[0]
		a.cardClick(a.notes[i].ID, i, 0)
		a.syncChosenOrder()
		a.cardDoubleClick(a.notes[i], i, true)
		if len(a.pending) != 3 {
			t.Fatalf("多图预检实际 %d 张", len(a.pending))
		}
		for j, n := range selected {
			if a.pending[j].ID != n.ID {
				t.Fatalf("双击发送顺序与第 %d 张选择顺序不同", j+1)
			}
		}
		a.cancelPending()
		a.syncChosenOrder()
	}
}
