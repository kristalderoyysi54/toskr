package main

import (
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/shot"
)

type fuseResize struct {
	edge                             string
	from                             mygo.Point
	start, work, want                mygo.Rectangle
	startLeft, startRatio, wantRatio float64 // 拖分隔线：左边那扇起始宽度、起始与想要的比例（占可用宽度）
	div                              int     // 拖的是第几条分隔线（第 div 扇与第 div+1 扇之间）
	busy, up                         bool    // 辅助功能调用未返回、鼠标已松开
	moved                            bool    // 已拖出 fuseSlop 点：之后小幅移动照常跟手
	pinRight                         bool    // 铺右半边：应用不肯变窄 / 按字符格取整时按右缘对齐（同拖左边）
}

// fuseSlop：拖外框边角、留白时离按下处不超过这么多点不算拖（分隔线双击等分用的也是 3 点）。
// 双击时手抖 1～2 点若当成拖动，第一下就会请应用改位置、等它答复期间占着 f.resize，第二下按下落空，双击最大化没反应。
const fuseSlop = 3

func fuseOverSpine(p mygo.Point, pb mygo.Rectangle) bool {
	return p.X >= pb.X+fuseHoverInset && p.X < pb.X+pb.Width && fuseSpineHover(p.Y-pb.Y, pb.Height)
}

// 左侧不盖住第一列图标，右侧只用槽位外的留白。四角止于第一排按钮上方。
func (a *app) fuseResizeHandles(c *ui.Context, f *fusion) {
	const corner = fusePad + 4
	for _, edge := range []string{"w", "e", "n", "s", "nw", "ne", "sw", "se"} {
		b := ui.Box(c).Absolute().Key("fusion-resize-" + edge).Cursor(handleCursor(shot.Handle(edge)))
		switch edge {
		case "n", "s":
			// 上下边在侧栏处有完整的 7 点，舞台内侧 2 点仍由 fuseAround 穿透给应用。
			b.Left(corner).Right(corner).Height(fusePad)
		case "w":
			b.Top(corner).Bottom(corner).Width(6)
		case "e":
			b.Top(corner).Bottom(corner).Width(fusePad)
		default:
			b.Size(corner, corner)
		}
		if strings.Contains(edge, "w") {
			b.Left(0)
		}
		if strings.Contains(edge, "e") {
			b.Right(0)
		}
		if strings.Contains(edge, "n") {
			b.Top(0)
		}
		if strings.Contains(edge, "s") {
			b.Bottom(0)
		}
		// 沿用原命中区，不扩大到侧脊。拖动越过另一条边时只强调起始边。
		active := f.resize != nil && f.resize.edge == edge
		color := ui.Transparent
		if active || (f.resize == nil && b.Hovered() && !f.moving() && !f.shot) {
			color = stok(c).primary.Alpha(0.42)
			if active {
				color = stok(c).primary.Alpha(.74)
			}
		}
		fadeColor(b.Radius(3), "edge", color, tweenControl)
		a.fuseResizeInput(b, f, edge)
	}
	if f.split != nil && f.overview == nil {
		a.fuseDividerView(c, f)
	}
	if f.resize != nil && f.resize.edge != fuseDivider && f.resize.edge != fusePan {
		w, _ := c.Size()
		// 用应用实际接受的外框尺寸，遇到终端字符对齐或最小宽度时也准确。
		ui.Box(c).Absolute().Bottom(fusePad+14).Left((w-112)/2).Size(112, 26).Radius(13).Background(ui.RGBA(28, 29, 33, 220)).Center().PassThrough().
			Key("fusion-size").Transition(fusePillTr(c)).Children(func() {
			text(c, itoa(f.frame.Width)+" × "+itoa(f.frame.Height), 12, 16, 600, ui.RGB(255, 255, 255)).FontFeatures("tnum")
		})
	}
	if f.resize != nil && !f.resize.up && c.Shortcut(0, ui.KeyEscape) {
		a.fuseResizeTo(fuseCursor(), true, true)
	}
}

func (a *app) fuseResizeInput(b ui.Element, f *fusion, edge string) {
	b.HandleInput(a.fuseResizeHandler(f, edge))
}

// fuseDividerInput：第 div 条分隔线的拖动；双击（第二下按下没挪就松开）各扇等分，第二下按住拖照常调宽度。
func (a *app) fuseDividerInput(b ui.Element, f *fusion, div int) {
	h := a.fuseResizeHandler(f, fuseDivider)
	var even bool
	var at mygo.Point
	b.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputPointerDown {
			f.dividerAt = div
			even, at = ev.Button == 0 && ev.Clicks == 2, fuseCursor()
		}
		handled := h(ev)
		if ev.Kind == ui.InputPointerUp && even {
			even = false
			p := fuseCursor()
			if !ev.Canceled && f.resize == nil && a.fuse == f && max(p.X-at.X, at.X-p.X) <= 3 && max(p.Y-at.Y, at.Y-p.Y) <= 3 {
				a.fuseSplitEqualize(f)
			}
		}
		return handled
	})
}

// 外框四边、四角：拖动调整大小，双击最大化 / 还原（原来四边中间的移动抓手已去掉，用户 2026-12-15；移动靠右栏留白和窗口标题栏）。
// 左栏、侧脊的留白（fusePan）拖动整体移动，双击同样最大化 / 还原，同 macOS 双击标题栏（用户 2026-12-15）。
func (a *app) fuseResizeHandler(f *fusion, edge string) func(ui.InputEvent) bool {
	zoomable := slices.Contains([]string{"w", "e", "n", "s", "nw", "ne", "sw", "se", fusePan}, edge)
	return func(ev ui.InputEvent) bool {
		if a.fuse != f {
			return false
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button != 0 || f.resize != nil || f.cur.away || f.moving() || f.shot {
				return false
			}
			if edge == fusePan && (a.fuseDropBusy() || f.railSort.active != "" || f.overview != nil && f.overview.zoom != nil) {
				return false
			}
			if edge == fuseDivider && (f.split == nil || f.overview != nil || a.fuseDropBusy()) {
				return false
			}
			p := fuseCursor()
			if zoomable && ev.Clicks == 2 && (edge != fusePan || f.overview == nil) { // 总览里的留白双击不缩放
				return a.fuseZoomBy(f, fuseWorkArea(p), map[bool]string{true: "双击留白", false: "双击外框边"}[edge == fusePan])
			}
			f.resize = &fuseResize{edge: edge, from: p, start: f.frame, work: fuseWorkArea(p), want: f.frame}
			if edge == fuseDivider {
				d := min(max(f.dividerAt, 0), len(f.split.slots)-2)
				f.resize.div, f.resize.startLeft = d, f.split.frames[d].W
				f.resize.startRatio, f.resize.wantRatio = f.split.shares[d], f.split.shares[d]
			}
			f.mark.Store(nil)
			f.hoverN, f.awayAt = 0, time.Time{}
			a.fdrag = fuseDrag{}
			return true
		case ui.InputPointerMove, ui.InputPointerUp:
			if rs := f.resize; rs != nil && rs.edge == edge && !rs.up {
				a.fuseResizeTo(fuseCursor(), ev.Kind == ui.InputPointerUp, ev.Canceled)
				return true
			}
		}
		return false
	}
}

// 位移始终相对按下时的屏幕坐标计算。拖到下限或屏幕边缘后，对边仍在原处。
func (r *fuseResize) rect(p mygo.Point) mygo.Rectangle {
	b, w := r.start, r.work
	dx, dy := p.X-r.from.X, p.Y-r.from.Y
	if r.edge == fusePan {
		b.X, b.Y = b.X+dx, b.Y+dy
		// 顶部不越过目标屏的菜单栏，左右可跨屏。
		if dy != 0 {
			b.Y = max(b.Y, fuseWorkArea(p).Y)
		}
		return b
	}
	if strings.Contains(r.edge, "w") {
		dx = min(max(dx, min(0, w.X-b.X)), b.Width-fuseMinFrameW())
		b.X, b.Width = b.X+dx, b.Width-dx
	} else if strings.Contains(r.edge, "e") {
		b.Width = max(fuseMinFrameW(), min(b.Width+dx, max(b.Width, w.X+w.Width-b.X)))
	}
	if strings.Contains(r.edge, "n") {
		dy = min(max(dy, min(0, w.Y-b.Y)), b.Height-fuseFloorH)
		b.Y, b.Height = b.Y+dy, b.Height-dy
	} else if strings.Contains(r.edge, "s") {
		b.Height = max(fuseFloorH, min(b.Height+dy, max(b.Height, w.Y+w.Height-b.Y)))
	}
	return b
}

func (a *app) fuseResizeTo(p mygo.Point, up, cancel bool) {
	f := a.fuse
	r := f.resize
	r.up = up || cancel
	var changed bool
	if r.edge == fuseDivider {
		ratio := r.startRatio
		if sp := f.split; !cancel && p.X != r.from.X {
			n := len(sp.slots)
			usable := f.stage.W - float64(n-1)*fuseSplitGap
			// 只动相邻两扇：两扇合起来的比例不变，各自不窄于布局的下限（fuseSplitWidths）
			pair, least := sp.shares[r.div]+sp.shares[r.div+1], min(120, usable/float64(n))/usable
			ratio = max(least, min(pair-least, (r.startLeft+float64(p.X-r.from.X))/usable))
		}
		changed, r.wantRatio = r.wantRatio != ratio, ratio
	} else {
		want := r.rect(p)
		if !r.moved && max(p.X-r.from.X, r.from.X-p.X) <= fuseSlop && max(p.Y-r.from.Y, r.from.Y-p.Y) <= fuseSlop {
			want = r.start // 还没拖出去：当作没动
		} else {
			r.moved = true
		}
		if cancel {
			want = r.start
		}
		changed, r.want = r.want != want, want
	}
	if r.busy {
		return
	}
	if changed || r.edge == fusePan && r.up && r.want != r.start {
		a.fuseResizeApply(f, r)
	} else if r.up {
		a.fuseResizeEnd(f, r)
	}
}

// 每次只发一次 AX 调整，期间的指针事件合并到最新位置，慢应用也不会积压拖动。
func (a *app) fuseResizeApply(f *fusion, r *fuseResize) {
	r.busy = true
	want, s, ratio := r.want, f.cur, r.wantRatio
	pair, from, final := f.split, f.stage, r.up
	var layout *fuseSplit
	if pair != nil {
		layout = pair.clone()
		if r.edge == fuseDivider {
			sum := pair.shares[r.div] + pair.shares[r.div+1]
			layout.shares[r.div], layout.shares[r.div+1] = ratio, sum-ratio
		}
	}
	stage := fuseRectOf(fuseOnScreen(want, fuseStage(want.Width, want.Height)))
	fuseAsync(func() {
		if f.done.Load() || f.curID.Load() != s.ID {
			return
		}
		got := stage
		var err error
		if r.edge == fusePan {
			err = f.moveStage(s, layout, from, stage, final)
		} else if pair != nil {
			layout.frames, err = layout.layout(f, stage, true)
		} else {
			got, err = f.host.SetFrame(s.ID, stage)
		}
		// 终端按字符对齐，应用也可能限制最小尺寸。按实际尺寸反算左、上坐标，只纠正一次。
		if r.edge != fusePan && pair == nil && err == nil && !f.done.Load() && f.curID.Load() == s.ID {
			x, y := stage.X, stage.Y
			if strings.Contains(r.edge, "w") || r.pinRight {
				x += stage.W - got.W
			}
			if strings.Contains(r.edge, "n") {
				y += stage.H - got.H
			}
			if math.Abs(x-got.X) > 1 || math.Abs(y-got.Y) > 1 {
				got.X, got.Y = x, y
				got, err = f.host.SetFrame(s.ID, got)
			}
		}
		a.onMain(func() {
			if a.fuse != f || f.resize != r || f.cur != s {
				return
			}
			r.busy = false
			if f.split != pair {
				a.fuseResizeEnd(f, r)
				return
			}
			if err == nil {
				if pair != nil {
					pair.frames = layout.frames
					if r.edge == fuseDivider {
						// 按应用实际接受的宽度记比例（终端按字符对齐、应用有最小宽度）
						d, sum := r.div, pair.shares[r.div]+pair.shares[r.div+1]
						pair.shares[d], pair.shares[d+1] = ratio, sum-ratio
						if ratio != r.startRatio {
							got := pair.frames[d].W / (stage.W - float64(len(pair.slots)-1)*fuseSplitGap)
							pair.shares[d], pair.shares[d+1] = got, sum-got
						}
						f.previewRegion()
						a.shadeFollow()
					}
				}
				fr := fuseHug(int(math.Round(got.X)), int(math.Round(got.Y)), int(math.Round(got.W)), int(math.Round(got.H)))
				if fr != f.frame {
					a.fuseMoveTo(fr)
				}
			} else {
				diag.Push("融合: 窗口 %d 调整失败 %s: %v", s.ID, r.edge, err)
				if r.edge == fusePan && final {
					r.want = r.start
				}
				if r.edge == fuseZoom && f.frame != r.start { // 外框先长过去了（fuseFrameLead）：应用不肯改，退回原样
					a.fuseMoveTo(r.start)
				}
			}
			// 在上一次移动等待应用答复时松手，也要核对最后一次落点。
			if r.want != want || r.wantRatio != ratio || r.edge == fusePan && r.up && !final {
				a.fuseResizeApply(f, r)
			} else if r.up {
				a.fuseResizeEnd(f, r)
			}
		})
	})
}

func (a *app) fuseResizeEnd(f *fusion, r *fuseResize) {
	f.resize = nil
	a.fuseVeilDrop(f) // 外框先动时盖上的（fuseFrameLead）
	// 窗口可能按字符取整或拒绝调整，只在实际变更后更新还原位置。
	if f.frame != r.start {
		if r.edge != fusePan {
			f.dropRooms()
		}
		if r.edge == fuseZoom && r.want == r.work {
			f.zoomed, f.unzoom = f.frame, r.start
		} else {
			f.zoomed, f.unzoom = mygo.Rectangle{}, mygo.Rectangle{}
		}
	}
	a.fuseRepaint()
	if f.split == nil {
		f.see(f.stage)
	}
	f.askedAt, f.still, f.loose = fuseNow(), 0, true
	f.waitLeave = !f.open && fuseOverSpine(fuseCursor(), a.fusePanelHit())
	if f.strays {
		a.fuseAlign()
	}
	if r.edge == fuseDivider || r.edge == fusePan || r.edge == fuseZoom {
		a.fuseSnapshot()
		switch {
		case f.overview != nil: // 在总览空白处拖动：外框留着键盘给方向键和 Esc
		case r.edge == fuseDivider || f.open:
			f.yieldFrameKey()
		default:
			a.fuseYieldMoveKey(f)
		}
	}
	if r.edge == fusePan {
		if f.frame != r.start {
			diag.Push("融合: 整体移动到 %d,%d", f.frame.X, f.frame.Y)
		}
	} else if f.frame != r.start {
		diag.Push("融合: 外框缩放 %s %d×%d → %d×%d@%d,%d", r.edge, r.start.Width, r.start.Height, f.frame.Width, f.frame.Height, f.frame.X, f.frame.Y)
	}
}
