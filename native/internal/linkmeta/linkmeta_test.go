package linkmeta

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func TestDetect(t *testing.T) {
	for in, want := range map[string]string{
		"https://a.com/x":          "https://a.com/x",
		"  http://a.com  ":         "http://a.com",
		"github.com/egoist/x":      "https://github.com/egoist/x",
		"www.example.cn:8080/a":    "https://www.example.cn:8080/a",
		"README.md":                "",
		"com.apple.Terminal":       "",
		"package.json":             "",
		"看 https://a.com":          "",
		"example.com":              "https://example.com",
		"baidu.cn":                 "https://baidu.cn",
		"linear.app/team/x":        "https://linear.app/team/x",
		"go.dev:443":               "https://go.dev:443",
		"www.go.dev":               "https://www.go.dev",
		"https://go.dev":           "https://go.dev",
		"deploy.sh":                "",
		"Toskr.app":                "",
		"libfoo.so":                "",
		"socket.io":                "",
		"com.toskr.app":            "",
		"com.toskr.native.cn":      "",
		"com.toskr.app/v1":         "",
		"Toskr.app/Contents/MacOS": "",
		"https://a.com b":          "",
	} {
		if got := Detect(in); got != want {
			t.Errorf("Detect(%q)=%q want %q", in, got, want)
		}
	}
}

// 同 Tauri linkmeta.rs 的六条用例。
func TestExtract(t *testing.T) {
	title, _ := Extract(`<html><head><title>后备标题</title>
		<meta property="og:title" content="JS 接入指南_抖音开放平台"/></head></html>`, "https://developer.open-douyin.com/docs/x")
	if title != "JS 接入指南_抖音开放平台" {
		t.Fatal(title)
	}
	if title, _ = Extract("<HTML><HEAD><TITLE>A &amp; B &lt;C&gt;</TITLE></HEAD>", "https://example.com"); title != "A & B <C>" {
		t.Fatal(title)
	}
	if _, icon := Extract(`<link rel="shortcut icon" href="/static/fav.png">`, "https://a.com/docs/page"); icon != "https://a.com/static/fav.png" {
		t.Fatal(icon)
	}
	if title, icon := Extract("<html></html>", "https://a.com/docs/page"); icon != "https://a.com/favicon.ico" || title != "" {
		t.Fatal(icon, title)
	}
	if _, icon := Extract(`<link rel="apple-touch-icon" href="/touch.png"><link rel="icon" href="//cdn.a.com/fav.svg">`, "https://a.com"); icon != "https://cdn.a.com/fav.svg" {
		t.Fatal(icon)
	}
	if title, _ = Extract(`<meta property="og:title" data-content="假的" content="真的">`, "https://a.com"); title != "真的" {
		t.Fatal(title)
	}
}

func TestPublic(t *testing.T) {
	for _, s := range []string{"127.0.0.1", "10.0.0.1", "169.254.169.254", "100.64.0.1", "0.0.0.0", "224.0.0.1", "::1", "::ffff:127.0.0.1", "64:ff9b::7f00:1", "2001:db8::1", "192.168.1.1", "198.18.0.1", "fd00::1"} {
		if Public(netip.MustParseAddr(s)) {
			t.Errorf("%s 不应算公网", s)
		}
	}
	for _, s := range []string{"8.8.8.8", "1.1.1.1", "2606:4700::1111"} {
		if !Public(netip.MustParseAddr(s)) {
			t.Errorf("%s 应算公网", s)
		}
	}
}

func pngBytes(w, h int) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 200
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

func ico(frames ...[]byte) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, [3]uint16{0, 1, uint16(len(frames))})
	off := 6 + 16*len(frames)
	for i, f := range frames {
		sz := byte(16 * (i + 1))
		b.Write([]byte{sz, sz, 0, 0, 1, 0, 32, 0})
		_ = binary.Write(&b, binary.LittleEndian, [2]uint32{uint32(len(f)), uint32(off)})
		off += len(f)
	}
	for _, f := range frames {
		b.Write(f)
	}
	return b.Bytes()
}

// 32 位 BMP 帧（无文件头、高度为两倍），自下而上 BGRA。
func bmpFrame(w, h int, c color.NRGBA) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, struct {
		Size          uint32
		W, H          int32
		Planes, Bpp   uint16
		Comp, ImgSize uint32
		XR, YR        int32
		Used, Imp     uint32
	}{40, int32(w), int32(2 * h), 1, 32, 0, 0, 0, 0, 0, 0})
	for i := 0; i < w*h; i++ {
		b.Write([]byte{c.B, c.G, c.R, c.A})
	}
	b.Write(make([]byte, h*((w+31)/32*4))) // AND 掩码
	return b.Bytes()
}

// icoFrame 按像素函数造 BMP 帧（32 或 24 位，自下而上，行按 4 字节对齐）；masked 为真的像素在 AND 掩码里置 1（透明）。
func icoFrame(w, h int, bpp uint16, px func(x, y int) color.NRGBA, masked func(x, y int) bool) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, struct {
		Size          uint32
		W, H          int32
		Planes, Bpp   uint16
		Comp, ImgSize uint32
		XR, YR        int32
		Used, Imp     uint32
	}{40, int32(w), int32(2 * h), 1, bpp, 0, 0, 0, 0, 0, 0})
	xs, ms := (w*int(bpp)+31)/32*4, (w+31)/32*4
	for y := h - 1; y >= 0; y-- {
		row := make([]byte, xs)
		for x := 0; x < w; x++ {
			c := px(x, y)
			if bpp == 32 {
				copy(row[4*x:], []byte{c.B, c.G, c.R, c.A})
			} else {
				copy(row[3*x:], []byte{c.B, c.G, c.R})
			}
		}
		b.Write(row)
	}
	for y := h - 1; y >= 0; y-- {
		row := make([]byte, ms)
		for x := 0; x < w; x++ {
			if masked(x, y) {
				row[x/8] |= 0x80 >> (x % 8)
			}
		}
		b.Write(row)
	}
	return b.Bytes()
}

// ICO 的 BMP 帧是 40 字节信息头，x/image/bmp 对它一律当不透明：32 位帧的 alpha、低位帧的 AND 掩码都得自己补，
// 否则透明角变成黑角（Google 账号页 favicon.ico 实例，用户 2026-12-02）。
func TestDecodeIconTransparency(t *testing.T) {
	corner := func(x, y int) bool { return (x < 2 || x > 13) && (y < 2 || y > 13) }
	alphaAt := func(img image.Image, x, y int) uint32 { _, _, _, a := img.At(x, y).RGBA(); return a >> 8 }
	red := color.NRGBA{R: 255, A: 255}
	none := func(x, y int) bool { return false }
	cases := []struct {
		name  string
		frame []byte
	}{
		{"32 位 alpha", icoFrame(16, 16, 32, func(x, y int) color.NRGBA {
			if corner(x, y) {
				return color.NRGBA{}
			}
			return red
		}, none)},
		{"32 位 alpha 全零退回掩码", icoFrame(16, 16, 32, func(x, y int) color.NRGBA { return color.NRGBA{R: 255} }, corner)},
		{"24 位掩码", icoFrame(16, 16, 24, func(x, y int) color.NRGBA { return red }, corner)},
	}
	for _, tc := range cases {
		img, err := DecodeIcon(ico(tc.frame))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if a := alphaAt(img, 0, 0); a != 0 {
			t.Errorf("%s: 左上角应透明，alpha=%d", tc.name, a)
		}
		if a := alphaAt(img, 15, 0); a != 0 { // 右上角：自下而上的行序也要对
			t.Errorf("%s: 右上角应透明，alpha=%d", tc.name, a)
		}
		if r, _, _, a := img.At(8, 8).RGBA(); a>>8 != 255 || r>>8 != 255 {
			t.Errorf("%s: 中心应为不透明红 %v", tc.name, img.At(8, 8))
		}
	}
}

func TestDecodeIcon(t *testing.T) {
	img, err := DecodeIcon(ico(pngBytes(16, 16), pngBytes(32, 32)))
	if err != nil || img.Bounds().Dx() != 32 {
		t.Fatalf("ICO 取最大 PNG 帧 %v %v", err, img)
	}
	img, err = DecodeIcon(ico(bmpFrame(16, 16, color.NRGBA{R: 255, A: 255})))
	if err != nil || img.Bounds().Dx() != 16 || img.Bounds().Dy() != 16 {
		t.Fatalf("ICO BMP 帧 %v %v", err, img)
	}
	if r, _, _, _ := img.At(3, 3).RGBA(); r>>8 != 255 {
		t.Fatalf("BMP 颜色错 %v", img.At(3, 3))
	}
	if _, err = DecodeIcon([]byte("\xef\xbb\xbf <svg xmlns=…>")); err == nil {
		t.Fatal("SVG 应报不支持")
	}
	src, _ := png.Decode(bytes.NewReader(pngBytes(200, 100)))
	u, err := PNGDataURL(src)
	if err != nil || !strings.HasPrefix(u, "data:image/png;base64,") {
		t.Fatal(err)
	}
}

// 本机回环地址：自动抓取一律拒绝；手动放行本 origin 后可抓，重定向到别的内网 origin 仍拒绝。
func TestFetchPrivateGuard(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "<title>别处</title>") }))
	defer other.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/jump":
			http.Redirect(w, r, other.URL, http.StatusFound)
		case "/big":
			w.Write(bytes.Repeat([]byte("x"), maxPage+10))
		case "/fav.png":
			w.Write(pngBytes(128, 128))
		default:
			fmt.Fprint(w, `<title>本地页</title><link rel="icon" href="/fav.png">`)
		}
	}))
	defer srv.Close()
	ctx := context.Background()
	if _, err := Fetch(ctx, srv.URL, ""); !errors.Is(err, ErrPrivate) {
		t.Fatalf("自动抓取应拒绝内网 %v", err)
	}
	m, err := Fetch(ctx, srv.URL+"/page", Origin(srv.URL))
	if err != nil || m.Title != "本地页" || !strings.HasPrefix(m.Icon, "data:image/png;base64,") {
		t.Fatalf("放行本 origin 后应抓到 %v %+v", err, m)
	}
	if _, err := Fetch(ctx, srv.URL+"/jump", Origin(srv.URL)); !errors.Is(err, ErrPrivate) {
		t.Fatalf("重定向到别的内网 origin 应拒绝 %v", err)
	}
	if _, err := Fetch(ctx, srv.URL+"/big", Origin(srv.URL)); err == nil || !strings.Contains(err.Error(), "过大") {
		t.Fatalf("超限应报过大 %v", err)
	}
	if _, err := Fetch(ctx, "ftp://a.com", ""); err == nil {
		t.Fatal("非 http(s) 应拒绝")
	}
}

// 增强模式代理（fake-ip）：域名只解析到 198.18/15 且有本机系统代理时经代理抓取；没有代理、IP 字面量、本地后缀一律拒绝。
func TestFetchViaFakeIPProxy(t *testing.T) {
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Host != "example.com" { // 经代理的请求行是绝对 URL
			http.Error(w, "bad", 400)
			return
		}
		fmt.Fprint(w, "<title>经代理</title>")
	}))
	defer proxy.Close()
	oldL, oldP := lookup, SystemProxy
	defer func() { lookup, SystemProxy = oldL, oldP }()
	lookup = func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("198.18.0.7")}, nil
	}
	SystemProxy = func() string { return strings.TrimPrefix(proxy.URL, "http://") }
	m, err := Fetch(context.Background(), "http://example.com/", "")
	if err != nil || m.Title != "经代理" {
		t.Fatalf("fake-ip 应经系统代理 %v %+v", err, m)
	}
	for _, u := range []string{"http://198.18.0.7/", "http://printer.local/"} {
		if _, err := Fetch(context.Background(), u, ""); !errors.Is(err, ErrPrivate) {
			t.Fatalf("%s 应拒绝 %v", u, err)
		}
	}
	SystemProxy = func() string { return "" }
	if _, err := Fetch(context.Background(), "http://example.com/", ""); !errors.Is(err, ErrPrivate) {
		t.Fatalf("没有系统代理时 fake-ip 应拒绝 %v", err)
	}
}

func TestFetchBytesRejectsSpecialAddresses(t *testing.T) {
	for _, src := range []string{"http://100.64.1.1/a.png", "http://198.18.0.5/a.png", "http://127.0.0.1/a.png", "http://[::ffff:192.168.1.1]/a.png", "http://printer.local/a.png"} {
		if _, err := FetchBytes(context.Background(), src, 1<<20, nil); !errors.Is(err, ErrPrivate) {
			t.Errorf("%s 应在拨号前以 ErrPrivate 拒绝：%v", src, err)
		}
	}
}

// 图标来自任意网页：ICO 里的帧也要先看尺寸再解码。几十字节就能声称几亿像素，按声称的大小分配会把内存打满。
func TestDecodeIconRejectsHugeICOFrames(t *testing.T) {
	huge := pngBytes(1, 1)
	binary.BigEndian.PutUint32(huge[16:], 30000)
	binary.BigEndian.PutUint32(huge[20:], 30000)
	binary.BigEndian.PutUint32(huge[29:], crc32.ChecksumIEEE(huge[12:29]))
	dib := bmpFrame(1, 1, color.NRGBA{A: 255})
	binary.LittleEndian.PutUint32(dib[4:], 30000)
	binary.LittleEndian.PutUint32(dib[8:], 60000)
	for name, frame := range map[string][]byte{"PNG 帧": huge, "BMP 帧": dib} {
		if _, err := DecodeIcon(ico(frame)); err == nil || err.Error() != "图标尺寸超限" {
			t.Errorf("%s：应按尺寸拒绝，得 %v", name, err)
		}
	}
}
