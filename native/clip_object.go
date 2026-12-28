package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"hash/fnv"
	"image/png"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/codehl"
	"github.com/toskr/native/internal/store"
)

// 物件行（舒适密度下剪贴页唯一的样式，用户 2026-12-01 去掉标准 / 浓缩模板；样张 tasks/clip-mockups/object-rows.html；用户 2026-11-30 两次改定）：
//   - 行不画卡片：左边是复制的原文（两行）+ 元数据行，右边一个按内容类型画的「物件」插在这一行的右缘里（像插在口袋里）：
//     只露出左边一大半（约七成），其余被行框的右边切掉——口袋是行自己，不是面板边（用户 2026-11-30：物件落在行框外「割裂」）；缩到 objScale，不抢正文（用户 2026-11-30：原尺寸「喧宾夺主」）；
//     物件统一斜放同一个角度（objTiltDeg，不按条目随机：随机角度被否决为「乱」），各行中线对齐；
//   - 悬停 / 键盘焦点：整行变白纸、上浮 1pt，物件稍微抽出一点（左 8、上 3）、摆正、放大一点、影子加深，仍有一截留在口袋里（用户 2026-11-30 由 F5 改回 F1）；
//     元数据行换成操作行；
//   - 功能分工：行上的操作行只放不用看内容就能做的——发送 · 置顶 · 复制 · 收下 · 提醒 … 删除；
//     要看着内容做的（展开编辑、模糊、恢复化名、打开页面、多图换张）在侧边速览里（clip_peek.go）；
//   - 物件不接点击（点它等于点这一行）；没有翻白面按钮、飞进速览的过渡（用户 2026-11-30 否决）；
//   - 发送成功后物件飞向目标栏的目标应用图标（clip_fly.go）。
// 物件样式按选择页 tasks/clip-mockups/object-styles.html 定（用户 2026-11-30 选 A1 B5 C1 D9 E2 F5 G1 N1 H2 J1 T1b T2b T3c T4a T5a T6b T7b）：
// 默认画成 40×40 的圆角方块（文字、代码、图片、色值、文件、凭据、模糊）；网页是浏览器窗、长文是带底边厚度的信纸、
// 多图是扇形一叠相片、图文是上图下文的纸（短句 2026-11-30 改 T3a：跟随方块）。口袋里有一格凹槽，深色下纸压暗。

const (
	objRowH  = 76 // 行高：内容 58 + 上下各 9 留白（同样张；64 时操作行贴着行底、行与行挤在一起，用户 2026-11-30 指出）
	objW     = 40 // 纸的宽高
	objH     = 50
	objTileW = 40 // 方块的边长
	objSlotW = 56 // 物件槽宽：物件在槽里居中（扇形相片最宽约 52）

	objTiltDeg = 12   // 所有物件静止时统一斜放的角度（顺时针）
	objScale   = 0.62 // 物件整体缩放：方块约 25×25
	objTuck    = 7    // 物件中线在行右缘内侧多少：其余部分插在口袋里（被行框右边切掉）
)

// springObject：物件抽出 / 摆正（阻尼比 0.75，约 3% 以内的过冲，同动效规范）。
var springObject = ui.Animation{Spring: ui.SpringOptions{Stiffness: 400, Damping: 30}}

// objRowHeight：物件行高。列表字号放大时，按原文区（标题 + 次行，或正文两行）多出的高度加高；12 号及以下恒为 objRowH。
func (a *app) objRowHeight() float32 {
	r := a.listScale()
	need := max(lsz(r, 18)+3+lsz(r, 16), 2*lsz(r, 18)) // 原文区在 12 号时是 37（18 + 3 + 16）
	return objRowH + max(0, float32(math.Ceil(float64(need-37))))
}

func (a *app) objectRow(c *ui.Context, k tokens, n store.Note) {
	idx, ok := a.noteIdx[n.ID]
	if !ok || a.page != pageClip {
		idx = -1
	}
	focused := idx >= 0 && idx == a.selected && a.focusList && a.kbFocus // 键盘移来的焦点同悬停（操作行常显）
	checked := a.chosen.Has(n.ID)
	// 右侧留白按物件抽出后露在行里的宽度算（41 = 半宽约 16 + 行缘内 7 + 18 间距，同样张 A1 C1 F1）：文字和删除钮不被物件压住；
	// 没有物件的行（纯文字类）右边只留常规边距
	obj := hasObject(n)
	padR := float32(14)
	if obj {
		padR = 41
	}
	rowH := a.objRowHeight()
	box := ui.Row(c).Height(rowH).Padding(0, padR, 0, 12).Radius(k.th.CardRadius(10)).AlignItems(ui.Center).Key(n.ID)
	hovered := box.Hovered()
	a.bandHover(n.ID, hovered)
	a.clipPeekHover(c, box, n, hovered, false)
	a.clipPeekFocus(c, box, n, focused)
	peeking := a.cp.id == n.ID && !a.cp.leaving
	out := hovered || focused || peeking
	// 选中样式同笔记页文件夹（用户 2026-12-01）：悬停 / 键盘焦点不在行上铺底，由这一段唯一的滑动浅底标出（clipGlide）；
	// 勾选是主色浅底（颜色过渡）；不浮起、不画投影与选中柔光。按下时轻压一下
	if out && idx >= 0 {
		a.clipGlideNext = rowGlideAt{sec: a.clipRowKey, y: a.clipRowY, h: rowH}
	}
	sheet := k.card.Alpha(0)
	if checked {
		sheet = stok(c).primary.Mix(k.card, 0.88)
	}
	box.Background(box.AnimateColor("obj-sheet", sheet, tweenTw))
	sepOn := !a.clipPrevLit && !out && !checked && a.clipRowY > 0
	a.clipPrevLit = out || checked
	move := a.rowTransition("clip", n.ID)      // 增删 / 过滤时行平移让位（模式 h）
	if a.justCaptured(n) && !reduceMotion(c) { // 刚复制进来的这一行从 0 高展开（物件同时落进口袋，见 objectIn）
		move.Animation, move.Duration, move.Ease, move.Enter = nil, 260*time.Millisecond, easeStandard, &ui.Motion{Collapse: true}
	}
	box.Transition(move)
	a.noteRowRect(c, n.ID, box)
	shown, secret := a.shownNote(n, box.Pressed()) // 含凭据：正文打码，按住这一行显示原文（D1）
	box.AnimatePose(ui.Pose{Scale: pressScale(box.Pressed(), 0.985)}, tweenControl)
	box.ContextMenu(func(m *ui.Menu) {
		if idx >= 0 {
			a.selected = idx
		}
		a.cardMenu(c, m, idx, n)
	})
	box.Children(func() {
		// 行间细分隔线：从正文起点画到右边距（同笔记页文件夹里的行），上下有底色的行不画
		sep := ui.Box(c).Absolute().Top(-1).Left(12).Right(14).Height(1).Background(k.fg.Alpha(0.06)).PassThrough().Key("row-sep")
		sep.Opacity(sep.AnimateTo("op", map[bool]float32{true: 1}[sepOn], tweenTw))
		// 定高：元数据 / 操作行恒在行底，原文在它上方的空间里垂直居中——一行和两行的条目操作行位置一致（用户 2026-11-30 指出不统一）
		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Height(rowH - 18).Gap(3).Children(func() { // MinWidth(0)：长串的最小宽不把这一列撑出行框
			// 裁切：没有断点的长串（如一整行 ====）排不进行宽时不越出行框（用户 2026-12-01 截图）
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(3).Justify(ui.Center).Clip().Children(func() { a.objectLines(c, k, shown) })
			ui.Row(c).Height(18).FillWidth().Gap(5).Shrink(0).AlignItems(ui.Center).Children(func() {
				// 最左边：复制来源应用的图标（14pt，用户 2026-12-01 嫌 18 大）；悬停 / 焦点时放大 1.1，同笔记页行首图标
				lead := ui.Box(c).Shrink(0)
				lead.AnimatePose(ui.Pose{Scale: map[bool]float32{true: 1.1, false: 1}[hovered || focused]}, springControl)
				lead.Children(func() { a.listLeadAt(c, k, n, listIcon) })
				ui.Box(c).Height(18).Grow(1).Basis(0).Children(func() { a.objectMeta(c, k, n, true, secret) })
			})
		})
		if obj {
			a.objectSlot(c, k, n, out)
		} else {
			a.plainRowMarks(c, k, n, box)
		}
		// 操作条同笔记页：浮起的胶囊（图标钮 22），悬停 / 焦点时从右侧滑入淡显，挂在行底元数据行的右端。
		// 只给显示中的行和最近一次显示过的行构建（每行七八颗钮，全构建占剪贴页一帧约两成）：后者不显示时不接输入，
		// 留着是因为收下钮挂着右键菜单，菜单选择下一帧才送达。发送状态带在这里是无文字细带，不让位：
		// 悬停会给带续停留，让位等于指针不离开就永远看不到操作条
		if show := hovered || focused; show || a.actsHold == n.ID {
			if show {
				a.actsHold = n.ID
			}
			a.objectActs(c, k, n, show, padR-4)
		}
		a.cardOverlays(c, k, n, false, true) // 勾选不画选中柔光：主色浅底已经标出（同笔记页）
		a.quickBadge(c, k, idx, 6)
		a.rowShield(c, box, n.ID)
	})
	clk, dbl, mods := cardPressed(box, n.ID) // 正文是拖出源，点在正文上也算点这一行
	if clk && !(mods&ui.Shift != 0 && a.rangeSelect(n.ID)) {
		a.cardClick(n.ID, idx, mods)
	}
	if dbl && idx >= 0 {
		a.cardDoubleClick(n, idx, true)
	}
}

// objectLines：行的原文——链接：标题 + 域名路径；图片：标题或文字备注 + 尺寸；有标题：标题 + 首行；
// 代码：两行着色；其余：正文两行。右键「重命名… / 新标签…」时就地输入占第一行。
func (a *app) objectLines(c *ui.Context, k tokens, n store.Note) {
	if a.titleEditID == n.ID || a.tagEditID == n.ID {
		ui.Row(c).Height(19).AlignItems(ui.Center).Children(func() { a.cardInlineInputOn(c, k, n, k.fg) })
		return
	}
	q := a.marksFor(n)
	r := a.store.Settings().ListScale() // 列表字号：原文两行按它放大，元数据行不变
	f12, h18, f11, h16 := lsz(r, 12), lsz(r, 18), lsz(r, 11), lsz(r, 16)
	title := func(s string) {
		doneText(highlightText(c, k, s, q, f12, h18, k.fg).FontWeight(600).SingleLine(), k, n)
	}
	sub := func(s string) {
		if s != "" {
			highlightText(c, k, s, q, f11, h16, k.muted).SingleLine()
		}
	}
	head := strings.TrimSpace(n.Title)
	if col, ok := noteColor(n); ok { // 色值：色块 + 原文，第二行是另一种写法（A3）
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(12, 12).Radius(3).Background(ui.RGBA(col.r, col.g, col.b, float32(col.a))).Shadow(0, 0, 0, 0.5, k.fg.Alpha(0.25)).Shrink(0)
			doneText(highlightText(c, k, strings.TrimSpace(n.Text), q, f12, h18, k.fg).Font(fontMono).FontWeight(500).SingleLine(), k, n)
		})
		other := col.rgbString()
		if !col.hex {
			other = col.hexString()
		}
		text(c, other, f11, h16, 400, k.muted).Font(fontMono).SingleLine()
		return
	}
	if dir, base, ok := notePath(n); ok { // 路径：文件名一行、所在目录一行（A3）
		title(base)
		highlightText(c, k, dir, q, f11, h16, k.muted).Font(fontMono).SingleLine()
		return
	}
	switch {
	case n.Blur: // 模糊的不显示内容
		ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
			licon(c, "eye-off", 12, k.muted)
			text(c, tr("已模糊的内容"), f12, h18, 500, k.muted).SingleLine()
		})
	case n.Kind == "link":
		t, s := n.LinkTitle, linkHost(cmpOr(n.URL, n.Text))
		if t == "" {
			t, s = s, ""
		}
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() { // 站点图标放在标题前（没有图标时画链接图标）
			ui.Box(c).Size(14, 14).Center().Shrink(0).Children(func() {
				if img := a.favicon(n.LinkIcon); img != nil {
					ui.Image(c, img).Size(14, 14).Radius(3)
				} else {
					licon(c, "link-2", 12, k.muted)
				}
			})
			doneText(highlightText(c, k, t, q, f12, h18, k.fg).FontWeight(600).SingleLine().Shrink(1), k, n)
		})
		if qs := linkQuery(n); qs != "" && q == "" { // 带跟踪参数：参数淡色接在地址后面（一键去掉见操作行，D2）
			ui.RichText(c, ui.Span{Text: s, Color: k.muted}, ui.Span{Text: "?" + qs, Color: k.muted.Alpha(0.45)}).FontSize(f11).FixedLineHeight(h16).SingleLine()
			break
		}
		sub(s)
	case n.Kind == "image":
		if s := strings.TrimSpace(imageNoteText(n)); head == "" && s != "" && !store.IsImagePlaceholder(s) {
			head = s
		}
		title(cmpOr(head, cmpOr(ocrTitle(n), cardTitle(n)))) // 没标题 / 备注：用图里识别出的第一行字（A2）
		if hit := ocrHitLine(n, q); hit != "" {              // 搜索命中图里的字：第二行换成命中的那一行
			sub(hit)
		} else if n.SourceURL != "" { // 截图：写是哪个网页，点它打开原网页；尺寸挪到元数据行
			a.imagePageLine(c, k, n, q, f11, h16)
		} else {
			sub(cardImageMeta(n))
		}
	case head != "":
		title(head)
		line := firstLine(n.Text)
		if q != "" && !hasHit(head, q) && !hasHit(line, q) { // 命中在正文深处：第二行换成命中处前后的文字（C5）
			line = cmpOr(searchSnippet(n.Text, q, 10, 60), line)
		}
		if isCode(n) {
			highlightText(c, k, line, q, f11, h16, k.muted).Font(fontMono).SingleLine()
		} else {
			sub(line)
		}
	case isCode(n): // 前两行代码各占一行（不折行，超出省略），保留缩进
		lines := codeHeadLines(n.Text, 2)
		if q != "" && len(lines) > 0 && !hasHit(strings.Join(lines, "\n"), q) { // 命中在后面：第二行换成命中那一段（C5）
			if sn := searchSnippet(n.Text, q, 10, 60); sn != "" {
				lines = []string{lines[0], sn}
			}
		}
		for _, l := range lines {
			if q != "" {
				doneText(highlightText(c, k, l, q, f11, h18, k.fg).Font(fontMono).SingleLine(), k, n)
				continue
			}
			doneText(ui.RichText(c, codeSpans(k, l, n.CodeLang, 0)...).Font(fontMono).FontSize(f11).FixedLineHeight(h18).SingleLine(), k, n)
		}
	default:
		if q != "" && !hasHit(runesPrefix(n.Text, 44), q) { // 两行放不下命中处：首行 + 命中处前后的文字（C5）
			if sn := searchSnippet(n.Text, q, 10, 60); sn != "" {
				doneText(highlightText(c, k, firstLine(n.Text), q, f12, h18, k.fg).SingleLine(), k, n)
				highlightText(c, k, sn, q, f11, h16, k.muted).SingleLine()
				break
			}
		}
		body := n.Text
		if n.MergedFrom > 0 { // 合并卡：各段之间是空行，两行只看得到第一段——各段压成一行、用「·」接起来
			body = mergedPreview(body)
		}
		doneText(highlightText(c, k, body, q, f12, h18, k.fg).Wrap().MaxLines(2), k, n)
	}
}

// objectMeta：元数据行——时间 · 来源应用 · 按类型最有用的一项（同 clipFootMeta；链接、图片已写在第二行）
// + 已收下 / 回复来源 / 化名 / 标签。悬停时让位给操作行。
func (a *app) objectMeta(c *ui.Context, k tokens, n store.Note, show, secret bool) {
	row := ui.Row(c).Absolute().Left(0).Right(0).Top(0).Bottom(0).Gap(4).AlignItems(ui.Center).Clip().IgnoreInput(true).Key("obj-meta")
	row.AnimatePose(ui.Pose{Y: map[bool]float32{false: -5}[show], Fade: map[bool]float32{false: 1}[show]}, tw(150, easeStandard))
	row.Children(func() {
		sep := func() { text(c, "·", 11, 16, 400, k.muted.Alpha(0.6)).Shrink(0) }
		if n.Kept {
			liconFilled(c, "pin", 10, amber400).Shrink(0)
		}
		if ic := objTypeIcon(n); ic != "" { // 没有物件后，代码 / 路径靠这枚小图标认类型（色值第一行已有色块、网页标题前有站点图标）
			licon(c, ic, 11, k.muted).Shrink(0)
		}
		lead := false
		part := func() {
			if lead {
				sep()
			}
			lead = true
		}
		if t := a.objTime(n); t != "" { // 「刚刚」段不写时间：分段头已经写了（F2）
			part()
			text(c, t, 11, 16, 400, k.muted).FontFeatures("tnum").Shrink(0)
		}
		if n.SourceApp != "" && (a.clipView != "source" || n.Kept) { // 按来源看时段头已经写了；置顶段里来源各不相同，照写
			part()
			text(c, n.SourceApp, 11, 16, 400, k.muted).SingleLine().Shrink(1)
		}
		if src := clipSourceLabel(n); src != "" { // 出处（A1）：网页站点 / 窗口标题；点开原页在侧边速览里
			part()
			text(c, src, 11, 16, 400, k.muted).SingleLine().Shrink(2)
		}
		if m := objMetaExtra(n); m != "" {
			part()
			text(c, m, 11, 16, 400, k.muted).SingleLine().Shrink(1)
		}
		if n.MergedFrom > 0 {
			part()
			text(c, fmt.Sprintf(tr("合并 %d 条"), n.MergedFrom), 11, 16, 400, k.muted).SingleLine().Shrink(0)
		}
		if msg, left, timed := a.secretMeta(n); secret || timed { // 到点会删的都写：链接、长文、模糊的正文不打码，也一样会删
			part()
			if timed { // 短保留倒计时（A4）：圆环代替盾牌
				secretRing(c, k, left)
			} else {
				licon(c, "shield", 10, k.muted).Shrink(0)
			}
			text(c, msg, 11, 16, 400, k.muted).SingleLine().Shrink(0)
		}
		if sec := a.store.SavedSection(n); sec != "" {
			ui.Row(c).Height(15).Padding(0, 6, 0, 4).Gap(2).Radius(999).AlignItems(ui.Center).Background(k.ok.Alpha(0.14)).Shrink(0).Children(func() {
				licon(c, "check", 9, k.ok)
				text(c, a.sectionLabel(sec), 10, 14, 500, k.ok).SingleLine()
			})
		}
		if n.Provenance != nil {
			licon(c, "link-2", 11, k.muted).Shrink(0)
		}
		if a.aliasCount(n) > 0 {
			licon(c, "venetian-mask", 11, k.muted).Shrink(0)
		}
		for i, t := range n.Tags {
			if i == 2 {
				break
			}
			highlightText(c, k, "#"+t, a.marksFor(n), 11, 16, stok(c).primary).FontWeight(500).SingleLine().Shrink(0)
		}
	})
}

func objMetaExtra(n store.Note) string {
	if n.Kind == "link" || n.Kind == "image" && n.SourceURL == "" {
		return ""
	}
	return clipFootMeta(n)
}

// imagePageLine：图片行的第二行「↗ 网页标题 · 站点」。标题长了省略标题，站点一直看得到。
func (a *app) imagePageLine(c *ui.Context, k tokens, n store.Note, q string, size, lh float32) {
	host := sourceHost(n.SourceURL)
	row := tipOf(c, ui.Row(c).Gap(4).AlignItems(ui.Center).Key("img-page").Role(ui.RoleButton), n.SourceURL)
	col := k.muted
	if row.Hovered() {
		col = k.fg
	}
	row.Children(func() {
		licon(c, "external-link", 11, col).Shrink(0)
		if t := strings.TrimSpace(n.SourceTitle); t != "" {
			highlightText(c, k, t, q, size, lh, col).SingleLine().Shrink(1).MinWidth(0)
			host = "· " + host
		}
		text(c, host, size, lh, 400, col).SingleLine().Shrink(0)
	})
	if row.Clicked() && isWebURL(n.SourceURL) {
		c.OpenURL(n.SourceURL)
	}
}

// objectActs：悬停 / 键盘焦点时浮出的操作条（同笔记页 rowToolbar 的胶囊），只放不用看内容就能做的：
// 发送 · 置顶 · 复制 · 收下（长按选分组）· 提醒 ·［一键处理］· 删除；编辑、模糊、恢复化名在侧边速览与右键菜单里。
func (a *app) objectActs(c *ui.Context, k tokens, n store.Note, show bool, right float32) {
	bar := ui.Row(c).Absolute().Right(right).Bottom(6).Height(24).Padding(0, 2).Radius(rr(8)).AlignItems(ui.Center).Key("obj-acts").IgnoreInput(!show)
	if !floatEdge(bar, k) {
		bar.Background(k.card).Border(1, k.inputBorder).Shadow(0, 1, 2, 0, k.floatShadowA).Shadow(0, 6, 14, -6, k.floatShadowB)
	}
	bar.AnimatePose(ui.Pose{X: map[bool]float32{false: 6}[show], Fade: map[bool]float32{false: 1}[show]}, springControl)
	// 不是每行都构建：首次出现（AnimatePose 头一帧直接到位）与不再构建时由进出场补上同一段滑入淡显
	away := &ui.Motion{X: 6}
	bar.Transition(ui.ElementTransition{Animation: &springControl, Enter: away, Exit: away})
	bar.Children(func() { a.clipActButtons(c, k, n) })
}

// clipActButtons：物件行和紧凑行共用的一组操作钮。
func (a *app) clipActButtons(c *ui.Context, k tokens, n store.Note) {
	icon := func(name, tip string, danger bool) ui.Element {
		return ghostIconButton(c, k, "oa-"+name, name, tip, 22, 12, danger, true)
	}
	send, sendTip := "send", tr("发送 / 添加（双击卡片同效）") // 目的地如实：详情窗开着时进那张卡（「添加」），否则外发
	if a.insertsIntoOpenCard(a.clipMoveTargets(n)) {
		send, sendTip = "text-cursor-input", tr("添加到打开的卡片光标处（双击卡片同效）")
	}
	if icon(send, sendTip, false).Clicked() {
		a.clipDo(n, "send")
	}
	pinTip := tr("置顶（不被清理）")
	if n.Kept {
		pinTip = tr("取消置顶")
	}
	b := icon("pin", pinTip, false)
	if n.Kept && !b.Hovered() { // 已置顶：钮常亮一层底
		b.Background(k.pressed)
	}
	if b.Clicked() {
		a.clipDo(n, "pin")
	}
	key := copyKey(n.ID)
	if ghostIconButton(c, k, "oa-copy", copyIcon(c, key, "copy"), copyLabel(c, key, tr("复制原文（不脱敏）")), 22, 12, false, true).Clicked() {
		copyBy(c, key, func() { a.clipDo(n, "copy") })
	}
	if a.fuse != nil && icon("blend", tr("在融合里打开"), false).Transition(fusePopTr(c)).Clicked() { // 融合开着才有（同笔记页预览那一格）
		a.clipDo(n, "blend")
	}
	ui.Box(c).Shrink(0).Key("oa-inbox-wrap").Children(func() { // 包一层：长按提示（小三角、按住填满）画在钮的位置上
		a.clipInboxButtonOn(icon("inbox", tr("收下（长按选择分类）"), false), n, c)
	})
	r := icon("alarm-clock", tr("提醒（同时收进收件箱）"), false)
	if a.remindPick == n.ID {
		r.Background(k.pressed)
	}
	if r.Clicked() { // 「提醒」浮层挂在这颗钮下
		if a.remindPick == n.ID {
			a.remindPick = ""
		} else {
			a.clipPick = ""
			a.remindPick, a.remindAt, a.remindText = n.ID, r.Bounds(), ""
		}
	}
	if f, ok := clipFixOf(n); ok { // 一键处理：只出现适用于这一条的那一个（D2），名称在悬停提示里
		if icon("wand-sparkles", f.label, false).Clicked() {
			a.applyClipFix(n, f)
		}
	}
	if icon("trash-2", tr("删除"), true).Clicked() {
		a.clipDo(n, "trash-2")
	}
}

// justCaptured：这一条是 1.5 秒内刚复制进来的（新捕获或重复复制排到最前），行展开、物件落进口袋（B4）。
func (a *app) justCaptured(n store.Note) bool {
	a.lastClipMu.Lock()
	id, at := a.lastClipID, a.lastClipAt
	a.lastClipMu.Unlock()
	return n.ID != "" && n.ID == id && a.now().Sub(at) < 1500*time.Millisecond
}

// springDrop：物件落袋——略带一点回弹（阻尼比约 0.6）。
var springDrop = ui.Animation{Spring: ui.SpringOptions{Stiffness: 300, Damping: 21}}

// hasObject：这一条右边画物件——只给真带图的：图片、多图、图文（用户 2026-11-30：文字类再配一个物件读起来像「带了附件」，
// 容易误导；网页物件是按站点图标画的示意、不是网页截图，同样去掉，站点图标改放在标题前）。
// 文字、短句、长文、代码、色值、路径、凭据、网页都只有文字行，内容在行里和侧边速览里看。
func hasObject(n store.Note) bool {
	return n.Kind == "image" || len(n.MediaFiles()) > 0 || n.MergedFrom > 0 // 合并卡也画（一叠整齐的方块，用户 2026-12-01）
}

// mergedPreview：合并卡的行内预览——按空行分段，每段内的换行与多余空白压成一个空格，段与段用「 · 」接起来（只看开头 2000 字节）。
func mergedPreview(s string) string {
	if len(s) > 2000 {
		s = s[:2000]
		for len(s) > 0 && !utf8.RuneStart(s[len(s)-1]) {
			s = s[:len(s)-1]
		}
	}
	var parts []string
	for _, p := range strings.Split(s, "\n\n") {
		if p = strings.Join(strings.Fields(p), " "); p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, " · ")
}

// objMerged：合并卡——身后两张错开的方块整齐叠着（不是多图那样的扇形相片），面上是两段内容、中间一道虚线接缝；
// 合进来有图时上一段是第一张图的缩略。左上角暗底小签写着由几条合成。
func (a *app) objMerged(c *ui.Context, k tokens, n store.Note, up bool) {
	paper, files := objPaperColor(k), n.MediaFiles()
	ui.Box(c).Size(objTileW, objTileW).Key("merged").Children(func() {
		for i := 2; i >= 1; i-- {
			ui.Box(c).Absolute().Left(0).Top(0).Size(objTileW, objTileW).Radius(8).Background(paper).
				Shadow(0, 0, 0, 0.5, objRing(k)).Shadow(0, 1, 2, 0, gray(0, 0.1)).Translate(float32(-3*i), float32(-3*i)) // token-exception: 物件是实物，影子照纸张画
		}
		p := ui.Column(c).Absolute().Left(0).Top(0).Size(objTileW, objTileW).Padding(5).Gap(3).AlignItems(ui.Start).Radius(8).Background(paper).Clip()
		objShadow(p, k, up)
		p.Children(func() {
			img := ui.ImageSource(nil)
			if len(files) > 0 && !n.Blur {
				img = a.rowThumb(files[0])
			}
			if img != nil {
				ui.Box(c).Height(11).FillWidth().Radius(2).Clip().Shrink(0).Children(func() { ui.Image(c, img).Fill().Fit(ui.Cover) })
			} else {
				objBarsDraw(c, k, []float32{0.75, 0.5}, 1)
			}
			ui.Row(c).Gap(2).Height(3).AlignItems(ui.Center).Shrink(0).Children(func() {
				for range 6 {
					ui.Box(c).Size(2.5, 1).Background(objBarDeep(k).Alpha(0.6))
				}
			})
			objBarsDraw(c, k, []float32{0.85, 0.6}, 0)
		})
		ui.Box(c).Absolute().Top(-7).Left(-8).Height(16).Padding(0, 4, 0, 3).Radius(8).PassThrough().
			Background(ui.RGBA(22, 22, 26, 0.86)).Shadow(0, 1, 3, 0, gray(0, 0.25)). // token-exception: 叠在物件上的暗底小签
			Children(func() {
				ui.Row(c).Height(16).Gap(2).AlignItems(ui.Center).Children(func() {
					licon(c, "layers", 8, colWhite)
					text(c, capCount(n.MergedFrom), 9.5, 12, 700, colWhite).FontFeatures("tnum")
				})
			})
		a.objMarks(c, k, n, objTileW)
	})
}

// objTypeIcon：元数据行开头的类型图标——代码 braces、路径 folder；其余类型不画（文字是默认，色值、网页在第一行已经看得出）。
func objTypeIcon(n store.Note) string {
	if n.Blur {
		return ""
	}
	if _, _, ok := notePath(n); ok {
		return "folder"
	}
	if isCode(n) {
		if _, ok := noteColor(n); !ok {
			return "braces"
		}
	}
	return ""
}

// plainRowMarks：没有物件的行上的记号与飞行起点——多选的点选顺序号挂在行右上角（有物件的行画在物件上，见 objMarks）；
// 发送成功时从行右缘飞出一张写着这条前几个字的纸条（clip_fly.go flySlip），起点取行右缘中段。
func (a *app) plainRowMarks(c *ui.Context, k tokens, n store.Note, box ui.Element) {
	if r := a.chosenRank(n.ID); r > 0 && a.chosen.Len() > 1 && a.page == pageClip {
		ui.Box(c).Absolute().Top(9).Right(10).Size(18, 18).Radius(9).Background(stok(c).primary).Center().PassThrough().Key("row-rank").
			Children(func() { text(c, capCount(r), 10.5, 14, 700, colWhite).FontFeatures("tnum") })
	}
	if f := a.flightFor(n.ID); f != nil && f.from.W == 0 {
		if b := box.Bounds(); b.W > 0 {
			f.from = ui.Rect{X: b.X + b.W - 134, Y: b.Y + b.H/2 - 12, W: 120, H: 24} // 纸条（flySlip）宽约 120
		}
	}
}

// objectSlot：右边的物件，插在这一行的右缘里。口袋是贴着行右缘、按行的圆角裁切的一格；物件中线落在行右缘内侧 objTuck 处
// （各行对齐），右半被行框切掉。静止时统一斜放 objTiltDeg；out（悬停 / 键盘焦点 / 速览中）时稍微抽出（左 8、上 3）、摆正、放大一点。不接输入。
func (a *app) objectSlot(c *ui.Context, k tokens, n store.Note, out bool) {
	pocket := ui.Box(c).Absolute().Top(0).Bottom(0).Right(0).Width(objSlotW).Radius(k.th.CardRadius(10)).Clip().IgnoreInput(true).Key("obj-slot")
	pocket.Children(func() {
		// 凹槽：物件身后一格浅底，左边两角圆、右边贴着行右缘（宽 = 静止时露出的部分 + 6，同样张 E2）；
		// 高 38、在行里竖直居中：物件缩到 0.62 后约 25–31 高，凹槽只比它高一圈（用户 2026-11-30：原 60 高显得空）
		well := gray(0, 0.055) // token-exception: 凹槽底色，同样张 --well
		if k.dark {
			well = gray(1, 0.07)
		}
		ui.Box(c).Absolute().Right(0).Top((a.objRowHeight()-38)/2).Height(38).Width(26*objScale+objTuck+6).Radius(8, 0, 0, 8).Background(well).InsetShadow(0, 1, 2, 0, gray(0, 0.09))
		ui.Box(c).Absolute().Top(0).Bottom(0).Right(objTuck - objSlotW/2).Width(objSlotW).Center().Children(func() { a.objectIn(c, k, n, out) })
	})
}

func (a *app) objectIn(c *ui.Context, k tokens, n store.Note, out bool) {
	drop := ui.Box(c).Center().Key("obj-drop")
	if a.justCaptured(n) && !reduceMotion(c) { // 刚复制进来：物件从上方斜着落进口袋（B4）
		drop.Transition(ui.ElementTransition{Animation: &springDrop, Enter: &ui.Motion{Y: -44, Rotate: -16, Scale: 0.9}})
	}
	drop.Children(func() { a.objectBody(c, k, n, out) })
}

func (a *app) objectBody(c *ui.Context, k tokens, n store.Note, out bool) {
	ob := ui.Box(c).Center().Key("obj")
	pose := ui.Pose{Rotate: objTiltDeg, Scale: objScale}
	if out {
		pose = ui.Pose{X: -8, Y: -3, Scale: objScale + 0.06}
	}
	ob.AnimatePose(pose, springObject)
	flying := false
	if f := a.flightFor(n.ID); f != nil { // 发送成功：物件从这里起飞（clip_fly.go），原位先淡下去
		if b := ob.Bounds(); f.from.W == 0 && b.W > 0 {
			f.from = b
		}
		flying = true
	}
	ob.Opacity(ob.AnimateTo("fly-dim", map[bool]float32{true: 0.15, false: 1}[flying], tw(180, easeStandard)))
	ob.Children(func() { a.objectFace(c, k, n, out) })
}

// objText：文字。默认画成方块：左上角来源应用图标，标题一条深色，正文按真实行长；
// 超 260 字的长文画成一张纸，底边叠两层厚度（T2b）。
func (a *app) objText(c *ui.Context, k tokens, n store.Note, up bool) {
	if runesUpTo(n.Text, 261) > 260 {
		a.objPaper(c, k, n, up, objPaperColor(k), 2, 2.5, func() { a.objTextFace(c, k, n, 8) })
		return
	}
	a.objTile(c, k, n, up, objPaperColor(k), 2.5, func() { a.objTextFace(c, k, n, 6) })
}

// objTextFace：纸面——来源应用图标一行 + 骨架条（标题一条深色）。rows = 没有图标时最多几条。
func (a *app) objTextFace(c *ui.Context, k tokens, n store.Note, rows int) {
	if icon := a.appIcon(n.BundleID); icon != nil {
		ui.Row(c).Height(9).Shrink(0).Children(func() { ui.Image(c, icon).Size(9, 9) })
		rows -= 2
	}
	var tb []float32
	if head := strings.TrimSpace(n.Title); head != "" {
		tb = objBars(head, 10, 1)
	}
	objBarsDraw(c, k, append(tb, objBars(n.Text, 11, rows-len(tb))...), len(tb))
}

// isSlip：短句——没起标题、不带图的单行文字，不超过 22 个字。
func isSlip(n store.Note) bool {
	if n.Kind == "link" || n.Kind == "image" || isCode(n) || strings.TrimSpace(n.Title) != "" || len(n.MediaFiles()) > 0 {
		return false
	}
	s := strings.TrimSpace(n.Text)
	return s != "" && !strings.Contains(s, "\n") && runesUpTo(s, 23) <= 22
}

// objSlip：短句跟随方块（T3a，同样张 D9）：来源应用图标 + 一条骨架条，长度按字数。
func (a *app) objSlip(c *ui.Context, k tokens, n store.Note, up bool) {
	a.objTile(c, k, n, up, objPaperColor(k), 2.5, func() { a.objTextFace(c, k, n, 1+map[bool]int{true: 2}[a.appIcon(n.BundleID) != nil]) })
}

// objNote：图文——一张纸，上半是第一张图，下面几条正文（T7b）。
func (a *app) objNote(c *ui.Context, k tokens, n store.Note, up bool, file string) {
	ui.Box(c).Size(objW, objH).Key("paper").Children(func() {
		p := ui.Column(c).Absolute().Left(0).Top(0).Size(objW, objH).Radius(3.5).Background(objPaperColor(k)).Clip()
		objShadow(p, k, up)
		p.Children(func() {
			ui.Box(c).Height(24).FillWidth().Shrink(0).Background(objBarLight(k)).Children(func() {
				if img := a.rowThumb(file); img != nil {
					ui.Image(c, img).Fill().Fit(ui.Cover)
				}
			})
			ui.Column(c).FillWidth().Padding(4, 5).Gap(2.5).AlignItems(ui.Start).Children(func() { objBarsDraw(c, k, objBars(n.Text, 11, 3), 0) })
		})
		a.objMarks(c, k, n, objW)
	})
}

// 代码窗的配色（token-exception：深浅色下都是深色代码窗）。
var (
	objCodeBg    = ui.RGB(31, 32, 37)
	objWinDots   = []ui.Color{ui.RGB(255, 95, 87), ui.RGB(254, 188, 46), ui.RGB(40, 200, 64)} // 窗口三色点
	objCodeKinds = map[codehl.Kind]ui.Color{
		codehl.Plain: ui.RGB(141, 142, 151), codehl.Keyword: ui.RGB(252, 95, 163), codehl.String: ui.RGB(252, 139, 110),
		codehl.Number: ui.RGB(217, 201, 124), codehl.Comment: ui.RGB(93, 102, 112),
	}
)

// objCode：深色代码方块。左上角来源应用图标、右上角三个窗口点；前四行代码画成按语法着色的色条，保留缩进。
func (a *app) objCode(c *ui.Context, k tokens, n store.Note, up bool) {
	const cols = 20
	unit := float32(objTileW-10) / cols
	a.objTile(c, k, n, up, objCodeBg, 2.5, func() {
		ui.Row(c).Height(9).FillWidth().Gap(2).AlignItems(ui.Center).Shrink(0).Children(func() {
			if icon := a.appIcon(n.BundleID); icon != nil {
				ui.Image(c, icon).Size(9, 9)
			}
			ui.Spacer(c)
			for _, col := range objWinDots {
				ui.Box(c).Size(3, 3).Radius(1.5).Background(col)
			}
		})
		for _, line := range objCodeLines(n.Text, n.CodeLang, 4, cols) {
			ui.Row(c).Height(2.4).Shrink(0).Children(func() {
				for _, sg := range line {
					b := ui.Box(c).Height(2.4).Width(sg.w * unit).Shrink(0)
					if !sg.gap {
						b.Width(max(sg.w*unit-0.6, 1)).Margin(0, 0.6, 0, 0).Radius(1.2).Background(objCodeKinds[sg.kind])
					}
				}
			})
		}
	})
}

// codeSeg：代码窗里一行上的一段——一条色条（按语法类别）或一段空白，w 以字符计。
type codeSeg struct {
	w    float32
	kind codehl.Kind
	gap  bool
}

// objCodeLines：前 maxLines 个非空代码行，各拆成色条与空白（保留缩进，制表符记 4 格，超出 cols 的截掉）。只看开头 600 字节。
func objCodeLines(src, lang string, maxLines int, cols float32) [][]codeSeg {
	if len(src) > 600 {
		cut := 600
		for cut > 0 && !utf8.RuneStart(src[cut]) {
			cut--
		}
		src = src[:cut]
	}
	var out [][]codeSeg
	var cur []codeSeg
	col, ink := float32(0), false
	flush := func() {
		if ink {
			out = append(out, cur)
		}
		cur, col, ink = nil, 0, false
	}
	add := func(w float32, kind codehl.Kind, gap bool) {
		if w = min(w, cols-col); w <= 0 {
			return
		}
		col += w
		if l := len(cur); l > 0 && cur[l-1].gap == gap && cur[l-1].kind == kind {
			cur[l-1].w += w
			return
		}
		cur = append(cur, codeSeg{w: w, kind: kind, gap: gap})
		ink = ink || !gap
	}
	for _, t := range codehl.Highlight(src, lang) {
		for _, r := range t.Text {
			if len(out) >= maxLines {
				return out
			}
			switch {
			case r == '\n':
				flush()
			case r == '\t':
				add(4, codehl.Plain, true)
			case r == ' ' || r == '\r':
				add(1, codehl.Plain, true)
			case r >= 0x2E80:
				add(2, t.Kind, false)
			default:
				add(1, t.Kind, false)
			}
		}
	}
	if len(out) < maxLines {
		flush()
	}
	return out
}

// objWeb：网页画成一个浏览器窗（T1b）：标题栏三个窗口点 + 地址栏（左端是站点图标，没有图标时只画空栏），下面一块取站点图标主色的色块、两条标题、一条正文。
func (a *app) objWeb(c *ui.Context, k tokens, n store.Note, up bool) {
	const w, h = 46, 38
	tint, paper := a.linkTint(n), objPaperColor(k)
	ui.Box(c).Size(w, h).Key("paper").Children(func() {
		p := ui.Column(c).Absolute().Left(0).Top(0).Size(w, h).Radius(3.5).Background(paper).Clip()
		objShadow(p, k, up)
		p.Children(func() {
			ui.Row(c).Height(10).FillWidth().Padding(0, 3).Gap(1.5).AlignItems(ui.Center).Shrink(0).Background(paper.Mix(ui.RGB(0, 0, 0), 0.14)).Children(func() {
				for _, col := range objWinDots {
					ui.Box(c).Size(2.6, 2.6).Radius(1.3).Background(col)
				}
				ui.Row(c).Height(7).Grow(1).Margin(0, 0, 0, 2).Padding(0, 1).AlignItems(ui.Center).Radius(3.5).Background(paper).Children(func() {
					if img := a.favicon(n.LinkIcon); img != nil { // 站点图标：网页之间不只靠色块颜色区分
						ui.Image(c, img).Size(5, 5).Radius(1)
					}
				})
			})
			ui.Column(c).FillWidth().Padding(3, 5).Gap(2.5).AlignItems(ui.Start).Children(func() {
				ui.Box(c).Height(7).FillWidth().Radius(2).Background(colWhite.Mix(tint, 0.3)).Shrink(0)
				objBarsIn(c, k, objBars(cmpOr(n.LinkTitle, linkHost(cmpOr(n.URL, n.Text))), 12, 2), 2, w-10)
				objBarsIn(c, k, []float32{0.7}, 0, w-10)
			})
		})
		a.objMarks(c, k, n, w)
	})
}

// objPhoto：单张图片画成方块缩略图；多张画成扇形一叠白边相片（T6b，身后最多两张向左转开）+ 左上角张数。
func (a *app) objPhoto(c *ui.Context, k tokens, n store.Note, up bool) {
	files := n.MediaFiles()
	thumb := func(i int) ui.ImageSource {
		if i < len(files) {
			return a.rowThumb(files[i])
		}
		return nil
	}
	fill := func(img ui.ImageSource, r float32) {
		if img != nil {
			ui.Image(c, img).Fill().Fit(ui.Cover).Radius(r)
			return
		}
		ui.Box(c).Fill().Radius(r).Background(objBarLight(k)).Center().Children(func() { licon(c, "image", 12, objBarDeep(k)) })
	}
	img := thumb(0)
	if len(files) <= 1 {
		ui.Box(c).Size(objTileW, objTileW).Key("photo").Children(func() {
			f := ui.Box(c).Absolute().Left(0).Top(0).Size(objTileW, objTileW).Radius(8).Background(objBarLight(k)).Clip()
			objShadow(f, k, up)
			f.Children(func() { fill(img, 8) })
			a.objMarks(c, k, n, objTileW)
		})
		return
	}
	iw, ih := float32(n.ImageW), float32(n.ImageH)
	if img != nil && (iw <= 0 || ih <= 0) {
		iw, ih = ui.ImageSize(img)
	}
	fw, fh := objPhotoSizeBox(iw, ih, 44)
	photo := func(img ui.ImageSource, deco func(ui.Element)) {
		f := ui.Box(c).Absolute().Left(0).Top(0).Size(fw, fh).Padding(2.5, 2.5, 6, 2.5).Radius(2.5).Background(objPaperColor(k))
		deco(f)
		f.Children(func() { fill(img, 1) })
	}
	ui.Box(c).Size(fw, fh).Key("photo").Children(func() {
		// 身后的相片绕底边下方（高度 130% 处）向左转开 9° / 18°，像扇面；全用绝对定位，按声明顺序叠
		for i := min(len(files), 3) - 1; i >= 1; i-- {
			photo(thumb(i), func(e ui.Element) {
				e.TransformOrigin(0.5, 1.3).Rotate(float32(-9*i)).Shadow(0, 0, 0, 0.5, objRing(k)).Shadow(0, 1, 2, 0, gray(0, 0.1)) // token-exception: 物件是实物，影子照纸张画
			})
		}
		photo(img, func(e ui.Element) { objShadow(e, k, up) })
		ui.Box(c).Absolute().Top(-7).Left(-8).Height(16).MinWidth(16).Padding(0, 4).Radius(8).Center().PassThrough().
			Background(ui.RGBA(22, 22, 26, 0.86)).Shadow(0, 1, 3, 0, gray(0, 0.25)). // token-exception: 叠在相片上的暗底张数
			Children(func() { text(c, capCount(len(files)), 9.5, 12, 700, colWhite).FontFeatures("tnum") })
		a.objMarks(c, k, n, fw)
	})
}

// objPhotoSize：相片外框尺寸。长边约 52，比例夹在 0.55–2.2 之间（长截屏不画成一根细条）。
func objPhotoSize(iw, ih float32) (w, h float32) { return objPhotoSizeBox(iw, ih, 52) }

// objPhotoSizeBox：同上，长边为 box；白边按 box 等比缩。
func objPhotoSizeBox(iw, ih, box float32) (w, h float32) {
	r := float32(4.0 / 3)
	if iw > 0 && ih > 0 {
		r = min(max(iw/ih, 0.55), 2.2)
	}
	sx, sy := 5*box/52, 8.5*box/52 // 左右白边合计、上下白边合计
	if r >= 1 {
		return box, (box-sx)/r + sy
	}
	return (box-sy)*r + sx, box
}

// objPaper：一张纸（paper 色、细边、贴身影；up = 抽出时影子加深），底边下面可以露出 thick 层厚度（长文，T2b）；
// inner 画纸面内容（竖排，间距 gap）。
func (a *app) objPaper(c *ui.Context, k tokens, n store.Note, up bool, paper ui.Color, thick int, gap float32, inner func()) {
	ui.Box(c).Size(objW, objH).Key("paper").Children(func() {
		for i := thick; i >= 1; i-- { // 厚度：每层左右各缩进 i、往下多露 2pt
			ui.Box(c).Absolute().Left(float32(i)).Top(float32(objH+2*i-5)).Size(objW-2*float32(i), 5).Radius(0, 0, 3, 3).Background(paper).Shadow(0, 0, 0, 0.5, objRing(k))
		}
		// 纸面也用绝对定位：绝对定位的元素画在普通流之上，否则厚度会盖住纸面
		p := ui.Column(c).Absolute().Left(0).Top(0).Size(objW, objH).Padding(5).Gap(gap).AlignItems(ui.Start).Radius(3.5).Background(paper).Clip()
		objShadow(p, k, up)
		p.Children(inner)
		a.objMarks(c, k, n, objW)
	})
}

// objTile：一块圆角方块（D9，边长 objTileW）。inner 竖排画内容（间距 gap），over 画压在方块上的东西（扩展名小签）。
func (a *app) objTile(c *ui.Context, k tokens, n store.Note, up bool, paper ui.Color, gap float32, inner func(), over ...func()) {
	ui.Box(c).Size(objTileW, objTileW).Key("tile").Children(func() {
		p := ui.Column(c).Absolute().Left(0).Top(0).Size(objTileW, objTileW).Padding(5).Gap(gap).AlignItems(ui.Start).Radius(8).Background(paper).Clip()
		objShadow(p, k, up)
		p.Children(inner)
		for _, f := range over {
			f()
		}
		a.objMarks(c, k, n, objTileW)
	})
}

// objShadow：物件的细边 + 投影；抽出时多一层落得更远的影子（颜色淡入淡出，不跳变）。token-exception: 物件是实物，影子照纸张画。
func objShadow(e ui.Element, k tokens, up bool) {
	deep, lift := gray(0, 0.26), gray(0, 0.3)
	if k.dark {
		deep, lift = gray(0, 0.5), gray(0, 0.55)
	}
	if !up {
		lift = lift.Alpha(0)
	}
	e.Shadow(0, 0, 0, 0.5, objRing(k)).Shadow(0, 1, 1, 0, gray(0, 0.07)).Shadow(0, 3, 8, -3, deep).
		Shadow(0, 10, 18, -8, e.AnimateColor("obj-lift", lift, tweenTw))
}

// objMarks：物件上的状态记号——置顶在上缘靠左插一枚图钉，已收下在左下盖一枚绿色对勾章（都在露出来的左半边）。token-exception: 图钉和章是实物。
func (a *app) objMarks(c *ui.Context, k tokens, n store.Note, w float32) {
	if n.Kept {
		ui.Box(c).Absolute().Top(-5).Left(min(w/2, 12)-5).Size(10, 10).Radius(5).Background(amber400).PassThrough().
			Shadow(0, 1, 2, 0, gray(0, 0.3)).InsetShadow(1, 1, 1, 0, gray(1, 0.55))
	}
	if r := a.chosenRank(n.ID); r > 0 && a.chosen.Len() > 1 && a.page == pageClip && !a.noRank { // 多选的点选顺序（C2）：按这个顺序发送
		ui.Box(c).Absolute().Top(-8).Left(-8).Size(20, 20).Radius(10).Background(stok(c).primary).Center().PassThrough().Key("obj-rank").
			Shadow(0, 0, 0, 1.5, objPaperColor(k)).Shadow(0, 1, 3, 0, gray(0, 0.3)).
			Children(func() { text(c, capCount(r), 11, 14, 700, colWhite).FontFeatures("tnum") })
	}
	if a.store.SavedSection(n) != "" {
		ui.Box(c).Absolute().Left(-6).Bottom(-5).Size(14, 14).Radius(7).Background(k.ok).Center().PassThrough().
			Shadow(0, 0, 0, 1.5, objPaperColor(k)).Shadow(0, 1, 3, 0, gray(0, 0.25)).
			Children(func() { licon(c, "check", 8, colWhite) })
	}
}

// 物件的纸色与骨架条色（token-exception：物件是画在面板上的实物，不跟随卡片底色；深色下纸压暗到灰白，同样张 H2）。
func objPaperColor(k tokens) ui.Color {
	if k.dark {
		return ui.RGB(185, 185, 180)
	}
	return colWhite
}

func objRing(k tokens) ui.Color {
	if k.dark {
		return gray(0, 0.4)
	}
	return gray(0, 0.13)
}

func objBarLight(k tokens) ui.Color {
	if k.dark {
		return ui.RGB(162, 162, 168)
	}
	return ui.RGB(226, 226, 232)
}

func objBarDeep(k tokens) ui.Color {
	if k.dark {
		return ui.RGB(120, 120, 130)
	}
	return ui.RGB(180, 180, 190)
}

// objBarsDraw 画骨架条（纸宽 objW 的内容区）：前 dark 条用深色（标题），-1 画一道缝。
func objBarsDraw(c *ui.Context, k tokens, bars []float32, dark int) {
	objBarsIn(c, k, bars, dark, objW-10)
}

// objBarsIn：同上，内容区宽 w。
func objBarsIn(c *ui.Context, k tokens, bars []float32, dark int, w float32) {
	light, deep := objBarLight(k), objBarDeep(k)
	for i, b := range bars {
		if b < 0 {
			ui.Box(c).Height(1).Shrink(0)
			continue
		}
		col := light
		if i < dark {
			col = deep
		}
		ui.Box(c).Height(2.4).Width(w * b).Radius(1.2).Background(col).Shrink(0)
	}
}

// objBars：按正文真实行长生成骨架条——每条是一行折行后占纸宽的比例（中日韩字记 1、其余 0.55，满 cols 折行），
// 段间空行记 -1（留一道缝），最多 maxN 条。只看开头 2000 字节：大文本每帧不能整段扫描。
func objBars(s string, cols float32, maxN int) []float32 {
	if maxN <= 0 {
		return nil
	}
	if len(s) > 2000 {
		cut := 2000
		for cut > 0 && !utf8.RuneStart(s[cut]) {
			cut--
		}
		s = s[:cut]
	}
	var out []float32
	for _, line := range strings.Split(s, "\n") {
		if len(out) >= maxN {
			break
		}
		l := strings.TrimSpace(line)
		if l == "" {
			if len(out) > 0 && out[len(out)-1] >= 0 {
				out = append(out, -1)
			}
			continue
		}
		v := float32(0)
		for _, r := range l {
			switch {
			case r >= 0x2E80: // 中日韩、全角
				v++
			case r == '\t':
				v += 2
			default:
				v += 0.55
			}
		}
		for v > cols && len(out) < maxN {
			out = append(out, 1)
			v -= cols
		}
		if len(out) < maxN && v > 0 {
			out = append(out, min(max(v/cols, 0.16), 1))
		}
	}
	for len(out) > 0 && out[len(out)-1] < 0 {
		out = out[:len(out)-1]
	}
	return out
}

// codeHeadLines：前 n 个非空行（制表符展开成 4 个空格），只看开头 2000 字节。
func codeHeadLines(s string, n int) []string {
	if len(s) > 2000 {
		cut := 2000
		for cut > 0 && !utf8.RuneStart(s[cut]) {
			cut--
		}
		s = s[:cut]
	}
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if len(out) == n {
			break
		}
		if strings.TrimSpace(l) != "" {
			out = append(out, strings.ReplaceAll(strings.TrimRight(l, " \t\r"), "\t", "    "))
		}
	}
	return out
}

// runesUpTo：s 的字数，数到 limit 为止（大文本每帧不整段数）。
func runesUpTo(s string, limit int) int {
	n := 0
	for range s {
		if n++; n >= limit {
			break
		}
	}
	return n
}

// linkTint：网页纸上色块的颜色——站点图标主色（同来源应用图标取色 dominantColor）；没有图标按域名取一个色相。
func (a *app) linkTint(n store.Note) ui.Color {
	if src := n.LinkIcon; src != "" {
		if col, ok := a.linkTints[src]; ok {
			return col
		}
		col, ok := faviconColor(src)
		if !ok {
			col = hostTint(linkHost(cmpOr(n.URL, n.Text)))
		}
		if a.linkTints == nil {
			a.linkTints = map[string]ui.Color{}
		}
		a.linkTints[src] = col
		return col
	}
	return hostTint(linkHost(cmpOr(n.URL, n.Text)))
}

func faviconColor(src string) (ui.Color, bool) {
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(src, prefix) || len(src) > 65536 {
		return ui.Color{}, false
	}
	raw, err := base64.StdEncoding.DecodeString(src[len(prefix):])
	if err != nil {
		return ui.Color{}, false
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return ui.Color{}, false
	}
	return dominantColor(img), true
}

func hostTint(host string) ui.Color {
	h := fnv.New32a()
	h.Write([]byte(strings.SplitN(host, "/", 2)[0]))
	return oklch(0.62, 0.13, float64(h.Sum32()%360), 1)
}

func init() {
	for k, v := range map[string]string{
		"已模糊的内容": "Blurred content", "发送": "Send", "添加": "Add", "提醒（同时收进收件箱）": "Remind (also keeps it in Inbox)",
		"置顶（不被清理）": "Pin (never cleaned up)", "取消置顶": "Unpin", "复制原文（不脱敏）": "Copy original (unredacted)",
		"收下（长按选择分类）":          "Keep (hold to choose a group)",
		"发送 / 添加（双击卡片同效）":     "Send / add (or double-click the card)",
		"添加到打开的卡片光标处（双击卡片同效）": "Add at the cursor of the open card (or double-click the card)",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
