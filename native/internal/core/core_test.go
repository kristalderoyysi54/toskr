package core

import (
	"strings"
	"testing"
	"time"

	"bytes"
	"github.com/toskr/native/internal/macos"
	"golang.org/x/image/tiff"
	"image"
	"image/png"
)

// fake 模拟剪贴板、前台应用与按键效果。
type fake struct {
	count      int
	items      []macos.Item
	front      macos.FrontApp
	sel        string
	selKind    macos.Selection
	copyResult string // ⌘C 后剪贴板变成的内容；空表示 ⌘C 无效
	activateOK bool
	pasted     []string
	activated  []int32
	userCopies func() // 在还原等待期间模拟用户复制
	transient  bool   // 最近一次 Write 是否带瞬时标记
}

func (f *fake) Frontmost() (macos.FrontApp, bool)       { return f.front, f.front.PID != 0 }
func (f *fake) SelectedText() (macos.Selection, string) { return f.selKind, f.sel }
func (f *fake) ChangeCount() int                        { return f.count }
func (f *fake) Types() []string {
	var out []string
	for _, it := range f.items {
		for t := range it {
			out = append(out, t)
		}
	}
	return out
}
func (f *fake) ReadString() (string, string) {
	if len(f.items) == 0 {
		return "", ""
	}
	return string(f.items[0][macos.TypeString]), string(f.items[0][macos.TypeHTML])
}
func (f *fake) Snapshot() []macos.Item { return f.items }
func (f *fake) Write(items []macos.Item, transient bool) int {
	f.items, f.transient = items, transient
	f.count++
	return f.count
}
func (f *fake) PostKey(k uint16, flags uint64) {
	switch k {
	case macos.KeyC:
		if f.copyResult != "" {
			f.Write([]macos.Item{{macos.TypeString: []byte(f.copyResult)}}, false)
		}
	case macos.KeyV:
		text, _ := f.ReadString()
		f.pasted = append(f.pasted, text)
	}
}
func (f *fake) Activate(pid int32) bool {
	f.activated = append(f.activated, pid)
	if f.activateOK {
		f.front = macos.FrontApp{PID: pid}
	}
	return f.activateOK
}
func (f *fake) Sleep(d time.Duration) {
	if d == restoreDelay && f.userCopies != nil {
		f.userCopies()
	}
}
func (f *fake) SelfPID() int32 { return 1 }

func original() []macos.Item { return []macos.Item{{macos.TypeString: []byte("用户原剪贴板")}} }

func TestCaptureViaCopyRestoresOriginalClipboard(t *testing.T) {
	f := &fake{items: original(), count: 10, copyResult: "选中的文字\n\n", selKind: macos.SelEmpty}
	got, ok := Capture(f, macos.FrontApp{PID: 42})
	if !ok || got.Text != "选中的文字" {
		t.Fatalf("%+v %v", got, ok)
	}
	if text, _ := f.ReadString(); text != "用户原剪贴板" {
		t.Fatalf("捕获后必须还原原剪贴板，实为 %q", text)
	}
	if !isOwn(f.count) {
		t.Fatal("还原写入应标记为自身写入，监听不得当成新复制")
	}
}

func TestCaptureFallsBackToAXWhenCopyDoesNothing(t *testing.T) {
	f := &fake{items: original(), selKind: macos.SelText, sel: "AX 文本"}
	got, ok := Capture(f, macos.FrontApp{PID: 42})
	if !ok || got.Text != "AX 文本" {
		t.Fatalf("%+v", got)
	}
	if text, _ := f.ReadString(); text != "用户原剪贴板" {
		t.Fatal("⌘C 无效时剪贴板不应被改动")
	}
}

func TestCaptureNothingSelected(t *testing.T) {
	if _, ok := Capture(&fake{items: original(), selKind: macos.SelEmpty}, macos.FrontApp{PID: 42}); ok {
		t.Fatal("无选中内容应返回 false（交给面板开关）")
	}
}

func TestDeliverPastesAndRestores(t *testing.T) {
	f := &fake{items: original(), activateOK: true, front: macos.FrontApp{PID: 1}}
	if err := Deliver(f, macos.FrontApp{PID: 42}, "发送内容"); err != nil {
		t.Fatal(err)
	}
	WaitIdle()
	if len(f.pasted) != 1 || f.pasted[0] != "发送内容" {
		t.Fatalf("%v", f.pasted)
	}
	if text, _ := f.ReadString(); text != "用户原剪贴板" {
		t.Fatalf("1.5s 后应还原，实为 %q", text)
	}
}

func TestDeliverAbortsWhenTargetNotFront(t *testing.T) {
	f := &fake{items: original(), activateOK: false, front: macos.FrontApp{PID: 1}}
	if err := Deliver(f, macos.FrontApp{PID: 42}, "发送内容"); err != ErrTargetFocus {
		t.Fatalf("应中止，得到 %v", err)
	}
	WaitIdle()
	if len(f.pasted) != 0 {
		t.Fatal("目标未就绪不得粘贴")
	}
	if text, _ := f.ReadString(); text != "用户原剪贴板" {
		t.Fatal("中止时立即还原剪贴板")
	}
}

func TestDeliverDoesNotClobberUserCopyDuringRestoreWindow(t *testing.T) {
	f := &fake{items: original(), activateOK: true, front: macos.FrontApp{PID: 1}}
	f.userCopies = func() { f.Write([]macos.Item{{macos.TypeString: []byte("用户新复制")}}, false) }
	if err := Deliver(f, macos.FrontApp{PID: 42}, "x"); err != nil {
		t.Fatal(err)
	}
	WaitIdle()
	if text, _ := f.ReadString(); text != "用户新复制" {
		t.Fatalf("用户期间复制的内容不得被还原覆盖，实为 %q", text)
	}
}

func TestDeliverRejectsSelfAndEmpty(t *testing.T) {
	f := &fake{}
	if Deliver(f, macos.FrontApp{PID: 1}, "x") != ErrNoTarget || Deliver(f, macos.FrontApp{PID: 9}, " \n") != ErrEmpty {
		t.Fatal()
	}
}

func TestClipWatcherSkipsOwnTransientExcluded(t *testing.T) {
	f := &fake{items: original(), count: 5, front: macos.FrontApp{PID: 9, BundleID: "com.app"}}
	w := &ClipWatcher{Sys: f, Excluded: func() []string { return []string{"com.secret"} }}
	if _, ok := w.Tick(); ok {
		t.Fatal("首次 tick 只建立基线")
	}
	f.Write([]macos.Item{{macos.TypeString: []byte("外部复制")}}, false)
	if ev, ok := w.Tick(); !ok || ev.Text != "外部复制" || ev.Source.BundleID != "com.app" {
		t.Fatalf("%+v", ev)
	}
	markOwn(f.Write([]macos.Item{{macos.TypeString: []byte("自身")}}, true))
	if _, ok := w.Tick(); ok {
		t.Fatal("自身写入跳过")
	}
	f.Write([]macos.Item{{macos.TypeString: []byte("pw"), "org.nspasteboard.ConcealedType": nil}}, false)
	if _, ok := w.Tick(); ok {
		t.Fatal("密码类型跳过")
	}
	f.front.BundleID = "com.secret"
	f.Write([]macos.Item{{macos.TypeString: []byte("机密")}}, false)
	if _, ok := w.Tick(); ok {
		t.Fatal("排除名单应用跳过")
	}
}

// 截图「存入剪贴」先入库再写剪贴板（非瞬时，别的剪贴板工具照常能收）；遮罩不激活本应用，写入时前台仍是别的应用，
// 监听器不能把它当外部复制再收一条（用户 2026-12-02：截图标注后剪贴页出现两条）。
func TestClipWatcherSkipsWriteOwn(t *testing.T) {
	// 自写登记是全局的：计数避开其他用例的 5、6、7…
	f := &fake{items: original(), count: 900, front: macos.FrontApp{PID: 9, BundleID: "com.app"}}
	w := &ClipWatcher{Sys: f}
	w.Tick()
	WriteOwn(f, []macos.Item{{macos.TypePNG: []byte("\x89PNG")}})
	if _, ok := w.Tick(); ok {
		t.Fatal("本应用写入（前台是别的应用）也应跳过")
	}
	if f.transient {
		t.Fatal("不加瞬时标记：别的剪贴板工具照常收")
	}
}

func TestClipWatcherLinksAndImages(t *testing.T) {
	f := &fake{items: original(), count: 5, front: macos.FrontApp{PID: 9, BundleID: "com.app"}}
	w := &ClipWatcher{Sys: f}
	w.Tick()
	f.Write([]macos.Item{{macos.TypeString: []byte("  https://github.com/egoist/mygo  ")}}, false)
	if ev, ok := w.Tick(); !ok || !ev.Link {
		t.Fatalf("单个链接应识别为 link %+v", ev)
	}
	f.Write([]macos.Item{{macos.TypeString: []byte("见 https://a.b 文档")}}, false)
	if ev, _ := w.Tick(); ev.Link {
		t.Fatal("夹在句子里的链接不算链接卡")
	}
	img := image.NewRGBA(image.Rect(0, 0, 3, 2))
	var tb, pb bytes.Buffer
	_ = tiff.Encode(&tb, img, nil)
	_ = png.Encode(&pb, img)
	f.Write([]macos.Item{{TypeTIFF: tb.Bytes()}}, false)
	ev, ok := w.Tick()
	if !ok || ev.W != 3 || ev.H != 2 || !bytes.HasPrefix(ev.PNG, []byte("\x89PNG")) {
		t.Fatalf("TIFF 应转 PNG %v %d×%d", ok, ev.W, ev.H)
	}
	f.Write([]macos.Item{{macos.TypePNG: pb.Bytes(), TypeTIFF: tb.Bytes()}}, false)
	if ev, ok := w.Tick(); !ok || !bytes.Equal(ev.PNG, pb.Bytes()) {
		t.Fatal("有 PNG 时原样使用")
	}
	f.Write([]macos.Item{{TypeTIFF: []byte("坏数据")}}, false)
	if _, ok := w.Tick(); ok {
		t.Fatal("解不开的图片跳过")
	}
}

func TestClipWatcherIgnoreSwitches(t *testing.T) {
	// 计数从 1000 起：别和其他测试 markOwn 过的计数撞上（own 标记是全局的）
	f := &fake{items: original(), count: 1000, front: macos.FrontApp{PID: 9, BundleID: "com.app"}}
	keepConcealed := false
	w := &ClipWatcher{Sys: f, Ignore: func() (bool, bool) { return !keepConcealed, true }}
	w.Tick()
	f.Write([]macos.Item{{macos.TypeString: []byte("pw"), "org.nspasteboard.ConcealedType": nil}}, false)
	if _, ok := w.Tick(); ok {
		t.Fatal("默认忽略隐藏内容")
	}
	keepConcealed = true
	f.Write([]macos.Item{{macos.TypeString: []byte("pw2"), "org.nspasteboard.ConcealedType": nil}}, false)
	if ev, ok := w.Tick(); !ok || ev.Text != "pw2" {
		t.Fatal("关闭「忽略隐藏内容」后应收")
	}
	f.Write([]macos.Item{{macos.TypeString: []byte("tmp"), macos.TypeTransient: nil}}, false)
	if _, ok := w.Tick(); ok {
		t.Fatal("瞬时内容仍忽略")
	}
}

// 隐私检查开着时超出扫描上限的文字不能粘贴（同 Tauri PrivacyIncomplete）；两段各自不超、合计超也拦；关掉隐私检查照常发。
func TestDeliverBlocksUnscannableText(t *testing.T) {
	half := strings.Repeat("x", maxScanBytes/2+1)
	if ScanComplete(half+half) || !ScanComplete(half) {
		t.Fatal("ScanComplete 边界不对")
	}
	f := &fake{items: original(), activateOK: true, front: macos.FrontApp{PID: 1}}
	p := Payload{Steps: []Step{{Text: half}, {Text: half}}}
	if _, err := DeliverWith(f, macos.FrontApp{PID: 42}, p, Options{Firewall: true}); err != ErrPrivacyIncomplete {
		t.Fatalf("应中止 %v", err)
	}
	if len(f.pasted) != 0 || len(f.activated) != 0 {
		t.Fatalf("中止前不应激活目标或粘贴 %v %v", f.activated, len(f.pasted))
	}
	if _, err := DeliverWith(f, macos.FrontApp{PID: 42}, Payload{Text: half}, Options{Firewall: true}); err != nil {
		t.Fatalf("未超限照常发 %v", err)
	}
	WaitIdle()
}

func TestFillTextRestoredClipboard(t *testing.T) {
	WaitIdle()
	f := &fake{count: 12345, items: []macos.Item{{macos.TypeString: []byte("test")}}}
	for range 2 {
		if err := PasteDraft(f, "sample", func() bool { return true }, func() {}); err != nil {
			t.Fatal(err)
		}
		WaitIdle()
		f.items[0][macos.TypeTransient] = []byte{}
		if got, ok := ReadFillText(f); !ok || got != "test" {
			t.Fatal("还原后无法继续使用普通文字")
		}
	}
	f.count++
	if _, ok := ReadFillText(f); ok {
		t.Fatal("不应读取外部临时内容")
	}
	if err := PasteDraft(f, "sample", func() bool { return true }, func() {}); err != nil {
		t.Fatal(err)
	}
	WaitIdle()
	if _, ok := ReadFillText(f); ok {
		t.Fatal("还原不能使原本的临时内容可用")
	}
}
