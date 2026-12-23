package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/toskr/native/internal/macos"
)

// runShareCheck（开发用）：核对「共享屏幕时蒙上」认不认得出来。TOSKR_SHARE_CHECK=<报告文件> 启动应用：自己取屏幕左上角 64×64 的
// 连续画面 3 秒，记下系统的看屏标志什么时候翻，写完就退出——不开窗口、不碰数据。画面不看也不存。
// go test 的进程没有录屏授权，只能在已授权的应用里跑。正式版不响应。
func runShareCheck(out string) {
	var b strings.Builder
	start := time.Now()
	line := func(f string, args ...any) {
		fmt.Fprintf(&b, "%5dms "+f+"\n", append([]any{time.Since(start).Milliseconds()}, args...)...)
	}
	defer func() { _ = os.WriteFile(out, []byte(b.String()), 0o600) }()
	was := macos.ScreenWatched()
	line("录屏授权=%v 看屏=%v", macos.ScreenCaptureAllowed(), was)
	watch := func(d time.Duration) {
		for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			if on := macos.ScreenWatched(); on != was {
				was = on
				line("看屏=%v", on)
			}
		}
	}
	watch(500 * time.Millisecond)
	s, err := macos.StartRegionStream(0, 0, 64, 64)
	line("开始取画面 err=%v", err)
	if err != nil {
		return
	}
	watch(3 * time.Second)
	s.Close()
	line("停止取画面")
	watch(3 * time.Second)
	line("结束")
}
