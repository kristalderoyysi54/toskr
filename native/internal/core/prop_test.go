package core

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/png"
	"math/rand/v2"
	"runtime"
	"testing"

	"golang.org/x/image/tiff"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/proptest"
)

// 2026-12-05 修过的 bug 的属性测试（core 部分）。重放见 internal/proptest。

// pngDeclaring：只有文件头的 PNG，IHDR 声明 w × h（校验和补正，确保是被尺寸把关拒的）。
func pngDeclaring(t *testing.T, w, h int) []byte {
	var buf bytes.Buffer
	png.Encode(&buf, image.NewGray(image.Rect(0, 0, 1, 1)))
	b := buf.Bytes()
	binary.BigEndian.PutUint32(b[16:], uint32(w))
	binary.BigEndian.PutUint32(b[20:], uint32(h))
	binary.BigEndian.PutUint32(b[29:], crc32.ChecksumIEEE(b[12:29]))
	return b
}

// tiffDeclaring：1×1 的 TIFF，把宽高标签改成 LONG 型的 w × h。
func tiffDeclaring(t *testing.T, w, h int) []byte {
	var buf bytes.Buffer
	if err := tiff.Encode(&buf, image.NewGray(image.Rect(0, 0, 1, 1)), nil); err != nil {
		t.Fatal(err)
	}
	b := buf.Bytes()
	le := binary.LittleEndian
	if string(b[:2]) != "II" {
		t.Fatal("预期小端 TIFF")
	}
	ifd := int(le.Uint32(b[4:]))
	for i := range int(le.Uint16(b[ifd:])) {
		e := ifd + 2 + 12*i
		switch le.Uint16(b[e:]) {
		case 256, 257:
			v := w
			if le.Uint16(b[e:]) == 257 {
				v = h
			}
			le.PutUint16(b[e+2:], 4) // LONG
			le.PutUint32(b[e+4:], 1)
			le.PutUint32(b[e+8:], uint32(v))
		}
	}
	return b
}

// 性质：剪贴板里声明尺寸超过上限的 PNG / TIFF 一律不收，而且是在解码前拒的（拒的过程中分配不到 32MB）。
// （修前：不看尺寸直接解码，几十字节的文件声明 3 万 × 3 万就要分配几 GB）
func TestPropClipImageRejectsHugeBeforeDecode(t *testing.T) {
	proptest.Check(t, 200, func(t *testing.T, r *rand.Rand) {
		w := 1 + r.IntN(60000)
		h := 1 + r.IntN(60000)
		if w*h <= maxClipPixels {
			h = maxClipPixels/w + 1 + r.IntN(1000)
		}
		isTIFF := r.IntN(2) == 0
		raw, typ, cfgOf := pngDeclaring(t, w, h), macos.TypePNG, png.DecodeConfig
		if isTIFF {
			raw, typ, cfgOf = tiffDeclaring(t, w, h), TypeTIFF, tiff.DecodeConfig
		}
		if cfg, err := cfgOf(bytes.NewReader(raw)); err != nil || cfg.Width != w || cfg.Height != h {
			t.Fatalf("构造的文件头要读得出 %d×%d：%+v %v", w, h, cfg, err)
		}
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
		_, ok := ClipImage([]macos.Item{{typ: raw}})
		runtime.ReadMemStats(&m1)
		if ok {
			t.Fatalf("声明 %d×%d（TIFF=%v）应拒", w, h, isTIFF)
		}
		if d := m1.TotalAlloc - m0.TotalAlloc; d > 32<<20 {
			t.Fatalf("声明 %d×%d（TIFF=%v）拒之前分配了 %dMB：应在解码前拒", w, h, isTIFF, d>>20)
		}
	})
}

// 反面性质：尺寸正常的 PNG / TIFF 照收，宽高如实。
func TestPropClipImageAcceptsNormal(t *testing.T) {
	proptest.Check(t, 60, func(t *testing.T, r *rand.Rand) {
		w, h := 1+r.IntN(300), 1+r.IntN(300)
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		for i := range img.Pix {
			img.Pix[i] = byte(r.IntN(256))
		}
		var buf bytes.Buffer
		typ := macos.TypePNG
		if r.IntN(2) == 0 {
			typ = TypeTIFF
			tiff.Encode(&buf, img, nil)
		} else {
			png.Encode(&buf, img)
		}
		ev, ok := ClipImage([]macos.Item{{typ: buf.Bytes()}})
		if !ok || ev.W != w || ev.H != h {
			t.Fatalf("%d×%d（%s）应照收：%v %d×%d", w, h, typ, ok, ev.W, ev.H)
		}
	})
}

// keyFake：记下每次按键时的前台；第 driftAt 次按键（从 1 数）之后前台换成别的应用（driftAt = 0 不换）。
type keyFake struct {
	fake
	driftAt, n int
	keys       []struct {
		k     uint16
		front int32
	}
}

func (d *keyFake) PostKey(k uint16, flags uint64) {
	d.keys = append(d.keys, struct {
		k     uint16
		front int32
	}{k, d.front.PID})
	d.fake.PostKey(k, flags)
	d.n++
	if d.driftAt > 0 && d.n == d.driftAt {
		d.front = macos.FrontApp{PID: 7}
	}
}

// 性质：不管焦点在发送过程中哪一刻被抢走，⌘V 和回车都只落在目标应用上；被抢走就报失败（不标完成）、不回车。
// （修前：回车前不核对前台，粘贴后焦点漂到别的应用时回车落进那个应用）
func TestPropDeliverKeysOnlyReachTarget(t *testing.T) {
	proptest.Check(t, 200, func(t *testing.T, r *rand.Rand) {
		steps := make([]Step, 1+r.IntN(4))
		for i := range steps {
			if r.IntN(3) == 0 {
				steps[i] = Step{PNG: []byte{byte(i)}}
			} else {
				steps[i] = Step{Text: proptest.Str(r, 1+r.IntN(20), proptest.Alnum)}
			}
		}
		enter := r.IntN(2) == 0
		d := &keyFake{fake: fake{activateOK: true, items: original()}, driftAt: r.IntN(len(steps) + 2)}
		_, err := DeliverWith(d, macos.FrontApp{PID: 42}, Payload{Steps: steps}, Options{Enter: enter})
		WaitIdle()
		returned := false
		for _, k := range d.keys {
			if (k.k == macos.KeyV || k.k == KeyReturn) && k.front != 42 {
				t.Fatalf("按键 %d 落在 pid=%d（段数 %d，第 %d 次按键后漂走，回车=%v）", k.k, k.front, len(steps), d.driftAt, enter)
			}
			returned = returned || k.k == KeyReturn
		}
		// 漂走之后还有键要按才算被抢走：最后一段粘完、又不用回车时漂走，内容已全部落进目标
		drifted := d.driftAt > 0 && (d.driftAt < len(steps) || d.driftAt == len(steps) && enter)
		if drifted && err == nil {
			t.Fatalf("焦点被抢走（第 %d 次按键后，共 %d 段，回车=%v）应报失败", d.driftAt, len(steps), enter)
		}
		if !drifted && err != nil {
			t.Fatalf("没被抢走不该失败：%v", err)
		}
		if returned != (enter && !drifted) {
			t.Fatalf("回车=%v，实际按了回车=%v（漂走=%v）", enter, returned, drifted)
		}
	})
}

// lateFake：⌘C 之后第 lateAt 次读 changeCount 时目标应用才写进剪贴板（lateAt < 0 不写）；写入那一刻让剪贴板监听看一眼。
type lateFake struct {
	fake
	lateAt, reads int
	pressed       bool
	w             *ClipWatcher
	watched       []string
}

func (f *lateFake) PostKey(k uint16, flags uint64) {
	if k == macos.KeyC {
		f.pressed = true
		return
	}
	f.fake.PostKey(k, flags)
}

func (f *lateFake) ChangeCount() int {
	if f.pressed && f.lateAt >= 0 {
		f.reads++
		if f.reads-1 == f.lateAt {
			f.fake.Write([]macos.Item{{macos.TypeString: []byte("迟到的选中内容")}}, false)
			if ev, ok := f.w.Tick(); ok { // 监听自己也读 changeCount：reads 已先加，不会重入
				f.watched = append(f.watched, ev.Text)
			}
		}
	}
	return f.fake.ChangeCount()
}

// 性质：不管目标应用的复制多晚才到（宽限期内），捕获结束后用户原剪贴板都在，迟到的内容不被剪贴板监听收走；
// 在 copyWait 内到达的照常作为捕获结果。
// （修前：只等 350ms，之后才到的复制覆盖原剪贴板，并被监听收成一条历史）
func TestPropLateCopyRestoredNotIngested(t *testing.T) {
	polls := int(lateCopyGrace / copyPoll)
	proptest.Check(t, 200, func(t *testing.T, r *rand.Rand) {
		f := &lateFake{fake: fake{items: original(), count: 10, selKind: macos.SelEmpty}, lateAt: r.IntN(polls+20) - 5}
		f.w = &ClipWatcher{Sys: f}
		f.w.Tick() // 基线
		got, ok := Capture(f, macos.FrontApp{PID: 42})
		WaitIdle()
		inWait := f.lateAt >= 0 && f.lateAt < int(copyWait/copyPoll)
		if inWait && (!ok || got.Text != "迟到的选中内容") {
			t.Fatalf("copyWait 内到达（第 %d 次）应作为捕获结果：%+v %v", f.lateAt, got, ok)
		}
		if text, _ := f.ReadString(); f.lateAt >= 0 && f.lateAt < polls-2 && text != "用户原剪贴板" {
			t.Fatalf("第 %d 次读时才到的复制：原剪贴板应还原，实为 %q", f.lateAt, text)
		}
		if len(f.watched) > 0 {
			t.Fatalf("第 %d 次读时才到的复制被监听收走：%v", f.lateAt, f.watched)
		}
	})
}
