//go:build darwin

package core

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/toskr/native/internal/macos"
)

// liveSys：测试进程没有主循环，NSWorkspace 的前台应用不更新，改问 lsappinfo。
type liveSys struct{ Mac }

func (liveSys) Frontmost() (macos.FrontApp, bool) {
	asn, _ := exec.Command("lsappinfo", "front").Output()
	out, _ := exec.Command("lsappinfo", "info", "-only", "pid", strings.TrimSpace(string(asn))).Output()
	var pid int32
	if _, rest, ok := strings.Cut(string(out), "pid = "); ok {
		fmt.Sscan(rest, &pid)
	}
	return macos.FrontApp{PID: pid}, pid != 0
}

// TOSKR_KEY_TO=<pid>:<窗口号>[:<文字>] 时真机把一段文字贴进后台那扇窗口，再把键盘还给原来的应用；窗口前后应不变。
func TestKeyToLive(t *testing.T) {
	arg := strings.SplitN(os.Getenv("TOSKR_KEY_TO"), ":", 3)
	if len(arg) < 2 {
		t.Skip("真机检查：TOSKR_KEY_TO=<pid>:<窗口号>")
	}
	var pid int32
	var window uint32
	fmt.Sscan(arg[0], &pid)
	fmt.Sscan(arg[1], &window)
	text := "第一行 one\n第二行 two"
	if len(arg) == 3 {
		text = arg[2]
	}
	sys := liveSys{}
	from, ok := sys.Frontmost()
	old := macos.KeyWindow(from.PID)
	if !ok || old == 0 {
		t.Fatal("读不到前台窗口，借了就还不回去")
	}
	order := func() (ids []uint32) {
		for _, w := range macos.WindowStack() {
			if w.Layer == 0 {
				ids = append(ids, w.ID)
			}
		}
		return
	}
	before, at := order(), time.Now()
	check, err := DeliverWith(sys, macos.FrontApp{PID: pid}, Payload{Text: text}, Options{WindowID: window, Trace: t.Logf, Activate: func() {
		t.Logf("交出键盘 %d/%d → %d/%d：%v", from.PID, old, pid, window, macos.KeyTo(pid, window, from.PID, old))
	}})
	sys.Sleep(200 * time.Millisecond)
	macos.KeyTo(from.PID, old, pid, window)
	took := time.Since(at)
	sys.Sleep(400 * time.Millisecond)
	now, _ := sys.Frontmost()
	t.Logf("check=%s err=%v 用时=%v 前台 %d → %d，键盘窗口 %d → %d", check, err, took, from.PID, now.PID, old, macos.KeyWindow(from.PID))
	if after := order(); fmt.Sprint(after) != fmt.Sprint(before) {
		t.Errorf("窗口前后变了\n%v\n%v", before, after)
	}
	WaitIdle()
}
