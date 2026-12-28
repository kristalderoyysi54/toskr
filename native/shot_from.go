package main

import (
	"slices"
	"time"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

// 按下截图键那一刻记下的两样：前台窗口里是哪个网页（写进卡片），剪贴板里原来是什么（撤销时放回）。
// 都放到后台去读，读多久都不挡着截图。

// shotFrom：一张截图的出处。
type shotFrom struct {
	front, frontID string
	web            *shotWeb  // nil = 不写网页（钉图、排除名单里的应用、截的不是那扇窗口）
	clip           *shotClip // nil = 撤销时不动剪贴板
}

// shotWeb：前台窗口里的网页。done 关闭之后才能看地址和标题。
type shotWeb struct {
	pid        int32
	done       chan struct{}
	url, title string
}

func (a *app) readShotWeb(f macos.FrontApp) *shotWeb {
	st := a.store.Settings()
	if slices.Contains(st.ExcludedApps, f.BundleID) || slices.Contains(st.ClipExcludedApps, f.BundleID) {
		return nil
	}
	w := &shotWeb{pid: f.PID, done: make(chan struct{})}
	go func() {
		defer close(w.done)
		start := time.Now()
		w.url, w.title = capturePageSource(a.sys, w.pid, "")
		diag.Push("截图: 前台网页 读到=%v %dms", w.url != "", time.Since(start).Milliseconds())
	}()
	return w
}

// put 把网页写进 n。还没读完的返回 false：先入库，读到了再补（shotWebLate）。
func (w *shotWeb) put(n *store.Note) bool {
	if w == nil {
		return true
	}
	select {
	case <-w.done:
		n.SourceURL, n.SourceTitle = w.url, w.title
		return true
	default:
		return false
	}
}

func (a *app) shotWebLate(id string, w *shotWeb) {
	go func() {
		<-w.done
		a.onMain(func() {
			if a.store.SetSource(id, w.url, w.title) == nil {
				a.reload()
			}
		})
	}()
}

// from：这块屏上的选区截的是哪里。选区中间那扇窗口不是前台应用的，就不写它的网页（多屏时浏览器可能在另一块屏上）。
func (s *shotSession) from(d *shotDisplay) shotFrom {
	f := shotFrom{front: s.front, frontID: s.frontID, web: s.web, clip: s.clip}
	if r := d.ed.sel; r != nil && f.web != nil && len(d.order) > 0 {
		pid := int32(0)
		if i := shot.WindowAt(d.windows, r.X+r.W/2, r.Y+r.H/2); d.ed.solo != nil {
			pid = d.ed.solo.pid
		} else if i >= 0 {
			pid = s.wins[d.order[i]].PID
		}
		if pid != f.web.pid {
			f.web = nil
		}
	}
	return f
}

// shotClip：剪贴板里原来的内容。done 关闭之后才能看另外两项。
type shotClip struct {
	done  chan struct{}
	count int // 读的时候剪贴板是第几版；-1 = 没留（密码、临时内容、太大）
	items []macos.Item
}

const shotClipMax = 32 << 20 // 撤销记录最多压十步，太大的不留

func (a *app) readShotClip() *shotClip {
	p := &shotClip{done: make(chan struct{}), count: -1}
	go func() {
		defer close(p.done)
		n := a.sys.ChangeCount()
		if core.ClipSecret(a.sys.Types()) {
			return
		}
		items, size := a.sys.Snapshot(), 0
		for _, it := range items {
			for _, b := range it {
				size += len(b)
			}
		}
		if size <= shotClipMax && a.sys.ChangeCount() == n {
			p.count, p.items = n, items
		}
	}()
	return p
}

// back：截图是接在第 before 版后面写进去的，写完是第 wrote 版。剪贴板现在还停在那一版，就放回原来的内容；
// 又复制过别的、截图期间剪贴板变过、原来的没读完或者没留，都不动它。
func (p *shotClip) back(sys core.System, before, wrote int) {
	if p == nil {
		return
	}
	select {
	case <-p.done:
	default:
		return
	}
	if p.count == before && sys.ChangeCount() == wrote {
		core.WriteOwn(sys, p.items)
	}
}
