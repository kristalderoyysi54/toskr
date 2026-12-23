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
	doing  map[string]*fuseHideJob   // 各作用域正在做、还没确认的那一次；只在界面线程读写
	gen    map[string]*atomic.Uint32 // 每个作用域最近一次隐藏 / 显示的编号：后来的让前一次停手
	mu     sync.Mutex                // 隐藏 / 显示在后台一次做一批，不交错
	stay   bool                      // 正在空闲自动重启（update_restart.go）：封存的现场藏着的应用，退出时不放、启动后接着藏
}

// fuseHideJob：一次隐藏 / 显示涉及的几条。被顶掉时它们可能没藏好、或放出来一半，由接手的那次重新藏（fuseHideLeft）。
type fuseHideJob struct {
	show bool
	es   []*fuseHidden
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

// fuseHideBegin：同 fuseHideNext，另记下这一次涉及哪几条；做完（live 还是 true 时）由调用方从 doing 里去掉。
func (a *app) fuseHideBegin(scope string, job *fuseHideJob) (live func() bool) {
	if a.hides.doing == nil {
		a.hides.doing = map[string]*fuseHideJob{}
	}
	if a.hides.doing[scope] = job; len(job.es) == 0 {
		delete(a.hides.doing, scope)
	}
	return a.fuseHideNext(scope)
}

// fuseHideLeft：scope 名下还没做完的那几个应用（包标识）：正在藏的没藏好，或正在放的放出来一半。
func (a *app) fuseHideLeft(scope string) (bundles []string) {
	if job := a.hides.doing[scope]; job != nil {
		for _, e := range job.es {
			if slices.ContainsFunc(a.hides.scopes[scope], e.same) && !slices.Contains(bundles, e.Bundle) {
				bundles = append(bundles, e.Bundle)
			}
		}
	}
	return bundles
}

// fuseHideShowing：e 那个应用正被某个作用域放出来，系统可能还没照办。
func (a *app) fuseHideShowing(e *fuseHidden) bool {
	for _, job := range a.hides.doing {
		if job.show && slices.ContainsFunc(job.es, e.same) {
			return true
		}
	}
	return false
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
// then 在界面线程上得到没隐藏成的应用（包标识）；读不到启动时刻的不藏，也算没成。返回要隐藏几个。界面线程。
func (a *app) fuseHideApps(scope string, bundles []string, then func(failed []string)) int {
	h, self := a.fuseDragHost(), int32(a.sys.SelfPID())
	if a.hides.scopes == nil {
		a.hides.scopes = map[string][]*fuseHidden{}
	}
	var pids []int32
	var unsure []string
	job := &fuseHideJob{}
	owner := map[int32]string{}
	for _, b := range bundles {
		for _, pid := range h.Running(b) {
			hidden, ok := h.AppHidden(pid)
			if !ok || pid == self || owner[pid] != "" {
				continue
			}
			e := &fuseHidden{PID: pid, Bundle: b, Start: fuseProcStart(pid)}
			if e.Start <= 0 { // 之后认不出还是不是它，藏了就不敢再放出来
				diag.Push("隐藏应用（%s）: %s 的启动时刻读不出来，没有藏它", scope, b)
				if !hidden {
					unsure = append(unsure, b)
				}
				continue
			}
			hidden = hidden && !a.fuseHideShowing(e) // 别处正放它出来：算没隐藏，否则这边放手时会当成用户自己藏的、一直不显示
			e.WasHidden = hidden
			if scope != fuseHideScene && !hidden { // 封存过、用户又自己叫了出来：现场不再藏着它，否则这边放手时会转记回去、一直不显示
				a.fuseHideDrop(fuseHideScene, e.same)
			}
			if !slices.ContainsFunc(a.hides.scopes[scope], e.same) { // 已经记着的（显示到一半又要隐藏）留原来那条
				a.hides.scopes[scope] = append(a.hides.scopes[scope], e)
			}
			pids, owner[pid] = append(pids, pid), b
			job.es = append(job.es, e)
		}
	}
	live := a.fuseHideBegin(scope, job)
	if len(pids) == 0 {
		if then != nil {
			then(unsure)
		}
		return 0
	}
	a.fuseSaveHides()
	start := fuseNow()
	fuseAsync(func() {
		left := a.fuseHideRun(h, pids, true, live)
		a.onMain(func() {
			if live() {
				delete(a.hides.doing, scope)
			}
			failed := unsure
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
	a.fuseShowSome(scope, func(string) bool { return true }, func(bool) {
		if then != nil {
			then()
		}
	})
}

// fuseShowSome：同 fuseShowApps，只显示 pick 选中的应用（包标识），其余照旧藏着、留在账本里——几张现场快照共用一个作用域。
// then 得到 done：false = 途中被同一作用域的下一次顶掉了，账没销。界面线程。
func (a *app) fuseShowSome(scope string, pick func(bundle string) bool, then func(done bool)) {
	h := a.fuseDragHost()
	var gone []*fuseHidden // 做完要销的账
	var pids []int32
	job := &fuseHideJob{show: true}
	for _, e := range a.hides.scopes[scope] {
		if !pick(e.Bundle) {
			continue
		}
		if !a.fuseHideKept(scope, e) {
			ours, unsure := fuseHideWho(h, e)
			if unsure {
				diag.Push("显示隐藏的应用（%s）: 认不准 %s 还是不是当初那个进程，不动它，记录留着", scope, e.Bundle)
				continue
			}
			if ours {
				job.es, pids = append(job.es, e), append(pids, e.PID)
			}
		}
		gone = append(gone, e)
	}
	live := a.fuseHideBegin(scope, job)
	finish := func() {
		done := live() // 显示到一半又要隐藏：账本归后来的那次
		if done {
			delete(a.hides.doing, scope)
			if len(gone) > 0 {
				a.fuseHideDrop(scope, func(e *fuseHidden) bool { return slices.Contains(gone, e) })
				a.fuseSaveHides()
			}
		}
		if then != nil {
			then(done)
		}
	}
	if len(pids) == 0 {
		finish()
		return
	}
	fuseAsync(func() {
		left := a.fuseHideRun(h, pids, false, live)
		a.onMain(func() {
			diag.Push("显示隐藏的应用（%s）%d 个，没照办 %d 个", scope, len(pids), len(left))
			finish()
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

// fuseHideWho：ours = e 是我们隐藏的，而且那个进程还是当初那个。启动时刻有一头读不出来（0）时认不准：进程号可能已经给了
// 别的进程，不能去动它，也不能当它没了——unsure，记录留着下次再认。
func fuseHideWho(h fuseHost, e *fuseHidden) (ours, unsure bool) {
	if e.WasHidden || !slices.Contains(h.Running(e.Bundle), e.PID) {
		return false, false
	}
	now := fuseProcStart(e.PID)
	if e.Start <= 0 || now <= 0 {
		return false, true
	}
	return now == e.Start, false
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

// fuseHideMove：把 from 名下的转到 to 名下，由 to 放手时显示。from 正在做的停手，没做完的那几个也记到 to 名下：
// 调用方接着要么重新藏一遍（fuseHideLeft），要么全部放出来。界面线程。
func (a *app) fuseHideMove(from, to string) {
	job := a.hides.doing[from]
	a.fuseHideBegin(from, &fuseHideJob{})
	if job != nil {
		if on := a.hides.doing[to]; on != nil {
			job = &fuseHideJob{show: on.show, es: slices.Concat(on.es, job.es)}
		}
		a.hides.doing[to] = job
	}
	if es := a.hides.scopes[from]; len(es) > 0 {
		a.hides.scopes[to] = fuseHideMerge(a.hides.scopes[to], es)
		delete(a.hides.scopes, from)
		a.fuseSaveHides()
	}
}

// fuseHideOnlyScene：只有封存的现场藏着应用，而且都已经藏好、没有正在放的。
func (a *app) fuseHideOnlyScene() bool {
	return len(a.hides.scopes) == 1 && len(a.hides.scopes[fuseHideScene]) > 0 && len(a.hides.doing) == 0 && !a.shelf.freeing
}

// fuseHideRecover：上次没来得及显示回来的（崩溃、被强杀）现在显示，完了再调 then。
// 空闲自动重启之后，封存的现场藏着的接着藏；已经没有卡片引用的照样显示，不然再没有人会去放它。
func (a *app) fuseHideRecover(then func()) {
	scopes := fuseReadHides(fuseHidePath())
	stay := a.hides.stay
	a.hides.stay = false
	if len(scopes) == 0 {
		then()
		return
	}
	n := 0
	var all, kept []*fuseHidden
	for scope, es := range scopes {
		if stay && scope == fuseHideScene {
			cards := a.sceneCards()
			for _, e := range es {
				if slices.ContainsFunc(cards, func(x *sceneCard) bool { return slices.Contains(x.bundles(), e.Bundle) }) {
					kept = append(kept, e)
				}
			}
			es = slices.DeleteFunc(es, func(e *fuseHidden) bool { return slices.Contains(kept, e) })
		}
		all = fuseHideMerge(all, es)
		n += len(es)
	}
	diag.Push("隐藏账本: 上次留下的 %d 条显示回来，%d 条接着藏", n, len(kept))
	a.hides.scopes = map[string][]*fuseHidden{}
	if len(all) > 0 {
		a.hides.scopes[fuseHideBoss] = all
	}
	if len(kept) > 0 {
		a.hides.scopes[fuseHideScene] = kept
	}
	a.fuseShowApps(fuseHideBoss, then)
}

// fuseHideQuit：退出应用时把藏着的都显示回来。界面线程停在这里等，最多 0.3 秒；没确认显示的留在账本里，下次启动再显示。
// 空闲自动重启时，封存的现场藏着的不放：账本写好留给下一个进程。没写成的话它认不出这些应用，照旧全部显示。
func (a *app) fuseHideQuit() {
	if a.hides.stay && a.fuseHideOnlyScene() {
		err := fuseWriteHides(fuseHidePath(), a.hides.scopes)
		if err == nil {
			diag.Push("退出应用: 空闲自动重启，现场藏着的应用 %d 个不放", len(a.hides.scopes[fuseHideScene]))
			return
		}
		diag.Push("退出应用: 隐藏账本没写成，照旧显示: %v", err)
	}
	var todo, keep []*fuseHidden
	for scope, es := range a.hides.scopes {
		a.fuseHideBegin(scope, &fuseHideJob{}) // 后台正在做的停手
		for _, e := range es {
			switch ours, unsure := fuseHideWho(fuseSys, e); {
			case ours && !slices.ContainsFunc(todo, e.same):
				todo = append(todo, e)
			case unsure && !slices.ContainsFunc(keep, e.same):
				keep = append(keep, e)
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
	if left := slices.Concat(todo, keep); len(left) > 0 {
		a.hides.scopes = map[string][]*fuseHidden{fuseHideBoss: left}
	}
	a.fuseSaveHides()
	diag.Push("退出应用: 显示隐藏的应用 %d 个，没确认 %d 个，认不准的 %d 个", n, len(todo), len(keep))
}
