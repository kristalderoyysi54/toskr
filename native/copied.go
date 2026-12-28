package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// 点按钮复制：按钮自己变成绿勾，停两秒；被复制的文字扫过一层浅色。不另弹「已复制」——眼睛就在按钮上，隐身模式下也看得到。
// 菜单和快捷键复制没有留在屏上的按钮，照旧弹气泡；复制失败、顺手删了东西（带撤销）的也照旧弹。

const (
	copiedFor = 2 * time.Second
	sweepIn   = 340 * time.Millisecond // 从左扫到右
	sweepHold = 200 * time.Millisecond
	sweepOut  = 420 * time.Millisecond

	copiedIcon = "copied" // licon 认这个名字：绿勾
)

// lastCopy：最近一次点按钮复制，全应用只记一处。key 既认按钮，也认被复制的那段文字（卡片用 copyKey）。
var lastCopy struct {
	key   string
	at    time.Time
	doing bool // copyBy 正在复制，还没说成没成
}

func copyKey(noteID string) string { return "note:" + noteID }

// copyBy 执行一次由按钮点出来的复制；成功了（saidCopied）按钮变勾。key 为空的不是复制按钮，照常执行。
func copyBy(c *ui.Context, key string, do func()) {
	lastCopy.doing = key != ""
	do()
	if key != "" && !lastCopy.doing {
		lastCopy.key, lastCopy.at = key, c.Now()
		c.Invalidate()
	}
	lastCopy.doing = false
}

// saidCopied：复制好了。点按钮来的由按钮说，其余弹气泡。
func (a *app) saidCopied(msg string) {
	if lastCopy.doing {
		lastCopy.doing = false
		return
	}
	a.showHUD("ok", msg)
}

func sinceCopy(c *ui.Context, key string) (time.Duration, bool) {
	d := c.Now().Sub(lastCopy.at)
	return d, key != "" && lastCopy.key == key && d >= 0
}

// justCopied：这颗按钮两秒内刚复制过；到点自己变回去。
func justCopied(c *ui.Context, key string) bool {
	d, ok := sinceCopy(c, key)
	if !ok || d >= copiedFor {
		return false
	}
	c.After(copiedFor - d)
	return true
}

// copyIcon：复制按钮此刻该画的图标——平时是 icon，刚复制完是绿勾。
func copyIcon(c *ui.Context, key, icon string) string {
	if justCopied(c, key) {
		return copiedIcon
	}
	return icon
}

// copyLabel：只有字的复制按钮，变成「已复制」。
func copyLabel(c *ui.Context, key, label string) string {
	if justCopied(c, key) {
		return tr("已复制")
	}
	return label
}

// sweepText：这段文字刚被复制——一层浅色从左扫到右，停一下再淡掉。
func sweepText(c *ui.Context, e ui.Element, key string) ui.Element {
	d, ok := sinceCopy(c, key)
	if !ok || d >= sweepIn+sweepHold+sweepOut {
		return e
	}
	c.Invalidate()
	wash := stok(c).primary.Alpha(0.14 * (1 - max(0, float32(d-sweepIn-sweepHold)/float32(sweepOut))))
	p := float32(d) / float32(sweepIn)
	if p >= 1 || reduceMotion(c) {
		return e.Background(wash)
	}
	p = 1 - (1-p)*(1-p) // 先快后慢
	return e.LinearGradient(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{{Color: wash, At: 0}, {Color: wash, At: p}, {Color: wash.Alpha(0), At: min(1, p+0.03)}, {Color: wash.Alpha(0), At: 1}}})
}
