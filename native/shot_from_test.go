package main

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

// pbSys：一块真的会变的剪贴板，前台是开着网页的 Safari（进程 7）。
type pbSys struct {
	nopSys
	mu    sync.Mutex
	n     int
	items []macos.Item
	page  chan struct{} // 非空：读网页要等它关闭
}

func (s *pbSys) Frontmost() (macos.FrontApp, bool) {
	return macos.FrontApp{PID: 7, Name: "Safari", BundleID: "com.apple.Safari"}, true
}
func (s *pbSys) WindowDocument(int32) (string, string) {
	if s.page != nil {
		<-s.page
	}
	return "用量与账单", "https://console.example.com/usage"
}
func (s *pbSys) ChangeCount() int { s.mu.Lock(); defer s.mu.Unlock(); return s.n }
func (s *pbSys) Types() (out []string) {
	for _, it := range s.Snapshot() {
		for t := range it {
			out = append(out, t)
		}
	}
	return
}
func (s *pbSys) Snapshot() []macos.Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.items)
}
func (s *pbSys) Write(items []macos.Item, _ bool) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n, s.items = s.n+1, slices.Clone(items)
	return s.n
}
func (s *pbSys) text() string {
	if it := s.Snapshot(); len(it) > 0 {
		return string(it[0][macos.TypeString])
	}
	return ""
}

func (s *pbSys) copy(text string) { s.Write([]macos.Item{{macos.TypeString: []byte(text)}}, false) }

// begin：按下截图键那一刻要记的都记上（遮罩用 shotTest 里现成的）。
func (s *pbSys) begin(a *app) {
	f, _ := s.Frontmost()
	a.sys = s
	a.shot.front, a.shot.frontID, a.shot.web, a.shot.clip = f.Name, f.BundleID, a.readShotWeb(f), a.readShotClip()
	<-a.shot.clip.done
	if s.page == nil && a.shot.web != nil {
		<-a.shot.web.done
	}
}

func pbShot(t *testing.T) (*app, *pbSys, *shotDisplay, *ui.Tester) {
	t.Helper()
	a, d, tt := shotTest(t)
	s := &pbSys{}
	s.copy("截图之前复制的")
	s.begin(a)
	return a, s, d, tt
}

func onlyClip(t *testing.T, a *app) store.Note {
	t.Helper()
	got := a.store.Section(store.SectionClipboard)
	if len(got) != 1 {
		t.Fatalf("剪贴里应只有一张截图：%d", len(got))
	}
	return got[0]
}

// 截图命令卡住：到时限就放弃，并说清楚可以再按一次；平常的失败照旧。
func TestShotCommandStuck(t *testing.T) {
	sh := filepath.Join(t.TempDir(), "stuck.sh")
	if err := os.WriteFile(sh, []byte("#!/bin/sh\nexec sleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	oldCmd, oldWait := shotCmd, shotCmdWait
	shotCmd, shotCmdWait = sh, 100*time.Millisecond
	t.Cleanup(func() { shotCmd, shotCmdWait = oldCmd, oldWait })
	start := time.Now()
	_, err := captureRect(mygo.Rectangle{Width: 10, Height: 10})
	if !errors.Is(err, errShotStuck) || time.Since(start) > 5*time.Second {
		t.Fatalf("卡住的命令要到点放弃：%v %v", err, time.Since(start))
	}
	if s := shotFailText([]error{nil, err}); !strings.Contains(s, "再按一次") {
		t.Fatalf("提示 %q", s)
	}
	shotCmd = "/usr/bin/false"
	if _, err := captureRect(mygo.Rectangle{Width: 10, Height: 10}); err == nil || errors.Is(err, errShotStuck) || !strings.Contains(shotFailText([]error{err}), "诊断日志") {
		t.Fatalf("普通的失败不算卡住：%v", err)
	}
}

// 冻结帧先在应用内取；取不到、到点没回来，才用系统截图命令。
func TestShotGrabFallsBack(t *testing.T) {
	sh := filepath.Join(t.TempDir(), "shot.sh") // 参数同 screencapture：最后一个是输出路径
	frame := filepath.Join(t.TempDir(), "frame.png")
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 20, 20))); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(os.WriteFile(frame, buf.Bytes(), 0o644), os.WriteFile(sh, []byte("#!/bin/sh\ncp '"+frame+"' \"$5\"\n"), 0o755)); err != nil {
		t.Fatal(err)
	}
	oldCmd, oldGrab, oldWait := shotCmd, shotGrab, shotGrabWait
	shotCmd = sh
	stuck := make(chan struct{})
	t.Cleanup(func() { close(stuck); shotCmd, shotGrab, shotGrabWait = oldCmd, oldGrab, oldWait })
	r := mygo.Rectangle{X: 5, Y: -7, Width: 10, Height: 10}
	want := image.NewRGBA(image.Rect(0, 0, 40, 40))
	shotGrab = func(got macos.Rect) *image.RGBA {
		if got != (macos.Rect{X: 5, Y: -7, W: 10, H: 10}) {
			t.Errorf("取的位置 %+v", got)
		}
		return want
	}
	if img, err := grabScreen(r); err != nil || img != want {
		t.Fatalf("应直接用应用内取到的：%v", err)
	}
	shotGrab = func(macos.Rect) *image.RGBA { return nil }
	if img, err := grabScreen(r); err != nil || img.Rect.Dx() != 20 {
		t.Fatalf("取不到时应改用系统命令：%v", err)
	}
	shotGrab, shotGrabWait = func(macos.Rect) *image.RGBA { <-stuck; return nil }, 50*time.Millisecond
	if img, err := grabScreen(r); err != nil || img.Rect.Dx() != 20 {
		t.Fatalf("卡住时应改用系统命令：%v", err)
	}
}

// 截图记下网页标题和地址，能按标题搜到；长截屏、转标注窗存的也有。
func TestShotKeepsPage(t *testing.T) {
	a, _, d, tt := pbShot(t)
	dragOn(tt, 60, 60, 200, 140)
	a.shotConfirm(d, shotSave, "")
	n := onlyClip(t, a)
	if n.SourceApp != "Safari" || n.SourceTitle != "用量与账单" || n.SourceURL != "https://console.example.com/usage" {
		t.Fatalf("出处 %+v", n)
	}
	if got := store.Search(a.store.Notes(), "用量"); len(got) != 1 || got[0].ID != n.ID {
		t.Fatalf("按网页标题应能搜到：%d", len(got))
	}
	// 转标注窗再存：出处跟着走
	a2, _, d2, tt2 := pbShot(t)
	dragOn(tt2, 60, 60, 200, 140)
	var le *longEditor
	old := openLongEditorFn
	openLongEditorFn = func(_ *app, img *image.RGBA, scale float64, _ shot.Rect, o longOrigin) *longEditor {
		le = &longEditor{d: &shotDisplay{W: float64(img.Rect.Dx()) / scale, H: float64(img.Rect.Dy()) / scale, pxW: img.Rect.Dx(), pxH: img.Rect.Dy(), sx: scale, sy: scale, img: img, bm: ui.NewBitmap(img)}, origin: o, z: 1}
		return le
	}
	t.Cleanup(func() { openLongEditorFn = old })
	a2.shotOpenEditor(d2)
	if le == nil {
		t.Fatal("没有转到标注窗")
	}
	a2.longFinishNow(le, shotSave, "")
	if n := onlyClip(t, a2); n.SourceTitle != "用量与账单" || n.SourceApp != "Safari" {
		t.Fatalf("标注窗存的出处 %+v", n)
	}
}

// 网页读得慢：截图照样马上存好，读到了再补上。
func TestShotPageLate(t *testing.T) {
	a, d, tt := shotTest(t)
	s := &pbSys{page: make(chan struct{})}
	s.begin(a)
	dragOn(tt, 60, 60, 200, 140)
	a.shotConfirm(d, shotSave, "")
	if n := onlyClip(t, a); n.SourceURL != "" {
		t.Fatalf("还没读到就写了：%q", n.SourceURL)
	}
	close(s.page)
	waitFor(t, func() bool { return onlyClip(t, a).SourceTitle == "用量与账单" })
}

// 不该写网页的：截的是别的应用的窗口、桌面，或者前台应用在排除名单里。
func TestShotPageSkipped(t *testing.T) {
	for _, c := range []struct {
		name  string
		owner int32
		x, y  float32
		want  bool
	}{{"前台的窗口", 7, 60, 60, true}, {"别的应用的窗口", 9, 60, 60, false}, {"桌面", 7, 280, 200, false}} {
		a, _, d, tt := pbShot(t)
		a.shot.wins, d.order = []macos.WinRect{{PID: c.owner}}, []int{0} // 窗口在 (50,40,200,120)
		dragOn(tt, c.x, c.y, c.x+100, c.y+60)
		a.shotConfirm(d, shotSave, "")
		if n := onlyClip(t, a); (n.SourceURL != "") != c.want {
			t.Fatalf("%s：网页 %q", c.name, n.SourceURL)
		}
	}
	a, _, _ := shotTest(t)
	st := a.store.Settings()
	st.ExcludedApps = []string{"com.apple.Safari"}
	_ = a.store.SetSettings(st)
	(&pbSys{}).begin(a)
	if a.shot.web != nil {
		t.Fatal("排除名单里的应用不读网页")
	}
}

// 气泡带缩略图；「撤销」删掉卡片，剪贴板放回截图之前的内容。
func TestShotUndo(t *testing.T) {
	a, s, d, tt := pbShot(t)
	dragOn(tt, 60, 60, 200, 140)
	a.shotConfirm(d, shotSave, "")
	n := onlyClip(t, a)
	if s.text() != "" || a.hudPic != n.ImageFile || a.hudTarget != n.ID {
		t.Fatalf("存好后的气泡 图=%q 卡=%q 剪贴板=%q", a.hudPic, a.hudTarget, s.text())
	}
	hud := ui.NewTester(a.hudView, hudW, hudH+28)
	hud.Frame()
	if err := hud.Click("撤销"); err != nil {
		t.Fatal(err, hud.Texts())
	}
	hud.Frame()
	if len(a.store.Section(store.SectionClipboard)) != 0 || s.text() != "截图之前复制的" {
		t.Fatalf("撤销后 剩 %d 张 剪贴板=%q", len(a.store.Section(store.SectionClipboard)), s.text())
	}
}

// 撤销不碰用户后来复制的内容；同一张图再截一次只是挪上来，不给撤销；隐身模式不弹，⌘Z 照样能撤。
func TestShotUndoKeeps(t *testing.T) {
	a, s, d, tt := pbShot(t)
	dragOn(tt, 60, 60, 200, 140)
	sel := *d.ed.sel
	a.shotConfirm(d, shotSave, "")
	s.copy("后来复制的")
	a.undoLast()
	if len(a.store.Section(store.SectionClipboard)) != 0 || s.text() != "后来复制的" {
		t.Fatalf("撤销后 剪贴板=%q", s.text())
	}

	a, s, d, tt = pbShot(t)
	dragOn(tt, 60, 60, 200, 140)
	a.shotConfirm(d, shotSave, "")
	_, d2, _ := shotTest(t)
	a.shot = &shotSession{displays: []*shotDisplay{d2}, done: make(chan struct{})}
	s.begin(a)
	d2.ed.sel = &sel
	a.shotConfirm(d2, shotSave, "")
	if onlyClip(t, a); a.hudUndo != nil || a.hudPic == "" {
		t.Fatalf("同一张图：撤销=%v 图=%q", a.hudUndo != nil, a.hudPic)
	}

	a, s, d, tt = pbShot(t)
	a.patchSettings(func(st *store.Settings) { st.Stealth = true })
	dragOn(tt, 60, 60, 200, 140)
	a.shotConfirm(d, shotSave, "")
	if a.hudPic != "" {
		t.Fatal("隐身模式不弹气泡")
	}
	a.undoLast()
	if len(a.store.Section(store.SectionClipboard)) != 0 || s.text() != "截图之前复制的" {
		t.Fatalf("隐身时撤销 剪贴板=%q", s.text())
	}
}

// 密码管理器放进来的内容不留副本，撤销时也就不放回去。
func TestShotClipSecret(t *testing.T) {
	a, d, tt := shotTest(t)
	s := &pbSys{}
	s.Write([]macos.Item{{macos.TypeString: []byte("pw"), "org.nspasteboard.ConcealedType": nil}}, false)
	s.begin(a)
	if a.shot.clip.items != nil {
		t.Fatal("密码不该留副本")
	}
	dragOn(tt, 60, 60, 200, 140)
	a.shotConfirm(d, shotSave, "")
	a.undoLast()
	if s.text() == "pw" {
		t.Fatal("密码被放回了剪贴板")
	}
}

// 剪贴里的截图行：第二行写网页标题和站点，点它不选中这一行。
func TestShotRowPage(t *testing.T) {
	a, tt, _ := objFixture(t, 430)
	raw := webPNG(t)
	name, _ := a.store.SaveImage(raw)
	for _, x := range []struct{ title, url string }{
		{"用量与账单", "https://console.example.com/usage"},
		{"一个特别长的网页标题：发布前检查清单、灰度步骤、回滚办法和联系人", "https://docs.example.com/release"},
		{"", "https://www.example.org/"},
	} {
		if _, _, err := a.store.Add(store.Note{Section: store.SectionClipboard, Kind: "image", Text: "图片 1280×720 " + x.url, ImageFile: name, ImageW: 1280, ImageH: 720,
			SourceApp: "Safari", BundleID: "com.apple.Safari", SourceURL: x.url, SourceTitle: x.title}); err != nil {
			t.Fatal(err)
		}
	}
	a.reload()
	tt.Frame()
	tt.Advance(time.Second) // 新来的行展开完再量
	tt.Frame()
	r, ok := tt.Find("用量与账单")
	host, ok2 := tt.Find("· console.example.com")
	if !ok || !ok2 || host.X < r.X {
		t.Fatalf("第二行应写「标题 · 站点」%v %v", r, host)
	}
	long, _ := tt.Find("· docs.example.com")
	if long.X+long.W > 430-14 || long.W < 60 {
		t.Fatalf("标题长时站点也要看得全 %+v", long)
	}
	sel := a.selected
	tt.Move(r.X+4, r.Y+r.H/2)
	tt.Frame()
	tt.Press(r.X+4, r.Y+r.H/2)
	tt.Release(r.X+4, r.Y+r.H/2)
	tt.Frame()
	if got := tt.OpenedURLs(); len(got) != 1 || got[0] != "https://console.example.com/usage" || a.selected != sel || a.chosen.Len() > 0 {
		t.Fatalf("点网页标题应打开原网页、不选中这一行：%v 选中 %d", got, a.chosen.Len())
	}
	tt.Move(0, 0)
	shotLD(t, a, tt, "row-page")
}

// webPNG：一张像网页的图，截图里看得出内容。
func webPNG(t *testing.T) []byte {
	t.Helper()
	tt := ui.NewTester(func(c *ui.Context) {
		c.Root().Background(ui.RGB(255, 255, 255))
		ui.Column(c).Fill().Padding(20).Gap(10).Children(func() {
			ui.Box(c).Size(120, 14).Background(ui.RGB(40, 44, 52))
			ui.Box(c).Size(300, 80).Radius(8).Background(ui.RGB(86, 130, 240))
			for range 4 {
				ui.Box(c).Size(340, 8).Background(ui.RGB(205, 208, 214))
			}
		})
	}, 400, 225)
	tt.Frame()
	f := filepath.Join(t.TempDir(), "web.png")
	save(t, f, tt.Image())
	raw, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
