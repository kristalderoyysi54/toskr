package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 收件箱「逐条整理」浮层：一次一条，归类、完成、删除或跳过，「上一条」取回刚处理的。

// inboxTriage：走过的每一步（进度和「上一条」都从这里算）、「更多分组」开着没有和它的搜索字。
type inboxTriage struct {
	hist  []triageStep
	first string // 刚取回来的：排到最前面接着看
	more  bool
	q     string
}

type triageStep struct {
	id   string
	step int    // 气泡里那一步撤销的编号；取回后一起作废
	undo func() // 空 = 跳过的
}

func (a *app) startInboxTriage() {
	a.triageOn, a.triageSkip, a.tri = true, map[string]bool{}, inboxTriage{}
}

// triageQueue：还没处理的条目（跳过的不再出现）。
func (a *app) triageQueue() []store.Note {
	var out []store.Note
	for _, n := range a.inboxOpenNotes() {
		if !a.triageSkip[n.ID] {
			out = append(out, n)
		}
	}
	if i := slices.IndexFunc(out, func(n store.Note) bool { return n.ID == a.tri.first }); i > 0 {
		n := out[i]
		out = slices.Insert(slices.Delete(out, i, i+1), 0, n)
	}
	return out
}

// triageDo：处理当前这条并记下怎么取回。
func (a *app) triageDo(id string, do, undo func()) {
	before := a.hudStep
	do()
	st := triageStep{id: id, undo: undo}
	if a.hudStep != before {
		st.step = a.hudStep
	}
	a.tri = inboxTriage{hist: append(a.tri.hist, st)}
}

func (a *app) triageFile(id, to string) {
	a.triageDo(id, func() { a.fileInbox([]string{id}, func(store.Note) string { return to }, false) },
		func() { _ = a.store.MoveTo(id, store.SectionInbox) })
}

func (a *app) triageDone(id string) {
	undo := func() { _ = a.store.SetDone(id, false) }
	a.triageDo(id, func() {
		_ = a.store.SetDone(id, true)
		a.reload()
		a.showHUDStep("ok", trAs("已标为完成", "Marked done"), func() { undo(); a.reload() })
	}, undo)
}

func (a *app) triageDelete(n store.Note) {
	a.triageDo(n.ID, func() { a.deleteNotesUndo([]string{n.ID}, "") }, func() { _ = a.store.RestoreMany([]store.Note{n}) })
}

func (a *app) triagePass(id string) {
	a.triageDo(id, func() { a.triageSkip[id] = true }, nil)
}

// triageBack：取回上一条。
func (a *app) triageBack() {
	n := len(a.tri.hist)
	if n == 0 {
		return
	}
	last := a.tri.hist[n-1]
	a.tri = inboxTriage{hist: a.tri.hist[:n-1], first: last.id}
	if last.undo == nil {
		delete(a.triageSkip, last.id)
		return
	}
	last.undo()
	if last.step != 0 {
		a.undoLog = slices.DeleteFunc(a.undoLog, func(s undoStep) bool { return s.id == last.step })
	}
	a.reload()
	a.showHUD("undone", trAs("已取回上一条", "Brought back the previous item"))
}

// triagePanel：数字键 1–9 归到对应分组（与「收到哪里」同一套键位），0 从更多分组里搜，⏎ 归到建议分组；
// 空格跳过，d 完成，⌫ 删除，← 上一条，Esc 退出。
func (a *app) triagePanel(c *ui.Context, k tokens) {
	if !a.triageOn || a.page != pageNotes {
		return
	}
	queue := a.triageQueue()
	all := a.allFileTargets()
	// 在别处撤销回来的（气泡、⌘Z）又在队列里了：不再算处理过
	a.tri.hist = slices.DeleteFunc(a.tri.hist, func(s triageStep) bool {
		return slices.ContainsFunc(queue, func(n store.Note) bool { return n.ID == s.id })
	})
	if len(queue) == 0 || len(all) == 0 {
		a.triageOn = false
		if len(queue) == 0 {
			a.showHUD("ok", tr("收件箱整理完了"))
			if len(a.undoLog) > 0 && !a.store.Settings().Stealth { // 这条盖掉了最后一步的「撤销」
				a.hudSub = trAs("⌘Z 撤销上一步", "⌘Z undoes the last step")
			}
		}
		return
	}
	n := queue[0]
	past := len(a.tri.hist)
	total := past + len(queue)
	sug, hasSug := a.inboxSug[n.ID]
	p := stok(c).primary
	secs := all[:min(len(all), 9)]
	if a.tri.more {
		secs = filterSections(all, a.tri.q)
		secs = secs[:min(len(secs), 9)]
	} else if i := slices.IndexFunc(all, func(s store.Section) bool { return hasSug && s.ID == sug.section }); i >= 9 {
		secs = append(slices.Clone(secs), all[i]) // 建议的排在第 10 个以后：直接摆出来
	}
	w, h := c.Size()
	ui.Overlay(c, func() {
		if ui.Box(c).Absolute().Left(0).Top(0).Size(w, h).Background(ui.RGBA(0, 0, 0, 0.18)).Key("triage-dim").Clicked() {
			a.triageOn = false
		}
		pw := min(float32(340), w-24)
		pop := floatSurface(ui.Column(c).Absolute().Left((w-pw)/2).Top(max(12, h*0.14)).Width(pw).Padding(14).Gap(10).Radius(rr(14)).Key("triage"), k)
		switch {
		case a.tri.more: // 在打字：只有输入框收键
		case pop.OverlayShortcut(0, ui.KeyEscape):
			a.triageOn = false
		case pop.OverlayShortcut(0, ui.KeySpace):
			a.triagePass(n.ID)
		case pop.OverlayShortcut(0, ui.KeyEnter):
			if hasSug {
				a.triageFile(n.ID, sug.section)
			}
		case pop.OverlayShortcut(0, ui.KeyBackspace):
			a.triageDelete(n)
		case pop.OverlayShortcut(0, ui.KeyD):
			a.triageDone(n.ID)
		case pop.OverlayShortcut(0, ui.KeyLeft):
			a.triageBack()
		case len(all) > 9 && pop.OverlayShortcut(0, ui.Key0):
			a.tri.more = true
		default:
			for i, s := range secs[:min(len(secs), 9)] {
				if pop.OverlayShortcut(0, digitKeys[i]) {
					a.triageFile(n.ID, s.ID)
				}
			}
		}
		pop.Children(func() {
			// 标题 + 进度
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				licon(c, "layers", 13, k.fg)
				text(c, tr("逐条整理"), 12.5, 18, 600, k.fg)
				ui.Box(c).Grow(1)
				text(c, fmt.Sprintf(tr("第 %d / %d 条"), past+1, total), 10.5, 15, 400, k.muted).Font(fontMono)
			})
			ui.Box(c).Height(3).FillWidth().Radius(2).Background(k.track).Children(func() {
				ui.Box(c).Absolute().Left(0).Top(0).Bottom(0).Width(max(3, (pw-28)*float32(past)/float32(total))).Radius(2).Background(p)
			})
			a.triageItem(c, k, n, pw, h)
			if a.tri.more {
				a.triageSearch(c, k, n, len(all), secs)
			}
			a.triageGrid(c, k, n, secs, len(all) > 9 && !a.tri.more)
			a.triageFoot(c, k, n)
		})
	})
}

// triageItem：当前这条——图、正文（长的在框里滚）、来源。
func (a *app) triageItem(c *ui.Context, k tokens, n store.Note, pw, h float32) {
	ui.Column(c).FillWidth().Padding(10, 12).Gap(4).Radius(rr(10)).Background(k.track).Key("triage-item-" + n.ID).Children(func() {
		text(c, cmpOr(n.Title, cardTitle(n)), 10, 14, 500, k.muted).SingleLine()
		if n.Blur && a.triageShown != n.ID { // 模糊的：同列表遮住，点一下才显示这一张
			cover := tipOf(c, ui.Box(c).Height(38).FillWidth().Key("triage-show").Role(ui.RoleButton).Label(tr("显示正文")), tr("显示正文"))
			cover.Children(func() { blurOverlay(c, k, 16) })
			if cover.Clicked() {
				a.triageShown = n.ID
			}
		} else {
			files := n.MediaFiles()
			body, textH := cmpOr(n.LinkTitle, n.Text), min(float32(152), h*0.24)
			if len(files) > 0 {
				a.cardImages(c, k, files, pw-52, min(140, h*0.22), a.peekThumb)
				textH = 57
			}
			if n.Kind == "image" {
				if body = strings.TrimSpace(imageNoteText(n)); store.IsImagePlaceholder(body) {
					body = ""
				}
			}
			if r := []rune(body); len(r) > 4000 {
				body = string(r[:4000]) + "…"
			}
			if body != "" {
				ui.Scroll(c).MaxHeight(textH).FillWidth().Scrollbars(false).Key("triage-body-" + n.ID).Children(func() {
					t := text(c, body, 12.5, 19, 400, k.fg).Wrap()
					if isCode(n) {
						t.Font(fontMono).FontSize(11.5)
					}
				})
			}
		}
		src := ago(n.CreatedAt, a.now())
		if n.SourceApp != "" {
			src = n.SourceApp + " · " + src
		}
		if n.Kind == "image" {
			src += " · " + cardImageMeta(n)
		}
		text(c, src, 10, 14, 400, k.muted).SingleLine()
	})
}

// triageSearch：「更多分组」的搜索框。⏎ 归到第一个，Esc 回到按键归类。
func (a *app) triageSearch(c *ui.Context, k tokens, n store.Note, total int, secs []store.Section) {
	ui.Row(c).Height(28).Padding(0, 9).Gap(6).Radius(rr(8)).AlignItems(ui.Center).Background(k.fg.Alpha(0.05)).Key("tri-search").Children(func() {
		licon(c, "search", 12, k.muted)
		in := ui.TextInputBase(c, &a.tri.q).Grow(1).Font(fontSans).FontSize(12).FixedLineHeight(16).TextColor(k.fg).
			Placeholder(trn("搜索 %d 个分组…", total)).Focus()
		in.OnTextKey(func(key ui.TextKey) bool {
			switch key.Key {
			case ui.KeyEnter:
				if len(secs) > 0 {
					a.triageFile(n.ID, secs[0].ID)
				}
			case ui.KeyEscape:
				a.tri.more, a.tri.q = false, ""
			default:
				return false
			}
			return true
		})
		kbdHint(c, "Esc", k.muted)
	})
	if len(secs) == 0 {
		text(c, fmt.Sprintf(tr("没有名字含「%s」的分组"), strings.TrimSpace(a.tri.q)), 10.5, 15, 400, k.muted).Padding(6, 2)
	}
}

// triageGrid：分组按钮，每行 3 个；more = 末尾多一个「更多分组…」。
func (a *app) triageGrid(c *ui.Context, k tokens, n store.Note, secs []store.Section, more bool) {
	p := stok(c).primary
	sug, hasSug := a.inboxSug[n.ID]
	cell := func(key, label, tip string, hot bool, kids func(col ui.Color)) bool {
		b := ui.Row(c).Height(30).Grow(1).Basis(0).Gap(5).Padding(0, 6).Radius(rr(8)).AlignItems(ui.Center).Justify(ui.Center).
			Background(k.card).Border(1, k.inputBorder).Key(key).Role(ui.RoleButton).Label(label)
		if tip != "" {
			tipOf(c, b, tip)
		}
		col := k.fg
		switch {
		case hot:
			b.Border(1, p).Background(p.Alpha(0.12))
			col = p
		case b.Hovered():
			b.Border(1, p.Alpha(0.6))
		}
		b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), 0.97)}, tweenControl)
		b.Children(func() { kids(col) })
		return b.Clicked()
	}
	count := len(secs)
	if more {
		count++
	}
	for r := 0; r*3 < count; r++ {
		ui.Row(c).FillWidth().Gap(5).Key("tri-row-" + itoa(r)).Children(func() {
			for i := r * 3; i < r*3+3; i++ {
				switch {
				case i < len(secs):
					s := secs[i]
					isSug := hasSug && sug.section == s.ID
					tip := ""
					if isSug {
						tip = tr("建议：") + sug.why
					}
					if cell("tri-"+s.ID, tr("归到 ")+sectionName(s), tip, isSug, func(col ui.Color) {
						switch {
						case a.tri.more && i == 0:
							text(c, "⏎", 9.5, 13, 500, k.muted).Font(fontMono).Shrink(0)
						case !a.tri.more && i < 9:
							text(c, itoa(i+1), 9.5, 13, 500, k.muted).Font(fontMono).Shrink(0)
						}
						text(c, sectionName(s), 11.5, 16, 500, col).SingleLine().Shrink(1)
						if isSug {
							tag := tr("建议")
							if !a.tri.more {
								tag += " ⏎"
							}
							text(c, tag, 8.5, 12, 600, ui.RGB(255, 255, 255)).Padding(0, 3).Radius(4).Background(p).Shrink(0)
						}
					}) {
						a.triageFile(n.ID, s.ID)
					}
				case i < count:
					if cell("tri-more", trAs("更多分组…", "More groups…"), "", false, func(col ui.Color) {
						text(c, "0", 9.5, 13, 500, k.muted).Font(fontMono).Shrink(0)
						text(c, trAs("更多分组…", "More groups…"), 11.5, 16, 500, col).SingleLine().Shrink(1)
					}) {
						a.tri.more = true
					}
				default: // 末行不满 3 个：补空位，按钮宽度与上一行一致
					ui.Box(c).Grow(1).Basis(0)
				}
			}
		})
	}
}

// triageFoot：上一条在左，完成 / 删除 / 跳过 / 结束在右，都带键位。
func (a *app) triageFoot(c *ui.Context, k tokens, n store.Note) {
	act := func(key, cap, label string) bool {
		b := ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Key(key).Role(ui.RoleButton).Label(label)
		b.Children(func() {
			if !a.tri.more { // 在搜索分组：这些键不管用，只能点
				kbdHint(c, cap, k.muted)
			}
			text(c, label, 10.5, 15, 500, hoverLink(b, k)).SingleLine()
		})
		return b.Clicked()
	}
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		if len(a.tri.hist) > 0 && act("tri-back", "←", trAs("上一条", "Back")) {
			a.triageBack()
		}
		ui.Box(c).Grow(1)
		if act("tri-done", "D", trAs("完成", "Done")) {
			a.triageDone(n.ID)
		}
		if act("tri-del", "⌫", tr("删除")) {
			a.triageDelete(n)
		}
		if act("tri-skip", tr("空格"), tr("跳过")) {
			a.triagePass(n.ID)
		}
		if act("tri-end", "Esc", trAs("结束", "Exit")) {
			a.triageOn = false
		}
	})
}
