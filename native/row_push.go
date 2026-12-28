package main

import (
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
)

// 列表被别的事推动（新内容进来、上一张发完离开）时，刚滑到指针下面的行 0.5 秒内不接受点击：手已经点下去，收不回来，
// 点到的会是另一张卡，双击还会直接发出去（用户 2026-12-25 选「列表刚挪动时，不接受点击」）。
// 只有这些事会叫 rowsPush；自己删除、展开、筛选引起的挪动不拦。

const (
	pushSpan  = 900 * time.Millisecond // 推动之后这么久里的挪动算它引起的
	pushBlock = 500 * time.Millisecond
)

type rowPush struct {
	mark   atomic.Int64 // 最近一次 rowsPush 的时刻；下一帧取走
	at     time.Time    // 同一时刻，按帧的时钟。零值 = 没有要留意的，每帧只多一次判断
	list   pushList
	fresh  bool    // 这一帧刚换了列表：行都是新建的，不算挪动
	origin ui.Rect // 列表内容的左上角：减掉它，滚动就不算挪动
	rows   map[string]rowPlace
}

// pushList 认「还是不是同一个列表」。
type pushList struct {
	page                int
	view, query, filter string
	bar                 bool
}

// rowPlace：一行记下的位置，以及什么时候被推动过。
type rowPlace struct {
	x, y  float32
	known bool
	moved time.Time
}

// rowsPush：列表接下来会挪动，而且不是用户在列表上的动作引起的。任何协程都能调，要在改数据之前。
func (a *app) rowsPush() { a.push.mark.Store(time.Now().UnixNano()) }

// pushBegin：面板每帧开头调一次。
func (a *app) pushBegin(c *ui.Context) {
	p := &a.push
	list := pushList{a.page, a.clipView, a.query, a.noteFilter, a.hbar()}
	p.fresh, p.list = list != p.list, list
	if m := p.mark.Swap(0); m != 0 {
		if d := time.Since(time.Unix(0, m)); d < pushSpan { // 面板藏着的时候来的：等它再露出来，早就不算了
			p.at = c.Now().Add(-d)
		}
	}
	if p.at.IsZero() {
		return
	}
	_, _, over := c.Root().PointerPosition()
	if !over || c.Now().Sub(p.at) >= pushSpan+pushBlock { // 指针不在面板里，没有正要点的
		p.at, p.rows = time.Time{}, nil
		return
	}
	if p.rows == nil || p.fresh {
		p.rows = map[string]rowPlace{}
	}
	c.AnimationFrame() // 位置要到下一帧才量得到；减弱动态时没有别的动画催它画
}

// rowShield：放在一行内容的最后。这一行刚被推到这里时盖上一层，吃掉点击（行上的按钮、右键也在内）；滚动照常。
func (a *app) rowShield(c *ui.Context, box ui.Element, id string) {
	p := &a.push
	if p.at.IsZero() {
		return
	}
	now, b, r := c.Now(), box.LayoutBounds(), p.rows[id] // 上一帧的位置
	live := now.Sub(p.at) < pushSpan
	if b.H == 0 { // 这一帧才有的行：新来的，占了别人的位置
		if live && !p.fresh {
			r.moved = now
		}
	} else {
		x, y := b.X-p.origin.X, b.Y-p.origin.Y
		switch { // 新来的一行是慢慢展开的，下面的行一帧只挪几点：和记下的位置比，挪够半行才算、才重新记
		case !r.known:
			r.x, r.y, r.known = x, y, true
		case 2*abs32(y-r.y) >= b.H || 2*abs32(x-r.x) >= b.W:
			if r.x, r.y = x, y; live {
				r.moved = now
			}
		}
	}
	p.rows[id] = r
	if r.moved.IsZero() || now.Sub(r.moved) >= pushBlock {
		return
	}
	ui.Box(c).Absolute().Top(0).Right(0).Bottom(0).Left(0).Key("row-shield").HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind != ui.InputPointerDown {
			return false
		}
		diag.Push("列表: 这一行刚滑到指针下面，没算这一下点击")
		return true
	})
}
