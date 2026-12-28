package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
)

// fakeFuseHost：一组假窗口。busy 是「接下来几次调用答复忙」，minW 模拟应用的最小宽度。
type fakeFuseHost struct {
	locked     bool
	screenLost bool
	untrusted  bool
	beforeSet  func() // 每次写位置之前调用
	wins       map[uint32]*fakeWin
	quitting   map[int32]string    // 关完窗口还没退出的进程（pid → 包标识），模拟应用更新时的退出过程
	started    map[int32]time.Time // 进程启动时间；没记的当作刚启动
	order      []uint32            // 自顶向下
	calls      []string
	moves      int           // 只挪位置的调用次数
	noRaise    bool          // 置前的请求照收，但窗口不上来（应用没照办）
	tint       ui.Color      // 取色给的颜色
	edges      [4][]fuseStop // 取色给的各边沿途的颜色（空 = 整条就是 tint）
	tintOK     bool          // 取得到色（有屏幕录制授权）
	tints      int           // 取了几次
	tintAt     []int         // 每次取色时已经有几次挪动 / 置前（看先后）

	tabBlind   bool           // 认不出标签页（应用没答复、标题对不上）
	foldBlind  bool           // 分不清窗口是不是应用自己收起来的（开着台前调度、应用没答复）
	hiddenApps map[int32]bool // 整个应用隐藏着的进程
	hideStuck  map[int32]int  // 接下来几次隐藏 / 显示请求：应用没照办

	reopen func(pid int32) error // 应用收到「重新打开」后做什么；nil = 什么都不做
}

func (h *fakeFuseHost) running(pid int32) bool {
	for _, w := range h.wins {
		if w.win.PID == pid {
			return true
		}
	}
	return false
}

func (h *fakeFuseHost) setHidden(pid int32, on bool) {
	if h.hideStuck[pid] > 0 {
		h.hideStuck[pid]--
		return
	}
	if h.hiddenApps == nil {
		h.hiddenApps = map[int32]bool{}
	}
	h.hiddenApps[pid] = on
	for _, w := range h.wins {
		if w.win.PID == pid {
			w.hidden = on
		}
	}
}

func (h *fakeFuseHost) HideApp(pid int32) {
	h.calls = append(h.calls, "hide")
	h.setHidden(pid, true)
}

func (h *fakeFuseHost) UnhideApp(pid int32) {
	h.calls = append(h.calls, "unhide")
	h.setHidden(pid, false)
}

func (h *fakeFuseHost) AppHidden(pid int32) (bool, bool) { return h.hiddenApps[pid], h.running(pid) }

type fakeWin struct {
	win        macos.Win
	busy       int
	lag        int         // 接下来几次改位置：应用没在时限内答复（返回 busy），但请求排着，下一次按时答复的改位置或 flush 时才照办
	pending    *macos.Rect // 排着还没照办的位置
	minW       float64
	maxH       float64 // 窗口最高这么高（0 = 不限）：舞台更高时读回的高度对不上
	hidden     bool
	otherSpace bool
	fullScreen bool
	folded     bool   // 应用自己收起来了（微信登录后的登录窗口）：编号还在，不在屏上，应用答复说没有这扇窗口
	fixed      bool   // 大小固定，改不动
	gone       bool   // 应用答复说没有这扇窗口（有些应用切走桌面后就不列出来了）
	tab        uint32 // 不为 0：同一扇窗口里没选中的标签页，正露着的是这个窗口号
	layer      int32
	shelf      *macos.Rect // 台前调度收在左侧时窗口服务器看到的缩略图；辅助功能（Frame）仍是 win.Frame
}

// shown：在屏上、显示着。
func (w *fakeWin) shown() bool {
	return w != nil && !w.hidden && !w.otherSpace && !w.folded && w.tab == 0
}

func newFakeFuseHost(ws ...macos.Win) *fakeFuseHost {
	h := &fakeFuseHost{wins: map[uint32]*fakeWin{}}
	for _, w := range ws {
		h.wins[w.ID] = &fakeWin{win: w}
		h.order = append(h.order, w.ID)
	}
	return h
}

func (h *fakeFuseHost) Absence(id uint32) macos.Absence {
	w := h.wins[id]
	switch {
	case w == nil || h.untrusted:
		return macos.UnknownAbsence
	case w.fullScreen:
		return macos.FullScreen
	case w.hidden:
		return macos.HiddenWindow
	case w.otherSpace || w.tab != 0: // 没选中的标签页，系统接口答的也像在别的桌面
		return macos.OtherSpace
	}
	return macos.UnknownAbsence
}

func (h *fakeFuseHost) Folded(id uint32) bool {
	w := h.wins[id]
	return w != nil && (w.folded || w.tab != 0) && !h.untrusted && !h.foldBlind // 没选中的标签页，系统接口答的和收起来的一样
}

func (h *fakeFuseHost) ShownTab(id uint32) (macos.Win, bool) {
	if w := h.wins[id]; w != nil && w.tab != 0 && !h.tabBlind && h.OnScreen(w.tab) {
		return h.wins[w.tab].win, true
	}
	return macos.Win{}, false
}

// showTab：在窗口 from 里切到标签页 to——旧的一页离屏，新的一页顶上同一个位置和层次。
func (h *fakeFuseHost) showTab(from, to uint32) {
	a, b := h.wins[from], h.wins[to]
	if b == nil {
		w := a.win
		w.ID, w.Title = to, "标签页 "+itoa(int(to))
		b = &fakeWin{win: w}
		h.wins[to] = b
	}
	a.tab, b.tab, b.win.Frame = to, 0, a.win.Frame
	h.order = slices.DeleteFunc(h.order, func(v uint32) bool { return v == to })
	h.order = slices.Insert(h.order, slices.Index(h.order, from), to)
}

// closeTab：关掉窗口里当前的标签页 from，露出 to。
func (h *fakeFuseHost) closeTab(from, to uint32) {
	h.showTab(from, to)
	delete(h.wins, from)
	h.order = slices.DeleteFunc(h.order, func(v uint32) bool { return v == from })
}

func (h *fakeFuseHost) PreviewWindows(pid int32) []macos.Win {
	var out []macos.Win
	for _, id := range h.order {
		if w := h.wins[id]; w != nil && w.win.PID == pid && !w.folded {
			out = append(out, w.win)
		}
	}
	return out
}

func (h *fakeFuseHost) Running(bundle string) []int32 {
	var out []int32
	for _, w := range h.wins {
		if w.win.Bundle == bundle && !slices.Contains(out, w.win.PID) {
			out = append(out, w.win.PID)
		}
	}
	for pid, b := range h.quitting {
		if b == bundle && !slices.Contains(out, pid) {
			out = append(out, pid)
		}
	}
	return out
}

func (h *fakeFuseHost) RestartWindows(pid int32, since time.Time) []macos.Win {
	if at, ok := h.started[pid]; ok && at.Before(since.Add(-2*time.Second)) { // 同 sysFuseHost：早就在运行的不算重启
		return nil
	}
	return slices.DeleteFunc(h.Windows(), func(w macos.Win) bool { return w.PID != pid })
}

func (h *fakeFuseHost) Locked() bool  { return h.locked }
func (h *fakeFuseHost) Trusted() bool { return !h.untrusted }

func (h *fakeFuseHost) Windows() []macos.Win {
	var out []macos.Win
	for _, id := range h.order {
		if w := h.wins[id]; w.shown() {
			out = append(out, w.win)
		}
	}
	return out
}

func (h *fakeFuseHost) get(id uint32) (*fakeWin, error) {
	if h.untrusted {
		return nil, macos.ErrNotTrusted
	}
	w := h.wins[id]
	if w == nil || w.folded || w.gone {
		return nil, macos.ErrNoWindow
	}
	if w.busy > 0 {
		w.busy--
		return nil, macos.ErrWindowBusy
	}
	return w, nil
}

func (h *fakeFuseHost) Frame(id uint32) (macos.Rect, error) {
	w, err := h.get(id)
	if err != nil {
		return macos.Rect{}, err
	}
	return w.win.Frame, nil
}

func (h *fakeFuseHost) SetFrame(id uint32, r macos.Rect) (macos.Rect, error) {
	h.calls = append(h.calls, "set")
	if h.beforeSet != nil {
		h.beforeSet()
	}
	w, err := h.get(id)
	if err != nil {
		return macos.Rect{}, err
	}
	if w.fixed {
		r.W, r.H = w.win.Frame.W, w.win.Frame.H
	}
	r.W = max(r.W, w.minW)
	if w.maxH > 0 {
		r.H = min(r.H, w.maxH)
	}
	if w.lag > 0 {
		w.lag--
		w.pending = &r // 排在前面没答复的那次后面：都还没照办，最后照办的是这一次
		return macos.Rect{}, macos.ErrWindowBusy
	}
	h.flush(id) // 应用按先后照办：先排着的，再这一次
	w.win.Frame = r
	return r, nil
}

// flush：应用把排着的那次改位置照办了（答复迟到）。
func (h *fakeFuseHost) flush(id uint32) {
	if w := h.wins[id]; w != nil && w.pending != nil {
		w.win.Frame, w.pending = *w.pending, nil
	}
}

func (h *fakeFuseHost) Move(id uint32, x, y float64) {
	h.moves++
	if w := h.wins[id]; w != nil {
		w.win.Frame.X, w.win.Frame.Y = x, y
	}
}

// add：屏上再多一个窗口（排在最上面）。
func (h *fakeFuseHost) add(w macos.Win) {
	h.wins[w.ID] = &fakeWin{win: w}
	h.order = append([]uint32{w.ID}, h.order...)
}

func (h *fakeFuseHost) ExitFullScreen(id uint32) (bool, error) {
	w, err := h.get(id)
	if err != nil || !w.fullScreen {
		return false, err
	}
	w.fullScreen, w.otherSpace = false, false
	w.win.Frame = fuseWinB
	return true, nil
}

func (h *fakeFuseHost) Raise(id uint32) error {
	h.calls = append(h.calls, "raise")
	if w := h.wins[id]; w != nil && w.folded { // 收起来的叫不出来，但应用成了前台，它露着的那扇跟着到最前
		if i := slices.IndexFunc(h.order, func(v uint32) bool { return h.wins[v].shown() && h.wins[v].win.PID == w.win.PID }); i >= 0 {
			id = h.order[i]
		}
	}
	if _, err := h.get(id); err != nil {
		return err
	}
	if h.noRaise {
		return nil
	}
	if !slices.Contains(h.order, id) {
		return nil
	}
	rest := slices.DeleteFunc(h.order, func(v uint32) bool { return v == id })
	top := 0 // 置前只到自己那一层的最上面：层更高的窗口仍在它上面
	for top < len(rest) && h.wins[rest[top]] != nil && h.wins[rest[top]].layer > h.wins[id].layer {
		top++
	}
	h.order = slices.Insert(rest, top, id)
	return nil
}

func (h *fakeFuseHost) Reopen(pid int32) error {
	h.calls = append(h.calls, "reopen")
	if h.reopen == nil {
		return nil
	}
	return h.reopen(pid)
}

func (h *fakeFuseHost) Stack() []macos.StackWin {
	var out []macos.StackWin
	for _, id := range h.order {
		if w := h.wins[id]; w.shown() {
			sw := macos.StackWin{ID: id, PID: w.win.PID, Layer: w.layer, Frame: w.win.Frame}
			if w.shelf != nil {
				sw.Frame, sw.Shelved = *w.shelf, true
			}
			out = append(out, sw)
		}
	}
	return out
}

func (h *fakeFuseHost) Bounds(id uint32) (macos.Rect, bool) {
	if w := h.wins[id]; w.shown() || w != nil && (w.folded || w.tab != 0) { // 收起来的、没选中的标签页，窗口服务器照样答得出它最后在哪
		if w.shelf != nil {
			return *w.shelf, true
		}
		return w.win.Frame, true
	}
	return macos.Rect{}, false
}

func (h *fakeFuseHost) Owner(id uint32) (int32, bool) {
	if w := h.wins[id]; w != nil {
		return w.win.PID, true
	}
	return 0, false
}

func (h *fakeFuseHost) OnScreen(id uint32) bool {
	return h.wins[id].shown()
}

func (h *fakeFuseHost) Forget(uint32) {}

func (h *fakeFuseHost) Tint(id uint32, _ macos.Rect) (fuseTints, bool) {
	h.tints++
	h.tintAt = append(h.tintAt, len(h.calls))
	return fuseTints{key: h.tint, edge: h.edges}, h.tintOK && h.wins[id] != nil
}

func noFuseSleep(t *testing.T) {
	t.Helper()
	old := fuseSleep
	fuseSleep = func(time.Duration) {}
	t.Cleanup(func() { fuseSleep = old })
}

// 放回原位：应用忙时重试到成功；窗口关了算成功；没授权直接报错；一直放不准时报出停在哪。
func TestFuseGiveBack(t *testing.T) {
	noFuseSleep(t)
	origin := macos.Rect{X: 100, Y: 80, W: 900, H: 600}
	h := newFakeFuseHost(macos.Win{ID: 7, PID: 42, App: "终端", Frame: macos.Rect{X: 64, Y: 52, W: 1375, H: 866}})
	d := fuseDock{ID: 7, PID: 42, App: "终端", Origin: origin}

	h.wins[7].busy = 2
	if err := fuseGiveBack(h, d, fuseGiveBackTries); err != nil || h.wins[7].win.Frame != origin || len(h.calls) != 3 {
		t.Fatalf("忙两次后应放回：err=%v frame=%+v 调用 %d 次", err, h.wins[7].win.Frame, len(h.calls))
	}

	if err := fuseGiveBack(h, fuseDock{ID: 99, Origin: origin}, fuseGiveBackTries); err != nil {
		t.Fatalf("窗口已关应算放回成功：%v", err)
	}

	h.wins[7].win.Frame = macos.Rect{X: 64, Y: 52, W: 1375, H: 866}
	h.wins[7].busy = 99
	if err := fuseGiveBack(h, d, fuseGiveBackTries); err == nil {
		t.Fatal("应用一直忙应报错")
	}
	h.wins[7].busy = 0

	h.wins[7].minW = 1000 // 应用不让窗口回到 900 宽（比如中途改了内容）
	err := fuseGiveBack(h, d, fuseGiveBackTries)
	if err == nil || !strings.Contains(err.Error(), "1000") {
		t.Fatalf("放不准应报出实际停在哪：%v", err)
	}
	h.wins[7].minW = 0

	// 退出时只试一次：应用忙就放弃，不拖住退出
	h.wins[7].busy = 3
	n := len(h.calls)
	if err := fuseGiveBack(h, d, 1); err == nil || len(h.calls) != n+1 {
		t.Fatalf("只试一次：err=%v 调了 %d 次", err, len(h.calls)-n)
	}
	h.wins[7].busy = 0

	h.untrusted = true
	n = len(h.calls)
	if err := fuseGiveBack(h, d, fuseGiveBackTries); err == nil || len(h.calls) != n+1 {
		t.Fatalf("没授权应立即报错、不重试：err=%v 多调了 %d 次", err, len(h.calls)-n)
	}
}

// 恢复清单：写入再读出一致、不含窗口标题；空清单等于删除。
func TestFuseRestoreFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fusion-restore.json")
	docks := []fuseDock{{ID: 7, PID: 42, App: "终端", Bundle: "com.apple.Terminal", Title: "ssh 生产库", Origin: macos.Rect{X: 100, Y: 80, W: 900, H: 600}}}
	if err := saveFuseRestore(path, docks); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), "生产库") {
		t.Fatalf("恢复清单不应写入窗口标题：%s", raw)
	}
	got := loadFuseRestore(path)
	if len(got) != 1 || got[0].ID != 7 || got[0].PID != 42 || got[0].Bundle != "com.apple.Terminal" || got[0].Origin != docks[0].Origin {
		t.Fatalf("读回 %+v", got)
	}
	if err := saveFuseRestore(path, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("空清单应删除文件")
	}
	if err := saveFuseRestore(path, nil); err != nil {
		t.Fatalf("文件本来就不在时不应报错：%v", err)
	}
}

// 崩溃后恢复：窗口号仍属于原进程的放回；窗口没了或窗口号已归别的进程的不动；都处理完清单即删，没放回的留着下次再试。
func TestFuseRecover(t *testing.T) {
	noFuseSleep(t)
	path := filepath.Join(t.TempDir(), "fusion-restore.json")
	staged := macos.Rect{X: 64, Y: 52, W: 1375, H: 866}
	origin := macos.Rect{X: 100, Y: 80, W: 900, H: 600}
	h := newFakeFuseHost(
		macos.Win{ID: 7, PID: 42, App: "终端", Frame: staged},
		macos.Win{ID: 9, PID: 500, App: "别的应用", Frame: staged}, // 窗口号 9 重启后归了别的进程
	)
	docks := []fuseDock{
		{ID: 7, PID: 42, App: "终端", Origin: origin},
		{ID: 8, PID: 43, App: "已退出", Origin: origin},
		{ID: 9, PID: 44, App: "旧进程", Origin: origin},
	}
	if err := saveFuseRestore(path, docks); err != nil {
		t.Fatal(err)
	}
	var logs []string
	restored, total := fuseRecover(h, path, func(s string) { logs = append(logs, s) })
	if restored != 1 || total != 3 {
		t.Fatalf("放回 %d / %d，应为 1 / 3；日志 %v", restored, total, logs)
	}
	if h.wins[7].win.Frame != origin {
		t.Fatalf("窗口 7 应回到原位：%+v", h.wins[7].win.Frame)
	}
	if h.wins[9].win.Frame != staged {
		t.Fatalf("窗口号已归别的进程的窗口不应被挪动：%+v", h.wins[9].win.Frame)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("恢复后应删除清单")
	}
	if len(logs) != 3 {
		t.Fatalf("每个窗口应有一行日志：%v", logs)
	}
	if r, n := fuseRecover(h, path, func(string) {}); r != 0 || n != 0 {
		t.Fatalf("没有清单时应什么都不做：%d / %d", r, n)
	}

	// 应用一直没答复：这次放不回，清单留着
	h.wins[7].win.Frame = staged
	_ = saveFuseRestore(path, docks[:1])
	h.wins[7].busy = 99
	if r, n := fuseRecover(h, path, func(string) {}); r != 0 || n != 1 {
		t.Fatalf("应用忙：放回 %d / %d", r, n)
	}
	if left := loadFuseRestore(path); len(left) != 1 || left[0].ID != 7 {
		t.Fatalf("没放回的应留在清单里：%+v", left)
	}
	h.wins[7].busy = 0

	// 没授权：不动窗口，清单留着，授权后下次启动放回
	h.untrusted = true
	logs = nil
	if r, n := fuseRecover(h, path, func(s string) { logs = append(logs, s) }); r != 0 || n != 1 || len(logs) != 1 {
		t.Fatalf("没授权：放回 %d / %d 日志 %v", r, n, logs)
	}
	if h.wins[7].win.Frame != staged || len(loadFuseRestore(path)) != 1 {
		t.Fatal("没授权时不应挪动窗口，清单应留着")
	}
	h.untrusted = false
	if r, _ := fuseRecover(h, path, func(string) {}); r != 1 || h.wins[7].win.Frame != origin {
		t.Fatalf("授权后应放回：%d %+v", r, h.wins[7].win.Frame)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("都放回后应删除清单")
	}
}

func TestFuseGiveBackActualPosition(t *testing.T) {
	noFuseSleep(t)
	h := newFakeFuseHost(macos.Win{ID: 7, PID: 42, Frame: fuseTestOrigin})
	d := fuseDock{ID: 7, PID: 42, Origin: fuseTestOrigin}
	w := h.wins[7]
	w.busy = 99
	if err := fuseGiveBack(h, d, 5); err != nil || len(h.calls) > 0 {
		t.Fatal("已在原位不应再请求 AX", err)
	}
	w.win.Frame.X += 30
	h.beforeSet = func() { w.win.Frame = d.Origin }
	if err := fuseGiveBack(h, d, 1); err != nil || len(h.calls) != 1 {
		t.Fatal("报忙后窗口已到位", err)
	}
	w.win.Frame.X += 30
	w.win.PID++
	if err := fuseGiveBack(h, d, 5); err != nil || len(h.calls) != 1 {
		t.Fatal("窗口属于新进程时不能改动", err)
	}
	for _, closed := range []bool{true, false} {
		h.add(macos.Win{ID: 7, PID: 42, Frame: fuseWinB})
		h.wins[7].busy = 1
		h.beforeSet = nil
		n := len(h.calls)
		fuseSleep = func(time.Duration) {
			if closed {
				delete(h.wins, 7)
			} else {
				h.wins[7].win.PID = 73
			}
		}
		if err := fuseGiveBack(h, d, 5); err != nil || len(h.calls) != n+1 {
			t.Fatal("重试前窗口已关闭或被复用", err)
		}
	}
}

func TestFuseRecoverLocked(t *testing.T) {
	noFuseSleep(t)
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	stage := h.wins[7].win.Frame
	n := len(h.calls)
	h.locked = true
	a.fuseQuit()
	if len(h.calls) != n || len(loadFuseRestore(fuseRestorePath())) != 1 {
		t.Fatal("锁屏时退出只能保留清单")
	}
	a.fuseOwed = nil
	_ = os.Remove(fuseResumePath()) // 像被强杀那样：只有清单
	a.fuseRecoverAtStart()
	*now = now.Add(2 * time.Second)
	a.fuseTick()
	a.fuseEnterTarget()
	if !a.fuseGiving || a.fuse != nil || len(h.calls) != n || h.wins[7].win.Frame != stage {
		t.Fatal("锁屏期间不应写入或丢失清单")
	}
	h.locked = false
	*now = now.Add(2 * time.Second)
	a.fuseTick()
	if a.fuseGiving || h.wins[7].win.Frame != fuseTestOrigin || len(loadFuseRestore(fuseRestorePath())) != 0 || len(h.calls) != n+1 {
		t.Fatal("解锁后应自动放回")
	}
}

func TestFuseRecoverKeepsOrigin(t *testing.T) {
	noFuseSleep(t)
	a, _, h, _ := fuseTestApp(t)
	a.fuseEnterTarget()
	w := h.wins[7]
	w.busy = 99
	a.fuseQuit()
	a.fuseOwed = nil
	a.fuseRecoverAtStart()
	if len(a.fuseOwed) != 1 || a.fuseGiving {
		t.Fatal("启动恢复失败仍须记住原位，允许继续融合")
	}
	w.busy = 0
	a.fuseEnterTarget()
	if a.fuse == nil || a.fuse.cur.Origin != fuseTestOrigin || len(a.fuseOwed) != 0 {
		t.Fatal("重新加入不得覆盖原位")
	}
	a.fuseExit("test")
	if w.win.Frame != fuseTestOrigin {
		t.Fatal("原位丢失")
	}
}

type fuseAXMissing struct{ *fakeFuseHost }

func (h fuseAXMissing) SetFrame(uint32, macos.Rect) (macos.Rect, error) {
	return macos.Rect{}, macos.ErrNoWindow
}

// 锁屏或桌面切换时 AX 可能看不见窗口，窗口服务器仍确认它存在且位置不对。
func TestFuseRecoverWhenAXUnavailable(t *testing.T) {
	noFuseSleep(t)
	h := fuseAXMissing{newFakeFuseHost(macos.Win{ID: 7, PID: 42, Frame: fuseWinB})}
	path := filepath.Join(t.TempDir(), fuseRestoreFile)
	d := fuseDock{ID: 7, PID: 42, Origin: fuseTestOrigin}
	if err := saveFuseRestore(path, []fuseDock{d}); err != nil {
		t.Fatal(err)
	}
	if restored, _ := fuseRecover(h, path, func(string) {}); restored != 0 || len(loadFuseRestore(path)) != 1 {
		t.Fatal("AX 暂时找不到真实窗口时不能丢掉清单")
	}
	h.wins[7].win.Frame = fuseTestOrigin
	if restored, _ := fuseRecover(h, path, func(string) {}); restored != 1 || len(loadFuseRestore(path)) != 0 {
		t.Fatal("确认到位后应清除记录")
	}
}

func (h *fakeFuseHost) HasDisplay(macos.Rect) bool { return !h.screenLost }

func TestFuseRecoverMissingDesktop(t *testing.T) {
	a, _, h, now := fuseTestApp(t)
	a.fuseEnterTarget()
	other := fuseWinB
	fuseAddWin(a, h, 8, 43, "Editor", other)
	a.fuseEnterTarget()
	n := len(h.calls)
	h.screenLost = true
	a.fuseExit("测试")
	if a.fuseGiving || len(h.calls) != n || len(a.fuseOwed) != 2 {
		t.Fatal("断屏期间不应请求移动或阻止融合")
	}
	a.fuseOwed = nil
	a.fuseRecoverAtStart()
	if a.fuseGiving || len(a.fuseOwed) != 2 || len(h.calls) != n {
		t.Fatal("断屏启动应保留记录，允许继续融合")
	}
	h.screenLost = false
	h.wins[8].otherSpace = true
	*now = now.Add(3 * time.Second)
	a.fuseTick()
	*now = now.Add(time.Second) // 停稳了（两次看到同一位置）才放
	a.fuseTick()
	if h.wins[7].win.Frame != fuseTestOrigin || len(h.calls) != n+1 || len(a.fuseOwed) != 1 {
		t.Fatal("只处理自己桌面已就绪的窗口")
	}
	h.wins[8].otherSpace = false
	*now = now.Add(3 * time.Second)
	a.fuseTick()
	*now = now.Add(time.Second)
	a.fuseTick()
	if len(a.fuseOwed) != 0 || h.wins[8].win.Frame != other || len(h.calls) != n+2 {
		t.Fatal("桌面恢复后应归位")
	}
}

// gateFuseHost：改位置时先等别的应用也来改，量得出「不同应用同时放、同一应用挨个来」。
type gateFuseHost struct {
	*fakeFuseHost
	mu     sync.Mutex
	apps   int           // 等几个应用都来了才放行
	seen   map[int32]int // 进程 → 正在改位置的窗口数
	open   chan struct{}
	alone  bool // 等不到别的应用
	queued bool // 同一应用的两扇同时在改
}

func (h *gateFuseHost) Owner(id uint32) (int32, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.fakeFuseHost.Owner(id)
}

func (h *gateFuseHost) Bounds(id uint32) (macos.Rect, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.fakeFuseHost.Bounds(id)
}

func (h *gateFuseHost) OnScreen(id uint32) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.fakeFuseHost.OnScreen(id)
}

func (h *gateFuseHost) Forget(id uint32) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.fakeFuseHost.Forget(id)
}

func (h *gateFuseHost) SetFrame(id uint32, r macos.Rect) (macos.Rect, error) {
	h.mu.Lock()
	pid := h.wins[id].win.PID
	h.queued = h.queued || h.seen[pid] > 0
	h.seen[pid]++
	if len(h.seen) == h.apps {
		select {
		case <-h.open:
		default:
			close(h.open)
		}
	}
	h.mu.Unlock()
	late := false
	select {
	case <-h.open:
	case <-time.After(5 * time.Second):
		late = true
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.alone = h.alone || late
	h.seen[pid]--
	return h.fakeFuseHost.SetFrame(id, r)
}

// 退出应用时放回窗口：不同应用同时放，同一应用挨个来；没答复的只影响它自己那一项结果。
func TestFuseGiveBackAllByApp(t *testing.T) {
	at := func(x float64) macos.Rect { return macos.Rect{X: x, Y: 40, W: 800, H: 600} }
	win := func(id uint32, pid int32) macos.Win { return macos.Win{ID: id, PID: pid, Frame: at(900)} }
	h := &gateFuseHost{fakeFuseHost: newFakeFuseHost(win(1, 10), win(2, 10), win(3, 20), win(4, 30)),
		apps: 3, seen: map[int32]int{}, open: make(chan struct{})}
	h.wins[3].busy = 1
	docks := []fuseDock{{ID: 1, PID: 10, Origin: at(1)}, {ID: 3, PID: 20, Origin: at(3)}, {ID: 2, PID: 10, Origin: at(2)}, {ID: 4, PID: 30, Origin: at(4)}}
	errs := fuseGiveBackAll(h, docks)
	if h.alone || h.queued {
		t.Fatalf("应按应用同时放（有应用没等到别的=%v），同一应用挨个来（同时改了两扇=%v）", h.alone, h.queued)
	}
	for i, d := range docks {
		busy := d.ID == 3
		if home := h.wins[d.ID].win.Frame == d.Origin; home == busy || errors.Is(errs[i], macos.ErrWindowBusy) != busy {
			t.Errorf("窗口 %d：放回=%v 结果=%v", d.ID, home, errs[i])
		}
	}
}
