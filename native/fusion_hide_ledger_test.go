package main

import (
	"os"
	"slices"
	"testing"
)

// hookHideHost：每次请应用隐藏之前先调 before。
type hookHideHost struct {
	*fakeFuseHost
	before func()
}

func (h hookHideHost) HideApp(pid int32) {
	h.before()
	h.fakeFuseHost.HideApp(pid)
}

func hideTestApp(t *testing.T) (*app, *fakeFuseHost) {
	t.Helper()
	a, _, h, _ := fuseTestApp(t) // 42 Cursor
	fuseAddWin(a, h, 8, 43, "Claude", fuseWinB)
	fuseAddWin(a, h, 9, 44, "Alma", fuseWinC)
	return a, h
}

const (
	hideCursor = "com.example.cursor"
	hideClaude = "com.example.claude"
	hideAlma   = "com.example.alma"
)

// 先落盘再隐藏；只显示我们自己隐藏的，原本就隐藏着的不动；都显示后账本文件删掉。
func TestFuseHideLedger(t *testing.T) {
	a, h := hideTestApp(t)
	h.setHidden(43, true) // 用户自己早就藏起来的
	listed := -1
	fuseSys = hookHideHost{h, func() {
		if listed < 0 {
			listed = len(fuseReadHides(fuseHidePath())[fuseHideBoss])
		}
	}}
	var failed []string
	if n := a.fuseHideApps(fuseHideBoss, []string{hideCursor, hideClaude, "没在运行"}, func(f []string) { failed = f }); n != 2 || failed != nil {
		t.Fatal("两个在运行的应用都算上", n, failed)
	}
	if listed != 2 {
		t.Fatal("隐藏之前账本应已落盘", listed)
	}
	if !h.hiddenApps[42] || !h.hiddenApps[43] || h.hiddenApps[44] {
		t.Fatal("只隐藏名单里的", h.hiddenApps)
	}
	shown := false
	a.fuseShowApps(fuseHideBoss, func() { shown = true })
	if !shown || h.hiddenApps[42] || !h.hiddenApps[43] {
		t.Fatal("原本就隐藏着的不能被显示出来", h.hiddenApps)
	}
	if _, err := os.Stat(fuseHidePath()); !os.IsNotExist(err) || len(a.hides.scopes) != 0 {
		t.Fatal("都显示后账本应清空", err)
	}
}

// 崩溃后重新启动：按落盘的账本显示回来；进程号被别的进程复用、应用已退出的不碰。
func TestFuseHideRecover(t *testing.T) {
	a, h := hideTestApp(t)
	a.fuseHideApps(fuseHideBoss, []string{hideCursor, hideClaude, hideAlma}, nil)
	a.hides = fuseHides{} // 像崩溃后重新启动：内存里什么都没有
	old := fuseProcStart
	fuseProcStart = func(pid int32) int64 {
		if pid == 43 {
			return 1 // 同一个进程号，已经是另一个进程
		}
		return old(pid)
	}
	delete(h.wins, 9) // Alma 已退出
	next := false
	a.fuseHideRecover(func() { next = true })
	if !next || h.hiddenApps[42] || !h.hiddenApps[43] {
		t.Fatal("只显示还是当初那个进程的", next, h.hiddenApps)
	}
	if _, err := os.Stat(fuseHidePath()); !os.IsNotExist(err) {
		t.Fatal("处理完账本应删掉", err)
	}
	next = false
	a.fuseHideRecover(func() { next = true })
	if !next {
		t.Fatal("没有账本时也要接着走启动流程")
	}
}

// 应用一开始没照办：重发请求直到照办；一直不照办的报给调用方，账本仍留着它。
func TestFuseHideStuck(t *testing.T) {
	a, h := hideTestApp(t)
	h.hideStuck = map[int32]int{42: 1, 43: 99}
	var failed []string
	a.fuseHideApps(fuseHideBoss, []string{hideCursor, hideClaude}, func(f []string) { failed = f })
	if !h.hiddenApps[42] || !slices.Equal(failed, []string{hideClaude}) {
		t.Fatal("第二次请求应照办，一直不照办的要报出来", h.hiddenApps, failed)
	}
	if len(a.hides.scopes[fuseHideBoss]) != 2 {
		t.Fatal("没确认隐藏的也留在账本里：它可能稍后才照办")
	}
}

// 两项功能都藏了同一个应用：先放手的不显示它，最后放手的才显示。
func TestFuseHideScopes(t *testing.T) {
	a, h := hideTestApp(t)
	a.fuseHideApps(fuseHideBoss, []string{hideCursor}, nil)
	a.fuseHideApps(fuseHideFocus, []string{hideCursor, hideClaude}, nil)
	a.fuseShowApps(fuseHideBoss, nil)
	if !h.hiddenApps[42] || !h.hiddenApps[43] || a.hides.scopes[fuseHideBoss] != nil {
		t.Fatal("专注还要它藏着", h.hiddenApps)
	}
	a.fuseShowApps(fuseHideFocus, nil)
	if h.hiddenApps[42] || h.hiddenApps[43] {
		t.Fatal("最后放手的要把它显示回来", h.hiddenApps)
	}
}

// 退出应用：显示回来、删账本；没确认显示的留在盘上，下次启动再显示。
func TestFuseHideQuit(t *testing.T) {
	a, h := hideTestApp(t)
	a.fuseHideApps(fuseHideBoss, []string{hideCursor}, nil)
	a.fuseHideApps(fuseHideScene, []string{hideClaude}, nil)
	h.hideStuck = map[int32]int{43: 1}
	a.fuseHideQuit()
	if h.hiddenApps[42] || !h.hiddenApps[43] {
		t.Fatal("照办的应已显示", h.hiddenApps)
	}
	left := fuseReadHides(fuseHidePath())
	if len(left) != 1 || len(left[fuseHideBoss]) != 1 || left[fuseHideBoss][0].PID != 43 {
		t.Fatal("没确认的应留在盘上", left)
	}
	a.hides = fuseHides{}
	a.fuseHideRecover(func() {})
	if h.hiddenApps[43] {
		t.Fatal("下次启动应显示回来")
	}
}

// 坏掉的账本不拦启动。
func TestFuseHideBadFile(t *testing.T) {
	a, _ := hideTestApp(t)
	for _, raw := range []string{"{", `{"boss":[null,{"pid":0,"bundle":"x"},{"pid":5}]}`} {
		if err := os.WriteFile(fuseHidePath(), []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
		next := false
		if a.fuseHideRecover(func() { next = true }); !next {
			t.Fatal("坏账本应略过", raw)
		}
	}
}

var _ fuseHost = hookHideHost{}
