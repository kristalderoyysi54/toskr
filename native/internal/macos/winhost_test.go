//go:build darwin

package macos

import (
	"errors"
	"math"
	"os"
	"testing"
)

// 叠放顺序与窗口列表只读窗口服务器：有图形会话就该列得出东西，且列表里的窗口都查得到归属、都在屏上。
func TestWindowStackAndList(t *testing.T) {
	stack := WindowStack()
	if len(stack) == 0 {
		t.Skip("没有图形会话")
	}
	seen, shelved := map[uint32]bool{}, map[uint32]bool{}
	for _, w := range stack {
		shelved[w.ID] = w.Shelved
		if seen[w.ID] {
			t.Fatalf("叠放顺序里窗口 %d 出现两次", w.ID)
		}
		seen[w.ID] = true
	}
	// 两次查询之间屏上的真实窗口可能关掉、隐藏或新开：查不到的跳过，只核对还在的
	for _, w := range Windows() {
		pid, ok := WindowOwner(w.ID)
		if !ok || !WindowOnScreen(w.ID) || !seen[w.ID] {
			continue
		}
		if pid != w.PID {
			t.Fatalf("窗口 %d 归属 %d，列表里是 %d", w.ID, pid, w.PID)
		}
		if (w.Frame.W < winMinW || w.Frame.H < winMinH) && !shelved[w.ID] || w.PID == int32(os.Getpid()) { // 台前调度左侧的缩略图除外
			t.Fatalf("窗口 %d 不该进列表：%+v", w.ID, w)
		}
	}
	if _, ok := WindowOwner(0xFFFFFFF0); ok {
		t.Fatal("不存在的窗口号不应查到归属")
	}
	if WindowOnScreen(0xFFFFFFF0) {
		t.Fatal("不存在的窗口号不应在屏上")
	}
	if _, err := WindowFrame(0xFFFFFFF0); !errors.Is(err, ErrNoWindow) && !errors.Is(err, ErrNotTrusted) {
		t.Fatalf("不存在的窗口应报不存在（或没有授权），得到 %v", err)
	}
}

// 实机核对读写位置（TOSKR_WINHOST_LIVE=1 才跑，需辅助功能授权）：读到的位置与窗口服务器一致；
// 把窗口「设回它现在的位置」应原样返回——走了写入通路，又不挪动任何窗口。
func TestWindowFrameRoundTripLive(t *testing.T) {
	if os.Getenv("TOSKR_WINHOST_LIVE") != "1" {
		t.Skip("设 TOSKR_WINHOST_LIVE=1 才跑")
	}
	if !AXTrusted(false) {
		t.Skip("没有辅助功能授权")
	}
	near := func(a, b Rect) bool {
		return math.Max(math.Max(math.Abs(a.X-b.X), math.Abs(a.Y-b.Y)), math.Max(math.Abs(a.W-b.W), math.Abs(a.H-b.H))) <= 1
	}
	wins := Windows()
	if len(wins) == 0 {
		t.Skip("屏上没有别的应用的标准窗口")
	}
	checked := 0
	for _, w := range wins {
		got, err := WindowFrame(w.ID)
		if errors.Is(err, ErrWindowBusy) {
			continue
		}
		if err != nil || !near(got, w.Frame) {
			t.Fatalf("%s 窗口 %d：辅助功能读到 %+v err=%v，窗口服务器是 %+v", w.App, w.ID, got, err, w.Frame)
		}
		back, err := SetWindowFrame(w.ID, got)
		if errors.Is(err, ErrWindowBusy) {
			continue
		}
		if err != nil || !near(back, got) {
			t.Fatalf("%s 窗口 %d：设回原位后是 %+v err=%v，原来是 %+v", w.App, w.ID, back, err, got)
		}
		ForgetWindow(w.ID)
		checked++
		t.Logf("%s 窗口 %d 标题长 %d：位置读写一致 %+v", w.App, w.ID, len([]rune(w.Title)), got)
		break // 一个窗口就够：不去碰屏上其余窗口
	}
	if checked == 0 {
		t.Skip("列出的窗口都没有答复")
	}
}
