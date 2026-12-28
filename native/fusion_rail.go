package main

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
)

const fuseRailCell = 32

// 一块固定大小的选中底只做绘制平移，不牵动图标布局、命中区或滚动位置。
// 返回选中底此刻的上沿（节日装饰的帽子跟着它走）。
func fuseRailSelection(list ui.Element, y float32, color ui.Color, key, snap, reduced bool) float32 {
	ms := 180 // 用户 2026-12-16 选「高频动效缩短」：原 280 / 190
	if key {
		ms = 140
	}
	if snap || reduced {
		list.Jump("selection", y)
	}
	dy := list.AnimateTo("selection", y, tw(ms, easeMInOut))
	last := ui.Local(list, "selectedY", func() float32 { return y })
	if reduced && *last != y {
		list.Jump("reveal", .6) // 首帧就能辨认选中项
	}
	*last = y
	alpha := list.AnimateTo("reveal", 1, ui.Animation{Duration: 150 * time.Millisecond, Ease: easeMInOut, NonMotion: true})
	list.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Transform(ui.Translation(0, dy), 0, 0, func() {
			p.Fill(ui.Rect{X: r.X + (r.W-fuseRailCell)/2, Y: r.Y, W: fuseRailCell, H: fuseRailCell}, color.Alpha(alpha), rr(9))
		})
	})
	return dy
}

type fuseRailLift struct {
	grip, velocity ui.Point
	at             time.Time
	held           bool
}

// mygo 用同一个 cell 在指针处绘制拖动图标。栏内落下时按抓取点接回原图标，
// 速度只交给回落弹簧；窗口并排始终按真实松手位置判定。
func fuseRailIconMotion(c *ui.Context, slot, cell ui.Element, pressed, dragging, landed bool, x, y float32) {
	if reduceMotion(c) {
		cell.Jump("scale", 1)
		cell.Jump("dx", 0)
		cell.Jump("dy", 0)
		return
	}
	const lifted = .82
	d := ui.Local(cell, "lift", func() fuseRailLift { return fuseRailLift{} })
	if dragging {
		d.velocity.X, d.velocity.Y = cell.DragVelocity()
		d.at = c.Now()
		cell.Jump("scale", lifted)
		cell.Scale(lifted, lifted)
		return
	}
	if cell.Pressed() && !d.held {
		px, py, _ := cell.PointerPosition()
		d.grip = ui.Point{X: px - fuseRailCell/2, Y: py - fuseRailCell/2}
	}
	d.held = cell.Pressed()
	sx, sy := springControl.Spring, springControl.Spring
	if landed {
		cell.Jump("dx", x-lifted*d.grip.X)
		cell.Jump("dy", y-lifted*d.grip.Y)
		if c.Now().Sub(d.at) <= 50*time.Millisecond {
			// 约束高速松手的余量，避免图标越过相邻槽位。
			sx.Velocity = max(-600, min(600, d.velocity.X))
			sy.Velocity = max(-600, min(600, d.velocity.Y))
		}
	}
	dx, dy := cell.Spring("dx", 0, sx), cell.Spring("dy", 0, sy)
	k := cell.AnimateTo("scale", pressScale(pressed, .94), tweenControl)
	if k != 1 {
		cell.Scale(k, k)
	}
	if dx != 0 || dy != 0 {
		slot.ZIndex(1)
		cell.Translate(dx, dy)
	}
}

// 轨道按格区分图标（railItems）：一个窗口、同一应用的几扇，或一页并排。栏内排序，舞台并排，框外分离。
func (a *app) fuseRailList(c *ui.Context, f *fusion, top, gap float32, groundAt func(float32) ui.Color) (pick, detach *fuseSlot, drop func()) {
	// 排序、分类、编号、选中都按格（fusion_page.go）
	items := f.railItems()
	clear(f.fill.cells)
	xmas := a.fuseXmas() // 节日装饰（fusion_xmas.go）
	ids := make([]string, len(items))
	for i, it := range items {
		ids[i] = it.key()
	}
	st := &f.railSort
	sc := ui.Scroll(c).Grow(1).Basis(0).Width(fuseRailW).Scrollbars(false).TrackScroll(&f.railScroll)
	sc.Children(func() {
		list := ui.Column(c).Width(fuseRailW).Gap(gap).AlignItems(ui.Center)
		if t := f.tour; t != nil { // 融合介绍只圈图标那一截，不圈下面的空白
			t.list, t.view = list.Bounds(), sc.Bounds()
		}
		var jump, seen bool
		sortListBegin[*fuseSlot](st, list, &jump, &seen, func(from, to string) {
			i, j := slices.Index(ids, from), slices.Index(ids, to)
			if i < 0 || j < 0 { // 拖动期间有窗口关掉
				return
			}
			it, target := items[i], items[j]
			if toGroup := target.at.fuseGroup(); it.page == nil && it.at.fuseGroup() != toGroup {
				for _, x := range it.slots {
					x.group = toGroup
				}
			}
			// 整格挪：先拿掉这一格的窗口，再插到目标那一格前面（往下挪时插到它最后一扇后面）
			rest := slices.DeleteFunc(slices.Clone(f.slots), func(x *fuseSlot) bool { return slices.Contains(it.slots, x) })
			at := slices.Index(rest, target.at)
			if j > i {
				for _, x := range target.slots {
					at = max(at, slices.Index(rest, x)+1)
				}
			}
			moved := slices.DeleteFunc(slices.Clone(f.slots), func(x *fuseSlot) bool { return !slices.Contains(it.slots, x) })
			f.slots = slices.Insert(rest, max(at, 0), moved...)
			items = f.railItems()
			for k, x := range items {
				if k < len(ids) {
					ids[k] = x.key()
				}
			}
		})
		if st.active != "" {
			if x, _, over := c.Root().PointerPosition(); !over || x >= fuseRailW {
				st.over = st.active
			} else {
				sortAutoScroll(c, sc, &f.railScroll)
			}
		}
		// 分类名称与细分隔线共用固定位置，悬停不移动图标，也不占快捷键编号。
		const header = 16 // 首组也在滚动区内留足标题与圆角的空间
		var offset [fuseMaxSlots + 1]float32
		var heads [fuseMaxSlots]bool
		for i, it := range items {
			heads[i] = i == 0 || it.at.fuseGroup() != items[i-1].at.fuseGroup()
			if heads[i] {
				offset[i] += header
			}
			offset[i+1] = offset[i] + fuseRailCell + gap
		}
		at := func(i int) ui.Color {
			return groundAt(top + offset[i] + fuseRailCell/2 - f.railScroll.Y)
		}
		hatY := float32(-1) // 节日装饰的帽子跟着选中块（-1 = 没有选中块）
		if idx := slices.IndexFunc(items, func(it fuseRailItem) bool { return slices.Contains(it.slots, f.cur) }); idx >= 0 && st.active == "" {
			hatY = fuseRailSelection(list, offset[idx], fuseInkOn(at(idx)).sel, f.railKey, jump, reduceMotion(c))
		}
		f.railKey = false
		shift := fuseRailShift(c, f, ids, st.active == "")
		px, py, over := list.PointerPosition()
		if xmas && hatY >= 0 { // 指针移到当前图标（连帽子）上时帽子晃两下
			fuseXmasRailHat(c, list, hatY, over && px >= fuseRailW/2-18 && px <= fuseRailW/2+18 && py >= hatY-8 && py <= hatY+fuseRailCell)
		}
		var regroup bool
		list.Children(func() {
			for i, it := range items {
				s := it.at
				if heads[i] {
					end := i + 1
					for end < len(items) && !heads[end] {
						end++
					}
					y := offset[i] - header
					h := offset[end-1] + fuseRailCell - y
					ink := fuseInkOn(at(i))
					hot := over && py >= y-gap/2 && py < y+h+gap/2 && st.active == ""
					box := ui.Column(c).Absolute().Left(3).Top(y).Size(fuseRailW-6, h+2).Radius(rr(9)).AlignItems(ui.Center).PassThrough().Key("rail-group-" + s.fuseGroup()).
						Transition(fuseRailTr(c, shift))
					if hot { // 悬停时底色渐变，标题和分隔线交叉淡化
						box.Background(ink.fg.Alpha(.055)).Padding((header-12)/2, 0, 0, 0).Children(func() {
							title := tr(s.fuseGroup())
							if langEN.Load() {
								switch s.fuseGroup() {
								case "开发":
									title = "Dev"
								case "终端":
									title = "Term"
								}
							}
							text(c, title, 9, 12, 600, ink.muted).SingleLine().Key("title").Transition(fuseSwapTr(c))
						})
					} else if i > 0 {
						box.Children(func() {
							ui.Box(c).Size(17, 1).Margin(header/2, 0, 0, 0).Background(ink.fg.Alpha(.22)).Key("line").Transition(fuseSwapTr(c))
						})
					}
				}
				id := ids[i]
				var pad float32
				if heads[i] {
					pad = header
				}
				slot := ui.Box(c).Size(fuseRailCell, fuseRailCell+pad).Padding(pad, 0, 0, 0).Key("rail-" + id).Transition(fuseRailTr(c, shift))
				if f.railReveal && slices.Contains(it.slots, f.cur) && st.active == "" {
					slot.ScrollIntoView()
					f.railReveal = false
				}
				sortTrack(st, slot, id)
				slot.Children(func() {
					inner := ui.Box(c).Fill()
					landed := st.active == "" && f.railDrag != nil && !f.railDrag.list && slices.Contains(it.slots, f.railDrag.source)
					// 让位的图标按列表内坐标连续运动，提前松手换序也不会跳到终点。
					y := offset[i]
					last := ui.Local(inner, "slotY", func() float32 { return y })
					// 还未开始让位就已换序，直接交还新槽位，避免旧位置遮住紧接着的点击。
					if reduceMotion(c) || st.active == id || landed || *last != y && inner.Velocity("sort") == 0 {
						inner.Jump("sort", y)
					} else if v := inner.AnimateTo("sort", y+st.offset(ids, id, gap), tw(250, easeMInOut)); v != y {
						inner.Translate(0, v-y)
					}
					*last = y
					inner.Children(func() {
						// 整格一起换分类、一起加入当前组：单个窗口、同一应用的几扇、一页横排共用
						groupMenu := func(m *ui.Menu, s *fuseSlot) {
							m.Submenu(tr("窗口分类"), func(m *ui.Menu) {
								set := func(g string) {
									for _, x := range it.slots {
										x.group = g
									}
									regroup = true
								}
								if m.Item(tr("自动分类")).Checked(s.group == "").Chosen() {
									set("")
								}
								m.Separator()
								for _, g := range fuseGroups {
									if m.Item(tr(g)).Checked(s.group == g).Chosen() {
										set(g)
									}
								}
							})
						}
						joinMenu := func(m *ui.Menu) {
							if out := slices.DeleteFunc(slices.Clone(it.slots), func(x *fuseSlot) bool { return !f.ungrouped(x) }); len(out) > 0 {
								if m.Item(trAs("加入当前组", "Add to This Set")).Chosen() {
									fuseAsync(func() { a.onMain(func() { a.fuseStageGroup(f, "左栏菜单", out, nil) }) })
								}
							}
						}
						if it.page != nil { // 一页并排：叠放图标，点它恢复整页；不能拖（拖动排序、拖到舞台都按单个窗口）
							cell := a.fuseRailPage(c, at(i), f, it, i)
							if act := a.fuseRailFillCell(c, f, it, cell, fuseInkOn(at(i))); act != nil {
								drop = act
							}
							fuseRailIconMotion(c, slot, cell, cell.Pressed() && !slices.Contains(it.slots, f.cur), false, false, px-fuseRailW/2, py-offset[i]-fuseRailCell/2)
							pg := it.page
							cell.ContextMenu(func(m *ui.Menu) {
								if m.Item(trAs("拆开横排", "Unsplit")).Chosen() {
									drop = func() {
										if a.fuse == f {
											a.fuseUnpage(pg)
										}
									}
								}
								groupMenu(m, it.at)
								a.fuseHookMenu(m, it.slots...)
								joinMenu(m)
								a.shadeMarkMenus(m, it.slots)
								m.Separator()
								// 单个窗口那格右键的「收成小窗」「移除」，这里逐扇给
								for i, x := range it.slots {
									if x.own == nil && m.Item(trAs("收成小窗 ", "Mini Window: ")+a.pageName(it.slots, i)).ID("mini-"+itoa(int(x.ID))).Chosen() {
										a.sceneSoon(func() { a.miniOpenID(x.ID) })
									}
								}
								m.Separator()
								for i, x := range it.slots {
									if m.Item(trAs("移除 ", "Remove ") + a.pageName(it.slots, i)).ID("out-" + itoa(int(x.ID))).Chosen() {
										detach = x
									}
								}
								m.Separator()
								a.fuseTintItem(m, it.slots...)
							})
							if cell.Clicked() {
								pick = it.lead(f.cur)
							}
							return
						}
						to := f.railPick(it)
						s := it.lead(f.cur) // 同一应用的几扇：名字、图标、菜单以在用的（没在用时是最近用过的）那扇为准
						cell := a.fuseRailApp(c, at(i), f, it, i)
						if act := a.fuseRailFillCell(c, f, it, cell, fuseInkOn(at(i))); act != nil {
							drop = act
						}
						cell.Drag(s)
						if p, ok := cell.DragMissed(); ok {
							drop = a.fuseRailRelease(c, f, it, p)
						}
						dragging := cell.Dragging()
						if dragging {
							inner.Opacity(0)
							if f.railDrag == nil {
								f.railDrag = a.fuseRailBegin(f, it.beside(f.cur), it.slots...)
								f.closePreview()
							}
							st.begin(id)
							seen = true
						}
						fuseRailIconMotion(c, slot, cell, cell.Pressed() && to != f.cur, dragging, landed, px-fuseRailW/2, py-offset[i]-fuseRailCell/2)
						cell.ContextMenu(func(m *ui.Menu) {
							defer func() { // 最后一项，叠着几扇的那种菜单会提前返回
								m.Separator()
								a.fuseTintItem(m, it.slots...)
							}()
							each := func(m *ui.Menu, current bool, fn func(x *fuseSlot)) { // 同一应用的几扇逐扇列出
								for j, x := range it.slots {
									item := m.Item(a.railTitle(x, j)).ID("win-" + itoa(int(x.railID())))
									if current {
										item.Checked(x == f.cur)
									}
									if item.Chosen() {
										fn(x)
									}
								}
							}
							if it.stacked() {
								each(m, true, func(x *fuseSlot) { pick = x })
								m.Separator()
							}
							groupMenu(m, s)
							a.shadeMarkMenu(m, s)
							a.fuseHookMenu(m, s)
							joinMenu(m)
							if f.split == nil && len(f.slots) > 1 && m.Item(trAs("横排…", "Split…")).Chosen() {
								a.onMain(func() { a.fuseArrangeFrom(f, s) }) // 这一帧画完再开总览
							}
							m.Separator()
							if it.stacked() {
								m.Submenu(tr("收成小窗"), func(m *ui.Menu) {
									each(m, false, func(x *fuseSlot) { a.sceneSoon(func() { a.miniOpenID(x.ID) }) })
								})
								m.Submenu(tr("移除"), func(m *ui.Menu) {
									each(m, false, func(x *fuseSlot) { detach = x })
									m.Separator()
									if m.Item(trAs("全部移除", "Remove all")).Chosen() {
										drop = func() {
											if a.fuse == f {
												a.fuseDetachByUser(it.slots...)
											}
										}
									}
								})
								return
							}
							if s.own == nil && m.Item(tr("收成小窗")).Chosen() {
								a.sceneSoon(func() { a.miniOpenID(s.ID) })
							}
							if m.Item(tr("移除")).Chosen() {
								detach = s
							}
						})
						if cell.Clicked() {
							pick = to
							if _, _, flip := a.shadeFlip(s); flip != nil && cell.ClickModifiers() == ui.Alt { // 按住 ⌥ 点：设为 / 取消私密，不切过去
								pick = nil
								flip()
							}
						}
					})
					if st.active != "" && st.over == id && over {
						slotMark(c)
					}
				})
			}
			if len(f.slots) < fuseMaxSlots {
				a.fuseRailAdd(c, fuseInkOn(at(len(items))))
			}
		})
		// 只使用列表末项以下的空白，滚动区仍负责长列表。
		end := offset[len(items)]
		if len(f.slots) < fuseMaxSlots {
			end += fuseRailCell
		} else {
			end -= gap
		}
		a.fuseSidebarPan(ui.Box(c).Absolute().Left(0).Right(0).Top(end).Bottom(0), f)
		if xmas {
			fuseXmasRailTree(c, end)
		}
		sortListEnd(st, seen)
		f.fill.over, f.fill.next = f.fill.next, ""
		if !seen && f.railDrag != nil && !f.railDrag.list {
			f.railDrag.remove.close()
			f.railDrag = nil
			c.Invalidate()
		}
		if regroup {
			f.fuseGroupSlots()
			f.railReveal = true
			c.Invalidate()
		}
	})
	return
}
