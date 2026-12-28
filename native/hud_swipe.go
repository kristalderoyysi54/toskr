package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// 往右拨走气泡：按着标题那块拖，或在触控板上两指往右扫。拨过 45 点、或者够快，松手就滑出去；不够就回原位。

const (
	hudSwipeFar  = 45                     // 点
	hudSwipeFast = 0.11                   // 点 / 毫秒
	hudSwipeMin  = 4                      // 挪不到这么多的算点击
	hudSwipeOut  = 200 * time.Millisecond // 滑出去
	hudSwipeRest = 90 * time.Millisecond  // 两指扫：这么久没有新的滚动，就当手抬起来了
)

type hudSwipe struct {
	by   string    // 哪一块在接这次拨动；空 = 没有
	x    float32   // 往右挪了多少；滑出去时是起点
	at   time.Time // 开始拨
	last time.Time // 两指扫：最近一次滚动
	out  time.Time // 开始滑出去
}

// hudPress：气泡里可点的一块（标题、小药丸），也能按着往右拖。返回这一下是不是点击。
func (a *app) hudPress(c *ui.Context, e ui.Element, by string) bool {
	s := &a.hudSwipe
	click := e.Clicked()
	dx, _, held := e.Dragged()
	switch {
	case !s.out.IsZero():
		return false
	case held && s.by != by:
		*s = hudSwipe{by: by, at: c.Now(), x: dx}
	case held:
		s.x += dx
	case s.by == by:
		click = click && abs32(s.x) <= hudSwipeMin
		a.hudSwipeEnd(c.Now())
		c.Invalidate()
	}
	return click && !held
}

// hudSwipeEnd：手松开了——滑出去，或回原位。
func (a *app) hudSwipeEnd(now time.Time) {
	s := &a.hudSwipe
	s.by = ""
	ms := float32(now.Sub(s.at)) / float32(time.Millisecond)
	if s.x >= hudSwipeFar || s.x > hudSwipeMin && ms > 0 && s.x/ms > hudSwipeFast {
		s.out = now
		a.closeHUD()
	}
}

// hudScroll：触控板两指横扫。这里不在构建里，时刻只能取事件自带的。
func (a *app) hudScroll(ev ui.InputEvent) bool {
	s := &a.hudSwipe
	if ev.Kind != ui.InputScroll || !ev.Precise || !s.out.IsZero() || s.by == "" && abs32(ev.DX) <= abs32(ev.DY) {
		return false
	}
	switch {
	case s.by != "" && s.by != "scroll": // 正按着拖
	case ev.Momentum: // 手已经抬起来，剩下的是惯性
		if s.by != "" {
			a.hudSwipeEnd(ev.Time)
		}
	case s.by == "":
		*s = hudSwipe{by: "scroll", at: ev.Time, last: ev.Time, x: -ev.DX}
	default:
		s.x, s.last = s.x-ev.DX, ev.Time
	}
	if a.hud != nil {
		a.hud.Invalidate()
	}
	return true
}

// hudSwipeShift：这一帧气泡往右挪多少、还剩多少不透明度。
func (a *app) hudSwipeShift(c *ui.Context, bubble ui.Element) (x, op float32) {
	s := &a.hudSwipe
	if s.by == "scroll" {
		if wait := hudSwipeRest - c.Now().Sub(s.last); wait > 0 {
			c.After(wait)
		} else {
			a.hudSwipeEnd(c.Now())
			c.Invalidate()
		}
	}
	switch {
	case !s.out.IsZero() && reduceMotion(c):
		return s.x, 1 // 停在原处，随离场淡掉
	case !s.out.IsZero():
		t := min(1, float32(c.Now().Sub(s.out))/float32(hudSwipeOut))
		if t < 1 {
			c.AnimationFrame()
		}
		t = easeMOut(t)
		return s.x + (hudW-s.x)*t, 1 - t
	case s.by == "":
		return bubble.AnimateTo("swipe", 0, tweenTw), 1
	case s.x < 0: // 往左拉不动
		return bubble.Jump("swipe", s.x/(1.5-s.x/20)), 1
	}
	return bubble.Jump("swipe", s.x), 1
}
