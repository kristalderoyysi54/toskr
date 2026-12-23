package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 剪贴卡「收进笔记」浮钮（同 Tauri MoveToNotesButton）：单击收进收件箱；长按（450ms）或右键弹出「移入笔记分类」挑分组。
// 多选时作用于所选全部剪贴卡（同卡片的多选感知移动）。

const longPressDelay = 450 * time.Millisecond

var lpAfter = func(d time.Duration, f func()) { time.AfterFunc(d, f) } // 测试里同步触发

type longPress struct {
	key   string
	fired bool
	at    ui.Rect
}

// clipMoveTargets：要移动的卡——当前卡在多选里就是整组，否则只有它。
func (a *app) clipMoveTargets(n store.Note) []store.Note {
	if a.chosen.Has(n.ID) && a.chosen.Len() > 1 {
		return a.chosenNotes()
	}
	return []store.Note{n}
}

// moveClipsTo：剪贴卡收进内容页（收件箱或分组）。用户 2026-11-17 定为「收下」语义：复制过去，原卡留在剪贴页带绿色分组小标，见 keepClipsTo。
func (a *app) moveClipsTo(notes []store.Note, section string) {
	a.keepClipsTo(notes, section)
}

func (a *app) noteSectionItems(m *ui.Menu, n store.Note) {
	m.Item(tr("收到哪里")).Disabled(true)
	for _, s := range a.store.Sections() {
		if s.ID == store.SectionClipboard {
			continue
		}
		name := sectionName(s)
		if s.ID == store.SectionInbox {
			name = tr("收件箱")
		}
		if m.Item(name).Chosen() {
			a.moveClipsTo(a.clipMoveTargets(n), s.ID)
		}
	}
}

// clipInboxButton 处理浮钮的单击 / 长按 / 右键。
func (a *app) clipInboxButton(b ui.Element, n store.Note) {
	a.clipInboxButtonOn(b, n, nil)
}

// clipInboxButtonOn：同 clipInboxButton；c 不为空时在钮上画长按提示——右下角一个小三角（这颗钮还有更多选项），
// 按住时一层主色从中心长满整颗钮（按满 450ms 弹出「收到哪里」分组选择；用户 2026-12-01：长按可选笔记文件夹，要看得出来）。
func (a *app) clipInboxButtonOn(b ui.Element, n store.Note, c *ui.Context) {
	b.ContextMenu(func(m *ui.Menu) { a.noteSectionItems(m, n) })
	key := n.ID
	at := b.Bounds() // 每帧都取：mygo 只记录上一帧要过位置的元素
	switch {
	case b.Pressed() && a.lp.key != key:
		a.lp = longPress{key: key, at: at}
		lpAfter(longPressDelay, func() {
			a.onMain(func() {
				if a.lp.key == key && !a.lp.fired {
					a.lp.fired, a.clipPick, a.clipPickAt = true, key, a.lp.at
					diag.Push("剪贴: 长按收下，弹出分组选择")
				}
			})
		})
	case !b.Pressed() && a.lp.key == key && !a.lp.fired:
		a.lp = longPress{} // 不到 450ms 就松开：普通单击
	}
	if c != nil {
		a.inboxHoldHint(c, ui.Rect{W: at.W, H: at.H}, a.lp.key == key && !a.lp.fired && b.Pressed())
	}
	if b.Clicked() {
		if a.lp.key == key && a.lp.fired { // 长按后的松开不算单击
			a.lp = longPress{}
			return
		}
		a.lp = longPress{}
		a.moveClipsTo(a.clipMoveTargets(n), store.SectionInbox)
	}
}

// inboxHoldHint：长按提示（见 clipInboxButtonOn）。画在钮的同级、按钮位置上，穿透点击。
func (a *app) inboxHoldHint(c *ui.Context, at ui.Rect, holding bool) {
	k := tok(c)
	p := stok(c).primary
	ui.Box(c).Absolute().Right(2).Bottom(2).Size(5, 5).IgnoreInput(true).Key("inbox-more").Children(func() {
		// 右下角的小三角：两条边各 5 的直角三角，取方块对角线一半（旋转的方块被裁去左上一半）
		ui.Box(c).Fill().Clip().Children(func() {
			ui.Box(c).Absolute().Left(2.5).Top(2.5).Size(5, 5).Rotate(45).Background(k.muted.Alpha(0.8))
		})
	})
	fill := ui.Box(c).Absolute().Left(0).Top(0).Size(at.W, at.H).Radius(rr(6)).Background(p.Alpha(0.22)).IgnoreInput(true).Key("inbox-hold")
	target, anim := float32(0), tw(120, easeStandard)
	if holding {
		target, anim = 1, tw(int(longPressDelay/time.Millisecond), ui.Linear)
	}
	v := fill.AnimateTo("v", target, anim)
	fill.Scale(v, v).Opacity(min(1, v*1.5))
}

// clipRemindPopover：「提醒我」浮层——输入框直接写时间（「后天下午3点」「3小时后」「周五 10:30」，与任务速记同一套解析），
// 下面实时显示认出的时间；也可以点快捷档。⏎ 确定，Esc 关闭。设提醒同时收进收件箱。
func (a *app) clipRemindPopover(c *ui.Context, k tokens) {
	if a.remindPick == "" {
		return
	}
	n, ok := a.store.Note(a.remindPick)
	if !ok || n.Section != store.SectionClipboard {
		a.remindPick = ""
		return
	}
	now := a.now()
	due := parseQuickTask(a.remindText, now, nil).due
	valid := !due.IsZero() && due.After(now)
	confirm := func(at time.Time) {
		a.remindPick, a.remindText = "", ""
		a.remindClip(n, at)
	}
	presets := a.upcomingPresets(now)
	p := stok(c).primary
	white := ui.RGB(255, 255, 255)
	page := a.pageBox(c)
	w := page.W
	at := a.remindAt
	at.X, at.Y = at.X-page.X, at.Y-page.Y
	ui.Overlay(c, func() {
		if ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Key("remind-dim").Clicked() {
			a.remindPick = ""
		}
		pw := min(float32(280), w-16)
		rows := (len(presets) + 2) / 3
		ph := float32(12+20+8+32+6+16+12) + float32(rows)*(26+5)
		x := min(max(8, at.X+at.W-pw), w-pw-8)
		y := at.Y - ph - 6
		if y < 8 {
			y = at.Y + at.H + 6
		}
		pop := floatSurface(ui.Column(c).Absolute().Left(page.X+x).Top(page.Y+y).Width(pw).Padding(12).Gap(6).Radius(rr(12)).Key("remind-pop"), k)
		if pop.OverlayShortcut(0, ui.KeyEscape) {
			a.remindPick = ""
		}
		pop.Children(func() {
			ui.Row(c).Height(20).Gap(5).AlignItems(ui.Center).Children(func() {
				licon(c, "alarm-clock", 13, k.fg)
				text(c, tr("提醒我"), 11, 16, 600, k.fg)
				ui.Box(c).Grow(1)
				text(c, tr("同时收进收件箱"), 10, 14, 400, k.muted)
			})
			in := ui.Row(c).Height(32).FillWidth().Gap(6).Padding(0, 4, 0, 10).Radius(rr(9)).AlignItems(ui.Center).Background(k.track).Border(1, k.inputBorder).Margin(2, 0, 0, 0)
			if valid {
				in.Border(1, p)
			}
			in.Children(func() {
				ui.TextInputBase(c, &a.remindText).Grow(1).Font(fontSans).FontSize(12).Focus().
					Placeholder(tr("后天下午3点、3小时后、周五 10:30")).OnTextKey(func(key ui.TextKey) bool {
					switch key.Key {
					case ui.KeyEnter:
						if d := parseQuickTask(key.Text(), a.now(), nil).due; !d.IsZero() && d.After(a.now()) {
							confirm(d)
						}
						return true
					case ui.KeyEscape:
						a.remindPick = ""
						return true
					}
					return false
				})
				ok := ui.Row(c).Height(24).Padding(0, 8).Radius(rr(7)).AlignItems(ui.Center).Shrink(0).Key("remind-ok").Role(ui.RoleButton).Label(tr("设提醒"))
				if valid {
					ok.Background(p)
				} else {
					ok.Background(k.fg.Alpha(0.08))
				}
				ok.Children(func() {
					col := k.muted
					if valid {
						col = white
					}
					text(c, "⏎", 11, 14, 600, col)
				})
				if ok.Clicked() && valid {
					confirm(due)
				}
			})
			// 认出的时间（或为什么不能设）
			ui.Row(c).Height(16).Gap(4).Padding(0, 2).AlignItems(ui.Center).Key("remind-preview").Children(func() {
				switch {
				case strings.TrimSpace(a.remindText) == "":
					text(c, tr("输入时间，或点下面的快捷档"), 10.5, 15, 400, k.muted)
				case due.IsZero():
					licon(c, "circle-question-mark", 11, k.amberText)
					text(c, tr("认不出时间，换个说法试试"), 10.5, 15, 400, k.amberText)
				case !due.After(now):
					licon(c, "circle-alert", 11, k.amberText)
					text(c, tr("这个时间已经过了"), 10.5, 15, 400, k.amberText)
				default:
					licon(c, "check", 11, p)
					text(c, dueLabel(due, now), 10.5, 15, 500, p)
				}
			})
			presetGrid(c, k, presets, now, confirm)
		})
	})
}

// upcomingPresets：到期快捷档里还没过的（晚上 8 点后没有「今天 20:00」）。
func (a *app) upcomingPresets(now time.Time) []store.DuePreset {
	return slices.DeleteFunc(a.store.Settings().Presets(), func(p store.DuePreset) bool { return !p.Due(now).After(now) })
}

// presetGrid：快捷档每行 3 个小片。
func presetGrid(c *ui.Context, k tokens, presets []store.DuePreset, now time.Time, pick func(time.Time)) {
	p := stok(c).primary
	for r := 0; r*3 < len(presets); r++ {
		ui.Row(c).FillWidth().Gap(5).Children(func() {
			for i := r * 3; i < min(len(presets), r*3+3); i++ {
				pr := presets[i]
				b := ui.Row(c).Height(26).Grow(1).Basis(0).Padding(0, 6).Radius(rr(8)).AlignItems(ui.Center).Justify(ui.Center).
					Background(k.card).Border(1, k.inputBorder).Key("rp-" + pr.ID).Role(ui.RoleButton).Label(presetLabel(pr))
				if b.Hovered() {
					b.Border(1, p.Alpha(0.6))
				}
				b.Children(func() { text(c, presetLabel(pr), 10.5, 15, 500, k.fg).SingleLine().Shrink(1) })
				if b.Clicked() {
					pick(pr.Due(now))
				}
			}
			for range r*3 + 3 - min(len(presets), r*3+3) {
				ui.Box(c).Grow(1).Basis(0)
			}
		})
	}
}

// dueLabel：提醒时间的读法——今天 / 明天 / 后天 / 周几（7 天内）/ 月日，后跟时分。
func dueLabel(t, now time.Time) string {
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	d := int(time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location()).Sub(day).Hours() / 24)
	hm := clockText(t, "15:04")
	switch {
	case d == 0:
		return tr("今天 ") + hm
	case d == 1:
		return tr("明天 ") + hm
	case d == 2:
		return tr("后天 ") + hm
	case d > 0 && d < 7:
		return weekdayLabel(int(t.Weekday())) + " " + hm
	}
	if langEN.Load() {
		return t.Format("Jan 2 ") + hm
	}
	return fmt.Sprintf("%d 月 %d 日 ", t.Month(), t.Day()) + hm
}

// clipPickPopover：「收到哪里」浮层（底栏「收下」旁的小箭头、浮钮长按都弹它；窗口级，挂在触发处上方）。
// 主操作（主题色整条，⏎）是上次选过的分组（用户 2026-12-01），没有上次时是收件箱；有上次时收件箱缩成主操作右边的方钮（0）。
// 下面是分组（数字键 1–9，建议分组带角标）。分组多于 9 个时顶部出搜索框（打字即过滤，⏎ 收进第一个匹配，此时不用数字键）。Esc 关闭。
func (a *app) clipPickPopover(c *ui.Context, k tokens) {
	if a.clipPick == "" {
		a.clipPickQuery = ""
		return
	}
	n, ok := a.store.Note(a.clipPick)
	if !ok || n.Section != store.SectionClipboard {
		a.clipPick = ""
		return
	}
	p := stok(c).primary
	white := ui.RGB(255, 255, 255)
	page := a.pageBox(c)
	w := page.W
	at := a.clipPickAt
	at.X, at.Y = at.X-page.X, at.Y-page.Y
	all := a.allFileTargets()
	searchable := len(all) > 9
	if !searchable {
		a.clipPickQuery = ""
	}
	q := strings.TrimSpace(a.clipPickQuery)
	secs := filterSections(all, q)
	if len(secs) > 9 {
		secs = secs[:9]
	}
	var last store.Section
	hasLast := false
	if id := a.store.Settings().ClipKeepLast; id != "" {
		if i := slices.IndexFunc(all, func(s store.Section) bool { return s.ID == id }); i >= 0 {
			last, hasLast = all[i], true
		}
	}
	sug, hasSug := a.suggestFile(n)
	keep := func(section string) {
		if section != store.SectionInbox && section != a.store.Settings().ClipKeepLast {
			a.patchSettings(func(st *store.Settings) { st.ClipKeepLast = section })
		}
		a.keepClipsTo(a.clipMoveTargets(n), section)
	}
	enter := store.SectionInbox // ⏎ 的去处
	switch {
	case q != "" && len(secs) > 0:
		enter = secs[0].ID
	case q != "":
		enter = ""
	case hasLast:
		enter = last.ID
	}
	digits := !searchable // 有搜索框时数字要能打进框里
	ui.Overlay(c, func() {
		if ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Key("clip-pick-dim").Clicked() {
			a.clipPick = ""
		}
		pw := min(float32(300), w-16)
		rows := (min(len(all), 9) + 2) / 3 // 按全部分组算高：搜索过滤时浮层不跳
		gridH := float32(0)
		if rows > 0 {
			gridH = float32(rows)*28 + float32(rows-1)*5
		}
		ph := float32(12 + 20 + 6 + 30 + 12)
		if rows > 0 {
			ph += gridH + 6
		}
		if searchable {
			ph += 28 + 6
		}
		x := min(max(8, at.X+at.W-pw), w-pw-8)
		y := at.Y - ph - 6
		if y < 8 {
			y = at.Y + at.H + 6
		}
		pop := floatSurface(ui.Column(c).Absolute().Left(page.X+x).Top(page.Y+y).Width(pw).Padding(12).Gap(6).Radius(rr(12)).Key("clip-pick"), k)
		switch { // 托盘开着时无论焦点在哪都收得到
		case pop.OverlayShortcut(0, ui.KeyEnter):
			if enter != "" {
				keep(enter)
			}
		case digits && hasLast && pop.OverlayShortcut(0, ui.Key0):
			keep(store.SectionInbox)
		case digits:
			for i, s := range secs {
				if pop.OverlayShortcut(0, digitKeys[i]) {
					keep(s.ID)
				}
			}
		}
		pop.Children(func() {
			ui.Row(c).Height(20).Gap(5).AlignItems(ui.Center).Children(func() {
				text(c, tr("收到哪里"), 11, 16, 600, k.fg)
				ui.Box(c).Grow(1)
				kbdHint(c, "⏎", k.muted)
				switch {
				case q != "":
					text(c, tr("第一个"), 10, 14, 400, k.muted)
				case hasLast:
					text(c, tr("上次"), 10, 14, 400, k.muted)
				default:
					text(c, tr("收件箱"), 10, 14, 400, k.muted)
				}
				if digits && len(secs) > 0 {
					kbdHint(c, fileKeyHint(len(secs)), k.muted)
					text(c, tr("分组"), 10, 14, 400, k.muted)
				}
				kbdHint(c, "Esc", k.muted)
			})
			if searchable {
				ui.Row(c).Height(28).Padding(0, 9).Gap(6).Radius(rr(8)).AlignItems(ui.Center).Background(k.fg.Alpha(0.05)).Children(func() {
					licon(c, "search", 12, k.muted)
					in := ui.TextInputBase(c, &a.clipPickQuery).Grow(1).Font(fontSans).FontSize(12).FixedLineHeight(16).TextColor(k.fg).
						Placeholder(trn("搜索 %d 个分组…", len(all))).Focus()
					in.OnTextKey(func(key ui.TextKey) bool {
						switch key.Key {
						case ui.KeyEnter:
							if enter != "" {
								keep(enter)
							}
						case ui.KeyEscape:
							a.clipPick, a.clipPickQuery = "", ""
						default:
							return false
						}
						return true
					})
				})
			}
			ui.Row(c).Height(30).FillWidth().Gap(6).Children(func() {
				primary := func(key, icon, title, sub, label string, onClick func()) {
					main := ui.Row(c).Height(30).Grow(1).Basis(0).Gap(6).Padding(0, 10).Radius(rr(9)).AlignItems(ui.Center).Key(key).Role(ui.RoleButton).Label(label)
					bg, fg := p, white
					if q != "" { // 搜索时 ⏎ 收进第一个匹配：这条不再是主操作，降成普通钮
						bg, fg = k.card, k.fg
						main.Border(1, k.inputBorder)
					}
					if main.Hovered() {
						bg = bg.Mix(white, 0.08)
					}
					main.Background(bg)
					main.AnimatePose(ui.Pose{Scale: pressScale(main.Pressed(), 0.98)}, tweenControl)
					main.Children(func() {
						licon(c, icon, 13, fg)
						text(c, title, 12, 16, 600, fg).SingleLine().Shrink(1)
						text(c, sub, 10.5, 15, 400, fg.Alpha(0.75)).SingleLine().Shrink(1)
						ui.Box(c).Grow(1)
						if q == "" {
							kbdHint(c, "⏎", white)
						}
					})
					if main.Clicked() {
						onClick()
					}
				}
				if !hasLast {
					primary("cp-inbox", "inbox", tr("收件箱"), tr("稍后再归类"), tr("收进收件箱"), func() { keep(store.SectionInbox) })
					return
				}
				primary("cp-last", "folder", sectionName(last), tr("上次"), tr("收到 ")+sectionName(last), func() { keep(last.ID) })
				ib := tipOf(c, ui.Row(c).Height(30).Padding(0, 8).Gap(4).Radius(rr(9)).AlignItems(ui.Center).Background(k.card).Border(1, k.inputBorder).
					Key("cp-inbox").Role(ui.RoleButton).Label(tr("收进收件箱")), tr("收件箱 · 稍后再归类"))
				if ib.Hovered() {
					ib.Border(1, p.Alpha(0.6))
				}
				ib.Children(func() {
					licon(c, "inbox", 13, k.fg)
					if digits {
						text(c, "0", 9.5, 13, 500, k.muted).Font(fontMono)
					}
				})
				if ib.Clicked() {
					keep(store.SectionInbox)
				}
			})
			if len(all) == 0 {
				text(c, tr("还没有分组：在内容页点 + 新建"), 10.5, 15, 400, k.muted)
				return
			}
			ui.Column(c).Height(gridH).Gap(5).Children(func() {
				if len(secs) == 0 {
					text(c, fmt.Sprintf(tr("没有名字含「%s」的分组"), q), 10.5, 15, 400, k.muted).Padding(6, 2)
					return
				}
				for r := 0; r*3 < len(secs); r++ {
					ui.Row(c).FillWidth().Gap(5).Children(func() {
						for i := r * 3; i < min(len(secs), r*3+3); i++ {
							s := secs[i]
							isSug := hasSug && sug.section == s.ID
							isLast := hasLast && last.ID == s.ID
							b := ui.Row(c).Height(28).Grow(1).Basis(0).Gap(5).Padding(0, 6).Radius(rr(8)).AlignItems(ui.Center).Justify(ui.Center).
								Background(k.card).Border(1, k.inputBorder).Key("cp-" + s.ID).Role(ui.RoleButton).Label(tr("收到 ") + sectionName(s))
							col := k.fg
							switch {
							case isSug: // 建议分组：主题色描边 + 浅底 + 角标
								b.Border(1, p).Background(p.Alpha(0.12))
								col = p
							case i == 0 && q != "": // 搜索时 ⏎ 收进的第一个
								b.Border(1, p.Alpha(0.6))
							case b.Hovered():
								b.Border(1, p.Alpha(0.6))
							}
							if isSug {
								tipOf(c, b, tr("建议：")+sug.why)
							}
							b.Children(func() {
								switch {
								case digits:
									text(c, itoa(i+1), 9.5, 13, 500, k.muted).Font(fontMono).Shrink(0)
								case i == 0 && q != "":
									text(c, "⏎", 9.5, 13, 500, k.muted).Font(fontMono).Shrink(0)
								}
								text(c, sectionName(s), 11, 15, 500, col).SingleLine().Shrink(1)
								switch {
								case isSug:
									text(c, tr("建议"), 8.5, 12, 600, white).Padding(0, 3).Radius(4).Background(p).Shrink(0)
								case isLast:
									licon(c, "rotate-ccw", 10, k.muted).Shrink(0)
								}
							})
							if b.Clicked() {
								keep(s.ID)
							}
						}
						for range r*3 + 3 - min(len(secs), r*3+3) { // 末行不满 3 个：补空位，按钮宽度与上一行一致
							ui.Box(c).Grow(1).Basis(0)
						}
					})
				}
			})
		})
	})
}

var digitKeys = []ui.Key{ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5, ui.Key6, ui.Key7, ui.Key8, ui.Key9}

// kbdHint：键帽样式的按键提示（等宽小字 + 细边）。
func kbdHint(c *ui.Context, s string, col ui.Color) {
	text(c, s, 9.5, 13, 500, col).Font(fontMono).Padding(0, 4).Radius(4).Border(1, col.Alpha(0.45)).Shrink(0)
}

// deleteSelfOrChosen 同 Tauri deleteSelfOrChecked：当前卡在多选里就删整组，提示「已删除 n 条」，可撤销。
func (a *app) deleteSelfOrChosen(n store.Note) {
	targets := a.clipMoveTargets(n)
	ids := make([]string, len(targets))
	for i, x := range targets {
		ids[i] = x.ID
		a.chosen.Remove(x.ID)
	}
	a.deleteNotesUndo(ids, trn("已删除 %d 条", len(ids)))
}
