package main

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/shot"
)

// 图内翻译的对照：识别面板里「原文 / 译文 / 对照」三格切换；按住翻译按钮临时看原图。

// translation：画在图上的那份译文（没有为 nil）。
func (e *shotEditor) translation() *shot.Shape {
	for _, s := range e.hist.Shapes {
		if s.Kind == shot.Translate {
			return s
		}
	}
	return nil
}

// peekOriginal：按着翻译按钮时图上显示原文；按得够久就算「看一眼」，松手回到译文、不取消。
func (e *shotEditor) peekOriginal(c *ui.Context, pressed bool) {
	const hold = 300 * time.Millisecond
	switch {
	case pressed && e.peekAt.IsZero():
		e.peekAt, e.peeked = c.Now(), false
		c.Invalidate()
		c.After(hold)
	case pressed:
		if left := hold - c.Now().Sub(e.peekAt); left > 0 {
			c.After(left)
		} else {
			e.peeked = true
		}
	case !e.peekAt.IsZero():
		e.peekAt = time.Time{}
		c.Invalidate()
	}
}

// lineText：识别出的一行按当前这格给出的文字。
func (o *shotOCR) lineText(src string) []string {
	dst, ok := o.trans[src]
	switch {
	case !ok || o.mode == 0:
		return []string{src}
	case o.mode == 1 || dst == src:
		return []string{dst}
	}
	return []string{src, dst}
}

// transSwitch：图上有译文时，面板标题右边的三格切换；译文取消了就回到原文。
func (o *shotOCR) transSwitch(c *ui.Context, pal shotPalette, s *shot.Shape) {
	if o.busy || len(o.lines) == 0 {
		return
	}
	if s == nil {
		if o.mode != 0 {
			o.mode, o.trans = 0, nil
			o.syncText()
		}
		return
	}
	o.trans = map[string]string{}
	for _, it := range s.Items {
		o.trans[it.Src] = it.Text
	}
	ui.Row(c).Padding(2).Gap(2).Radius(rr(8)).Background(pal.accent).Shrink(0).Children(func() {
		for i, label := range []string{trAs("原文", "Original"), trAs("译文", "Translated"), trAs("对照", "Both")} {
			b := ui.Box(c).Height(18).Padding(0, 7).Radius(rr(6)).Center().Key("trans-" + itoa(i)).Role(ui.RoleButton).Label(label)
			col, weight := pal.muted, 500
			switch {
			case o.mode == i:
				b.Background(pal.surface).Shadow(0, 1, 2, 0, pal.k.floatShadowA)
				col, weight = pal.fg, 600
			case b.Hovered():
				b.Background(pal.hover)
				col = pal.fg
			}
			b.Children(func() { text(c, label, 11, 14, weight, col).SingleLine() })
			if b.Clicked() && o.mode != i {
				o.mode = i
				o.syncText()
			}
		}
	})
}
