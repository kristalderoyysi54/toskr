package main

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 连着收进来几条时还是一个气泡，写「已捕获 ×3」。指针停上去，在标题下面列出最近三条，每条单独归组或撤销。
// 标题那一行和右上角的按钮不动，只往下展开；点过之后按钮也留在原处，免得手底下换成了别的。

const (
	hudBurstRows = 3
	hudBurstHead = 28 // 标题那一行：收着时两行字，展开后一行字，高度一样
	hudBurstRow  = 30
	hudBurstPick = 26 // 点开「归到分组」后多出来的一行
	// 窗口一次给够（三行都点开、上面还有「替换相似旧卡」）；没画东西的地方照样点得穿
	hudBurstH = 14 + hudBurstHead + 26 + hudBurstRows*(hudBurstRow+hudBurstPick) + 6 + 12 + 36
)

// hudCaught 是连着收进来的其中一条。
type hudCaught struct {
	kind, id, text string // kind：note / task（openItem 认的）
	state          func() (gone, edited bool)
	file           bool             // 在收件箱里，能归组
	steps          []undoStep       // 能往回撤的：收进来那一步，归过组再加一步
	picks          []fileSuggestion // 「归到分组」点开了
	to             string           // 归到了哪个分组
	said           string           // 处理完了，写在按钮的位置：已撤销 / 改过了，留着
	off            bool             // 撤掉了，不算在 ×N 里
}

// hudCatch 把刚出气泡的那条记进这一串；隐身时没弹气泡，不记。
func (a *app) hudCatch(x hudCaught) {
	if a.store.Settings().Stealth {
		return
	}
	x.steps = []undoStep{a.undoLog[len(a.undoLog)-1]}
	a.hudBurst, a.hudBurstAt = append(a.hudBurst, x), time.Time{}
	if a.hudBurstOn() && a.hud != nil {
		a.hud.SetSize(hudW, hudBurstH)
	}
}

// hudBurstOn：眼前的气泡是连着收的几条，而且每一条都认得出（中间夹着别的「已加到…」就照旧，只能撤最后一条）。
func (a *app) hudBurstOn() bool {
	return a.hudKind == "added" && len(a.hudBurst) > 1 && len(a.hudBurst) == a.hudStreak
}

func (a *app) hudBurstShown() []hudCaught { return a.hudBurst[max(0, len(a.hudBurst)-hudBurstRows):] }

// hudBurstBottom：展开后气泡的下沿。能点的区域按它算：展开的动画没走完时，指针往下移不会被当成移开。
func (a *app) hudBurstBottom() int {
	h := 14 + hudBurstHead + 6
	if a.hudReplaceTo != "" {
		h += 26
	}
	for _, x := range a.hudBurstShown() {
		h += hudBurstRow
		if x.picks != nil {
			h += hudBurstPick
		}
	}
	return h
}

// hudBurstList：展开后的那几行，先收的在上。
func (a *app) hudBurstList(c *ui.Context, ink ui.Color) {
	if a.hudBurstAt.IsZero() {
		a.hudBurstAt = c.Now()
	}
	tapped := func(e ui.Element) bool { // 刚换过内容：连点的第二下不算
		if !e.Clicked() || c.Now().Sub(a.hudBurstAt) < 300*time.Millisecond {
			return false
		}
		a.hudBurstAt = c.Now()
		return true
	}
	fold := foldTransition
	fold.Duration = 160 * time.Millisecond
	ui.Column(c).FillWidth().Key("hud-burst").Transition(fold).Children(func() {
		rows := a.hudBurstShown()
		for i := range rows {
			x := &rows[i]
			ui.Column(c).FillWidth().Key("hb-" + x.id).Children(func() { a.hudBurstLine(c, ink, x, tapped) })
		}
	})
}

func (a *app) hudBurstLine(c *ui.Context, ink ui.Color, x *hudCaught, tapped func(ui.Element) bool) {
	ui.Box(c).FillWidth().Height(1).Background(ink.Alpha(0.1))
	ui.Row(c).FillWidth().Height(hudBurstRow - 1).Gap(4).AlignItems(ui.Center).Children(func() {
		body := tipOf(c, ui.Row(c).Grow(1).Basis(0).Height(22).Margin(0, 0, 0, -5).Padding(0, 5).Radius(rr(6)).AlignItems(ui.Center), x.text).
			Role(ui.RoleButton).Label(tr("看这一条：") + x.text)
		col := ink.Alpha(0.85)
		switch {
		case x.off:
			col = ink.Alpha(0.4)
		case body.Hovered():
			body.Background(ink.Alpha(0.06))
		}
		body.Children(func() { tightText(c, x.text, 11, 15, 400, col).Grow(1).Basis(0) })
		if !x.off && tapped(body) {
			a.closeHUD()
			a.openItem(x.kind, x.id)
			return
		}
		if x.said != "" {
			text(c, x.said, 10, 14, 400, ink.Alpha(0.55)).SingleLine().Shrink(0).Margin(0, 4, 0, 0)
			return
		}
		back := tr("撤销")
		switch {
		case x.to != "":
			back = tr("放回收件箱")
			tipOf(c, ui.Row(c).Height(20).Padding(0, 4).Gap(3).AlignItems(ui.Center).Shrink(0), x.steps[len(x.steps)-1].text).Children(func() {
				licon(c, "check", 10, ink.Alpha(0.6))
				text(c, preview(x.to, 6), 10, 14, 500, ink.Alpha(0.6)).SingleLine()
			})
		case x.file:
			b := hudSmall(c, ink, "folder-input", tr("归到分组")).Label(tr("归到分组：") + x.text)
			if x.picks != nil {
				b.Background(ink.Alpha(0.12))
			}
			if tapped(b) {
				a.hudBurstPick(x)
			}
		}
		u := tipOf(c, ui.Box(c).Size(22, 22).Radius(rr(6)).Center().Shrink(0), back).Role(ui.RoleButton).Label(tr("撤销：") + x.text)
		if u.Hovered() {
			u.Background(ink.Alpha(0.1))
		}
		u.AnimatePose(ui.Pose{Scale: pressScale(u.Pressed(), 0.94)}, tweenControl)
		u.Children(func() { licon(c, "undo-2", 12, ink.Alpha(0.75)) })
		if tapped(u) {
			a.hudBurstUndo(x)
		}
	})
	if x.picks == nil {
		return
	}
	ui.Row(c).FillWidth().Height(hudBurstPick).Padding(0, 0, 6, 0).Gap(4).Children(func() {
		a.hudFileChips(c, ink, x.picks, func(b ui.Element, section string) {
			if tapped(b) {
				a.hudBurstFile(x, section)
			}
		})
	})
}

// hudBurstPick 点开 / 收起一条的去向。
func (a *app) hudBurstPick(x *hudCaught) {
	n, ok := a.store.Note(x.id)
	switch {
	case x.picks != nil:
		x.picks = nil
	case !ok || n.Section != store.SectionInbox: // 气泡还开着时，在面板里挪走或删掉了
		x.said = tr("已不在收件箱")
	default:
		x.picks = a.newFileIndex(a.store.Notes()).choices(n, 3)
	}
}

func (a *app) hudBurstFile(x *hudCaught, section string) {
	x.picks = nil
	if a.fileInbox([]string{x.id}, func(store.Note) string { return section }, true) == 0 {
		x.said = tr("已不在收件箱")
		return
	}
	x.steps, x.to = append(x.steps, a.undoLog[len(a.undoLog)-1]), a.sectionLabel(section)
}

// hudBurstUndo 撤一条最近的一步：归过组的先放回收件箱，再撤才是删掉。
func (a *app) hudBurstUndo(x *hudCaught) {
	s := x.steps[len(x.steps)-1]
	a.forgetUndo(s.id)
	if len(x.steps) > 1 {
		x.steps, x.to = x.steps[:len(x.steps)-1], ""
		s.fn()
		return
	}
	x.picks = nil
	switch gone, edited := x.state(); {
	case gone:
		x.said, x.off = tr("已不在了"), true
	case edited:
		x.said = tr("改过了，留着")
	default:
		x.said, x.off = tr("已撤销"), true
		s.fn()
	}
	if n := len(a.hudBurst); !slices.ContainsFunc(a.hudBurst, func(x hudCaught) bool { return !x.off }) {
		a.hudInstead("undone", trn("已撤销 %d 条", n), "")
	}
}

// hudUndoAll：这一串全部撤掉，列不下的也算。改过的留着，写明几条。
func (a *app) hudUndoAll() {
	undone, kept := 0, 0
	for _, x := range slices.Backward(a.hudBurst) {
		if x.off {
			continue
		}
		for _, s := range x.steps {
			a.forgetUndo(s.id)
		}
		switch gone, edited := x.state(); {
		case edited && !gone:
			kept++
		case !gone:
			x.steps[0].fn()
			undone++
		}
	}
	kind, msg, sub := "undone", trn("已撤销 %d 条", undone), ""
	if kept > 0 {
		sub = trn("改过的 %d 条留着没删", kept)
	}
	if undone == 0 {
		kind, msg, sub = "info", cmpOr(sub, tr("这几条已经不在了")), ""
	}
	a.hudInstead(kind, msg, sub)
}

// hudInstead：在气泡里点出来的结果，原地换掉这个气泡，不留残影、不重播进场。
func (a *app) hudInstead(kind, text, sub string) {
	a.showHUDForce(kind, text)
	a.hudSub, a.hudStep = sub, 0
	a.hudGhost, a.hudAt = nil, time.Now().Add(-time.Second)
}
