package main

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 发送成功后，物件行的物件飞向目标栏里的目标应用图标（用户 2026-11-30 指定）：
// 回执落定为「已发送」时，从这一行的物件原位起飞（节奏同样张 object-rows.html 的 flyTo，用户 2026-11-30：
// 第一版 520ms 匀速缩小「过快、缺少从大变小」）：前 38% 从口袋里抽出来、抬高、放大到 1.25 倍并摆正，
// 后 62% 飞向目标图标，一路缩到 0.26 倍、略微倒向飞行方向，最后一段淡出；到达时目标图标弹一下。
// 只在剪贴页的物件行（舒适密度）下有；发送失败不飞；一次最多飞 4 个（多选发送依次错开 70ms）；系统开了「减少动态效果」不飞。

const (
	objFlyDur  = 760 * time.Millisecond
	objFlyPeak = 0.38 // 抽出放大这一段占全程的比例
	objFlyBig  = 1.25 // 抽出后放到多大
	objFlyEnd  = 0.26 // 到达时缩到多小
	objFlyLift = 34   // 抽出时抬高多少
	objFlyMax  = 4
	objFlyWait = 400 * time.Millisecond // 起点量不到（这一行不在屏上）多久后放弃
)

type objFlight struct {
	id      string
	order   int
	from    ui.Rect // 物件在面板里的位置（W = 0：还没量到）
	born    time.Time
	started bool
	back    bool // 发送失败：沿原路折返回口袋
}

// flyObjects 在发送回执落定为成功时调用。
func (a *app) flyObjects(ids []string) {
	if a.page != pageClip || a.clipLayout() != clipObject || a.clipView == "image" {
		return
	}
	a.flights = a.flights[:0]
	for i, id := range ids {
		if i == objFlyMax {
			break
		}
		a.flights = append(a.flights, &objFlight{id: id, order: i, born: time.Now()})
	}
	if a.panel != nil {
		a.panel.Invalidate()
	}
}

// flyBack：发送失败时把还在路上的物件折返（已经落地的不追回，失败由状态带提示）。
func (a *app) flyBack() {
	for _, f := range a.flights {
		f.back = true
	}
	if a.panel != nil {
		a.panel.Invalidate()
	}
}

func (a *app) flightFor(id string) *objFlight {
	for _, f := range a.flights {
		if f.id == id {
			return f
		}
	}
	return nil
}

// objFlyOverlay 画正在飞的物件（压在面板内容之上，不接输入）。剪贴页每帧调用。
func (a *app) objFlyOverlay(c *ui.Context, k tokens) {
	if len(a.flights) == 0 {
		return
	}
	to := a.targetIconAt
	ui.Overlay(c, func() {
		keep := a.flights[:0]
		for _, f := range a.flights {
			n, ok := a.store.Note(f.id)
			if !ok || to.W == 0 || reduceMotion(c) {
				continue
			}
			if f.from.W == 0 {
				if time.Since(f.born) < objFlyWait {
					keep = append(keep, f)
				}
				continue
			}
			g := ui.Box(c).Absolute().Size(f.from.W, f.from.H).Center().IgnoreInput(true).Key("fly-" + f.id)
			if !f.started {
				g.Jump("t", 0)
				f.started = true
			}
			anim := tw(int(objFlyDur/time.Millisecond), objFlyEase)
			anim.Delay = time.Duration(f.order) * 70 * time.Millisecond
			if f.back {
				anim = tw(320, easeStandard)
			}
			t := g.AnimateTo("t", map[bool]float32{false: 1}[f.back], anim)
			if f.back && t <= 0.001 {
				continue // 回到口袋：原位物件跟着恢复（objectBody 的 fly-dim）
			}
			if !f.back && t >= 0.999 {
				a.flyLanded(c)
				continue
			}
			keep = append(keep, f)
			dx := to.X + to.W/2 - (f.from.X + f.from.W/2)
			dy := to.Y + to.H/2 - (f.from.Y + f.from.H/2)
			x, y, sc, rot := objFlyPose(t, dx, dy)
			g.Left(f.from.X+x).Top(f.from.Y+y).Scale(sc, sc).Rotate(rot).Opacity(min(1, 0.25+(1-t)/0.2))
			g.Children(func() {
				if hasObject(n) {
					a.objectFace(c, k, n, true)
				} else {
					a.flySlip(c, k, n)
				}
			})
		}
		a.flights = keep
	})
}

// objFlyEase：整段慢起慢停（同样张 cubic-bezier(.5,0,.35,1)）。
var objFlyEase = ui.CubicBezier(0.5, 0, 0.35, 1)

// objFlyPose：飞行进度 t（已过缓动）处的位移、缩放与角度。dx / dy = 起点到终点。
// 前 objFlyPeak：走 35% 的路、抬高 objFlyLift、从 objScale 放大到 objFlyBig、摆正；之后飞到终点、缩到 objFlyEnd、倒向飞行方向 12°。
func objFlyPose(t, dx, dy float32) (x, y, sc, rot float32) {
	px, py := dx*0.35, dy*0.35-objFlyLift
	if t < objFlyPeak {
		u := t / objFlyPeak
		return px * u, py * u, objScale + (objFlyBig-objScale)*u, objTiltDeg * (1 - u)
	}
	u := (t - objFlyPeak) / (1 - objFlyPeak)
	lean := float32(-12)
	if dx > 0 {
		lean = 12
	}
	return px + (dx-px)*u, py + (dy-py)*u, objFlyBig + (objFlyEnd-objFlyBig)*u, lean * u
}

// flyLanded：物件到达，目标图标弹一下（160ms 后再出一帧让它落回）。
func (a *app) flyLanded(c *ui.Context) {
	a.flyHit = c.Now()
	if a.panel != nil {
		time.AfterFunc(180*time.Millisecond, func() { a.panel.Update(a.panel.Invalidate) })
	}
}

// flyTargetIcon 在目标栏画完目标图标后调用：记下它的位置（飞行终点），刚有物件到达时放大一下。
func (a *app) flyTargetIcon(c *ui.Context, icon ui.Element) {
	if b := icon.Bounds(); b.W > 0 {
		a.targetIconAt = b
	}
	hit := !a.flyHit.IsZero() && c.Now().Sub(a.flyHit) < 160*time.Millisecond
	icon.AnimatePose(ui.Pose{Scale: map[bool]float32{true: 1.3}[hit]}, springObject)
}

// objectFace：按内容类型画物件本体（物件槽与飞行共用）。up = 抽出 / 飞行中，影子加深。
func (a *app) objectFace(c *ui.Context, k tokens, n store.Note, up bool) {
	files := n.MediaFiles()
	switch {
	case n.Blur: // 模糊的只画一块空方块 + 眼睛（不露缩略图）
		a.objTile(c, k, n, up, objPaperColor(k), 2.5, func() {
			ui.Box(c).Fill().Center().Children(func() { licon(c, "eye-off", 13, objBarDeep(k)) })
		})
	case len(a.secretFinds(n)) > 0: // 含凭据：空方块 + 盾牌（D1）
		a.objTile(c, k, n, up, objPaperColor(k), 2.5, func() {
			ui.Box(c).Fill().Center().Children(func() { licon(c, "shield", 13, objBarDeep(k)) })
		})
	case n.MergedFrom > 0:
		a.objMerged(c, k, n, up)
	case n.Kind == "image":
		a.objPhoto(c, k, n, up)
	case n.Kind == "link":
		a.objWeb(c, k, n, up)
	case isCode(n):
		a.objCode(c, k, n, up)
	case len(files) > 0:
		a.objNote(c, k, n, up, files[0])
	case a.objSmart(c, k, n, up):
	case isSlip(n):
		a.objSlip(c, k, n, up)
	default:
		a.objText(c, k, n, up)
	}
}

// objSmart：按内容画的物件（A3）——色值是一块色卡（上半色块），路径是一块文件方块（左下角扩展名小签）。画了返回 true。
func (a *app) objSmart(c *ui.Context, k tokens, n store.Note, up bool) bool {
	if col, ok := noteColor(n); ok {
		a.objTile(c, k, n, up, objPaperColor(k), 3, func() {
			ui.Box(c).Height(18).FillWidth().Radius(2).Shrink(0).Background(ui.RGBA(col.r, col.g, col.b, float32(col.a))).Shadow(0, 0, 0, 0.5, gray(0, 0.12))
			objBarsDraw(c, k, []float32{0.7, 0.45}, 1)
		})
		return true
	}
	if _, base, ok := notePath(n); ok {
		ext := pathExt(base)
		a.objTile(c, k, n, up, objPaperColor(k), 3, func() {
			objBarsDraw(c, k, []float32{0.55, 0.85, 0.7}, 1)
		}, func() {
			if ext == "" {
				return
			}
			tag := ui.RGB(47, 125, 134) // token-exception: 文件扩展名签
			ui.Box(c).Absolute().Left(4).Bottom(5).Height(10).Padding(0, 3).Radius(2).Background(tag).Center().PassThrough().
				Children(func() { text(c, ext, 7, 10, 700, colWhite).Font(fontMono) })
		})
		return true
	}
	return false
}

// flySlip：没有物件的行（文字、代码、网页等）发送成功时飞出的小纸条——写着这一条开头的十来个字，读起来是「这段内容发出去了」，
// 不是「一个附件」（用户 2026-11-30）。凭据照样打码；代码用等宽字。
func (a *app) flySlip(c *ui.Context, k tokens, n store.Note) {
	shown, _ := a.shownNote(n, false)
	s := strings.TrimSpace(n.Title)
	if n.Kind == "link" {
		s = cmpOr(s, cmpOr(n.LinkTitle, linkHost(cmpOr(n.URL, n.Text))))
	}
	s = strings.Join(strings.Fields(cmpOr(s, firstLine(shown.Text))), " ")
	if short := runesPrefix(s, 12); short != s {
		s = short + "…"
	}
	if n.Blur || s == "" {
		s = cardTitle(n)
	}
	ink := ui.RGB(44, 44, 50) // token-exception: 纸条是画在面板上的实物，纸色不跟随深色，字也用深墨
	p := ui.Row(c).Height(24).Padding(0, 9).Gap(5).Radius(6).AlignItems(ui.Center).Background(objPaperColor(k))
	objShadow(p, k, true)
	p.Children(func() {
		if n.Kind == "link" {
			if img := a.favicon(n.LinkIcon); img != nil {
				ui.Image(c, img).Size(12, 12).Radius(2).Shrink(0)
			}
		}
		t := text(c, s, 11, 14, 500, ink).SingleLine()
		if isCode(n) && n.Kind != "link" {
			t.Font(fontMono)
		}
	})
}
