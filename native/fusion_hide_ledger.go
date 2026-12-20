package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 隐藏账本：替用户隐藏了哪些应用（系统的整个应用隐藏，同 ⌘H）。隐藏之前先落盘，崩溃、被强杀后下次启动照着显示回来。
// 各功能一个作用域，互不影响；只显示我们自己隐藏的，原本就隐藏着的不动。
// 同一个应用被两个作用域隐藏时，先放手的那个不显示它，转记到还要它藏着的那个名下。

const (
	fuseHideBoss  = "boss"  // 秒切工作台
	fuseHideFocus = "focus" // 专注时隐藏社交应用
	fuseHideScene = "scene" // 现场封存
)

// fuseHidden 是账本里的一条：哪个进程、隐藏之前是不是已经隐藏着。
type fuseHidden struct {
	PID       int32  `json:"pid"`
	Bundle    string `json:"bundle"`
	Start     int64  `json:"start,omitempty"` // 进程启动时刻（毫秒）：重启电脑后进程号会重新分配，不能按旧号去动别人
	WasHidden bool   `json:"wasHidden,omitempty"`
}

func (e *fuseHidden) same(o *fuseHidden) bool { return e.PID == o.PID && e.Start == o.Start }

// fuseHides：账本在内存里的那份。scopes 只在界面线程读写。
type fuseHides struct {
	scopes map[string][]*fuseHidden
	gen    map[string]*atomic.Uint32 // 每个作用域最近一次隐藏 / 显示的编号：后来的让前一次停手
	mu     sync.Mutex                // 隐藏 / 显示在后台一次做一批，不交错
}

const (
	fuseHideTries = 20 // 等应用照办：最多 1 秒，每 0.3 秒重发一次请求
	fuseHideWait  = 50 * time.Millisecond
	fuseHideAgain = 6
)

var fuseProcStart = macos.ProcessStartMs // 测试替换

func fuseHidePath() string {
	return filepath.Join(filepath.Dir(fuseRestorePath()), "fusion-hidden.json")
}

func fuseReadHides(path string) map[string][]*fuseHidden {
	raw, err := os.ReadFile(path)
	var scopes map[string][]*fuseHidden
	if err != nil || json.Unmarshal(raw, &scopes) != nil {
		return nil
	}
	for k, es := range scopes {
		if es = slices.DeleteFunc(es, func(e *fuseHidden) bool { return e == nil || e.PID <= 0 || e.Bundle == "" }); len(es) == 0 {
			delete(scopes, k)
		} else {
			scopes[k] = es
		}
	}
	return scopes
}

func fuseWriteHides(path string, scopes map[string][]*fuseHidden) error {
	if len(scopes) == 0 {
		if err := os.Remove(path); !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	raw, err := json.Marshal(scopes)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", raw, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

func (a *app) fuseSaveHides() {
	if err := fuseWriteHides(fuseHidePath(), a.hides.scopes); err != nil {
		diag.Push("隐藏账本没写成: %v", err)
	}
}

// fuseHideNext：作用域 scope 开始新的一次隐藏 / 显示；返回的函数在又有新的一次时变成 false（后台可调）。
func (a *app) fuseHideNext(scope string) (live func() bool) {
	h := &a.hides
	if h.gen == nil {
		h.gen = map[string]*atomic.Uint32{}
	}
	if h.gen[scope] == nil {
		h.gen[scope] = &atomic.Uint32{}
	}
	g := h.gen[scope]
	n := g.Add(1)
	return func() bool { return g.Load() == n }
}

// fuseHideDone：应用已经是要的样子了。系统的 hide / unhide 成功时也可能返回 false，不看返回值；
// 只认隐藏状态和屏上的窗口列表。进程不在了算完成。
func fuseHideDone(h fuseHost, pid int32, hide bool) bool {
	hidden, ok := h.AppHidden(pid)
	if !ok || hidden == hide {
		return true
	}
	shown := slices.ContainsFunc(h.Stack(), func(w macos.StackWin) bool { return w.PID == pid && w.Layer == 0 })
	return !hide && shown // 隐藏必须等状态确认：窗口都最小化着的应用屏上本来就没有窗口
}

// fuseHideRun：请 pids 隐藏 / 显示，等它们照办；返回到时限还没照办的。后台调。
func (a *app) fuseHideRun(h fuseHost, pids []int32, hide bool, live func() bool) (left []int32) {
	a.hides.mu.Lock()
	defer a.hides.mu.Unlock()
	left = slices.Clone(pids)
	for i := range fuseHideTries {
		if !live() {
			return nil
		}
		if i%fuseHideAgain == 0 {
			for _, pid := range left {
				if hide {
					h.HideApp(pid)
				} else {
					h.UnhideApp(pid)
				}
			}
		}
		if left = slices.DeleteFunc(left, func(pid int32) bool { return fuseHideDone(h, pid, hide) }); len(left) == 0 {
			return nil
		}
		fuseSleep(fuseHideWait)
	}
	return left
}

// fuseHideApps：隐藏 bundles 里正在运行的应用，记在 scope 名下。先记账再隐藏。
// then 在界面线程上得到没隐藏成的应用（包标识）。返回要隐藏几个。界面线程。
func (a *app) fuseHideApps(scope string, bundles []string, then func(failed []string)) int {
	h, self := a.fuseDragHost(), int32(a.sys.SelfPID())
	if a.hides.scopes == nil {
		a.hides.scopes = map[string][]*fuseHidden{}
	}
	var pids []int32
	owner := map[int32]string{}
	for _, b := range bundles {
		for _, pid := range h.Running(b) {
			hidden, ok := h.AppHidden(pid)
			if !ok || pid == self || owner[pid] != "" {
				continue
			}
			e := &fuseHidden{PID: pid, Bundle: b, Start: fuseProcStart(pid), WasHidden: hidden}
			if scope != fuseHideScene && !hidden { // 封存过、用户又自己叫了出来：现场不再藏着它，否则这边放手时会转记回去、一直不显示
				a.fuseHideDrop(fuseHideScene, e.same)
			}
			if !slices.ContainsFunc(a.hides.scopes[scope], e.same) { // 已经记着的（显示到一半又要隐藏）留原来那条
				a.hides.scopes[scope] = append(a.hides.scopes[scope], e)
			}
			pids, owner[pid] = append(pids, pid), b
		}
	}
	live := a.fuseHideNext(scope)
	if len(pids) == 0 {
		if then != nil {
			then(nil)
		}
		return 0
	}
	a.fuseSaveHides()
	start := fuseNow()
	fuseAsync(func() {
		left := a.fuseHideRun(h, pids, true, live)
		a.onMain(func() {
			var failed []string
			for _, pid := range left {
				failed = append(failed, owner[pid])
			}
			diag.Push("隐藏应用（%s）%d 个，没照办 %d 个，用时 %dms", scope, len(pids), len(left), fuseNow().Sub(start).Milliseconds())
			if then != nil {
				then(failed)
			}
		})
	})
	return len(pids)
}

// fuseShowApps：把 scope 名下我们隐藏的应用显示回来，显示完（或到时限）从账本里去掉，再调 then。界面线程。
func (a *app) fuseShowApps(scope string, then func()) {
	a.fuseShowSome(scope, func(string) bool { return true }, then)
}

// fuseShowSome：同 fuseShowApps，只显示 pick 选中的应用（包标识），其余照旧藏着、留在账本里——几张现场快照共用一个作用域。界面线程。
func (a *app) fuseShowSome(scope string, pick func(bundle string) bool, then func()) {
	h, live := a.fuseDragHost(), a.fuseHideNext(scope)
	var mine []*fuseHidden
	for _, e := range a.hides.scopes[scope] {
		if pick(e.Bundle) {
			mine = append(mine, e)
		}
	}
	var pids []int32
	for _, e := range mine {
		if a.fuseHideKept(scope, e) || !fuseHideOurs(h, e) {
			continue
		}
		pids = append(pids, e.PID)
	}
	finish := func() {
		if !live() { // 显示到一半又要隐藏：账本归后来的那次
			return
		}
		if len(mine) == 0 {
			return
		}
		a.fuseHideDrop(scope, func(e *fuseHidden) bool { return slices.Contains(mine, e) })
		a.fuseSaveHides()
	}
	if len(pids) == 0 {
		finish()
		if then != nil {
			then()
		}
		return
	}
	fuseAsync(func() {
		left := a.fuseHideRun(h, pids, false, live)
		a.onMain(func() {
			diag.Push("显示隐藏的应用（%s）%d 个，没照办 %d 个", scope, len(pids), len(left))
			finish()
			if then != nil {
				then()
			}
		})
	})
}

// fuseHideDrop：把 scope 名下 drop 选中的几条销掉（不落盘，由调用方写）。
func (a *app) fuseHideDrop(scope string, drop func(*fuseHidden) bool) {
	if es := slices.DeleteFunc(slices.Clone(a.hides.scopes[scope]), drop); len(es) > 0 {
		a.hides.scopes[scope] = es
	} else {
		delete(a.hides.scopes, scope)
	}
}

// fuseHideKept：e 那个应用还有别的作用域要它藏着：不显示，「原本没隐藏」转记过去，由那边放手时显示。
func (a *app) fuseHideKept(scope string, e *fuseHidden) bool {
	for k, es := range a.hides.scopes {
		if k == scope {
			continue
		}
		if i := slices.IndexFunc(es, e.same); i >= 0 {
			es[i].WasHidden = es[i].WasHidden && e.WasHidden
			return true
		}
	}
	return false
}

// fuseHideOurs：e 是我们隐藏的，而且那个进程还是当初那个。
func fuseHideOurs(h fuseHost, e *fuseHidden) bool {
	return !e.WasHidden && slices.Contains(h.Running(e.Bundle), e.PID) && fuseProcStart(e.PID) == e.Start
}

// fuseHideMerge：把 es 并进 all。两个作用域都藏过的：有一处记着「原本没隐藏」就要显示。
func fuseHideMerge(all, es []*fuseHidden) []*fuseHidden {
	for _, e := range es {
		if i := slices.IndexFunc(all, e.same); i < 0 {
			all = append(all, e)
		} else {
			all[i].WasHidden = all[i].WasHidden && e.WasHidden
		}
	}
	return all
}

// fuseHideMove：把 from 名下的转到 to 名下，应用照旧藏着，由 to 放手时显示。to 不能正在显示。界面线程。
func (a *app) fuseHideMove(from, to string) {
	a.fuseHideNext(from) // 正在做的停手
	if es := a.hides.scopes[from]; len(es) > 0 {
		a.hides.scopes[to] = fuseHideMerge(a.hides.scopes[to], es)
		delete(a.hides.scopes, from)
		a.fuseSaveHides()
	}
}

// fuseHideRecover：上次没来得及显示回来的（崩溃、被强杀）现在显示，完了再调 then。
func (a *app) fuseHideRecover(then func()) {
	scopes := fuseReadHides(fuseHidePath())
	if len(scopes) == 0 {
		then()
		return
	}
	n := 0
	var all []*fuseHidden
	for _, es := range scopes {
		all = fuseHideMerge(all, es)
		n += len(es)
	}
	diag.Push("隐藏账本: 上次留下 %d 条，显示回来", n)
	a.hides.scopes = map[string][]*fuseHidden{fuseHideBoss: all}
	a.fuseShowApps(fuseHideBoss, then)
}

// fuseHideQuit：退出应用时把藏着的都显示回来。界面线程停在这里等，最多 0.3 秒；没确认显示的留在账本里，下次启动再显示。
func (a *app) fuseHideQuit() {
	var todo []*fuseHidden
	for scope, es := range a.hides.scopes {
		a.fuseHideNext(scope) // 后台正在做的停手
		for _, e := range es {
			if fuseHideOurs(fuseSys, e) && !slices.ContainsFunc(todo, e.same) {
				todo = append(todo, e)
			}
		}
	}
	if len(a.hides.scopes) == 0 {
		return
	}
	for _, e := range todo {
		fuseSys.UnhideApp(e.PID)
	}
	n := len(todo)
	for range 10 {
		if todo = slices.DeleteFunc(todo, func(e *fuseHidden) bool { return fuseHideDone(fuseSys, e.PID, false) }); len(todo) == 0 {
			break
		}
		fuseSleep(30 * time.Millisecond)
	}
	a.hides.scopes = nil
	if len(todo) > 0 {
		a.hides.scopes = map[string][]*fuseHidden{fuseHideBoss: todo}
	}
	a.fuseSaveHides()
	diag.Push("退出应用: 显示隐藏的应用 %d 个，没确认 %d 个", n, len(todo))
}
