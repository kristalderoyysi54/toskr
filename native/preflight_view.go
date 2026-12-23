package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/store"
)

// 预检概览里的几块：发到哪 + 检查结果、将要粘贴的内容（标出敏感处）、收成一行的发送选项；以及「全部替换并发送」、改过的正文找回。

// ---- 改过的正文找回（只放内存） ----

// pfStash：上次预检里改过、没发出去的正文。auto = 因为目标变化没发成，重新打开时直接带上。
type pfStash struct {
	key, final string
	ph         map[string]string
	replaced   int
	auto       bool
}

// stashKey：同一批卡。库里的卡按编号认，临时副本（只发选中的一段、粘贴为…）还要带上文字。
func (a *app) stashKey(notes []store.Note) string {
	var b strings.Builder
	for _, n := range notes {
		b.WriteString(n.ID + "\x00")
		if cur, ok := a.store.Note(n.ID); !ok || cur.Text != n.Text {
			b.WriteString(n.Text + "\x00")
		}
	}
	return b.String()
}

// stashEdited：预检要关掉时，正文改过就留一份。
func (a *app) stashEdited() bool {
	p := &a.pf
	if !p.edited || strings.TrimSpace(p.final) == "" || a.pfRehearsal {
		return false
	}
	a.pfStash = pfStash{key: a.stashKey(p.preAlias), final: p.final, ph: maps.Clone(p.ph), replaced: p.replaced}
	return true
}

// useStash：把上次改过的正文带回来，按它重新检测。
func (a *app) useStash() {
	s := a.pfStash
	a.pfStash = pfStash{}
	a.pf.final, a.pf.edited, a.pf.ph, a.pf.replaced = s.final, true, s.ph, s.replaced
	a.pf.scanned = false
}

// dismissPending：用户关掉预检（Esc / ✕ / 取消）。改过正文的能找回。
func (a *app) dismissPending() {
	notes, tmpl, mode := a.pf.preAlias, a.pendingTmpl, a.sendMode
	kept := a.stashEdited()
	a.cancelPending()
	if !kept {
		return
	}
	a.showHUD("info", trAs("已取消发送", "Send canceled"))
	a.hudOfferAction(trAs("找回", "Bring it back"), "rotate-ccw", func() {
		if a.pfStash.key == "" {
			return
		}
		a.pfStash.auto = true
		a.sendMode = mode
		a.sendT(notes, tmpl)
	})
}

// ---- 全部替换并发送 ----

// pfReplaceAll：文字命中全换成占位符，图片命中区域全遮挡；已经逐项保留的不动。
func (a *app) pfReplaceAll() {
	a.pfReplace(func(pfItem) bool { return true })
	a.pfMaskImages(func(im *pfImage, r pfRegion) bool { return !im.kept[r.id] }, true)
}

// pfCanReplaceAll：全部替换之后就能发（没有图片还在检查或检查失败）。
func (a *app) pfCanReplaceAll() bool {
	p := &a.pf
	return !a.pfRehearsal && !(p.edited && strings.TrimSpace(p.final) == "") &&
		!slices.ContainsFunc(p.images, func(im *pfImage) bool { return im.status == "scanning" || im.status == "failed" && !im.rawOK })
}

func (a *app) pfReplaceAllSend() {
	a.pfReplaceAll()
	e, ie := a.pfCombined(a.pfPolicy())
	if e.canSend && ie.canSend {
		a.pfSend(pfEval{canSend: true, noEnter: e.noEnter || ie.noEnter})
	}
}

// pfReplaceAllLabel：方案会按回车时写明；已经保留过高风险原文的不会按。
func (a *app) pfReplaceAllLabel(prof store.TargetProfile) string {
	kept := slices.ContainsFunc(a.pf.items, func(it pfItem) bool { return it.block() && a.pf.kept[it.id] })
	for _, im := range a.pf.images {
		kept = kept || im.status == "failed" || slices.ContainsFunc(im.regions, pfRegion.block)
	}
	if prof.EnterPolicy != "never" && !kept {
		return trAs("全部替换、粘贴并回车", "Replace all, paste and press Return")
	}
	return trAs("全部替换并发送", "Replace all and send")
}

// pfPrimary：底栏主操作，占满剩余宽度，右边带 ⌘⏎。
func pfPrimary(c *ui.Context, k tokens, key, label string) bool {
	s := stok(c)
	b := ui.Row(c).Height(28).Padding(0, 10).Gap(6).Grow(1).Basis(0).Radius(rr(8)).Justify(ui.Center).AlignItems(ui.Center).Key(key).Role(ui.RoleButton).Label(label)
	fg, w, themed := k.th.PushButton(b)
	if !themed {
		fg, w = s.btnFg, 600
		bg := s.btn
		if b.Hovered() {
			bg = s.btnHover
		}
		b.Border(1, s.btnBorder).Shadow(0, 1, 2, 0, s.btnShadow)
		fadeColor(b, "bg", bg, tweenControl)
		b.AnimatePose(ui.Pose{Y: pressY(b.Pressed())}, tweenControl)
	}
	b.Children(func() {
		text(c, label, 12, 17, w, fg).SingleLine()
		text(c, "⌘⏎", 10, 17, 500, fg).Opacity(0.6).SingleLine()
	})
	return b.Clicked()
}

// ---- 重新检测 ----

// pfRescan：改过的正文先套一遍化名词典再扫，气泡写实际结果。
func (a *app) pfRescan() {
	p, n := &a.pf, 0
	if st := a.store.Settings(); p.edited && !st.AliasOff {
		p.final, n = core.ApplyAliases(p.final, st.AliasEntities)
	}
	a.pfScan()
	a.pfScanImages()
	msg, kind := "", "ok"
	if n > 0 {
		msg = trn("已替换 %d 处", n) + trAs("，", "; ")
	}
	left := 0
	for _, it := range p.items {
		if !p.kept[it.id] {
			left++
		}
	}
	switch {
	case left > 0:
		msg, kind = msg+trn("还有 %d 处要处理", left), "info"
	case a.scanRules().Off:
		msg, kind = msg+trAs("隐私检查已关闭", "Privacy check is off"), "info"
	default:
		msg += trAs("未发现敏感内容", "nothing sensitive found")
	}
	a.showHUD(kind, msg)
}

// ---- 概览 ----

// pfTargetStrip：发到哪、输入框状态、用哪个方案（点开切换）。
func (a *app) pfTargetStrip(c *ui.Context, k tokens, prof store.TargetProfile) {
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(28, 28).Radius(rr(8)).Background(k.track).Center().Children(func() { a.targetIcon(c, k, a.target) })
		ui.Column(c).Grow(1).Basis(0).Children(func() {
			text(c, fmt.Sprintf(tr("发送到 %s"), cmpOr(a.target.Name, tr("未识别目标"))), 12, 17, 600, k.fg).SingleLine()
			state, tone := a.pasteFocusLabel(k)
			text(c, state, 10, 14, 400, tone).SingleLine()
		})
		name := profileName(prof)
		b := tipOf(c, ui.Row(c).Height(22).Padding(0, 6).Gap(3).Radius(rr(6)).Background(k.track).AlignItems(ui.Center).MaxWidth(130).Shrink(0).Key("pf-profile").
			Role(ui.RoleButton).Label(trAs("本次发送方案", "Profile for this send")), name)
		if b.Hovered() {
			b.Background(k.hoverBg)
		}
		b.Children(func() {
			text(c, name, 10, 14, 500, k.fg).SingleLine().Shrink(1)
			licon(c, "chevron-down", 10, k.muted)
		})
		b.Menu(a.profileMenuItems)
	})
}

// pfCheckLine：检查结果写在最前面——没问题 / 几处要处理 / 都处理过了 / 没开检查。右侧是对比与重新检测。
func (a *app) pfCheckLine(c *ui.Context, k tokens) {
	p := &a.pf
	kinds, open := map[string]int{}, 0
	var order []string
	count := func(kind string) {
		if kinds[kind] == 0 {
			order = append(order, kind)
		}
		kinds[kind]++
		open++
	}
	kept, masked, scanning, failed := 0, 0, false, false
	for _, it := range p.items {
		if p.kept[it.id] {
			kept++
		} else {
			count(it.f.Kind)
		}
	}
	for _, im := range p.images {
		scanning, failed = scanning || im.status == "scanning", failed || im.status == "failed" && !im.rawOK
		for _, r := range im.regions {
			switch {
			case im.masked[r.id]:
				masked++
			case im.kept[r.id]:
				kept++
			default:
				count(r.kind)
			}
		}
	}
	icon, tone, msg := "circle-check", k.ok, trAs("查过了，没有敏感内容", "Checked. Nothing sensitive")
	switch done := p.replaced + masked; {
	case a.scanRules().Off && !a.pfRehearsal:
		icon, tone, msg = "shield-off", k.muted, trAs("隐私检查已关闭", "Privacy check is off")
	case open > 0:
		parts := make([]string, len(order))
		for i, kd := range order {
			parts[i] = fmt.Sprintf("%s %d", trMsg(kd), kinds[kd])
		}
		icon, tone, msg = "triangle-alert", k.amberText, trn("%d 处要处理：", open)+strings.Join(parts, tr("、"))
	case scanning:
		icon, tone, msg = "loader-circle", k.muted, trAs("正在检查图片", "Checking images")
	case failed:
		icon, tone, msg = "triangle-alert", k.amberText, trAs("有图片没能检查", "Some images couldn't be checked")
	case done > 0 || kept > 0:
		var parts []string
		if done > 0 {
			parts = append(parts, trn("已替换 %d 处", done))
		}
		if kept > 0 {
			parts = append(parts, trn("保留原文 %d 处", kept))
		}
		msg = strings.Join(parts, trAs("，", ", "))
	}
	ui.Row(c).Gap(6).AlignItems(ui.Center).Key("pf-check").Children(func() {
		licon(c, icon, 14, tone)
		text(c, msg, 12, 17, 500, k.fg).Wrap().Grow(1).Basis(0)
		if ghostIconButton(c, k, "pf-compare", "columns-2", tr("对比原文与将发送的内容"), 22, 13, false, true).Clicked() {
			a.openPFCompare()
		}
		if ghostIconButton(c, k, "pf-rescan", "refresh-cw", tr("重新检测当前文本和原始图片"), 22, 13, false, true).Clicked() {
			a.pfRescan()
		}
	})
}

// pfMark：将要粘贴的内容里的一处。id 对应命中列表里的那一项；占位符为空。
type pfMark struct {
	start, end int
	id         string
	block      bool
	ph         bool
}

// pfMarks：按最终文本标出敏感处和占位符（列表里的命中按原卡分段，套上模板和格式后位置不同，按同一个值依次对上）。
func (a *app) pfMarks() []pfMark {
	p := &a.pf
	if p.marksFor == p.final && p.marksOK {
		return p.marks
	}
	var out []pfMark
	rules := a.scanRules()
	if a.pfRehearsal {
		rules = core.Rules{CustomFields: rules.CustomFields}
	}
	used := map[string]bool{}
	for _, f := range core.Scan(p.final, rules) {
		m := pfMark{start: f.Start, end: f.End, block: !slices.Contains(core.WarnCategories, f.Category)}
		for _, it := range p.items {
			if !used[it.id] && it.f.Category == f.Category && a.pfText(it.note)[it.f.Start:it.f.End] == p.final[f.Start:f.End] {
				m.id, used[it.id] = it.id, true
				break
			}
		}
		if m.id != "" { // 模板里自带的不归这次检查管，不标
			out = append(out, m)
		}
	}
	phs := slices.Collect(maps.Values(p.ph))
	for _, h := range a.pfAliasHits() {
		phs = append(phs, h.hit.Entity.Placeholder)
	}
	slices.Sort(phs)
	for _, ph := range slices.Compact(phs) {
		for from := 0; ph != ""; {
			i := strings.Index(p.final[from:], ph)
			if i < 0 {
				break
			}
			i += from
			if from = i + len(ph); !slices.ContainsFunc(out, func(m pfMark) bool { return m.start < from && i < m.end }) {
				out = append(out, pfMark{start: i, end: from, ph: true})
			}
		}
	}
	slices.SortFunc(out, func(x, y pfMark) int { return x.start - y.start })
	p.marks, p.marksFor, p.marksOK = out, p.final, true
	return out
}

const (
	pfPlainLines = 8   // 没有要标的：先露前几行
	pfMaxLines   = 300 // 展开也不超过这么多行，更长的去「内容」页看
	pfLongLine   = 240 // 一行超过这么多字节就只露标记附近
)

// pfPreview：将要粘贴的内容。有敏感处时先露那几行和前后各一行，其余收着；点一处弹出「替换 / 保留原文 / 加入词典」。
func (a *app) pfPreview(c *ui.Context, k tokens) {
	p := &a.pf
	marks := a.pfMarks()
	lines := strings.Split(p.final, "\n")
	starts := make([]int, len(lines))
	for i, at := 0, 0; i < len(lines); i++ {
		starts[i] = at
		at += len(lines[i]) + 1
	}
	show := make([]bool, len(lines))
	if len(marks) > 0 {
		for _, m := range marks {
			i := pfLineOf(starts, m.start)
			for j := max(0, i-1); j <= min(len(lines)-1, i+1); j++ {
				show[j] = true
			}
		}
	} else {
		for i := range min(pfPlainLines, len(lines)) {
			show[i] = true
		}
	}
	shown, hidden := 0, 0
	for i := range show {
		if show[i] = (show[i] || p.allLines) && shown < pfMaxLines; show[i] {
			shown++
		} else {
			hidden++
		}
	}
	var act func()
	defer func() {
		if act != nil {
			act()
		}
	}()
	ui.Column(c).Padding(6, 8).Radius(rr(6)).Background(k.track).Key("pf-preview").Children(func() {
		gap := false
		for i, l := range lines {
			if !show[i] {
				gap = gap || i > 0
				continue
			}
			if gap {
				text(c, "⋯", 10, 12, 400, k.muted).Key("gap" + itoa(i))
				gap = false
			}
			a.pfPreviewLine(c, k, i, l, starts[i], marks, &act)
		}
	})
	if hidden > 0 || p.allLines {
		ui.Row(c).Children(func() {
			label := trn("还有 %d 行", hidden)
			if p.allLines {
				if label = tr("收起"); hidden > 0 {
					label = trn("还有 %d 行，去「内容」页看", hidden)
				}
			}
			if linkButton(c, k, "pf-lines", label) {
				if p.allLines && hidden > 0 {
					p.tab = 1
				}
				p.allLines = !p.allLines
			}
		})
	}
}

func pfLineOf(starts []int, at int) int {
	i, ok := slices.BinarySearch(starts, at)
	if !ok {
		i--
	}
	return max(0, i)
}

func (a *app) pfPreviewLine(c *ui.Context, k tokens, row int, l string, start int, marks []pfMark, act *func()) {
	end := start + len(l)
	var here []pfMark
	for _, m := range marks {
		if m.start >= start && m.end <= end {
			here = append(here, m)
		}
	}
	from, to := start, end
	if len(l) > pfLongLine && !a.pf.allLines {
		if len(here) == 0 {
			to = start + pfLongLine
		} else {
			from, to = max(start, here[0].start-60), min(end, max(here[len(here)-1].end, here[0].start+pfLongLine)+60)
		}
		for from > start && !utf8.RuneStart(a.pf.final[from]) {
			from--
		}
		for to < end && !utf8.RuneStart(a.pf.final[to]) {
			to++
		}
	}
	ui.RichText(c).FillWidth().Font(fontMono).FontSize(11).FixedLineHeight(16).TextColor(k.fg).Wrap().Key("pl" + itoa(row)).Children(func() {
		at := from
		plain := func(to int) {
			if to > at {
				ui.Text(c, a.pf.final[at:to])
			}
			at = max(at, to)
		}
		if from > start {
			ui.Text(c, "…").TextColor(k.muted)
		}
		for i, m := range here {
			if m.start < at || m.end > to { // 与前一处重叠
				continue
			}
			plain(m.start)
			at = m.end
			word := ui.Text(c, a.pf.final[m.start:m.end]).Key("m" + itoa(i))
			if m.ph {
				word.TextColor(k.ok)
				continue
			}
			if a.pf.kept[m.id] {
				continue
			}
			word.Background(k.amberBar.Alpha(0.22)).Radius(3)
			if m.block {
				word.Underline().DecorationColor(k.danger)
			}
			if j := slices.IndexFunc(a.pf.items, func(it pfItem) bool { return it.id == m.id }); j >= 0 {
				it := a.pf.items[j]
				word.Role(ui.RoleButton).Label(trAs("处理这一处：", "Handle this: ") + trMsg(it.f.Kind)).Menu(func(mm *ui.Menu) { a.pfItemMenu(mm, it, act) })
			}
		}
		plain(to)
		if to < end {
			ui.Text(c, "…").TextColor(k.muted)
		}
		if from == to { // 空行也占一行高
			ui.Text(c, " ")
		}
	})
}

// pfItemMenu：一处命中的「替换 / 保留原文 / 加入词典」。
func (a *app) pfItemMenu(mm *ui.Menu, it pfItem, act *func()) {
	if mm.Item(trAs("替换", "Replace")).Chosen() {
		*act = func() { a.pfReplace(func(x pfItem) bool { return x.id == it.id }) }
	}
	if mm.Item(trAs("保留原文", "Keep original")).Chosen() {
		*act = func() { a.pfKeep(func(x pfItem) bool { return x.id == it.id }) }
	}
	a.pfDictMenu(mm, it, act)
}

// pfDictMenu：只有提示级命中能升级为词典词条（高风险密钥类不进词典）。
func (a *app) pfDictMenu(mm *ui.Menu, it pfItem, act *func()) {
	if it.block() {
		return
	}
	src := a.pfText(it.note)[it.f.Start:it.f.End]
	if !a.pfRehearsal {
		mm.Separator()
		if mm.Item(trAs("以后不再提醒这个值", "Don't ask about this value again")).Chosen() {
			*act = func() { a.pfAllow(it.f.Category, src) }
		}
	}
	mm.Separator()
	mm.Item(tr("加入词典")).Disabled(true)
	for _, cc := range slices.Concat(core.AliasPresetCategories, a.store.Settings().AliasCategories) {
		if mm.Item(tr(cc.Label)).Chosen() {
			code := cc.Code
			*act = func() { a.pfAddFindingAlias(src, code) }
		}
	}
}

// pfItemContext：这一处在第几行、前后写着什么（命中值都遮着）。
func (a *app) pfItemContext(it pfItem) (line int, ctx string) {
	body, start, end := a.pfText(it.note), it.f.Start, it.f.End
	for _, m := range a.pfMarks() {
		if m.id == it.id {
			body, start, end = a.pf.final, m.start, m.end
		}
	}
	line = strings.Count(body[:start], "\n") + 1
	from := strings.LastIndexByte(body[:start], '\n') + 1
	to := len(body)
	if i := strings.IndexByte(body[end:], '\n'); i >= 0 {
		to = end + i
	}
	hide := func(s string) string {
		for _, x := range a.pf.items {
			v := a.pfText(x.note)[x.f.Start:x.f.End]
			s = strings.ReplaceAll(s, v, core.MaskedPreview(v))
		}
		return s
	}
	pre, post := []rune(hide(body[from:start])), []rune(hide(body[end:to]))
	if len(pre) > 6 {
		pre = append([]rune("…"), pre[len(pre)-6:]...)
	}
	if len(post) > 12 {
		post = append(post[:12:12], '…')
	}
	return line, string(pre) + core.MaskedPreview(body[start:end]) + string(post)
}

// ---- 发送选项 ----

func (a *app) pfTmplLabel(st store.Settings) string {
	if a.pendingTmpl == "" {
		return tr("不使用模板")
	}
	for _, sn := range st.PromptSnippets {
		if sn.Text == a.pendingTmpl {
			return snippetLabel(sn)
		}
	}
	return tr("自定义模板")
}

// pfEnterDecision：这次粘贴后到底按不按回车。
func (a *app) pfEnterDecision(prof store.TargetProfile, noEnter bool) (s string, press bool) {
	switch {
	case a.pfRehearsal || noEnter || prof.EnterPolicy == "never":
		return tr("本次不按回车"), false
	case prof.EnterPolicy == "confirm":
		return tr("点击发送即确认，粘贴后按回车"), true
	}
	return tr("本次会按回车"), true
}

// pfOptionsRow：模板、格式、回车平时收成一行，点开才是下拉。
func (a *app) pfOptionsRow(c *ui.Context, k tokens, prof store.TargetProfile, noEnter bool) {
	p := &a.pf
	enter, press := a.pfEnterDecision(prof, noEnter)
	head := []string{a.pfTmplLabel(a.store.Settings()), optLabel(outputModeOpts, a.outputMode(prof))}
	label := strings.Join(append(head, enter), " · ")
	b := ui.Row(c).Gap(4).Margin(-4).Padding(4).Radius(rr(6)).AlignItems(ui.Center).Key("pf-opts").Role(ui.RoleButton).Label(trAs("发送选项", "Send options"))
	if b.Hovered() {
		b.Background(k.hoverBg)
	}
	b.Children(func() {
		ui.Row(c).Grow(1).Basis(0).Children(func() {
			fg := k.muted
			if press {
				fg = k.amberText
			}
			tipOf(c, ui.RichText(c, ui.Span{Text: strings.Join(head, " · ") + " · ", Color: k.fg}, ui.Span{Text: enter, Color: fg}).
				Font(fontSans).FontSize(11).FixedLineHeight(16).SingleLine().Shrink(1), label)
		})
		licon(c, map[bool]string{true: "chevron-up", false: "chevron-down"}[p.optsOpen], 12, k.muted)
	})
	if b.Clicked() {
		p.optsOpen = !p.optsOpen
	}
	if p.optsOpen {
		a.pfSendOptions(c, k, prof, noEnter)
	}
}
