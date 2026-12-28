package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const fuseDivider = "divider"

// dividerRects：并排各扇之间的分隔线（第 i 条在第 i 扇与第 i+1 扇之间）。用实际间隙的中点，终端按字符对齐后手柄和鼠标命中区仍在同一位置。
func (f *fusion) dividerRects() []mygo.Rectangle {
	p := f.split
	stage := fuseStage(f.frame.Width, f.frame.Height)
	out := make([]mygo.Rectangle, 0, len(p.frames))
	for i := 1; i < len(p.frames); i++ {
		l, r := p.frames[i-1], p.frames[i]
		center := int(math.Round((l.X+l.W+r.X)/2)) - f.frame.X
		out = append(out, mygo.Rectangle{X: center - fuseSplitGap/2, Y: stage.Y, Width: fuseSplitGap, Height: stage.Height})
	}
	return out
}

// dividerRect：第一条分隔线（两扇并排时就是那一条）。
func (f *fusion) dividerRect() mygo.Rectangle { return f.dividerRects()[0] }

func (a *app) fuseDividerView(c *ui.Context, f *fusion) {
	p := f.split
	for i, r := range f.dividerRects() {
		a.fuseSeamView(c, f, i, r)
		if s := a.fuseDividerAt(c, f, i, r); s != nil {
			fuseAsync(func() { a.onMain(func() { a.fuseSolo(f, p, s) }) })
			return
		}
	}
}

func (a *app) fuseDividerAt(c *ui.Context, f *fusion, i int, r mygo.Rectangle) *fuseSlot {
	active := f.resize != nil && f.resize.edge == fuseDivider && f.resize.div == i
	key := "fusion-divider"
	if i > 0 {
		key += "-" + itoa(i)
	}
	b := ui.Box(c).Absolute().Left(float32(r.X)).Top(float32(r.Y)).Size(float32(r.Width), float32(r.Height)).
		Key(key).Label(trAs("调整横排窗口宽度，双击等分", "Resize split windows. Double-click to even out")).
		Description(trAs("右键单独看一扇", "Right-click to view one window alone")).Cursor(ui.CursorResizeEW).Center()
	ink := fuseInkOn(a.fuseTintOf(tok(c))).fg
	line, grip := ink.Alpha(.14), ink.Alpha(.52)
	if active || f.resize == nil && b.Hovered() {
		accent := stok(c).primary
		line, grip = accent.Alpha(.48), accent
		if active {
			line = accent.Alpha(.8)
		}
	}
	b.Children(func() { // 悬停、拖动时颜色渐变过去
		fadeColor(ui.Box(c).Absolute().Top(0).Bottom(0).Left(2.5).Width(1).PassThrough(), "line", line, tweenControl)
		fadeColor(ui.Box(c).Size(3, 36).Radius(1.5).PassThrough(), "grip", grip, tweenControl)
	})
	var solo *fuseSlot
	b.ContextMenu(func(m *ui.Menu) {
		for j, s := range f.split.slots {
			name := a.slotName(s)
			if s.own != nil {
				name = s.Title
			}
			if m.Item(trAs("单独看 ", "View alone · ") + name).ID("solo-" + itoa(int(s.ID))).
				Subtitle(fmt.Sprintf(trAs("从左数第 %d 扇", "Pane %d from the left"), j+1)).Chosen() {
				solo = s
			}
		}
	})
	a.fuseDividerInput(b, f, i)
	if active {
		label := fuseSplitPercents(f.split, f.stage.W)
		w := float32(max(104, 22+7*len([]rune(label))))
		ui.Box(c).Absolute().Bottom(fusePad+14).Left(float32(r.X+r.Width/2)-w/2).Size(w, 26).Radius(13).
			Background(ui.RGBA(28, 29, 33, 220)).Center().PassThrough().Key("fusion-ratio").Transition(fusePillTr(c)).Children(func() {
			text(c, label, 12, 16, 600, ui.RGB(255, 255, 255)).FontFeatures("tnum").SingleLine()
		})
	}
	return solo
}

// fuseSplitPercents：拖分隔线时的比例胶囊——各扇占可用宽度的百分比（两扇「58%  ·  42%」，多扇省掉百分号）。
func fuseSplitPercents(p *fuseSplit, stageW float64) string {
	n := len(p.frames)
	usable := stageW - float64(n-1)*fuseSplitGap
	parts := make([]string, n)
	left := 100
	for i, fr := range p.frames {
		pct := int(math.Round(100 * fr.W / usable))
		if i == n-1 {
			pct = left
		}
		left -= pct
		parts[i] = itoa(pct)
		if n == 2 {
			parts[i] += "%"
		}
	}
	sep := " · "
	if n == 2 {
		sep = "  ·  "
	}
	return strings.Join(parts, sep)
}

// fuseSplitEqualize：双击分隔线，各扇等分（已经等分就不动）。
func (a *app) fuseSplitEqualize(f *fusion) bool {
	p := f.split
	if p == nil || f.overview != nil || a.fuseDropBusy() {
		return false
	}
	even := fuseEqualShares(len(p.slots))
	same := true
	for i, s := range p.shares {
		same = same && math.Abs(s-even[i]) < .01
	}
	if same {
		return true
	}
	np := p.clone()
	np.shares = even
	a.fuseVeilHold(f)
	a.fusePlaceSplit(f, np, f.cur, func(ok bool) {
		a.fuseVeilDrop(f)
		if ok {
			a.fuseSnapshot()
		}
	})
	return true
}
