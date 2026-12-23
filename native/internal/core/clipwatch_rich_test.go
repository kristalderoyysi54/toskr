package core

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/png"
	"testing"

	"github.com/toskr/native/internal/macos"
)

// 监听带 <img> 的 HTML 一并交出（之前只读纯文本，图片只剩文件名）；无图 HTML 不带。
func TestClipWatcherPassesRichHTML(t *testing.T) {
	f := &fake{count: 1, front: macos.FrontApp{PID: 9, BundleID: "com.x"}}
	w := &ClipWatcher{Sys: f}
	w.Tick() // 首次只记基线
	f.count, f.items = 2, []macos.Item{{macos.TypeString: []byte("正文\nimage_1.png"), macos.TypeHTML: []byte(`<p>正文</p><img src="data:image/png;base64,AA">`)}}
	ev, ok := w.Tick()
	if !ok || ev.HTML == "" {
		t.Fatalf("应带上 HTML %+v", ev)
	}
	f.count, f.items = 3, []macos.Item{{macos.TypeString: []byte("纯字"), macos.TypeHTML: []byte(`<p>纯字</p>`)}}
	if ev, _ := w.Tick(); ev.HTML != "" {
		t.Fatal("无图 HTML 不走图文")
	}
}

// 剪贴板图片先按声明尺寸把关：小文件声明超大尺寸（解压炸弹）不解码。
func TestClipImageRejectsHugeDeclaredSize(t *testing.T) {
	var buf bytes.Buffer
	png.Encode(&buf, image.NewGray(image.Rect(0, 0, 1, 1)))
	b := buf.Bytes()
	binary.BigEndian.PutUint32(b[16:], 30000) // IHDR 宽高改成 3 万 × 3 万（解码会写 3.6 GB）
	binary.BigEndian.PutUint32(b[20:], 30000)
	binary.BigEndian.PutUint32(b[29:], crc32.ChecksumIEEE(b[12:29])) // 补正 IHDR 校验和：确保是尺寸把关拒的，不是 CRC 错
	if cfg, err := png.DecodeConfig(bytes.NewReader(b)); err != nil || cfg.Width != 30000 {
		t.Fatalf("构造的 PNG 头要能读出尺寸：%v", err)
	}
	if _, ok := ClipImage([]macos.Item{{macos.TypePNG: b}}); ok {
		t.Fatal("声明 9 亿像素的图片应在解码前拒绝")
	}
	buf.Reset()
	png.Encode(&buf, image.NewGray(image.Rect(0, 0, 40, 20)))
	if ev, ok := ClipImage([]macos.Item{{macos.TypePNG: buf.Bytes()}}); !ok || ev.W != 40 || ev.H != 20 {
		t.Fatalf("正常图片照收：%+v %v", ev, ok)
	}
}

// 访达复制文件：剪贴板里同时有文件名文字和图标位图，收到的应是文件地址。
func TestClipWatcherPrefersFiles(t *testing.T) {
	icon := pngOf(t, 3, 2)
	f := &fileSys{fake: fake{items: original(), count: 5, front: macos.FrontApp{PID: 9, BundleID: finderID}}}
	w := &ClipWatcher{Sys: f}
	w.Tick()
	f.paths = []string{"/tmp/a.pdf", "/tmp/b.pdf"}
	item := macos.Item{macos.TypeFileURL: []byte("file:///tmp/a.pdf"), macos.TypeString: []byte("a.pdf"), macos.TypePNG: icon}
	f.Write([]macos.Item{item}, false)
	ev, ok := w.Tick()
	if !ok || len(ev.Files) != 2 || ev.Text != "" || ev.PNG != nil {
		t.Fatalf("%v %+v", ok, ev)
	}
	f.front.BundleID = "com.chat"
	f.Write([]macos.Item{item}, false)
	if ev, _ = w.Tick(); len(ev.Files) != 2 || ev.PNG == nil {
		t.Fatalf("别的应用附带的位图要带上 %+v", ev)
	}
}

type fileSys struct {
	fake
	paths []string
}

func (f *fileSys) FilePaths() []string { return f.paths }

func pngOf(t *testing.T, w, h int) []byte {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// 编辑器没选文字时复制整行、只选了图片：前者按没选中处理，后者收图。两种都要还原原剪贴板。
func TestCaptureEmptySelectionAndImage(t *testing.T) {
	f := &itemSys{fake: fake{items: original(), count: 10, selKind: macos.SelEmpty}}
	mark := append([]byte{1, 0, 0, 0}, utf16le(`{"version":1,"isFromEmptySelection":true,"mode":"go"}`)...)
	f.copied = macos.Item{macos.TypeString: []byte("整行代码"), typeWebCustom: mark}
	if got, ok := Capture(f, macos.FrontApp{PID: 42}); ok || got.Text != "" {
		t.Fatalf("空选区不该收：%+v", got)
	}
	if s, _ := f.ReadString(); s != "用户原剪贴板" {
		t.Fatalf("没有还原：%q", s)
	}
	f.copied = macos.Item{macos.TypeString: []byte("选中的代码"), typeWebCustom: utf16le(`{"isFromEmptySelection":false}`)}
	if got, ok := Capture(f, macos.FrontApp{PID: 42}); !ok || got.Text != "选中的代码" {
		t.Fatalf("%v %+v", ok, got)
	}
	f.copied = macos.Item{macos.TypePNG: pngOf(t, 12, 8)}
	if got, ok := Capture(f, macos.FrontApp{PID: 42}); !ok || got.W != 12 || got.H != 8 || got.Text != "" {
		t.Fatalf("%v %+v", ok, got)
	}
	if s, _ := f.ReadString(); s != "用户原剪贴板" {
		t.Fatalf("没有还原：%q", s)
	}
}

type itemSys struct {
	fake
	copied macos.Item
}

func (f *itemSys) PostKey(k uint16, _ uint64) {
	if k == macos.KeyC {
		f.Write([]macos.Item{f.copied}, false)
	}
}
