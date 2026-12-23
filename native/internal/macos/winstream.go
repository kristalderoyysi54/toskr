//go:build darwin

package macos

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// 连续取一扇窗口的画面（小窗用）。按窗口号取，不按屏幕矩形：被别的窗口盖住、挪到别的屏都照样有，不含它外面的阴影。
// 画面是显存里的 IOSurface，不经过 CPU，交给 native.Texture 直接画。取流期间菜单栏的录屏紫点一直亮着。

// StreamStatus 是一次取样的状态（SCFrameStatus）。
type StreamStatus int

const (
	StreamComplete  StreamStatus = iota // 有新画面
	StreamIdle                          // 画面没变
	StreamBlank                         // 屏幕熄了
	StreamSuspended                     // 系统暂停更新
	StreamStarted
	StreamStopped
)

// ErrStreamRefused：用户在菜单栏里停掉了取画面，或没给授权。
var ErrStreamRefused = errors.New("用户停止了取画面")

var (
	winStreamOnce sync.Once
	winStreamErr  error
	winSinkCl     objc.Class
	winSinks      sync.Map // 接收对象（objc.ID）→ *winSink

	cvPixelBufferGetIOSurface   func(pb uintptr) uintptr
	cmSampleBufferGetAttachment func(sb uintptr, create bool) uintptr
	kSCStreamFrameInfoStatus    uintptr
)

// winSink 是一条流的回调，都在系统的取帧线程上调用。
type winSink struct {
	frame   func(surface uintptr) // 接手 surface 的一次引用
	status  func(StreamStatus)    // 可为 nil
	stopped func(error)           // 系统停掉了这条流：窗口关了、用户在菜单栏里停了、授权撤了
}

func loadWinStream() error {
	if err := loadSCK(); err != nil {
		return err
	}
	winStreamOnce.Do(func() {
		cv, err := purego.Dlopen("/System/Library/Frameworks/CoreVideo.framework/CoreVideo", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			winStreamErr = err
			return
		}
		cm, err := purego.Dlopen("/System/Library/Frameworks/CoreMedia.framework/CoreMedia", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			winStreamErr = err
			return
		}
		sck, err := purego.Dlopen("/System/Library/Frameworks/ScreenCaptureKit.framework/ScreenCaptureKit", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			winStreamErr = err
			return
		}
		purego.RegisterLibFunc(&cvPixelBufferGetIOSurface, cv, "CVPixelBufferGetIOSurface")
		purego.RegisterLibFunc(&cmSampleBufferGetAttachment, cm, "CMSampleBufferGetSampleAttachmentsArray")
		kSCStreamFrameInfoStatus = deref(sck, "SCStreamFrameInfoStatus")

		var protos []*objc.Protocol
		for _, name := range []string{"SCStreamOutput", "SCStreamDelegate"} {
			if p := objc.GetProtocol(name); p != nil {
				protos = append(protos, p)
			}
		}
		winSinkCl, winStreamErr = objc.RegisterClass("ToskrWindowFrameSink", objc.GetClass("NSObject"), protos, nil, []objc.MethodDef{
			{Cmd: sel("stream:didOutputSampleBuffer:ofType:"), Fn: winDidOutput},
			{Cmd: sel("stream:didStopWithError:"), Fn: winDidStop},
		})
	})
	return winStreamErr
}

func winDidOutput(self objc.ID, _ objc.SEL, _ objc.ID, sample objc.ID, kind int) {
	v, ok := winSinks.Load(self)
	if !ok || kind != 0 { // 0 = SCStreamOutputTypeScreen
		return
	}
	s := v.(*winSink)
	if s.status != nil {
		if st, ok := sampleStatus(uintptr(sample)); ok {
			s.status(st)
		}
	}
	pb := cmSampleBufferGetImageBuffer(uintptr(sample)) // 画面没变时的「空闲」样本不带像素
	if pb == 0 {
		return
	}
	if surface := cvPixelBufferGetIOSurface(pb); surface != 0 {
		s.frame(CFRetain(surface))
	}
}

func winDidStop(self objc.ID, _ objc.SEL, _ objc.ID, nsErr objc.ID) {
	if v, ok := winSinks.Load(self); ok {
		v.(*winSink).stopped(streamError(nsErr))
	}
}

func streamError(nsErr objc.ID) error {
	err := errors.New(nsErrorText(nsErr))
	if nsErr != 0 {
		if code := objc.Send[int](nsErr, sel("code")); code == -3801 || code == -3817 { // SCStreamErrorUserDeclined、SCStreamErrorUserStopped
			return fmt.Errorf("%w：%v", ErrStreamRefused, err)
		}
	}
	return err
}

func sampleStatus(sample uintptr) (StreamStatus, bool) {
	arr := cmSampleBufferGetAttachment(sample, false)
	if arr == 0 || cfArrayGetCount(arr) == 0 {
		return 0, false
	}
	var v int32
	n := cfDictionaryGetValue(cfArrayGetValueAtIndex(arr, 0), kSCStreamFrameInfoStatus)
	return StreamStatus(v), n != 0 && cfNumberGetValue(n, 3, unsafe.Pointer(&v)) // kCFNumberSInt32Type
}

// WindowStream 是一条正在取画面的流。
type WindowStream struct {
	stream, sink, filter, config objc.ID
	queue                        uintptr
}

// StartWindowStream 开始连续取窗口 id 的画面，缩放到 pw×ph 像素、每秒最多 fps 帧（需屏幕录制权限与 macOS 14+）。
// 会等系统答复（列窗口、启动各最多 3 秒），不在界面线程调。
func StartWindowStream(id uint32, pw, ph, fps int, frame func(surface uintptr), status func(StreamStatus), stopped func(error)) (*WindowStream, error) {
	if err := loadWinStream(); err != nil {
		return nil, err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var s *WindowStream
	var err error
	withPool(func() { s, err = startWindowStream(id, pw, ph, fps, &winSink{frame, status, stopped}) })
	return s, err
}

func startWindowStream(id uint32, pw, ph, fps int, sink *winSink) (*WindowStream, error) {
	content, err := sckShareableContent(false) // 含别的桌面、最小化着的窗口
	if err != nil {
		return nil, err
	}
	defer content.Send(sel("release"))
	var win objc.ID
	windows := content.Send(sel("windows"))
	for i, n := 0, objc.Send[int](windows, sel("count")); i < n; i++ {
		w := windows.Send(sel("objectAtIndex:"), i)
		if objc.Send[uint32](w, sel("windowID")) == id {
			win = w
			break
		}
	}
	if win == 0 {
		return nil, ErrNoWindow
	}
	s := &WindowStream{}
	ok := false
	defer func() {
		if !ok {
			s.release()
		}
	}()
	if s.filter = class("SCContentFilter").Send(sel("alloc")).Send(sel("initWithDesktopIndependentWindow:"), win); s.filter == 0 {
		return nil, errors.New("SCContentFilter 创建失败")
	}
	s.config = windowStreamConfig(pw, ph, fps)
	s.sink = objc.ID(winSinkCl).Send(sel("alloc")).Send(sel("init"))
	winSinks.Store(s.sink, sink)
	if s.stream = class("SCStream").Send(sel("alloc")).Send(sel("initWithFilter:configuration:delegate:"), s.filter, s.config, s.sink); s.stream == 0 {
		return nil, errors.New("SCStream 创建失败")
	}
	s.queue = dispatchQueueCreate("com.toskr.winstream", 0)
	var nsErr objc.ID
	if !objc.Send[bool](s.stream, sel("addStreamOutput:type:sampleHandlerQueue:error:"), s.sink, 0, s.queue, &nsErr) {
		return nil, fmt.Errorf("addStreamOutput 失败：%s", nsErrorText(nsErr))
	}
	if err := sckWaitErr(s.stream, "startCaptureWithCompletionHandler:"); err != nil {
		return nil, fmt.Errorf("SCStream 启动失败：%w", err)
	}
	ok = true
	return s, nil
}

func windowStreamConfig(pw, ph, fps int) objc.ID {
	const bgra = 0x42475241 // kCVPixelFormatType_32BGRA：native.Texture 只收这一种
	c := class("SCStreamConfiguration").Send(sel("alloc")).Send(sel("init"))
	c.Send(sel("setWidth:"), uint(max(pw, 2)))
	c.Send(sel("setHeight:"), uint(max(ph, 2)))
	c.Send(sel("setScalesToFit:"), true) // 窗口比小窗小时也放大到铺满
	c.Send(sel("setShowsCursor:"), false)
	c.Send(sel("setIgnoreShadowsSingleWindow:"), true)
	c.Send(sel("setIgnoreGlobalClipSingleWindow:"), true) // 有一半在屏幕外也取整扇
	c.Send(sel("setPixelFormat:"), uint32(bgra))
	c.Send(sel("setColorSpaceName:"), kCGColorSpaceSRGB)
	c.Send(sel("setMinimumFrameInterval:"), cmTime{Value: 1, Timescale: int32(max(fps, 1)), Flags: 1})
	return c
}

// Resize 换取流的像素大小和帧率，不断流。会等系统答复，不在界面线程调。
func (s *WindowStream) Resize(pw, ph, fps int) error {
	if s == nil || s.stream == 0 {
		return ErrNoWindow
	}
	var err error
	withPool(func() {
		c := windowStreamConfig(pw, ph, fps)
		if err = sckWaitErr(s.stream, "updateConfiguration:completionHandler:", c); err != nil {
			c.Send(sel("release"))
			return
		}
		s.config.Send(sel("release"))
		s.config = c
	})
	return err
}

// Close 停止取画面并释放（等停止回调最多 3 秒），之后不再有回调。不在取帧线程里调。
func (s *WindowStream) Close() {
	if s == nil || s.stream == 0 {
		return
	}
	winSinks.Delete(s.sink) // 迟到的回调找不到接收方就直接返回
	_ = sckWaitErr(s.stream, "stopCaptureWithCompletionHandler:")
	s.release()
}

func (s *WindowStream) release() {
	if s.sink != 0 {
		winSinks.Delete(s.sink)
	}
	for _, o := range []objc.ID{s.stream, s.sink, s.config, s.filter} {
		if o != 0 {
			o.Send(sel("release"))
		}
	}
	if s.queue != 0 {
		dispatchRelease(s.queue)
	}
	*s = WindowStream{}
}
