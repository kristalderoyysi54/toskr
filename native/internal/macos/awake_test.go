//go:build darwin

package macos

import (
	"os"
	"testing"
	"time"

	"github.com/ebitengine/purego"
)

// 登记一条、读得到，撤掉就没有；被截图的那种不算在放视频。
func TestAwakeFor(t *testing.T) {
	pid := int32(os.Getpid())
	if video, call := AwakeFor(pid); video || call {
		t.Fatal("还没登记", video, call)
	}
	lib, err := purego.Dlopen("/System/Library/Frameworks/IOKit.framework/IOKit", purego.RTLD_NOW)
	if err != nil {
		t.Fatal(err)
	}
	var create func(kind uintptr, level uint32, name uintptr, id *uint32) int32
	var release func(id uint32) int32
	purego.RegisterLibFunc(&create, lib, "IOPMAssertionCreateWithName")
	purego.RegisterLibFunc(&release, lib, "IOPMAssertionRelease")
	for _, x := range []struct {
		kind, name  string
		video, call bool
	}{
		{"NoDisplaySleepAssertion", "Video Wake Lock", true, false},
		{"PreventUserIdleDisplaySleep", "正在播放", true, false},
		{"NoDisplaySleepAssertion", "Capturing", false, false},
		{"PreventUserIdleSystemSleep", "WebRTC has active PeerConnections", false, true},
		{"PreventUserIdleSystemSleep", "Playing audio", false, false},
	} {
		kind, name := cfString(x.kind), cfString(x.name)
		var id uint32
		if st := create(kind, 255, name, &id); st != 0 {
			t.Fatal("登记不上", st)
		}
		CFRelease(kind)
		CFRelease(name)
		start := time.Now()
		video, call := AwakeFor(pid)
		took := time.Since(start)
		release(id)
		if video != x.video || call != x.call {
			t.Errorf("%s「%s」：视频=%v 通话=%v", x.kind, x.name, video, call)
		}
		if took > 50*time.Millisecond { // 在界面线程上每 30 秒读一次
			t.Errorf("读一次用了 %v", took)
		}
	}
	if video, call := AwakeFor(pid); video || call {
		t.Fatal("撤掉之后不该还在", video, call)
	}
}

func TestAppCategory(t *testing.T) {
	if got := AppCategory("com.apple.MobileSMS"); got != "social-networking" {
		t.Errorf("信息 %q", got)
	}
	if got := AppCategory("com.example.none"); got != "" {
		t.Errorf("没装的 %q", got)
	}
}
