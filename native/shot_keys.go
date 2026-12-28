package main

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/shot"
)

// 截图遮罩与编辑窗共用的按键：数字选工具、方向键挪选中的标注；以及 Esc 清掉选区后的找回。

// shotToolKeys：工具条从左到右 10 个工具（shotTools 的顺序）对应 1–9、0；调整工具顺序会改变键位。
var shotToolKeys = [...]ui.Key{ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5, ui.Key6, ui.Key7, ui.Key8, ui.Key9, ui.Key0}

// shotToolTip：工具的悬停说明带上按键（「矩形 2」），有用法的写在后面。
func shotToolTip(i int) string {
	t := shotTools[i]
	s := tr(t.label) + " " + strconv.Itoa((i+1)%10)
	if t.tip != t.label {
		s += " · " + tr(t.tip)
	}
	return s
}

// shotToolKey：这一帧按了哪个工具的数字键。
func shotToolKey(c *ui.Context) (shot.Kind, bool) {
	for i, k := range shotToolKeys {
		if c.Shortcut(0, k) {
			return shotTools[i].tool, true
		}
	}
	return "", false
}

// pickTool：选工具；已经选着就退出。
func (e *shotEditor) pickTool(k shot.Kind) {
	e.commitEditing()
	if e.tool == k {
		k = ""
	}
	e.tool = k
}

// arrowStep：方向键的位移，每次 1 pt，⇧ 每次 10 pt。
func arrowStep(c *ui.Context) (dx, dy float64, ok bool) {
	for _, m := range []struct {
		mods ui.Modifiers
		step float64
	}{{0, 1}, {ui.Shift, 10}} {
		switch {
		case c.Shortcut(m.mods, ui.KeyLeft):
			return -m.step, 0, true
		case c.Shortcut(m.mods, ui.KeyRight):
			return m.step, 0, true
		case c.Shortcut(m.mods, ui.KeyUp):
			return 0, -m.step, true
		case c.Shortcut(m.mods, ui.KeyDown):
			return 0, m.step, true
		}
	}
	return 0, 0, false
}

// nudgeShape：方向键挪选中的标注；半秒内连按算一步撤销。
func (e *shotEditor) nudgeShape(now time.Time, dx, dy, W, H float64) {
	p := e.pickedShape()
	next := shot.EditShape(p, "", dx, dy, W, H)
	was, _ := shot.ShapeBounds(p)
	if b, _ := shot.ShapeBounds(next); b == was { // 已经贴边
		return
	}
	if p == e.nudged && now.Sub(e.nudgeAt) < 500*time.Millisecond {
		e.hist.Shapes = replaceShape(e.hist.Shapes, p, next)
	} else {
		e.setHist(shot.CommitShapes(e.hist, replaceShape(e.hist.Shapes, p, next)))
	}
	e.picked, e.nudged, e.nudgeAt = next, next, now
}

// shotCleared：Esc / 右键清掉的选区连同标注，⌘Z 原样放回；在新选区里画下第一笔就不再留。
type shotCleared struct {
	sel        shot.Rect
	hist       shot.History
	undo, redo []shotUndoOp
	solo       *shotSolo
}

func (e *shotEditor) restoreCleared() {
	x := e.cleared
	e.clearSel()
	sel := x.sel
	e.cleared, e.tool = nil, ""
	e.sel, e.hist, e.undoOps, e.redoOps, e.solo = &sel, x.hist, x.undo, x.redo, x.solo
}

// clearedHint：还没重新框选时，在原来选区的位置说明怎么找回。
func (e *shotEditor) clearedHint(c *ui.Context) {
	if e.cleared == nil || e.sel != nil {
		return
	}
	shotNotice(c, e.cleared.sel.X+shotBarGap, e.cleared.sel.Y+shotBarGap, trn("已清空 %d 个标注 · ⌘Z 恢复", len(e.cleared.hist.Shapes)))
}

// shotNotice：遮罩里的黑底提示条（遮罩盖住气泡，提示都走这里）。
func shotNotice(c *ui.Context, x, y float64, s string) {
	ui.Row(c).Absolute().Left(f32(x)).Top(f32(y)).Height(shotNoticeH).Padding(0, 8).AlignItems(ui.Center).Radius(rr(8)).Background(gray(0, 0.75)).IgnoreInput(true).
		Children(func() { text(c, s, 11, 16, 400, colWhite).SingleLine() })
}

// shotSay：截图里的结果提示——遮罩开着时写在选区旁（气泡在遮罩下面看不到），编辑窗照旧用气泡。
func (a *app) shotSay(e *shotEditor, kind, note, hud string) {
	if a.shot != nil {
		for _, d := range a.shot.displays {
			if &d.ed == e {
				e.notice, e.noticeAt = note, time.Time{} // 下一帧起计时
				if d.win != nil {
					d.win.Invalidate()
				}
				return
			}
		}
	}
	a.showHUD(kind, hud)
}
