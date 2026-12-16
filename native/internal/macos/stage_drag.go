//go:build darwin

package macos

import "time"

// DragPointer 模拟一次左键拖动：光标从 (bx, by) 滑到 (fx, fy) 按下，拖到 (tx, ty) 松开，再滑回 (bx, by)。
// 台前调度没有编组接口，把左侧缩略图拖到台上是唯一的做法。光标走得慢、先快后慢，用户看得清它去了哪（用户 2026-12-15 选的）。
// 阻塞约 1.5 秒，不要在主线程调；调用方先确认用户没在动鼠标。按下后停 150ms、到点停 250ms 是实机台前调度认可的节奏，别缩短。
func DragPointer(fx, fy, tx, ty, bx, by float64) {
	load()
	const (
		leftDown, leftUp, moved, dragged = 1, 2, 5, 6 // CGEventType
		clickState                       = 1          // kCGMouseEventClickState
	)
	post := func(typ uint32, x, y float64) {
		ev := cgCreateMouseEvent(0, typ, cgPoint{x, y}, 0)
		if ev == 0 {
			return
		}
		CGEventSetIntegerValueField(ev, fieldSourceUser, SynthMarker)
		if typ != moved {
			CGEventSetIntegerValueField(ev, clickState, 1)
		}
		CGEventPost(0, ev) // kCGHIDEventTap
		CFRelease(ev)
	}
	x, y := bx, by
	glide := func(typ uint32, tx, ty float64, steps int, gap time.Duration) {
		x0, y0 := x, y
		for i := 1; i <= steps; i++ {
			k := easeInOut(float64(i) / float64(steps))
			x, y = x0+(tx-x0)*k, y0+(ty-y0)*k
			post(typ, x, y)
			time.Sleep(gap)
		}
	}
	glide(moved, fx, fy, 18, 16*time.Millisecond)
	time.Sleep(120 * time.Millisecond)
	post(leftDown, fx, fy)
	defer func() { // 无论怎样都松开并把光标放回去
		post(leftUp, x, y)
		time.Sleep(50 * time.Millisecond)
		glide(moved, bx, by, 18, 16*time.Millisecond)
	}()
	time.Sleep(150 * time.Millisecond)
	glide(dragged, tx, ty, 36, 20*time.Millisecond)
	time.Sleep(250 * time.Millisecond)
}

// easeInOut：0→1 先慢后快再慢。
func easeInOut(k float64) float64 { return k * k * (3 - 2*k) }
