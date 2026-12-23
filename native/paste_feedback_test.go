package main

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func TestPasteFocusLabels(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t, "笔记")
	a.fuseEnterTarget()
	a.fuseSetOpen(true)
	tt.Frame()
	for state, want := range map[macos.PasteFocus]string{
		macos.PasteUnknown:     "输入框未确认",
		macos.PasteReady:       "输入框已就绪",
		macos.PasteUnfocused:   "请点击输入框",
		macos.PasteOtherWindow: "目标窗口未聚焦",
	} {
		a.pasteFocus = pasteFocusCheck{target: a.pasteFocusTarget(), state: state, at: time.Now()}
		tt.Frame()
		if !tt.HasText(want) || tt.HasText("可发送") {
			t.Fatalf("状态 %d 未显示 %s %v", state, want, tt.Texts())
		}
		if hint := a.pasteFocusHint(); (hint == "") != (state == macos.PasteReady) {
			t.Fatalf("状态 %d 展开区说「%s」", state, hint)
		}
		if state == macos.PasteReady || state == macos.PasteUnfocused {
			shotLD(t, a, tt, "focus-"+itoa(int(state)))
		}
	}
	a.pasteFocus.state = macos.PasteReady
	fuseAddWin(a, h, 8, 42, "Cursor", fuseWinB)
	a.fuseEnterTarget()
	tt.Frame()
	if !tt.HasText("检查中") || tt.HasText("输入框已就绪") {
		t.Fatal("同应用换窗口不应沿用旧输入框状态")
	}
}

func TestPasteStepMenus(t *testing.T) {
	a, _ := testApp(t)
	render := func(c *ui.Context) {
		k, s := tok(c), stok(c)
		c.Root().Background(s.bg)
		ui.Column(c).Padding(14).Children(func() {
			settingsSection(c, k, s, setSection{title: tr("多段粘贴"), rows: a.pasteStepRows(c, k, s, a.store.Settings())})
		})
	}
	tt := ui.NewTester(render, 592, 304)
	tt.Frame()
	pick := func(value string, name string) {
		t.Helper()
		if err := tt.Click(value); err != nil {
			t.Fatal(err)
		}
		if err := tt.ChooseMenuItem(name); err != nil {
			t.Fatalf("%v %v", err, tt.Menu())
		}
		tt.Frame()
	}
	pick("自动", "标准 0.35 秒")
	pick("跟随全局", "很慢 1 秒")
	pick("跟随全局", "快 0.2 秒")
	pick("跟随全局", "慢 0.6 秒")
	st := a.store.Settings()
	if st.PasteStepMs != 350 || st.PasteStepByApp[macos.ClaudeDesktop] != 1000 || st.PasteStepByApp["com.openai.codex"] != 200 || st.PasteStepByApp["com.tencent.xinWeChat"] != 600 {
		t.Fatalf("全局 %d 应用 %v", st.PasteStepMs, st.PasteStepByApp)
	}
	pick("快 0.2 秒", "跟随全局")
	if got := a.store.Settings().PasteStepFor("com.openai.codex", 3); got != 350*time.Millisecond {
		t.Fatalf("恢复全局失败 %v", got)
	}
	shotLD(t, a, tt, "paste-step")
}

type progressSys struct {
	stepSys
	pause  chan struct{}
	resume chan struct{}
}

func (s *progressSys) Sleep(d time.Duration) {
	if d == time.Second {
		s.pause <- struct{}{}
		<-s.resume
	}
}

func TestPasteImageProgress(t *testing.T) {
	a, _ := testApp(t, "图片说明")
	sys := &progressSys{pause: make(chan struct{}, 3), resume: make(chan struct{})}
	defer close(sys.resume)
	a.sys = sys
	a.target = macos.FrontApp{PID: 42, Name: "Claude", BundleID: macos.ClaudeDesktop}
	a.patchSettings(func(st *store.Settings) { st.SetPasteStepFor(macos.ClaudeDesktop, 1000) })
	files := addColorImages(t, a, 3)
	n := a.store.Notes()[0]
	n.Attachments = files
	a.deliver([]store.Note{n}, false, "")
	band := a.band
	for i := 0; i < 3; i++ {
		select {
		case <-sys.pause:
		case <-time.After(2 * time.Second):
			t.Fatal("未应用该应用的 1 秒间隔")
		}
		a.drainUpdates()
		if i == 0 {
			if band.progress != "" {
				t.Fatal("文字不应计入图片进度")
			}
		} else {
			want := "正在粘贴图片 " + itoa(i) + "/3"
			if a.hudText != want || band.progress != want || a.hudGen != band.progressHUD {
				t.Fatalf("进度 %s %s", a.hudText, band.progress)
			}
		}
		if i == 2 {
			shotLD(t, a, ui.NewTester(a.hudView, hudW, hudH), "progress")
		}
		sys.resume <- struct{}{}
	}
	deliverSettled(t, a)
	if band.progress != "正在粘贴图片 3/3" || band.phase != "unconfirmed" || a.hudKind != "warn" {
		t.Fatalf("末张与结果 %+v %v", band, a.hudText)
	}
	a.imageProgress(band, 1, 3)
	if a.hudKind != "warn" {
		t.Fatal("延迟进度覆盖最终回执")
	}
	a.patchSettings(func(st *store.Settings) { st.Stealth = true })
	a.beginBand([]string{n.ID})
	a.imageProgress(a.band, 1, 2)
	if a.hudKind != "warn" {
		t.Fatal("隐身时不应弹进度")
	}
}

func TestPasteFocusImageSheet(t *testing.T) {
	orig, origGo := pfOCR, pfGo
	t.Cleanup(func() { pfOCR, pfGo = orig, origGo })
	pfGo = func(f func()) { f() }
	pfOCR = func(*image.RGBA) ([]macos.OCRLine, error) { return nil, nil }
	a, tt := testApp(t)
	a.target = macos.FrontApp{PID: 42, BundleID: macos.ClaudeDesktop, Name: "Claude"}
	a.pasteFocus = pasteFocusCheck{target: a.pasteFocusTarget(), state: macos.PasteUnfocused, at: time.Now()}
	fs := addColorImages(t, a, 2)
	a.pending = []store.Note{{Kind: "image", Text: "图片 40×30", ImageFile: fs[0], Attachments: fs[1:]}}
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if !tt.HasText("请点击输入框") || !tt.HasText("发送预检") {
		t.Fatalf("图片预检应能看到焦点状态 %v", tt.Texts())
	}
	shotLD(t, a, tt, "preflight-image")
}
