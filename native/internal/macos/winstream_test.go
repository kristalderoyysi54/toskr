//go:build darwin

package macos

import (
	"errors"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// 不需要录屏授权的部分：取流的配置、带显存画面的样本连同一次引用交给接收方、收流之后迟到的样本不再送达、系统停流的原因怎么归类。
func TestWindowStreamPlumbing(t *testing.T) {
	if err := loadWinStream(); err != nil {
		t.Skipf("ScreenCaptureKit 不可用：%v", err)
	}
	withPool(func() {
		c := windowStreamConfig(640, 400, 30)
		defer c.Send(sel("release"))
		if w, h := objc.Send[uint](c, sel("width")), objc.Send[uint](c, sel("height")); w != 640 || h != 400 {
			t.Errorf("取流大小 %d×%d", w, h)
		}
		if f := objc.Send[uint32](c, sel("pixelFormat")); f != 0x42475241 {
			t.Errorf("像素格式 %#x，画图只收 BGRA", f)
		}
		if m := objc.Send[cmTime](c, sel("minimumFrameInterval")); m.Value != 1 || m.Timescale != 30 {
			t.Errorf("帧间隔 %+v", m)
		}
		if objc.Send[bool](c, sel("showsCursor")) {
			t.Error("画面里不该有光标")
		}

		for code, refused := range map[int]bool{-3801: true, -3817: true, -3815: false, -3821: false} {
			e := class("NSError").Send(sel("errorWithDomain:code:userInfo:"), nsString("SCStreamErrorDomain"), code, 0)
			if err := streamError(e); err == nil || errors.Is(err, ErrStreamRefused) != refused {
				t.Errorf("错误 %d 归类成 %v", code, err)
			}
		}
	})

	var (
		cvCreate func(alloc, w, h uintptr, format uint32, attrs uintptr, out *uintptr) int32
		cmFmt    func(alloc, pb uintptr, out *uintptr) int32
		cmSample func(alloc, pb, fmtDesc uintptr, timing *[3]cmTime, out *uintptr) int32
		cm, _    = purego.Dlopen("/System/Library/Frameworks/CoreMedia.framework/CoreMedia", purego.RTLD_NOW)
		cv, _    = purego.Dlopen("/System/Library/Frameworks/CoreVideo.framework/CoreVideo", purego.RTLD_NOW)
	)
	purego.RegisterLibFunc(&cvCreate, cv, "CVPixelBufferCreate")
	purego.RegisterLibFunc(&cmFmt, cm, "CMVideoFormatDescriptionCreateForImageBuffer")
	purego.RegisterLibFunc(&cmSample, cm, "CMSampleBufferCreateReadyWithImageBuffer")
	sample := func(attrs uintptr) (sb uintptr) {
		var pb, fd uintptr
		if cvCreate(0, 64, 40, 0x42475241, attrs, &pb) != 0 || cmFmt(0, pb, &fd) != 0 {
			t.Fatal("造不出画面")
		}
		defer CFRelease(pb)
		defer CFRelease(fd)
		if cmSample(0, pb, fd, &[3]cmTime{{Value: 1, Timescale: 30, Flags: 1}, {Timescale: 30, Flags: 1}, {}}, &sb) != 0 {
			t.Fatal("造不出样本")
		}
		return sb
	}
	withPool(func() {
		attrs := class("NSDictionary").Send(sel("dictionaryWithObject:forKey:"), class("NSDictionary").Send(sel("dictionary")), objc.ID(deref(cv, "kCVPixelBufferIOSurfacePropertiesKey")))
		onGPU, plain := sample(uintptr(attrs)), sample(0)
		defer CFRelease(onGPU)
		defer CFRelease(plain)

		var got []uintptr
		sink := objc.ID(winSinkCl).Send(sel("alloc")).Send(sel("init"))
		defer sink.Send(sel("release"))
		winSinks.Store(sink, &winSink{frame: func(s uintptr) { got = append(got, s) }})
		deliver := func(sb uintptr, kind int) {
			sink.Send(sel("stream:didOutputSampleBuffer:ofType:"), objc.ID(0), sb, kind)
		}
		deliver(plain, 0) // 不在显存里的画不了
		deliver(onGPU, 1) // 声音
		if len(got) != 0 {
			t.Fatalf("不该送达：%v", got)
		}
		deliver(onGPU, 0)
		if len(got) != 1 || got[0] == 0 {
			t.Fatalf("画面没有送达：%v", got)
		}
		CFRelease(got[0]) // 接手的那次引用
		winSinks.Delete(sink)
		deliver(onGPU, 0)
		if len(got) != 1 {
			t.Error("收流之后迟到的样本又送达了")
		}
	})
}
