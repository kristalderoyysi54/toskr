package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 日报窗：独立小窗，三段都能直接改。入口在收工卡的「先看日报草稿」和 ⌘K。

func init() {
	en["%d 段对话"], en["%d 个任务"], en["，另有 %d 段没列"] = "%d {conversation|conversations}", "%d {task|tasks}", ", %d more not listed"
	en["%d 轮"] = "%d {turn|turns}"
}

const (
	dailyW, dailyH       = 600, 540
	dailyMinW, dailyMinH = 520, 400
)

// openDaily：打开日报窗。改过的草稿当天一直留着；没改过的每次打开都重新读一遍。
func (a *app) openDaily() {
	d := a.daily
	if d == nil || !d.facts.at.IsZero() && !sameDay(d.facts.at, a.now()) {
		if d != nil {
			d.stop()
		}
		d = &daily{}
		a.daily = d
	}
	if !d.edited {
		a.dailyRead()
	}
	if a.dailyWin != nil {
		a.dailyWin.Invalidate()
		a.dailyWin.Show()
		a.dailyWin.Focus()
		return
	}
	if a.panel == nil { // 视图测试
		return
	}
	wa := a.detailWorkArea()
	w, h := min(dailyW, wa.Width-48), min(dailyH, wa.Height-48)
	win := mygo.NewWindow(mygo.WindowOptions{
		Title: trAs("日报草稿", "Daily report"), Width: w, Height: h, X: wa.X + (wa.Width-w)/2, Y: wa.Y + (wa.Height-h)/2,
		MinWidth: dailyMinW, MinHeight: dailyMinH, Hidden: true, AlwaysOnTop: true,
		TitleBarStyle: mygo.TitleBarHidden, TrafficLightPosition: &mygo.Point{X: 12, Y: 15},
		Vibrancy: vibrancyFor(a.store.Settings().Glass), Transparent: true,
		Content: ui.View(a.dailyView),
	})
	win.SetVisibleOnAllWorkspaces(true)
	win.OnClose(func(*mygo.CloseEvent) {
		if a.dailyWin == win {
			a.dailyWin = nil
			a.daily.stop()
		}
	})
	a.dailyWin = win
	win.Show()
	win.Focus()
	diag.Push("日报: 打开")
}

func (a *app) closeDaily() {
	if w := a.dailyWin; w != nil {
		w.Close()
	}
}

func (a *app) dailyRepaint() {
	if a.dailyWin != nil {
		a.dailyWin.Invalidate()
	}
}

// dailyRead：重新读今天的记录，读完换进草稿。读的时候已经动手改了就不换。
func (a *app) dailyRead() {
	d := a.daily
	d.stop()
	d.reads++
	n := d.reads
	d.reading, d.edited = n, false
	a.readDay(func(f dayFacts) {
		if a.daily != d || d.reading != n {
			return
		}
		d.reading = 0
		if d.edited {
			d.facts = f
		} else {
			d.fill(f)
		}
		a.dailyRepaint()
	})
}

// dailyAgain：按今天的记录重新整理。改过的可以撤销。
func (a *app) dailyAgain() {
	d := a.daily
	before, facts, list, edited := d.rows, d.facts, d.list, d.edited
	a.dailyRead()
	if edited {
		a.showHUDUndo("ok", trAs("按今天的记录重新整理", "Rebuilt from today's records"), func() {
			d.reading = 0
			d.rows, d.facts, d.list, d.edited, d.focus = before, facts, list, true, 0
			a.dailyRepaint()
		})
	}
}

func (a *app) copyDaily() {
	if core.TryWriteOwn(a.sys, []macos.Item{{macos.TypeString: []byte(a.daily.text())}}) {
		a.saidCopied(trAs("已复制日报", "Report copied"))
	} else {
		a.showHUD("warn", trAs("未能复制，请检查剪贴板", "Clipboard unavailable. Copy failed."))
	}
}

func (a *app) dailyView(c *ui.Context) {
	registerFonts()
	k, s := tok(c), stok(c)
	bg := s.bg
	if c.Vibrancy() {
		bg = bg.Alpha(0.9)
	}
	c.Root().Background(bg)
	d := a.daily
	if d == nil {
		return
	}
	var act func()
	defer func() {
		if act != nil {
			act()
			a.dailyRepaint()
		}
	}()
	if c.Shortcut(ui.Cmd, ui.KeyW) || c.Shortcut(0, ui.KeyEscape) {
		act = a.closeDaily
	}
	now := a.now()
	if !d.facts.at.IsZero() {
		now = d.facts.at
	}
	spans := a.workSpans()
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).Height(48).Padding(0, 14, 0, 80).Gap(8).AlignItems(ui.Center).DragWindow().Shrink(0).Children(func() { // 左侧让出红绿灯
			text(c, dailyDate(now), 15, 21, 600, k.fg).SingleLine().Shrink(0)
			day := weekdayText(now)
			if n := len(spans); n > 0 {
				day += "  " + clockRange(spans[0].From, spans[n-1].To)
			}
			text(c, day, 12, 17, 400, k.muted).SingleLine().Grow(1).Basis(0)
			if len(spans) > 0 {
				licon(c, "eye-off", 13, k.muted)
				text(c, trAs("时间条只有你看得到", "Only you see the time bar"), 11, 16, 400, k.muted).SingleLine().Shrink(0)
			} else if st := a.store.Settings(); !workLogOn(st) {
				b := ui.Row(c).Height(26).Padding(0, 7).Gap(5).Radius(rr(7)).AlignItems(ui.Center).Shrink(0).Key("daily-bar-on").Role(ui.RoleButton).Label(trAs("打开时间条", "Turn on the time bar"))
				tipOf(c, b, trAs("今天写代码、开会、聊天各用了多久，只有你看得到。点一下去设置里打开，之后开始记", "See how long you spent on code, meetings and chat. Only you see it. Click to turn it on in Settings; it starts counting from then"))
				ink := hoverLink(b, k)
				b.Children(func() {
					licon(c, "clock", 12, ink)
					text(c, trAs("打开时间条", "Turn on the time bar"), 11, 16, 400, ink).SingleLine()
				})
				if b.Clicked() {
					act = func() { a.openSettingsRow("融合", trAs("下班倒计时", "Workday countdown"), true) }
				}
			}
			if ghostIconButton(c, k, "daily-again", "refresh-cw", trAs("按今天的记录重新整理", "Rebuild from today's records"), 26, 13, false, true).Clicked() && d.reading == 0 {
				act = a.dailyAgain
			}
		})
		if len(spans) > 0 {
			dailyBar(c, k, spans)
		}
		ui.Scroll(c).FillWidth().Grow(1).Basis(0).Scrollbars(false).Children(func() {
			ui.Row(c).FillWidth().Padding(8, 20, 16, 20).Gap(24).AlignItems(ui.Start).Children(func() {
				col := func(parts ...int) {
					ui.Column(c).Grow(1).Basis(0).Gap(14).Children(func() {
						for _, part := range parts {
							a.dailyPart(c, k, d, part, now)
						}
					})
				}
				col(dailyDone)
				col(dailyDoing, dailyNext)
			})
		})
		ui.Column(c).FillWidth().Padding(8, 20, 16, 20).Gap(10).Shrink(0).Children(func() {
			if a.dailyWriteRow(c, k, d) {
				act = func() {
					switch {
					case d.cancel != nil:
						d.stop()
					case d.list != nil:
						d.rows, d.list, d.focus = *d.list, nil, 0
					default:
						a.dailyWrite()
					}
				}
			}
			ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
				if dailyCopyButton(c, d.empty()) {
					act = func() { copyBy(c, "daily", a.copyDaily) }
				}
				if d.reading != 0 {
					ui.Spinner(c).Size(12, 12)
					text(c, trAs("正在读今天的对话…", "Reading today's conversations…"), 11, 16, 400, k.muted).SingleLine().Grow(1).Basis(0)
				} else {
					tipOf(c, text(c, dailyFrom(d.facts), 11, 16, 400, k.muted).Wrap().MaxLines(2).Grow(1).Basis(0),
						trAs("对话读的是 Claude Code、Codex、Antigravity 存在本机的记录，按用时取前 8 段", "Conversations come from the records Claude Code, Codex and Antigravity keep on this Mac. The 8 longest are listed."))
				}
			})
		})
	})
}

// dailyFrom：「来自 7 段对话、2 个任务，另有 82 段没列」。
func dailyFrom(f dayFacts) string {
	var from []string
	if f.talks > 0 {
		from = append(from, trn("%d 段对话", f.talks))
	}
	if f.tasks > 0 {
		from = append(from, trn("%d 个任务", f.tasks))
	}
	if len(from) == 0 {
		return trAs("今天还没有对话和任务", "No conversations or tasks yet today")
	}
	s := fmt.Sprintf(trAs("来自 %s", "From %s"), strings.Join(from, trAs("、", " and ")))
	if f.more > 0 {
		s += trn("，另有 %d 段没列", f.more)
	}
	return s
}

// dailyPart：一段：标题、各条、「加一条」。
func (a *app) dailyPart(c *ui.Context, k tokens, d *daily, part int, now time.Time) {
	next := d.facts.next
	if next.IsZero() {
		next = nextWorkday(now)
	}
	head := dailyHead(part, next, now)
	ui.Column(c).FillWidth().Gap(1).Key("daily-part-" + itoa(part)).Children(func() {
		text(c, head, 12, 18, 550, k.muted).SingleLine().Margin(0, 0, 3, 0)
		for i, r := range d.rows[part] {
			if a.dailyRow(c, k, d, part, i, r) {
				d.remove(part, i, false)
			}
		}
		add := ui.Row(c).Height(26).Padding(0, 8, 0, 0).Gap(7).Radius(rr(7)).AlignItems(ui.Center).Key("daily-add-" + itoa(part)).
			Role(ui.RoleButton).Label(head + "：" + trAs("加一条", "Add an item"))
		ink := hoverLink(add, k)
		add.Children(func() {
			licon(c, "plus", 12, ink)
			text(c, trAs("加一条", "Add an item"), 12, 17, 400, ink).SingleLine()
		})
		if add.Clicked() {
			d.insert(part, len(d.rows[part]), "")
		}
		if part == dailyDone && len(d.facts.notes) > 0 {
			a.dailyNoteChips(c, k, d)
		}
	})
}

// dailyRow：一条，直接改。回车加一条，空的一条按退格删掉，粘进来几行就拆成几条。
func (a *app) dailyRow(c *ui.Context, k tokens, d *daily, part, i int, r *dailyRow) (gone bool) {
	row := ui.Row(c).FillWidth().Padding(3, 3, 3, 4).Gap(9).Radius(rr(7)).AlignItems(ui.Start).Key("daily-" + itoa(r.id))
	hov := row.Hovered()
	bg := ui.Transparent
	if hov || d.focus == r.id {
		bg = k.track.Alpha(.7)
	}
	fadeColor(row, "bg", bg, tweenControl)
	if r.tip != "" {
		tipOf(c, row, r.tip)
	}
	row.Children(func() {
		ui.Box(c).Size(4, 4).Radius(2).Background(k.muted).Margin(8, 0, 0, 0).Shrink(0)
		in := ui.TextAreaBase(c, &r.text).Grow(1).Basis(0).Lines(1, 12).Font(fontSans).FontSize(13).FixedLineHeight(20).TextColor(k.fg).
			PlaceholderColor(k.muted).Placeholder(trAs("写一条", "Write an item")).Label(trAs("日报的一条", "Report item")).FocusBind(&d.focus, r.id).
			OnTextKey(func(key ui.TextKey) bool {
				switch {
				case key.Key == ui.KeyEnter && key.Mods == 0:
					d.insert(part, i+1, "")
					return true
				case key.Key == ui.KeyBackspace && key.Text() == "":
					d.remove(part, i, true)
					return true
				}
				return false
			})
		if in.Changed() {
			d.edited = true
			if lines := strings.FieldsFunc(r.text, func(x rune) bool { return x == '\n' || x == '\r' }); len(lines) > 1 {
				r.text = lines[0]
				for j, s := range lines[1:] {
					d.insert(part, i+1+j, s)
				}
			}
		}
		gone = ghostIconButton(c, k, "daily-rm-"+itoa(r.id), "x", trAs("删掉这一条", "Remove this item"), 20, 11, false, hov).
			Label(fmt.Sprintf(trAs("删掉：%s", "Remove: %s"), r.text)).Clicked()
	})
	return gone
}

// dailyNoteChips：今天写的笔记。看不出是做完的事还是待办，点一下才加进去。
func (a *app) dailyNoteChips(c *ui.Context, k tokens, d *daily) {
	ui.Column(c).FillWidth().Gap(5).Margin(8, 0, 0, 0).Children(func() {
		text(c, trAs("今天写的笔记，点一下加进来", "Notes from today. Click to add"), 11, 16, 400, k.muted).SingleLine()
		for i, s := range d.facts.notes {
			b := ui.Row(c).MaxWidthPercent(100).Height(26).Padding(0, 10, 0, 8).Gap(5).Radius(13).AlignItems(ui.Center).AlignSelf(ui.Start).
				Key("daily-note-" + s).Role(ui.RoleButton).Label(fmt.Sprintf(trAs("加进来：%s", "Add: %s"), s))
			bg := k.track.Alpha(.7)
			if b.Hovered() {
				bg = k.track
			}
			fadeColor(b, "bg", bg, tweenControl)
			b.Children(func() {
				licon(c, "plus", 11, k.muted)
				text(c, s, 12, 17, 450, k.fg).SingleLine().Shrink(1)
			})
			if b.Clicked() {
				d.facts.notes = append(append([]string(nil), d.facts.notes[:i]...), d.facts.notes[i+1:]...)
				d.insert(dailyDone, len(d.rows[dailyDone]), s)
				break
			}
		}
	})
}

// dailyWriteRow：写成句子 / 停下 / 改回清单。发到哪、发多少写在按钮上。
func (a *app) dailyWriteRow(c *ui.Context, k tokens, d *daily) bool {
	icon, label, hint := "sparkles", trAs("用 AI 写成句子", "Write it up with AI"), ""
	cfg := a.aiConfig("")
	switch {
	case d.cancel != nil:
		label, hint = trAs("正在写成句子…", "Writing it up…"), trAs("点一下停下，清单不变", "Click to stop. The list stays as it is")
	case d.list != nil:
		icon, label, hint = "undo-2", trAs("改回清单", "Back to the list"), trAs("上面是 AI 写的，交之前看一遍", "AI wrote the text above. Read it before sending")
	case !a.dailyAIReady(cfg):
		hint = trAs("还没配置 AI 服务，点这里去设置。现在只在本机列清单", "No AI service yet. Click to set one up. The list is made on this Mac")
	case d.empty():
		hint = trAs("清单还是空的", "The list is empty")
	default:
		hint = fmt.Sprintf(trAs("清单和这几段对话的开头结尾，约 %d 字，会发给 %s", "Sends the list and short excerpts, about %d characters, to %s"), roughRunes(d.material()), endpointHost(cfg.Endpoint))
	}
	b := ui.Row(c).FillWidth().Padding(8, 10).Gap(9).Radius(rr(10)).AlignItems(ui.Center).Key("daily-write").Role(ui.RoleButton).Label(label)
	bg := k.track.Alpha(.6)
	if b.Hovered() {
		bg = k.track
	}
	fadeColor(b, "bg", bg, tweenControl)
	b.Children(func() {
		if d.cancel != nil {
			ui.Spinner(c).Size(14, 14)
		} else {
			licon(c, icon, 15, stok(c).primary).Shrink(0)
		}
		ui.Column(c).Grow(1).Basis(0).Gap(1).Children(func() {
			text(c, label, 12, 17, 550, k.fg).SingleLine()
			text(c, hint, 11, 16, 400, k.muted).SingleLine()
		})
	})
	return b.Clicked()
}

func dailyCopyButton(c *ui.Context, off bool) bool {
	label := trAs("复制日报", "Copy report")
	b := ui.Row(c).Height(34).Padding(0, 18, 0, 15).Radius(rr(9)).Center().Gap(6).Shrink(0).Key("daily-copy").Role(ui.RoleButton).Label(label)
	bg := stok(c).primary
	if b.Hovered() && !off {
		bg = fuseMixColor(bg, gray(1, 1), .08)
	}
	fadeColor(b, "bg", bg, tweenControl)
	if off {
		b.Opacity(.45)
	} else if !reduceMotion(c) {
		b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), .98)}, tweenControl)
	}
	b.Children(func() {
		icon := "copy"
		if justCopied(c, "daily") {
			icon = "check" // 蓝底上用白勾
		}
		licon(c, icon, 13, gray(1, 1))
		text(c, copyLabel(c, "daily", label), 12, 17, 600, gray(1, 1)).SingleLine()
	})
	return b.Clicked() && !off
}

// —— 时间条 ——

var workFaces = [workKinds]struct {
	zh, en string
	col    ui.Color
}{
	workOther: {"其他", "Other", ui.RGB(156, 163, 175)},
	workCode:  {"代码和 AI", "Code and AI", ui.RGB(47, 139, 153)},
	workMeet:  {"开会", "Meetings", ui.RGB(91, 127, 214)},
	workChat:  {"聊天", "Chat", ui.RGB(255, 125, 86)},
	workVideo: {"视频", "Video", ui.RGB(240, 182, 63)},
}

// workOrder：图例的先后。
var workOrder = []workKind{workCode, workMeet, workChat, workVideo, workOther}

// dailyBar：今天的时间都在哪。空着的地方是离开电脑的时候。
func dailyBar(c *ui.Context, k tokens, spans []workSpan) {
	bar := workBar(spans)
	if len(bar) == 0 {
		return
	}
	from, to := bar[0].From, bar[len(bar)-1].To
	all := float32(to.Sub(from))
	pct := func(d time.Duration) float32 { return 100 * float32(d) / all }
	ui.Column(c).FillWidth().Padding(4, 20, 8, 20).Gap(8).Shrink(0).Children(func() {
		ui.Row(c).FillWidth().Height(26).Radius(rr(7)).Clip().Background(k.track.Alpha(.6)).Children(func() {
			at := from
			for i, s := range bar {
				if gap := s.From.Sub(at); gap > 0 {
					ui.Box(c).WidthPercent(pct(gap)).FillHeight().Shrink(1)
				}
				at = s.To
				face := workFaces[s.Kind]
				box := ui.Box(c).WidthPercent(pct(s.To.Sub(s.From))).FillHeight().Shrink(1).Padding(0, 1.5, 0, 0).Key("work-" + itoa(i))
				tipOf(c, box, trAs(face.zh, face.en)+"  "+clockRange(s.From, s.To))
				box.Children(func() { ui.Box(c).Fill().Background(face.col) })
			}
		})
		sum := workTotals(spans)
		ui.Row(c).FillWidth().Wrap().Gap(14).AlignItems(ui.Center).Children(func() {
			for _, kind := range workOrder {
				if sum[kind] < time.Minute {
					continue
				}
				ui.Row(c).Gap(5).AlignItems(ui.Center).Shrink(0).Children(func() {
					ui.Box(c).Size(9, 9).Radius(3).Background(workFaces[kind].col)
					text(c, trAs(workFaces[kind].zh, workFaces[kind].en), 11, 16, 400, k.muted).SingleLine()
					text(c, minutesLabel(int(sum[kind].Minutes())), 11, 16, 500, k.fg).SingleLine()
				})
			}
		})
	})
}
