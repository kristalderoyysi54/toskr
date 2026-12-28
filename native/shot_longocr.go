package main

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 标注窗「识别文字」：识别当前图（含已画的标注，打过码的地方不再认出字；有裁剪框只认框内），
// 结果停靠在窗口右侧；图上各行有框，点选 / ⇧ 连选 / 拖框只取几行（与截图遮罩的识别面板同一套选行）。
// 复制、存入都不关窗，可接着标注。

const longOCRPanelW = 300.0

// longToggleOCR：顶栏按钮——没开就识别，开着就收起。
func (a *app) longToggleOCR(le *longEditor) {
	d, e := le.d, &le.d.ed
	if e.ocr != nil {
		e.ocr = nil
		return
	}
	e.commitEditing()
	e.tool, e.picked = "", nil
	le.cropping = false
	sel := le.cropRect()
	img := renderShot(d, sel, e.allShapes(), shotFrame{}) // 无边框：与 sel 的像素对齐
	if img == nil {
		return
	}
	o := &shotOCR{busy: true, anchor: -1}
	e.ocr, le.ocrAt = o, sel
	onWin(le.win, func(update func(func())) {
		lines, qr, err := ocrImageCodes(img, true, o.stepper(update))
		update(func() {
			if e.ocr == o {
				o.setResult(lines, qr, err)
			}
		})
	})
}

// longOCRLines：图上的行框层（识别时的范围），未选工具、不在裁剪时接管指针选行。
func (a *app) longOCRLines(c *ui.Context, le *longEditor) {
	d, e, z := le.d, &le.d.ed, le.z
	o := e.ocr
	if o == nil || o.busy || len(o.lines) == 0 || e.tool != "" || le.cropping {
		return
	}
	at := le.ocrAt
	ui.Box(c).Absolute().Left(f32(at.X*z)).Top(f32(at.Y*z)).Size(f32(at.W*z), f32(at.H*z)).Cursor(ui.CursorText).Key("long-ocr-lines").
		Label(tr("识别出的文字行")).
		HandleInput(func(ev ui.InputEvent) bool {
			return o.pickInput(ev, float64(ev.X)/z*d.sx, float64(ev.Y)/z*d.sy)
		}).
		Children(func() { ocrLineBoxes(c, o, z/d.sx, z/d.sy) })
}

// longOCRPanel：右侧停靠的识别结果——标题与行数 → 查找 → 可改的文字 → 选行提示 / 二维码 → 复制（主）与次操作链接。
// 文本框里选了一段时，复制 / 发送 / 存入都只取选中的部分。
func (a *app) longOCRPanel(c *ui.Context, le *longEditor, pal shotPalette) {
	d, e := le.d, &le.d.ed
	o := e.ocr
	k, st := tok(c), stok(c)
	ui.Column(c).Width(longOCRPanelW).Shrink(0).Padding(12).Gap(8).BorderWidth(0, 0, 0, 1).BorderColor(pal.border).Key("long-ocr").Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			licon(c, "scan-text", 14, pal.muted)
			title := tr("识别结果")
			if o.busy {
				title = o.busyTitle()
			}
			text(c, title, 12, 17, 600, pal.fg).SingleLine()
			if n := len(o.lines); !o.busy && n > 0 {
				text(c, trn("%d 行", n), 10, 14, 500, pal.muted).FontFeatures("tnum").Padding(1, 6).Radius(rr(6)).Background(pal.hover).SingleLine()
			}
			ui.Spacer(c)
			x := ui.Box(c).Size(22, 22).Radius(rr(8)).Center().Key("long-ocr-close").Label(tr("关闭识别结果")).Role(ui.RoleButton)
			fg := pal.muted
			if x.Hovered() {
				x.Background(pal.hover)
				fg = pal.fg
			}
			x.Children(func() { licon(c, "x", 12, fg) })
			a.shotTipTarget(c, d, x, tr("关闭 Esc"))
			if x.Clicked() {
				e.ocr = nil
			}
		})
		if e.ocr == nil {
			return
		}
		if !o.busy && len(o.lines) > 1 {
			ocrFindBox(c, o, pal, st)
		}
		ta := ui.TextAreaBase(c, &o.text).Grow(1).Basis(0).Padding(8).Radius(rr(6)).Border(1, pal.border).Background(st.input).
			Font(fontSans).FontSize(12).FixedLineHeight(18).TextColor(pal.fg).ReadOnly(o.busy)
		take, partial := ocrTake(ta, o.text)
		if o.err != "" {
			text(c, o.err, 11, 16, 400, k.amberText)
		}
		a.shotOCRExtras(c, pal, o, tr("在图上点选或拖框，只取其中几行"), a.copyText, openURL)
		empty := strings.TrimSpace(take) == ""
		acts := ui.Column(c).Gap(4)
		if empty {
			acts.Opacity(0.5)
		}
		acts.Children(func() {
			if o.fanOpen {
				a.ocrFanPicker(c, k, pal, o, take, le.origin)
				return
			}
			ui.Row(c).Children(func() {
				label := tr("复制")
				if partial {
					label = trn("复制选中的 %d 字", utf8.RuneCountInString(take))
				}
				if pfButton(c, k, "long-ocr-copy", copyLabel(c, "long-ocr", label), "", true, true) && !empty {
					copyBy(c, "long-ocr", func() { a.copyText(take) })
				}
			})
			ui.Row(c).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
				a.ocrSendLinks(c, k, o, take, empty, le.origin)
				linkSep(c, k)
				if linkButton(c, k, "long-ocr-save", tr("存入「剪贴」")) && !empty {
					a.saveClipText(take, le.origin.front, le.origin.frontID)
				}
				if md, ok := tableFromLines(o.pickedLines()); ok && !partial { // 选中的行排得像表格：复制为 Markdown 表
					linkSep(c, k)
					if linkButton(c, k, "long-ocr-table", copyLabel(c, "long-ocr-table", tr("复制为表格"))) {
						copyBy(c, "long-ocr-table", func() { a.copyText(md) })
					}
				}
			})
		})
	})
}

// ocrSendLinks：「发到 <目标>」文字链（长应用名截短，悬停看全名）+ 右侧 ▾ 选别的目标 / 同时发到几个应用。
// 没有目标时链接写「发回对话」，点它直接展开目标菜单（同详情窗发送钮）。
func (a *app) ocrSendLinks(c *ui.Context, k tokens, o *shotOCR, take string, empty bool, at longOrigin) {
	menu := func(m *ui.Menu) {
		m.Item(tr("发送到…")).Disabled(true)
		if a.sendTargetMenu(m, empty, func() { a.sendOCRText(take, at.front, at.frontID) }) >= 2 {
			m.Separator()
			if m.Item(tr("同时发到…")).Disabled(empty).Chosen() { // 勾 2–3 个应用依次发送，回复可并排对比
				o.fanOpen = true
			}
		}
	}
	label, tip, ready := a.sendLinkLabel()
	ui.Row(c).AlignItems(ui.Center).Children(func() {
		b := ui.Row(c).Padding(2, 2, 2, 6).Radius(rr(6)).Key("long-ocr-send").Role(ui.RoleButton).Label(label)
		col := hoverLink(b, k)
		b.Children(func() { text(c, label, 11, 16, 500, col).SingleLine() })
		tipOf(c, b, tip)
		if !ready {
			b.Menu(menu)
		} else if b.Clicked() && !empty {
			a.sendOCRText(take, at.front, at.frontID)
		}
		v := ui.Box(c).Size(16, 20).Radius(rr(6)).Center().Key("long-ocr-send-more").Role(ui.RoleButton).Label(tr("选择发送目标"))
		vc := hoverLink(v, k)
		v.Children(func() { licon(c, "chevron-down", 11, vc) })
		v.Menu(menu)
	})
}

// sendTargetMenu：列出能发的应用，选了就换成它并 send；返回列了几个。
func (a *app) sendTargetMenu(m *ui.Menu, disabled bool, send func()) int {
	apps := runningTargets()
	for _, app := range apps {
		if m.Item(app.Name).Disabled(disabled).Chosen() {
			if a.adoptTarget(app) {
				send()
			} else {
				a.showHUD("warn", tr("该应用暂不可作为发送目标"))
			}
		}
	}
	if len(apps) == 0 {
		m.Item(tr("暂无其他可用应用")).Disabled(true)
	}
	return len(apps)
}

// sendLinkLabel：「发到 <目标>」与悬停全名；没有目标时 ready = false。
func (a *app) sendLinkLabel() (label, tip string, ready bool) {
	name := a.target.Name
	if a.target.PID == 0 || name == "" {
		return tr("发回对话"), tr("选择发送目标"), false
	}
	short := name
	if rs := []rune(name); len(rs) > 9 {
		short = string(rs[:8]) + "…"
	}
	return fmt.Sprintf(tr("发到 %s"), short), tr("发送到 ") + name, true
}

// ocrFanPicker：识别结果里的「同时发到」——勾应用（最多 3 个，与详情窗同一份勾选），全宽主按钮发出，取消降为文字链接。
func (a *app) ocrFanPicker(c *ui.Context, k tokens, pal shotPalette, o *shotOCR, take string, at longOrigin) {
	apps := runningTargets()
	picked := a.fanPicked(apps)
	ui.Row(c).AlignItems(ui.Center).Children(func() {
		text(c, tr("同时发到"), 12, 17, 600, pal.fg).Grow(1).Basis(0)
		text(c, fmt.Sprintf(tr("已选 %d / %d"), len(picked), fanoutMax), 10, 14, 400, pal.muted).FontFeatures("tnum")
	})
	if len(apps) == 0 {
		text(c, tr("暂无其他可用应用"), 11, 16, 400, pal.muted)
	}
	a.fanAppList(c, k, apps, picked, 180)
	label := tr("至少选 2 个应用")
	if len(picked) >= 2 {
		label = trn("发到 %d 个应用", len(picked))
	}
	go_ := ui.Row(c)
	if len(picked) < 2 {
		go_.Opacity(0.5)
	}
	go_.Children(func() {
		if pfButton(c, k, "ocr-fan-go", label, "", true, true) && len(picked) >= 2 && strings.TrimSpace(take) != "" {
			o.fanOpen = false
			a.startFanout([]store.Note{{FromShot: true, Section: store.SectionClipboard, Text: take, SourceApp: at.front, BundleID: at.frontID}}, picked)
		}
	})
	ui.Row(c).Justify(ui.Center).Children(func() {
		if linkButton(c, k, "ocr-fan-cancel", tr("取消")) {
			o.fanOpen = false
		}
	})
}

// sendOCRText：识别出的文字直接发到当前目标（走同一条投递链路：预检、粘贴、回车策略）；不入库，标注窗不关。
func (a *app) sendOCRText(text, front, frontID string) {
	a.send([]store.Note{{FromShot: true, Section: store.SectionClipboard, Text: text, SourceApp: front, BundleID: frontID}})
}

func init() {
	for k, v := range map[string]string{
		"关闭识别结果": "Close recognized text", "在图上点选或拖框，只取其中几行": "Click or drag on the image to take only some lines",
		"复制选中的 %d 字": "Copy %d selected {char|chars}", "发回对话": "Send back", "发送到当前目标（同 ⌘⏎）": "Send to the current target (as ⌘⏎)",
		"发到 %s": "Send to %s", "选择发送目标": "Choose where to send", "查找，⏎ 下一处": "Find, ⏎ for next", "在识别结果里查找": "Find in recognized text", "无匹配": "No match",
		"识别文字…": "Recognize text…",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
