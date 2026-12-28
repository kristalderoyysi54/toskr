package main

import (
	"fmt"
	"math"
	"net/url"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 剪贴页按时间分段（同 Tauri lib/cliprow.ts）：段头 28（标签 + 细线，首段右侧带视图切换）→ 物件行 76（段内间距 2）
// 或紧凑流水行 32（无间距）。

var clipViews = []struct{ id, label string }{{"time", "按时间"}, {"source", "按来源"}, {"image", "图片"}}

// clipTimeBand 与 Tauri clipTimeBand 同口径：15 分钟内「刚刚」、1 小时内、今天、昨天、7 天内、更早。
func clipTimeBand(ts, now time.Time) string { return newBandClock(now).band(ts) }

// bandClock：时间分段的分界点（现在、今天零点、昨天零点）。剪贴页每帧算一次，逐行只做比较——
// 此前每行都取一次当前时间并做日历换算，2000 条时占一帧一成多。
type bandClock struct{ now, today, yday time.Time }

func newBandClock(now time.Time) bandClock {
	y, m, d := now.Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	return bandClock{now, today, today.AddDate(0, 0, -1)}
}

func (b bandClock) band(ts time.Time) string {
	d := b.now.Sub(ts)
	switch {
	case d < 15*time.Minute:
		return tr("刚刚")
	case d < time.Hour:
		return tr("1 小时内")
	case !ts.Before(b.today):
		return tr("今天")
	case !ts.Before(b.yday):
		return tr("昨天")
	case d < 7*24*time.Hour:
		return trAs("7 天内", "Past 7 days")
	}
	return tr("更早")
}

// arrangeClips 决定剪贴页的展示顺序（键盘选择沿用同一顺序）：置顶在前；按来源时同源相邻；图片视图只留图片。
func arrangeClips(notes []store.Note, view string) []store.Note {
	if view == "image" {
		notes = slices.DeleteFunc(notes, func(n store.Note) bool { return n.Kind != "image" })
	}
	// 排下标再一次搬到位：Note 很大，直接排要反复搬；多数时候本来就是排好的，一次都不用搬
	at := make([]int, len(notes))
	for i := range at {
		at[i] = i
	}
	sortAt := func(cmp func(x, y *store.Note) int) {
		by := func(i, j int) int { return cmp(&notes[i], &notes[j]) }
		if !slices.IsSortedFunc(at, by) {
			slices.SortStableFunc(at, by)
		}
	}
	sortAt(func(x, y *store.Note) int { return y.CreatedAt.Compare(x.CreatedAt) }) // 剪贴历史按时间新→旧（同 Tauri insertNoteByTimeWithin）
	first := map[string]int{}
	if view == "source" {
		for i, k := range at {
			if _, ok := first[notes[k].SourceApp]; !ok {
				first[notes[k].SourceApp] = i
			}
		}
	}
	sortAt(func(x, y *store.Note) int {
		if x.Kept != y.Kept {
			if x.Kept {
				return -1
			}
			return 1
		}
		if view == "source" && !x.Kept {
			return first[x.SourceApp] - first[y.SourceApp]
		}
		return 0
	})
	if slices.IsSorted(at) {
		return notes
	}
	out := make([]store.Note, len(notes))
	for i, k := range at {
		out[i] = notes[k]
	}
	return out
}

// clipsOf：notes 里的剪贴历史，按搜索词过滤、按当前视图排好。
func (a *app) clipsOf(notes []store.Note) []store.Note {
	return arrangeClips(store.Search(store.InSection(notes, store.SectionClipboard), a.query), a.clipView)
}

func (a *app) clipBandAt(n store.Note, bc bandClock) string {
	switch {
	case n.Kept:
		return tr("置顶")
	case a.clipView == "source":
		if n.SourceApp == "" {
			return tr("未知来源")
		}
		return n.SourceApp
	}
	return bc.band(n.CreatedAt)
}

func (a *app) clipPage(c *ui.Context, k tokens) {
	a.clipSwapStep(c)
	defer a.clipPickPopover(c, k)
	defer a.clipRemindPopover(c, k)
	defer a.pasteAsPopover(c, k)
	defer a.objFlyOverlay(c, k)
	if a.cp.id != "" { // 侧边速览：滚动、换模板、这一条没了等立即收（看门狗 150ms 一查，这里不等）
		if why := a.cpStale(); why != "" {
			a.closeClipPeek(why, true)
		}
	}
	a.syncChosenOrder()
	a.clipBandSpans = a.clipBandSpans[:0]
	a.clipGlideHov, a.clipGlideNext = a.clipGlideNext, rowGlideAt{} // 上一帧量到的悬停 / 焦点行，本帧画滑动浅底（同笔记页分组；字段与笔记页分开：两页同帧都可能构建）
	list := a.clipList
	_, vh := c.Size()
	vis := visWindow{top: a.clipScroll.Y - 600, bottom: a.clipScroll.Y + vh + 600}
	view := visWindow{top: a.clipScroll.Y, bottom: a.clipScroll.Y + vh} // 视口本身：只有这里面的行做进出场（rowTransition）
	a.clipViewport = view
	a.ahead.begin(c.Now(), clipLook{a.query, a.clipView, a.clipLayout(), a.listScale(), a.clipInnerW}, a.clipScroll.Y, vh, vis)
	a.thumbDrawn = 0
	defer func() {
		a.thumbs.budget = max(thumbBudget, a.thumbDrawn*rowThumbBytes) // 正画着的都要放得下，不然会互相挤掉、一直重解
		if a.ahead.more {
			c.AnimationFrame()
		}
	}()
	// 视图切换：外层不再整块重挂（之前连带切换器一起重建，滑块的共享布局动画断掉、新旧两层叠影）；
	// 切换器原地保留滑块动画，分段标签与卡片列按切换方向淡入 + 横移（clipSwapIn）
	ui.Column(c).Grow(1).Children(func() {
		a.clipStrips(c, k) // 暂停记录 / 采集中：滚动区外的细条，不动行的定高占位
		sc := ui.Scroll(c).Grow(1).Scrollbars(false).TrackScroll(&a.clipScroll)
		pick := "" // 键盘刚选中的：画到它时滚进可视区
		if a.kbReveal && a.page == pageClip {
			pick, a.kbReveal = a.focusID(), false
		}
		reveal := func(n store.Note, y, h float32) {
			if n.ID == pick && pick != "" {
				revealY(c, &a.clipScroll, y, h, sc.Bounds().H, 34) // 上面让出浮着的段名胶囊（clipStickyBand）
			}
		}
		sc.Children(func() {
			padR := clipPadR(k)
			col := ui.Column(c).Padding(4, padR, 8, 14)
			a.push.origin = col.LayoutBounds()
			if bw := col.Bounds().W; bw > 0 { // 上一帧量到的内容宽：方格墙按它排列（主题的窗框、滚动条会占掉一部分面板宽）
				a.clipInnerW = bw - padR - 14
			}
			col.Children(func() {
				if len(list) == 0 {
					if !a.store.Settings().ClipboardWatch && a.query == "" {
						a.clipOffState(c, k)
						return
					}
					a.clipHeader(c, k, "", true)
					a.clipEmpty(c, k)
					return
				}
				// 行定高（物件行 76 / 紧凑行 32，紧凑行间不留缝）：只构建视口附近的卡，其余等高占位（同笔记页）
				layout := a.clipLayout()
				gap := float32(4)
				switch layout {
				case clipCompact:
					gap = 0
				case clipObject:
					gap = 2
				}
				y := float32(4)
				bc := newBandClock(a.now())
				for i := 0; i < len(list); {
					band := a.clipBandAt(list[i], bc)
					j := i
					for j < len(list) && a.clipBandAt(list[j], bc) == band {
						j++
					}
					y0 := y
					a.clipHeader(c, k, band, i == 0, list[i:j]...)
					y += 28
					if a.clipSrcCollapsed[a.clipCollapseKey(band)] { // 同 Tauri clipSourceCollapsed：折叠的分段只留段头（各视图都能折叠，A2）
						a.clipBandSpans = append(a.clipBandSpans, clipBandSpan{band, y0, y, j - i})
						i = j
						continue
					}
					rows := list[i:j]
					if list[i].Kept {
						rows = rows[:min(len(rows), a.clipPinMax())]
					}
					more := func() { // 置顶多于 3 条：末尾一行「还有 N 条」/「收起」
						if !list[i].Kept || j-i <= clipPinShow || a.query != "" {
							return
						}
						label := trAs("收起", "Show less")
						if n := j - i - len(rows); n > 0 {
							label = fmt.Sprintf(trAs("还有 %d 条", "%d more"), n)
						}
						ui.Row(c).Height(clipMoreH).Justify(ui.Center).AlignItems(ui.Center).Key("pin-more-" + a.clipView).Children(func() {
							if linkButton(c, k, "pin-more", label) {
								a.clipPinAll = !a.clipPinAll
								a.reload()
							}
						})
						y += clipMoreH
					}
					if a.clipView == "image" {
						if cols, tile := a.clipWall(c); pick != "" {
							for x, n := range rows {
								reveal(n, y+float32(x/cols)*(tile+clipWallGap), tile)
							}
						}
						y += a.clipGrid(c, k, rows, band, y, vis)
						more()
						a.clipBandSpans = append(a.clipBandSpans, clipBandSpan{band, y0, y, j - i})
						i = j
						continue
					}
					ui.Column(c).Gap(gap).Key("band-" + a.clipView + "-" + band).Transition(a.clipSwapIn(c)).Children(func() {
						gkey := "clip:" + a.clipView + ":" + band
						if layout == clipObject {
							a.clipGlide(c, k, gkey)
						}
						a.clipRowKey, a.clipPrevLit = gkey, false
						rowY := float32(0)
						skip := float32(0)
						flush := func() {
							if skip > 0 {
								ui.Box(c).Height(skip - gap).Key("gap-" + itoa(int(y)))
								skip = 0
							}
						}
						h := a.clipCardH(layout) // 行定高：每帧算一次（此前每行都取一遍设置，2000 条时占一帧的两成）
						for _, n := range rows {
							lay := layout
							reveal(n, y, h)
							if !a.ahead.build(n.ID, y, h) && !a.chosen.Has(n.ID) {
								skip += h + gap
							} else {
								flush()
								a.clipRowY = rowY
								a.rowInView = view.has(y, h)
								a.clipCard(c, k, n, lay)
							}
							y += h + gap
							rowY += h + gap
						}
						flush()
					})
					y -= gap
					more()
					a.clipBandSpans = append(a.clipBandSpans, clipBandSpan{band, y0, y, j - i})
					i = j
				}
			})
		})
		a.clipStickyBand(c, k)
		a.clipStickyView(c, k)
	})
}

// clipGlide：一段里唯一的一块悬停 / 键盘焦点浅底，跟着指针或 ↑↓ 在行间弹簧滑动，移出这一段时原地淡出（同笔记页分组的 rowGlide，
// 用户 2026-12-01：剪贴列表的选中样式与切换动效照笔记页文件夹）。行本身不再各自铺白底、不再浮起。
func (a *app) clipGlide(c *ui.Context, k tokens, key string) {
	on := a.clipGlideHov.sec == key
	b := ui.Box(c).Absolute().Left(0).Right(0).Radius(k.th.CardRadius(10)).Background(k.fg.Alpha(0.05)).PassThrough().Key("glide-" + key)
	if on {
		a.rowGlideLast[key] = a.clipGlideHov
	}
	last := a.rowGlideLast[key]
	b.Top(b.AnimateTo("y", last.y, springControl)).Height(b.AnimateTo("h", max(last.h, 1), springControl))
	b.Opacity(b.AnimateTo("op", map[bool]float32{true: 1}[on], tweenTw))
}

// clipBandSpan：一个分段在列表内容里的上下界（段头顶边 y0 到最后一行底边 y1）与条数。
type clipBandSpan struct {
	label  string
	y0, y1 float32
	count  int
}

const (
	clipPinShow = 3 // 置顶段平时露几条：置顶多了会把刚复制的挤出一屏
	clipMoreH   = float32(26)
)

// clipPinMax：置顶段现在列几条；搜索时、点开「还有 N 条」后不限。
func (a *app) clipPinMax() int {
	if a.clipPinAll || a.query != "" {
		return math.MaxInt
	}
	return clipPinShow
}

// clipCollapseKey：折叠状态按「视图 + 分段名」记（按时间的「今天」与按来源的某个应用互不影响）。
func (a *app) clipCollapseKey(label string) string { return a.clipView + "\x00" + label }

func (a *app) toggleClipBand(label string) {
	if a.clipSrcCollapsed == nil {
		a.clipSrcCollapsed = map[string]bool{}
	}
	key := a.clipCollapseKey(label)
	a.clipSrcCollapsed[key] = !a.clipSrcCollapsed[key]
	a.reload() // 键盘用的列表跟着增减
}

// clipStickyBand：滚过某一段的段头后，列表左上角浮出这一段的小胶囊（折叠箭头 · 名称 · 条数），下一段的段头顶上来时被推走；
// 点它折叠这一段并回到段首（用户 2026-11-30 选 A2）。胶囊不铺满整行：面板底是半透明材质，整条底色对不上。
func (a *app) clipStickyBand(c *ui.Context, k tokens) {
	sy := a.clipScroll.Y
	for _, b := range a.clipBandSpans {
		if sy <= b.y0+16 || sy >= b.y1-8 || a.clipSrcCollapsed[a.clipCollapseKey(b.label)] {
			continue
		}
		off := min(float32(0), b.y1-sy-34) // 本段只剩最后一点时跟着往上走
		chip := ui.Row(c).Absolute().Top(6+off).Left(10).Height(22).Padding(0, 9, 0, 6).Gap(4).Radius(11).AlignItems(ui.Center).
			Key("clip-sticky-" + a.clipView + "-" + b.label).Role(ui.RoleButton).Label(fmt.Sprintf(tr("折叠「%s」"), b.label)).
			Transition(ui.ElementTransition{Duration: 150 * time.Millisecond, Ease: easeStandard, Enter: &ui.Motion{Y: -4}, Exit: &ui.Motion{Y: -4}})
		if !floatEdge(chip, k) {
			chip.Background(k.card).Border(1, k.inputBorder).Shadow(0, 2, 6, -2, k.floatShadowA)
		}
		fg := k.muted
		if chip.Hovered() {
			fg = k.fg
		}
		chip.Opacity(min(1, 1+off/34))
		chip.AnimatePose(ui.Pose{Scale: pressScale(chip.Pressed(), 0.95)}, tweenControl)
		chip.Children(func() {
			licon(c, "chevron-down", 11, fg)
			text(c, b.label, 10.5, 14, 600, k.fg).SingleLine()
			text(c, capCount(b.count), 10, 14, 400, k.muted).FontFeatures("tnum")
		})
		if chip.Clicked() {
			a.toggleClipBand(b.label)
			a.clipScroll.ScrollTo(0, b.y0, springSnappy)
		}
		return
	}
}

// clipStickyView：第一段段头（挂着视图切换）滚出去后，右上角浮出一颗小钮，点开换视图；换完回到列表顶部。
func (a *app) clipStickyView(c *ui.Context, k tokens) {
	if a.hbar() || len(a.clipBandSpans) == 0 || a.clipScroll.Y <= a.clipBandSpans[0].y0+28 {
		return
	}
	icon := map[string]string{"source": "app-window", "image": "image"}[a.clipView]
	b := tipOf(c, ui.Box(c).Absolute().Top(6).Right(10).Size(22, 22).Radius(11).Center().Key("clip-sticky-view"), trAs("换视图", "Change view")).
		Role(ui.RoleButton).Label(trAs("换视图", "Change view")).
		Transition(ui.ElementTransition{Duration: 150 * time.Millisecond, Ease: easeStandard, Enter: &ui.Motion{Y: -4}, Exit: &ui.Motion{Y: -4}})
	if !floatEdge(b, k) {
		b.Background(k.card).Border(1, k.inputBorder).Shadow(0, 2, 6, -2, k.floatShadowA)
	}
	fg := k.muted
	if b.Hovered() {
		fg = k.fg
	}
	b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), 0.94)}, tweenControl)
	b.Children(func() { licon(c, cmpOr(icon, "clock"), 12, fg) })
	b.Menu(func(m *ui.Menu) {
		for _, v := range clipViews {
			if m.Item(clipViewLabel(v.id)).Radio(v.id == a.clipView).Chosen() && v.id != a.clipView {
				a.pickClipView(v.id)
				a.clipScroll.ScrollTo(0, 0, springSnappy)
				c.Invalidate()
			}
		}
	})
}

func clipViewLabel(id string) string {
	switch id {
	case "source":
		return tr("按来源")
	case "image":
		return trAs("图片", "Images")
	}
	return tr("按时间")
}

// pickClipView：新视图从它所在的那一侧滑进来，内容在下两帧换（clipSwapStep）。
func (a *app) pickClipView(id string) {
	at := func(id string) int {
		return slices.IndexFunc(clipViews, func(x struct{ id, label string }) bool { return x.id == id })
	}
	a.clipSwapDX, a.clipViewNext, a.clipNextArmed = 24*sign(at(id)-at(a.clipView)), id, false
}

// clipHeader 是分段头：10/14 标签 + 1px 细线；第一段右侧挂视图切换（按时间 / 按来源 / 图片）。
func (a *app) clipHeader(c *ui.Context, k tokens, label string, first bool, band ...store.Note) {
	top := float32(10)
	if first {
		top = 2
	}
	row := ui.Row(c).Height(28).Padding(top, 0, 4, 0).Gap(8).AlignItems(ui.Center)
	if first { // 首段头挂着视图切换器：固定 key 原地保留，滑块共享布局动画才连得上
		row.Key("clip-hd-first")
	} else {
		row.Key("clip-hd-" + a.clipView + "-" + label).Transition(a.clipSwapIn(c))
	}
	source := a.clipView == "source" && len(band) > 0 && !band[0].Kept
	if source {
		a.clipSourceMenu(row, label, band)
	}
	byApp := a.clipView == "source" && len(band) > 0
	fold := len(band) > 0 // 各视图的分段都能折叠、都带条数（用户 2026-11-30 选 A2；此前只有按来源）
	row.Children(func() {
		hd := ui.Row(c).Gap(8).AlignItems(ui.Center).Key("srchd-" + a.clipView + "-" + label).Shrink(1).Transition(a.clipSwapIn(c))
		if fold {
			hd.Role(ui.RoleButton).Label(label)
			if hd.Clicked() {
				a.toggleClipBand(label)
			}
		}
		hd.Children(func() {
			if fold { // 同 Tauri 来源组头：箭头 ·（按来源）应用图标（置顶段为图钉）· 名称 · 条数
				chev := "chevron-right"
				if !a.clipSrcCollapsed[a.clipCollapseKey(label)] {
					chev = "chevron-down"
				}
				licon(c, chev, 12, k.muted).Margin(0, -4, 0, 0)
			}
			if byApp {
				if band[0].Kept {
					licon(c, "pin", 12, k.muted).Margin(0, -4, 0, 0)
				} else if img := a.appIcon(band[0].BundleID); img != nil {
					ui.Image(c, img).Size(14, 14).Margin(0, -4, 0, 0)
				}
			}
			if label != "" {
				text(c, label, 10, 14, 500, k.muted)
			}
			if fold {
				text(c, capCount(len(band)), 10, 14, 400, k.muted).FontFeatures("tnum").Margin(0, 0, 0, -4)
			}
		})
		if source {
			if d, ok := a.store.Settings().ClipAppRetention[store.ClipSourceKey(band[0])]; ok {
				text(c, fmt.Sprintf(tr("· 保留 %s"), formatRetention(d)), 10, 14, 400, k.muted).SingleLine()
			}
		}
		ui.Box(c).Grow(1).Height(1).Background(k.bandLine)
		if !first {
			return
		}
		seg := ui.Row(c).Height(22).Padding(2).Radius(rr(10)).Background(k.track).InsetShadow(0, 1, 2, 0, k.insetShadow)
		k.th.SegTrack(seg)
		seg.Children(func() {
			for vi, v := range clipViews {
				sel := a.clipView == v.id
				if a.clipViewNext != "" { // 点下去就换选中样式与滑块，内容在下两帧换（clipSwapStep）
					sel = a.clipViewNext == v.id
				}
				b := ui.Box(c).Height(18).Padding(2, 6).Radius(rr(8)).Center().Key("cv-" + v.id)
				w, col := 400, k.muted
				if sel {
					w, col = 500, k.fg
				} else if b.Hovered() {
					col = k.fg
				}
				b.Children(func() {
					if sel { // Segmented xs：共享选中滑块，从旧选项伸过来（stretchThumb）
						thumb := shade(a.stretchThumb(c, "clip-view", vi, b, 0).Radius(rr(8)).Background(k.pill), k, shadePick)
						if !k.dark {
							thumb.InsetShadow(0, 1, 0, 0, k.pillHighlight)
						}
						k.th.SegThumb(thumb)
					}
					fg := b.AnimateColor("fg", col, tweenControl)
					label := clipViewLabel(v.id)
					overThumb(c, func() { text(c, label, 10, 14, w, fg) })
				})
				if b.Clicked() && !sel {
					a.pickClipView(v.id)
					c.Invalidate()
				}
			}
		})
	})
}

func linkHost(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return raw
	}
	return strings.TrimPrefix(u.Host, "www.") + strings.TrimSuffix(u.EscapedPath(), "/")
}

const (
	clipObject  = "object" // 物件行（clip_object.go），舒适密度下剪贴页唯一的样式（用户 2026-12-01 去掉标准 / 浓缩模板）
	clipCompact = "compact"
)

// clipLayout：紧凑密度 → 32 高流水行；舒适密度 → 物件行。
func (a *app) clipLayout() string {
	if a.store.Settings().CardDensity == "compact" {
		return clipCompact
	}
	return clipObject
}

func (a *app) clipCardH(layout string) float32 {
	if layout == clipCompact {
		return 32
	}
	return a.objRowHeight()
}

// clipPadR：剪贴列表右侧留白（经典滚动条主题让给滚动条）。物件行按它算物件探出右缘的位置。
func clipPadR(k tokens) float32 {
	if k.th.ClassicScroll() {
		return 4
	}
	return 14
}

// firstLine：首个非空行。
// 逐行找、不整段 Split（大卡每帧都会调）；结果截到预览上限。
func firstLine(s string) string {
	for s != "" {
		var l string
		l, s, _ = strings.Cut(s, "\n")
		if l = strings.TrimSpace(l); l != "" {
			return previewCap(l)
		}
	}
	return ""
}

// clipCard：舒适密度画物件行（clip_object.go）；紧凑密度是去卡片化的 32 高流水行（悬停才浮现行底），见 clipRow。
func (a *app) clipCard(c *ui.Context, k tokens, n store.Note, layout string) {
	if layout != clipCompact {
		a.objectRow(c, k, n)
		return
	}
	idx, ok := a.noteIdx[n.ID]
	if !ok || a.page != pageClip {
		idx = -1
	}
	focused := idx >= 0 && idx == a.selected && a.focusList && a.kbFocus // 同笔记行：鼠标点选后移走即隐藏操作钮
	checked := a.chosen.Has(n.ID)
	box := ui.Row(c).Height(32).Padding(0, 8).Gap(8).Radius(rr(6)).AlignItems(ui.Center).Key(n.ID).Transition(a.rowTransition("clip", n.ID))
	a.noteRowRect(c, n.ID, box)
	box.AnimatePose(ui.Pose{Scale: pressScale(box.Pressed(), 0.985)}, tweenControl) // 按下微缩（同舒适行）
	hovered := box.Hovered()
	a.bandHover(n.ID, hovered)
	// 行底：悬停 / 键盘焦点 / 侧边速览正显示这一行时浮现（hover:bg-black/5，暗色 white/6）
	bg := k.fg.Alpha(0)
	if hovered || focused || a.cp.id == n.ID && !a.cp.leaving {
		bg = k.fg.Alpha(0.05)
	}
	if checked { // 紧凑行选中：主题给高亮淡底
		if sel, ok := k.th.SelectedRow(box); ok {
			bg = sel
		}
	}
	box.Background(box.AnimateColor("row-bg", bg, tweenTw))
	box.ContextMenu(func(m *ui.Menu) {
		if idx >= 0 {
			a.selected = idx
		}
		a.cardMenu(c, m, idx, n)
	})
	isLink := n.Kind == "link"
	box.Children(func() {
		active := a.compactHover(c, box, n)
		a.clipPeekHover(c, box, n, active, false) // 停留弹侧边速览（clip_peek.go）
		a.clipPeekFocus(c, box, n, focused)
		a.clipRow(c, k, n, hovered, isLink, active, box.Pressed())
		if hovered {
			bar := clipActsBar(c, k).Right(4).Top(4)
			bar.Children(func() { a.clipActButtons(c, k, n) })
		}
		a.cardOverlays(c, k, n, checked, true)
		a.quickBadge(c, k, idx, 8)
		a.rowShield(c, box, n.ID)
	})
	clk, dbl, mods := cardPressed(box, n.ID) // 正文是拖出源，点在正文上也算点卡片
	if clk && !(mods&ui.Shift != 0 && a.rangeSelect(n.ID)) {
		a.cardClick(n.ID, idx, mods)
	}
	if dbl && idx >= 0 {
		a.cardDoubleClick(n, idx, true)
	}
}

// clipActions 是悬停操作条（用户 2026-11-18：与内容页行操作条同款——一个浮起的胶囊里排无底图标钮，不再是一个个独立浮钮）：发送 / 置顶 / 复制 / 收进笔记 / 详情（链接为打开页面）/ 编辑 / 模糊 / 删除。
// 挂底缘右端，用在横栏卡和图片网格瓷砖上；物件行、紧凑行是 clipActButtons。
func (a *app) clipActions(c *ui.Context, k tokens, n store.Note, isLink bool, grid ...bool) {
	open := "expand"
	if isLink {
		open = "external-link"
	}
	clipActsBar(c, k).Right(6).Bottom(4 + a.bandLift(n.ID, false)).Children(func() {
		alias := a.aliasCount(n) > 0
		openTip := "预览（Space）"
		if isLink {
			openTip = "打开页面（Space）"
		}
		// 同 Tauri 顺序与提示：发送 · 置顶 · 复制 · 移入笔记 · [恢复化名] · 预览 · 编辑 · 模糊 · 删除
		for _, act := range []struct{ icon, tip string }{
			{"send", "发送 / 添加（双击卡片同效）"}, {"pin", "置顶（不被清理）"}, {"copy", "复制原文（不脱敏）"}, {"inbox", "收下（长按选择分类）"},
			{"venetian-mask", "恢复化名"}, {"blend", "在融合里打开（Space）"}, {open, openTip}, {"pencil", "编辑"}, {"eye-off", "模糊内容"}, {"trash-2", "删除"},
		} {
			if act.icon == "venetian-mask" && !alias {
				continue
			}
			// 融合开着：预览那一格换成「在融合里打开」（同笔记页）；链接的「打开页面」留着，另加一格
			if act.icon == "blend" && a.fuse == nil || act.icon == "expand" && a.fuse != nil {
				continue
			}
			if act.icon == "blend" && isLink {
				act.tip = "在融合里打开"
			}
			if act.icon == "pin" && n.Kept {
				act.tip = "取消置顶"
			}
			if len(grid) > 0 && grid[0] && !slices.Contains([]string{"send", "copy", open, "trash-2"}, act.icon) && (act.icon != "blend" || isLink) {
				continue // 图片网格瓷砖只留 4 个（同 Tauri NoteCard grid：发送 / 复制 / 预览 / 删除）
			}
			if act.icon == "pencil" && n.Kind == "image" { // 同 Tauri：图片卡是文字备注
				act.tip = "添加文字备注"
				if imageNoteText(n) != "" {
					act.tip = "编辑文字备注"
				}
			}
			if act.icon == "eye-off" && n.Blur {
				act.icon, act.tip = "eye", "取消模糊"
			}
			glyph := act.icon
			if act.icon == "send" && a.insertsIntoOpenCard(a.clipMoveTargets(n)) { // 目的地如实：详情窗开着时进那张卡，不外发
				glyph, act.tip = "text-cursor-input", "添加到打开的卡片光标处（双击卡片同效）"
			}
			tip := tr(act.tip)
			if act.icon == "copy" {
				glyph, tip = copyIcon(c, copyKey(n.ID), glyph), copyLabel(c, copyKey(n.ID), tip)
			}
			b := ghostIconButton(c, k, "ca-"+act.icon, glyph, tip, 22, 12, act.icon == "trash-2", true)
			if act.icon == "pin" && n.Kept && !b.Hovered() { // 已置顶：钮常亮一层底
				b.Background(k.pressed)
			}
			if act.icon == "inbox" {
				a.clipInboxButton(b, n)
				continue
			}
			if b.Clicked() {
				copyBy(c, copyKey(n.ID), func() { a.clipDo(n, act.icon) })
			}
		}
	})
}

// clipActsBar：悬停操作钮的浮起胶囊（opacity 100ms 淡入淡出）。
func clipActsBar(c *ui.Context, k tokens) ui.Element {
	fade := ui.ElementTransition{Duration: 100 * time.Millisecond, Ease: easeTw, Enter: &ui.Motion{}, Exit: &ui.Motion{}}
	row := ui.Row(c).Absolute().Height(24).Padding(0, 2).Radius(rr(8)).AlignItems(ui.Center).Key("acts").Transition(fade)
	if !floatEdge(row, k) {
		row.Background(k.card).Border(1, k.inputBorder).Shadow(0, 1, 2, 0, k.floatShadowA).Shadow(0, 6, 14, -6, k.floatShadowB)
	}
	return row
}

// clipDo 执行剪贴卡的一个悬停动作（按图标名）：紧凑行与网格瓷砖的浮钮、物件行的操作行、侧边速览的底栏共用。
// 发送、收下、删除跟多选走（同 Tauri sendSelfOrChecked / deleteSelfOrChecked）。
func (a *app) clipDo(n store.Note, icon string) {
	switch icon {
	case "venetian-mask":
		a.restoreCardAliases(n)
	case "send":
		a.sendFromList(a.clipMoveTargets(n))
	case "pin":
		_ = a.store.SetKept(n.ID, !n.Kept)
	case "copy":
		if a.copyNoteMedia(n) || a.copySecretOnce(n) { // 含密钥且「用一次就删」：复制后删掉（A4）
			break
		}
		core.WriteOwn(a.sys, []macos.Item{{macos.TypeString: []byte(n.Text)}}) // 登记为自己写的：监听再收一次会把来源和时间改成现在的
		a.saidCopied(tr("已复制"))
	case "inbox":
		a.moveClipsTo(a.clipMoveTargets(n), store.SectionInbox)
	case "blend":
		a.onMain(func() { a.openInFusion(n) })
	case "expand":
		a.openDetail(n)
	case "external-link":
		if u, err := url.Parse(n.Text); err == nil && (u.Scheme == "http" || u.Scheme == "https") {
			_ = exec.Command("/usr/bin/open", u.String()).Start()
		}
	case "pencil":
		a.editInDetail(n)
	case "eye-off", "eye":
		_ = a.store.SetBlur(n.ID, !n.Blur)
	case "trash-2":
		a.deleteSelfOrChosen(n)
	}
	a.reload()
}

// clipRow 是紧凑密度的剪贴流水行（同 Tauri CompactRow 剪贴形态）：缩略图 + 首行（命名过的先标题、摘要淡色跟随，
// 代码等宽）+ 尾部置顶图钉或相对时间；尾部元数据悬停时让位给操作钮。含凭据的同舒适行打码，按住（pressed）显示原文；
// 到点会删的，尾部时间换成剩余时间。
func (a *app) clipRow(c *ui.Context, k tokens, n store.Note, hovered, isLink, active, pressed bool) {
	no := a.pickNo(n.ID)
	if no > 0 { // 多选：序号占行首图标的位置
		rankDot(c, no, listIcon+2).Margin(-1)
	} else if !(isLink && a.favicon(n.LinkIcon) != nil) {
		a.sourceIcon(c, n, listIcon) // 来源图标与其他列表同尺寸（用户 2026-12-01 统一）
	}
	if files := n.MediaFiles(); len(files) > 0 && !n.Blur { // 带图行（图片 / 图文）首图缩略
		if img := a.rowThumb(files[0]); img != nil {
			w, h := ui.ImageSize(img)
			ui.Image(c, img).Size(min(24*w/max(h, 1), 40), 24).Radius(4)
		} else if n.ImageW > 0 && n.ImageH > 0 { // 还在后台解：先占住位置，图到了文字不挪
			ui.Box(c).Size(min(24*float32(n.ImageW)/float32(n.ImageH), 40), 24).Radius(4).Background(k.fg.Alpha(0.05))
		}
	}
	shown, _ := a.shownNote(n, pressed)
	line := firstLine(shown.Text)
	switch {
	case n.Blur:
		line = shownTitle(n)
	case n.Kind == "image": // 同 Tauri imageListLabel：真实备注优先，否则「图片 ×N」/「图片」
		line = cardTitle(n)
		if s := strings.TrimSpace(imageNoteText(n)); s != "" && !store.IsImagePlaceholder(s) {
			line = s
		}
	case isLink:
		if no == 0 {
			a.linkFavicon(c, n, 16)
		}
		if n.LinkTitle != "" {
			line = n.LinkTitle
		}
	}
	r := a.store.Settings().ListScale()
	if n.Blur {
		licon(c, "eye-off", 12, k.muted).Shrink(0)
	}
	a.marqueeLine(c, n.ID, active, func() ui.Element { // 悬停行文字溢出时跑马灯；正文可拖出（同 Tauri CompactRow）
		if n.Blur {
			return doneText(text(c, line, lsz(r, 11), lsz(r, 16), 500, k.muted), k, n)
		}
		if title := strings.TrimSpace(n.Title); title != "" && !n.Blur {
			spans := []ui.Span{{Text: title, Weight: 500, Color: k.fg}}
			if line != "" {
				spans = append(spans, ui.Span{Text: " — " + line, Color: k.muted})
			}
			return doneText(ui.RichText(c, spans...).Font(fontSans).FontSize(lsz(r, 11)).FixedLineHeight(lsz(r, 16)), k, n)
		}
		// 紧凑行主文字比 Tauri（12/17）小一号：正文 11/16、代码 10.5/15（用户 2026-11-10 指定，仅主文字行，元数据不变）；
		// 再按列表字号放大（行高 32 放得下 16 号）
		if isCode(n) {
			return doneText(highlightText(c, k, line, a.marksFor(n), lsz(r, 10.5), lsz(r, 15), k.fg).Font(fontMono), k, n)
		}
		return doneText(highlightText(c, k, line, a.marksFor(n), lsz(r, 11), lsz(r, 16), k.fg), k, n)
	})
	if hovered {
		return
	}
	if n.Provenance != nil { // 同 Tauri CompactRow：回复卡标链接图标
		licon(c, "link-2", 12, stok(c).primary).Shrink(0)
	}
	if files := n.MediaFiles(); n.Kind != "image" && len(files) > 0 {
		text(c, trn("%d图", len(files)), 10, 14, 400, k.muted).Shrink(0)
	}
	if sec := a.store.SavedSection(n); sec != "" { // 已收下：绿色对勾（悬停写分组），收下入口在悬停浮钮里
		tipOf(c, licon(c, "circle-check", 12, k.ok).Shrink(0), tr("已收下：")+a.sectionLabel(sec))
	}
	if n.Kept {
		liconFilled(c, "pin", 12, amber400)
		return
	}
	if d, ok := a.secretDeadline(n); ok {
		msg, left, _ := a.secretMeta(n)
		tipOf(c, ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Label(msg).Children(func() {
			secretRing(c, k, left)
			text(c, fmt.Sprintf(tr("%d 分"), minutesLeft(d.Sub(a.now()))), 10, 14, 400, k.muted).FontFeatures("tnum")
		}), msg)
		return
	}
	text(c, ago(n.CreatedAt, a.now()), 10, 14, 400, k.muted)
}

// clipEmpty：列表是空的，说清是哪一种——搜不到、图片视图里没有图、真的一条都没有。
func (a *app) clipEmpty(c *ui.Context, k tokens) {
	switch {
	case strings.TrimSpace(a.query) != "":
		a.emptyState(c, k, "search", fmt.Sprintf(trAs("没有匹配「%s」的剪贴", "No clips match “%s”"), preview(a.query, 24)), "",
			emptyLink{trAs("清除搜索", "Clear search"), a.clearSearch})
	case a.clipView == "image" && len(a.searchPool(true)) > 0:
		a.emptyState(c, k, "image", trAs("还没有图片", "No images yet"), trAs("截图或复制图片后会出现在这里", "Screenshots and copied images show up here"),
			emptyLink{trAs("看全部记录", "Show all clips"), func() { a.clipSwapDX, a.clipViewNext, a.clipNextArmed = -24, "time", false }})
	default:
		a.emptyState(c, k, "clipboard-list", tr("还没有剪贴板记录"), tr("复制任意文字、链接或图片试试，会自动出现在这里。"))
	}
}

// clearSearch：清掉搜索词，搜索框留着接着打。
func (a *app) clearSearch() {
	a.query, a.selected = "", 0
	a.reload()
}

// clipOffState：剪贴板历史未开启时的空状态（同 Tauri ClipHistoryOff）——说明 + 一键开启，下面是「调整规则」。
func (a *app) clipOffState(c *ui.Context, k tokens) {
	st := a.store.Settings()
	lines := []string{tr("只存在本机，加密保存，不上传")}
	switch {
	case !st.ClipKeepConcealed:
		lines = append(lines, tr("自动忽略密码管理器和标记为隐藏的内容"))
	}
	if st.ClipRetainDays > 0 {
		lines = append(lines, trn("超过 %d 天自动清理，置顶的保留", st.ClipRetainDays))
	}
	ui.Column(c).Padding(48, 24, 40, 24).Gap(8).AlignItems(ui.Center).Children(func() {
		licon(c, "clipboard-list", 24, k.muted.Alpha(0.5))
		text(c, tr("剪贴板历史未开启"), 13, 18, 500, k.muted)
		text(c, tr("开启后，复制过的文字、链接和图片会自动收集到这里"), 11, 16.5, 400, k.muted).TextAlign(ui.Center).Wrap()
		ui.Column(c).Margin(8, 0, 8, 0).Gap(6).Children(func() {
			for _, l := range lines {
				ui.Row(c).Gap(6).AlignItems(ui.Start).Children(func() {
					ui.Box(c).Size(4, 4).Radius(2).Margin(6, 0, 0, 0).Background(k.muted)
					text(c, l, 11, 16, 400, k.muted).Wrap()
				})
			}
		})
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			if primaryButton(c, k, "clip-on", tr("开启剪贴板历史")) {
				cur := a.store.Settings()
				cur.ClipboardWatch = true
				_ = a.store.SetSettings(cur)
				a.setClip = true
			}
		})
		ui.Row(c).Children(func() {
			if linkButton(c, k, "clip-rules", tr("调整规则")) {
				a.setJump = "剪贴板" // 设置 → 捕获 → 剪贴板（按名字跳，不依赖页序）
				a.openSettings()
			}
		})
	})
}

// clipGrid：「图片」视图的方格墙（同 Tauri App.tsx images 视图 grid-cols-[repeat(auto-fill,minmax(104px,1fr))] gap-1.5）：
// 列数随面板宽度（常见 2～4 列），正方形瓷砖；视口外的行用等高占位。返回这段的高度。
func (a *app) clipGrid(c *ui.Context, k tokens, notes []store.Note, band string, top float32, vis visWindow) float32 {
	const gap = clipWallGap
	allCols, tile := a.clipWall(c)
	rows := (len(notes) + allCols - 1) / allCols
	ui.Column(c).Gap(gap).Key("grid-" + band).Transition(a.clipSwapIn(c)).Children(func() {
		for r := 0; r < rows; r++ {
			y := top + float32(r)*(tile+gap)
			row := notes[r*allCols : min(len(notes), (r+1)*allCols)]
			visible := y+tile >= vis.top && y <= vis.bottom
			if !visible && !slices.ContainsFunc(row, func(n store.Note) bool { return a.chosen.Has(n.ID) }) {
				ui.Box(c).Height(tile).Key("grow-" + itoa(r))
				continue
			}
			ui.Row(c).Gap(gap).Key("grow-" + itoa(r)).Children(func() {
				for col, n := range row {
					a.rowInView = a.clipViewport.has(y, tile)
					a.clipTile(c, k, n, tile, a.tileTransition(n.ID, r, col, allCols, tile+gap))
				}
			})
		}
	})
	return float32(rows)*(tile+gap) - gap
}

const clipWallGap = float32(6)

// clipWall：图片墙几列、每格多大。
func (a *app) clipWall(c *ui.Context) (cols int, tile float32) {
	const gap, minW = clipWallGap, float32(104)
	w, _ := c.Size()
	inner := w - 28
	if a.clipInnerW > 0 {
		inner = a.clipInnerW
	}
	cols = max(1, int((inner+gap)/(minW+gap))) // auto-fill：列宽按容器算，张数少也不拉宽
	return cols, (inner - gap*float32(cols-1)) / float32(cols)
}

// clipTile：图片网格瓷砖（同 Tauri NoteCard strip grid）——无通栏、正方形、p-1.5，图片区居中等比；
// 底行来源图标 + 尺寸，悬停淡出让位给 4 个操作钮。
func (a *app) clipTile(c *ui.Context, k tokens, n store.Note, size float32, move ui.ElementTransition) {
	idx, ok := a.noteIdx[n.ID]
	if !ok || a.page != pageClip {
		idx = -1
	}
	checked := a.chosen.Has(n.ID)
	focused := idx >= 0 && idx == a.selected && a.focusList
	box := ui.Column(c).Size(size, size).Padding(6).Gap(4).Radius(rr(10)).Background(k.card).Key(n.ID).Transition(move)
	k.th.Card(box, checked)
	hovered := box.Hovered()
	a.bandHover(n.ID, hovered)
	lifted(box, k, hovered || checked || (focused && !checked))
	lift := float32(0)
	if hovered {
		lift = -1
	}
	box.AnimatePose(ui.Pose{Y: lift, Scale: pressScale(box.Pressed(), 0.97)}, tweenTw)
	box.ContextMenu(func(m *ui.Menu) {
		if idx >= 0 {
			a.selected = idx
		}
		a.cardMenu(c, m, idx, n)
	})
	box.Children(func() {
		if files := n.MediaFiles(); len(files) > 1 { // 同 Tauri 网格瓷砖：多图并排 3 张 +N
			a.cardImages(c, k, files, size-12, size-12-20, a.rowThumb)
		} else {
			pic := ui.Box(c).Grow(1).Basis(0).FillWidth().Radius(4).Background(k.fg.Alpha(0.04)).Center().Clip()
			if tip := clipTileTip(n); tip != "" {
				tipOf(c, pic, tip)
			}
			pic.Children(func() {
				if img := a.rowThumb(n.ImageFile); img != nil {
					iw, ih := ui.ImageSize(img)
					aw, ah := size-12, size-12-20
					sc := min(aw/max(iw, 1), ah/max(ih, 1))
					ui.Image(c, img).Size(iw*sc, ih*sc)
				} else {
					text(c, tr("加载中…"), 10, 14, 400, k.muted)
				}
			})
		}
		meta := ui.Row(c).Height(16).Gap(4).AlignItems(ui.Center)
		meta.Opacity(meta.AnimateTo("meta", map[bool]float32{true: 0, false: 1}[hovered], tweenTw)).Children(func() {
			a.sourceIcon(c, n, 14)
			highlightText(c, k, clipTileLine(n, a.marksFor(n)), a.marksFor(n), 10, 14, k.muted).FontFeatures("tnum").SingleLine().Shrink(1)
		})
		if n.Blur {
			blurOverlay(c, k, 20).Bottom(26) // 只遮图：来源和尺寸照写
		}
		if hovered {
			a.clipActions(c, k, n, false, true)
		}
		a.cardOverlays(c, k, n, checked, false)
		k.th.CardOutline(c)
		a.quickBadge(c, k, idx, 4)
		if r := a.pickNo(n.ID); r > 0 {
			rankDot(c, r, 18).Absolute().Top(8).Right(8).PassThrough().Shadow(0, 0, 0, 1.5, objPaperColor(k)) // 压在图上，留一圈纸色分得开
		}
		a.rowShield(c, box, n.ID)
	})
	clk, dbl, mods := cardPressed(box, n.ID) // 正文是拖出源，点在正文上也算点卡片
	if clk && !(mods&ui.Shift != 0 && a.rangeSelect(n.ID)) {
		a.cardClick(n.ID, idx, mods)
	}
	if dbl && idx >= 0 {
		a.cardDoubleClick(n, idx, true)
	}
}

// clipTileLine：瓷砖底行的一句话——搜索时写命中的那一行；平时写标题 / 备注，没有就写图里第一行字，都没有才写尺寸。
func clipTileLine(n store.Note, q string) string {
	size := ""
	if n.ImageW > 0 {
		size = fmt.Sprintf("%d × %d", n.ImageW, n.ImageH)
	}
	if n.Blur { // 图遮着，字也不写
		return cmpOr(strings.TrimSpace(n.Title), size)
	}
	note := strings.TrimSpace(imageNoteText(n))
	if store.IsImagePlaceholder(note) {
		note = ""
	}
	head := cmpOr(strings.TrimSpace(n.Title), firstLine(note))
	if q != "" && !hasHit(head, q) {
		if hit := cmpOr(searchSnippet(note, q, 6, 40), ocrHitLine(n, q)); hit != "" {
			return hit
		}
	}
	return cmpOr(head, cmpOr(ocrTitle(n), size))
}

// clipTileTip：悬停看全文——标题 / 备注或图里的字，末尾带尺寸。
func clipTileTip(n store.Note) string {
	parts := []string{}
	if note := strings.TrimSpace(imageNoteText(n)); !n.Blur {
		if store.IsImagePlaceholder(note) {
			note = ""
		}
		if s := cmpOr(note, n.OCRText()); s != "" {
			if r := []rune(s); len(r) > 200 {
				s = string(r[:200]) + "…"
			}
			parts = append(parts, s)
		}
	}
	if n.ImageW > 0 {
		parts = append(parts, fmt.Sprintf("%d × %d", n.ImageW, n.ImageH))
	}
	return strings.Join(parts, "\n")
}

// clipSwapStep：剪贴视图切换与顶部页签换页同款（用户 2026-12-03 指定，代替 2026-11-09 的「旧内容直接让位」）：
// 新视图的分段从切换方向 24pt 外滑入淡入，旧视图的分段向反方向滑出淡出，springSnappy。
// 旧分段的退场只能挂在它们还在的帧上，所以点下去后先整帧按旧视图带退场构建一次（armed），下一帧才真正换视图。
func (a *app) clipSwapStep(c *ui.Context) {
	if a.clipViewNext != "" {
		if !a.clipNextArmed {
			a.clipNextArmed = true
			c.Invalidate()
		} else {
			a.clipView, a.clipViewNext, a.clipNextArmed = a.clipViewNext, "", false
			a.clipSwapAt = c.Now()
			a.selected = 0
			if v := strings.TrimPrefix(a.clipView, "time"); v != a.store.Settings().ClipView { // 重开后沿用
				a.patchSettings(func(s *store.Settings) { s.ClipView = v })
			}
			a.reload()
		}
	}
	a.clipSwapLive = !a.clipSwapAt.IsZero() && c.Now().Sub(a.clipSwapAt) < 400*time.Millisecond
}

// clipSwapIn：挂在分段头 / 卡片列 / 方格墙上的过渡。换视图前那一帧带退场，换后 400ms 内带进场；平时照旧（全部属性默认补间）。
func (a *app) clipSwapIn(c *ui.Context) ui.ElementTransition {
	dx := a.clipSwapDX
	if reduceMotion(c) {
		dx = 0
	}
	switch {
	case a.clipNextArmed:
		return ui.ElementTransition{Animation: &springSnappy, Exit: &ui.Motion{X: -dx}}
	case a.clipSwapLive:
		return ui.ElementTransition{Animation: &springSnappy, Position: true, Enter: &ui.Motion{X: dx}}
	}
	return ui.ElementTransition{}
}
