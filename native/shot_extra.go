package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/ai"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
)

// 遮罩上的识别文字面板与图内翻译（ScreenshotView runOcr / translateInImage / erasePatch）。

type shotOCR struct {
	text string
	busy bool
	step [2]int // 长图分段识别：第几段 / 共几段
	err  string
	// 选行 / 二维码 / 表格（shot_pick.go）
	lines   []macos.OCRLine // 各行文字与框（选区内的图片像素坐标）
	picked  map[int]bool    // 选中的行；空 = 全部
	anchor  int             // ⇧ 连选的起点
	band    [4]float64      // 拖选框（图片像素）：起点 x y、当前 x y
	banding bool
	moved   bool
	qr      []string // 选区里二维码 / 条码的内容
	panelH  float64  // 面板上一帧的高度（避让工具条用）
	// 查找（shot_pick.go）：命中的行全部选中，cur 为当前定位到的那一处
	query   string
	found   []int // 命中的行下标（升序）
	cur     int   // 当前定位到 found 里的第几个
	reveal  bool  // 下一帧把当前那行滚进视野
	fanOpen bool  // 标注窗：「同时发到…」勾选应用的浮层开着
	// 有译文时的三格切换（shot_translate.go）：0 原文 1 译文 2 对照；trans 是原文 → 译文
	mode  int
	trans map[string]string
}

// shotTranslateJob：识别出的行（选区像素坐标）与 AI 逐行译文，等下一帧（有排版上下文）再生成覆盖。
type shotTranslateJob struct {
	lines []macos.OCRLine
	out   []string
	pr    shot.Rect
	sel   shot.Rect
	err   string
	hint  string // 遮罩关掉后弹的引导（缺离线语言包）
}

const (
	shotOCRPanelW    = 320.0
	shotOCRPanelMaxH = 420.0
	shotOCRPanelEstH = 240.0 // 首帧还不知道面板高度时的估值
	strokeDiff       = 40    // 与背景色的最大通道差超过此值视为文字笔画
)

// update：后台结果回到主线程（没有窗口的测试走 headlessMain）。
func (d *shotDisplay) update(fn func()) {
	if d.win != nil {
		d.win.Update(fn)
		return
	}
	headlessMain(fn)
}

// crop：选区按冻结帧像素裁出（不含标注）。
func (d *shotDisplay) crop(sel shot.Rect) (*image.RGBA, shot.Rect) {
	pr := shot.ToPixelRect(sel, d.sx, d.sy, float64(d.pxW), float64(d.pxH))
	if pr.W < 1 || pr.H < 1 || d.img == nil {
		return nil, pr
	}
	sub := d.img.SubImage(image.Rect(int(pr.X), int(pr.Y), int(pr.X+pr.W), int(pr.Y+pr.H))).(*image.RGBA)
	out := image.NewRGBA(image.Rect(0, 0, sub.Rect.Dx(), sub.Rect.Dy()))
	for y := range out.Rect.Dy() {
		copy(out.Pix[y*out.Stride:y*out.Stride+out.Rect.Dx()*4], sub.Pix[y*sub.Stride:])
	}
	return out, pr
}

// ocrImage：Vision 逐行识别（简中 + 英文），框为图片像素坐标。
func ocrImage(img *image.RGBA) ([]macos.OCRLine, error) {
	lines, _, err := ocrImageCodes(img, false, nil)
	return lines, err
}

// ocrImageCodes：同 ocrImage，codes 为 true 时顺带找图里的二维码 / 条码（同一张临时图，不重复编码）。长图分段识别，step 报第几段。
var ocrImageCodes = func(img *image.RGBA, codes bool, step func(i, n int)) ([]macos.OCRLine, []string, error) { // 测试替换
	f, err := os.CreateTemp("", "toskr-ocr-*.png")
	if err != nil {
		return nil, nil, err
	}
	defer os.Remove(f.Name())
	err = (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(f, img)
	f.Close()
	if err != nil {
		return nil, nil, err
	}
	lines, err := macos.OCRLinesRunes(f.Name(), img.Rect.Dx(), img.Rect.Dy(), step)
	var qr []string
	if codes {
		qr, _ = detectBarcodes(f.Name()) // 找不到 / 失败都不影响文字识别
	}
	return lines, qr, err
}

func (a *app) shotRunOCR(c *ui.Context, d *shotDisplay) {
	e := &d.ed
	if e.sel == nil {
		return
	}
	img, _ := d.crop(*e.sel)
	if img == nil {
		return
	}
	e.commitEditing()
	e.tool = ""
	o := &shotOCR{busy: true, anchor: -1}
	e.ocr = o
	go func() {
		lines, qr, err := ocrImageCodes(img, true, o.stepper(d.update))
		d.update(func() {
			if e.ocr == o {
				o.setResult(lines, qr, err)
			}
		})
	}()
}

// stepper：识别进度回到主线程（update），面板标题跟着变。
func (o *shotOCR) stepper(update func(func())) func(i, n int) {
	return func(i, n int) { update(func() { o.step = [2]int{i, n} }) }
}

// busyTitle：「识别中…」，长图写第几段「识别中 3 / 12」。
func (o *shotOCR) busyTitle() string {
	if o.step[1] > 1 {
		return fmt.Sprintf(tr("识别中 %d / %d"), o.step[0], o.step[1])
	}
	return tr("识别中…")
}

// setResult：识别结果回填面板（截图遮罩与标注窗共用）。
func (o *shotOCR) setResult(lines []macos.OCRLine, qr []string, err error) {
	o.busy = false
	if err != nil {
		diag.Push("识别文字失败：%v", err)
		o.err = tr("识别失败")
		return
	}
	texts := make([]string, len(lines))
	for i, l := range lines {
		texts[i] = l.Text
	}
	o.text = strings.Join(texts, "\n")
	o.lines, o.qr = lines, qr
	if strings.TrimSpace(o.text) == "" && len(qr) == 0 {
		o.err = tr("未识别到文字")
	}
}

// shotOCRPanelPlace：识别面板的位置（h 为面板高度）。与选框的间隔同工具条（shotBarGap）：
// 贴选区右侧，放不下换左侧，再放不下进选区内侧右上；与工具条相交时整体让到工具条的另一边。
func shotOCRPanelPlace(s shot.Rect, dW, dH, toolbarTop, toolbarH, h float64) (left, top float64) {
	const g = shotBarGap
	left, top = s.X+s.W+g, s.Y
	if left+shotOCRPanelW > dW {
		left = s.X - g - shotOCRPanelW
		if left < 0 {
			left, top = math.Max(g, s.X+s.W-shotOCRPanelW-g), s.Y+g
		}
	}
	top = math.Min(math.Max(top, g), math.Max(g, dH-h-g))
	tl := s.X + s.W - shotToolbarWEst // 工具条横向范围：贴选区右缘，够不着时贴左（同 shotToolbar）
	if s.X+s.W < shotToolbarWEst {
		tl = 4
	}
	if left < tl+shotToolbarWEst+g && left+shotOCRPanelW > tl-g && top < toolbarTop+toolbarH+g && top+h > toolbarTop-g {
		above, below := toolbarTop-g-h, toolbarTop+toolbarH+g
		okAbove, okBelow := above >= g, below+h <= dH-g
		switch {
		case toolbarTop > s.Y && okAbove, !okBelow && okAbove: // 工具条在选区下方或内侧底部：面板收到工具条上面
			top = above
		case okBelow:
			top = below
		}
	}
	return left, top
}

// shotOCRPanel：识别结果（可改）+ 复制（不入库）/ 存入「剪贴」，两者都结束截图；贴选区右侧，放不下换左侧或内侧。
func (a *app) shotOCRPanel(c *ui.Context, d *shotDisplay, pal shotPalette, toolbarTop, toolbarH float64) {
	e := &d.ed
	o, s := e.ocr, e.sel
	h := o.panelH
	if h == 0 {
		h = shotOCRPanelEstH
	}
	left, top := shotOCRPanelPlace(*s, d.W, d.H, toolbarTop, toolbarH, h)
	st := stok(c)
	panel := ui.Column(c).Absolute().Left(f32(left)).Top(f32(top)).Width(shotOCRPanelW).MaxHeight(shotOCRPanelMaxH).Padding(8).Gap(8).Radius(rr(8)).
		Cursor(ui.CursorDefault).Key("shot-ocr")
	if b := panel.Bounds(); b.H > 0 && float64(b.H) != o.panelH { // 高度变了：记下并再画一帧，按真实高度重新避让
		o.panelH = float64(b.H)
		c.Invalidate()
	}
	noText := !o.busy && len(o.lines) == 0 && strings.TrimSpace(o.text) == ""
	pal.float(panel, shadePop).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			title := tr("识别结果")
			if o.busy {
				title = o.busyTitle()
			}
			text(c, title, 12, 17, 600, pal.fg).SingleLine()
			if n := len(o.lines); !o.busy && n > 0 {
				text(c, trn("%d 行", n), 10, 14, 500, pal.muted).FontFeatures("tnum").Padding(1, 6).Radius(rr(6)).Background(pal.hover).SingleLine()
			}
			ui.Spacer(c)
			o.transSwitch(c, pal, e.translation())
			x := ui.Box(c).Size(20, 20).Radius(rr(8)).Center().Label(tr("关闭")).Role(ui.RoleButton)
			if x.Hovered() {
				x.Background(pal.hover)
			}
			x.Children(func() { licon(c, "x", 12, pal.muted) })
			a.shotTipTarget(c, d, x, tr("关闭 Esc"))
			if x.Clicked() {
				e.ocr = nil
			}
		})
		if e.ocr == nil {
			return
		}
		if noText {
			if len(o.qr) == 0 { // 没认出来：只说结果和下一步
				msg := trAs("这块没有认出文字", "No text found here")
				if o.err != tr("未识别到文字") {
					msg = o.err
				}
				ui.Column(c).Padding(10, 0, 6, 0).Gap(4).AlignItems(ui.Center).Children(func() {
					text(c, msg, 12, 17, 400, pal.muted).SingleLine()
					if linkButton(c, pal.k, "shot-ocr-again", trAs("重新框选", "Select again")) {
						e.clearSel()
					}
				})
				return
			}
			a.shotOCRExtras(c, pal, o, "", a.copyShotText, a.openShotURL)
			return
		}
		if !o.busy && len(o.lines) > 1 {
			ocrFindBox(c, o, pal, st)
		}
		// AutoFocus 只给一次：每帧 Focus 会把焦点从查找框抢回来
		ta := ui.TextAreaBase(c, &o.text).Grow(1).Lines(5, 18).Padding(6).Radius(rr(6)).Border(1, pal.border).Background(st.input).
			Font(fontSans).FontSize(12).FixedLineHeight(17).TextColor(pal.fg).ReadOnly(o.busy).AutoFocus()
		take, partial := ocrTake(ta, o.text)
		a.shotOCRExtras(c, pal, o, tr("在选区里点选或拖框，只取其中几行"), a.copyShotText, a.openShotURL)
		if a.shot == nil || o.busy { // 点二维码结束了截图 / 还没有结果
			return
		}
		empty := strings.TrimSpace(take) == ""
		acts := ui.Column(c).Gap(4)
		if empty {
			acts.Opacity(0.5)
		}
		acts.Children(func() {
			ui.Row(c).Children(func() {
				label := tr("复制")
				if partial { // 文本框里选了一段：复制 / 发送 / 存入只取这段
					label = trn("复制选中的 %d 字", utf8.RuneCountInString(take))
				}
				if pfButton(c, pal.k, "shot-ocr-copy", label, "", true, true) && !empty { // 只复制、不入库；与「存入」一样结束截图，气泡回报
					a.copyShotText(take)
				}
			})
			ui.Row(c).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
				label, _, _ := a.sendLinkLabel()
				if linkButton(c, pal.k, "shot-ocr-send", label) && !empty && a.shot != nil {
					front, id := a.shot.front, a.shot.frontID
					a.endShot(false)
					a.sendOCRText(take, front, id)
				}
				linkSep(c, pal.k)
				if linkButton(c, pal.k, "shot-ocr-save", tr("存入「剪贴」")) && !empty && a.shot != nil {
					a.saveShotText(take)
				}
				if md, ok := tableFromLines(o.pickedLines()); ok && !partial && o.mode == 0 { // 选中的行排得像表格：复制为 Markdown 表
					linkSep(c, pal.k)
					if linkButton(c, pal.k, "shot-ocr-table", tr("复制为表格")) && a.shot != nil {
						a.copyShotText(md)
					}
				}
			})
		})
	})
}

// openShotURL：二维码里的网址——先结束截图，浏览器才不会开在遮罩下面。
func (a *app) openShotURL(u string) {
	a.endShot(false)
	openURL(u)
}

// shotTranslate：图内翻译：识别各行 → 本机系统翻译（不可用时退回 AI）逐行翻译 → 只抹原文笔画、译文盖回原处。再点一次去掉。
func (a *app) shotTranslate(c *ui.Context, d *shotDisplay) {
	e := &d.ed
	if s := e.translation(); s != nil {
		e.trans = s
		e.setHist(shot.CommitShapes(e.hist, replaceShape(e.hist.Shapes, s, nil)))
		return
	}
	if e.sel == nil || e.translating {
		return
	}
	if e.trans != nil && e.transSel == *e.sel { // 刚取消的那份还对得上：不再识别和请求
		e.setHist(shot.PushShape(e.hist, e.trans))
		return
	}
	img, pr := d.crop(*e.sel)
	if img == nil {
		return
	}
	e.commitEditing()
	e.tool = ""
	e.translating = true
	e.translateGen++
	gen, sel := e.translateGen, *e.sel
	st := a.store.Settings()
	cfg := ai.Config{Endpoint: st.AIEndpoint, Model: st.AIModel, Off: !st.AIOn(), Purpose: tr("图内翻译"), Subject: tr("截图选区")}
	go func() {
		job := &shotTranslateJob{pr: pr, sel: sel}
		a.putAIKey(&cfg)
		all, err := ocrImage(img)
		for _, l := range all {
			if strings.TrimSpace(l.Text) != "" {
				job.lines = append(job.lines, l)
			}
		}
		switch {
		case err != nil:
			diag.Push("图内翻译识别失败：%v", err)
			job.err = tr("翻译失败")
		case len(job.lines) == 0:
			job.err = tr("未识别到文字")
		default:
			texts := make([]string, len(job.lines))
			for i, l := range job.lines {
				texts[i] = l.Text
			}
			job.out, job.err, job.hint = translateTexts(cfg, texts)
		}
		d.update(func() {
			if e.translateGen != gen {
				return
			}
			e.translating = false
			e.translated = job
		})
	}()
}

// translateLines：JSON 数组进、同长 JSON 数组出（与 Tauri 主窗口代办的提示词一致）。
func translateLines(cfg ai.Config, texts []string) ([]string, error) {
	target, fallback := "Simplified Chinese", "English"
	if langEN.Load() {
		target, fallback = "English", "Simplified Chinese"
	}
	in, _ := json.Marshal(texts)
	system := "The user message is a JSON array of text lines recognized from a screenshot. Translate each line into " + target +
		"; a line already in " + target + " goes into " + fallback +
		". Keep numbers, code, URLs and product names unchanged. Output only a JSON array of strings with exactly the same length and order."
	out, err := ai.Rewrite(context.Background(), cfg, system, string(in))
	if err != nil {
		return nil, err
	}
	return parseLines(out, len(texts))
}

// parseLines：取回复里的 JSON 字符串数组（容忍代码块包裹），行数须与原文一致。
func parseLines(out string, n int) ([]string, error) {
	out = strings.TrimSpace(out)
	if i, j := strings.Index(out, "["), strings.LastIndex(out, "]"); i >= 0 && j > i {
		out = out[i : j+1]
	}
	var res []string
	if json.Unmarshal([]byte(out), &res) != nil || len(res) != n {
		return nil, errors.New("译文行数不符")
	}
	return res, nil
}

// applyTranslation：在构建期（有排版上下文量字宽）把译文变成图内翻译图形。
func (a *app) applyTranslation(c *ui.Context, d *shotDisplay) {
	e := &d.ed
	job := e.translated
	e.translated = nil
	if job.hint != "" && a.shot != nil {
		a.shot.hint = job.hint
	}
	if job.err != "" {
		e.flash(c, job.err)
	}
	if job.out == nil {
		return
	}
	pad := math.Round(shot.TranslatePad * d.sx)
	var items []shot.TranslatedLine
	for i, l := range job.lines {
		if job.out[i] == l.Text { // 没翻的行留着原图，只记下文字供对照
			items = append(items, shot.TranslatedLine{Text: l.Text, Src: l.Text})
			continue
		}
		patch, bg := erasePatch(d.img, job.pr.X+l.X, job.pr.Y+l.Y, l.W, l.H, pad)
		w, h := l.W/d.sx, l.H/d.sy
		txt := job.out[i]
		items = append(items, shot.TranslatedLine{
			X: job.sel.X + l.X/d.sx, Y: job.sel.Y + l.Y/d.sy, W: w, H: h, Text: txt, Src: l.Text, Patch: patch,
			FG: shot.ContrastText(float64(bg[0]), float64(bg[1]), float64(bg[2])),
			FontSize: shot.FitFontSize(w, h, func(size float64) float64 {
				tw, _ := c.MeasureText(0, ui.Span{Text: txt, Font: shotFont, Size: f32(size), Weight: 500})
				return float64(tw)
			}),
		})
	}
	e.setHist(shot.PushShape(e.hist, &shot.Shape{Kind: shot.Translate, Items: items}))
	e.transSel = job.sel
}

// erasePatch：只抹掉文字笔画：识别框外扩 pad 像素，取外圈亮度中位数的像素色当背景，
// 与背景差异明显的像素（再外扩 1px 吃掉抗锯齿边）换成背景色，其余原样保留。
func erasePatch(src *image.RGBA, x, y, w, h, pad float64) (*image.RGBA, [3]uint8) {
	cw, ch := max(1, int(math.Round(w+pad*2))), max(1, int(math.Round(h+pad*2)))
	ox, oy := int(math.Round(x-pad)), int(math.Round(y-pad))
	out := image.NewRGBA(image.Rect(0, 0, cw, ch))
	for yy := range ch {
		sy := oy + yy
		if sy < 0 || sy >= src.Rect.Dy() {
			continue
		}
		for xx := range cw {
			sx := ox + xx
			if sx < 0 || sx >= src.Rect.Dx() {
				continue
			}
			copy(out.Pix[yy*out.Stride+xx*4:yy*out.Stride+xx*4+4], src.Pix[sy*src.Stride+sx*4:])
		}
	}
	d := out.Pix
	type ring struct {
		l       float64
		r, g, b uint8
	}
	var rs []ring
	for yy := range ch {
		for xx := range cw {
			if yy >= 1 && yy < ch-1 && xx >= 1 && xx < cw-1 {
				continue
			}
			i := yy*out.Stride + xx*4
			rs = append(rs, ring{0.299*float64(d[i]) + 0.587*float64(d[i+1]) + 0.114*float64(d[i+2]), d[i], d[i+1], d[i+2]})
		}
	}
	sort.SliceStable(rs, func(i, j int) bool { return rs[i].l < rs[j].l })
	bg := [3]uint8{255, 255, 255}
	if len(rs) > 0 {
		m := rs[len(rs)/2]
		bg = [3]uint8{m.r, m.g, m.b}
	}
	diff := func(v, b uint8) int { return int(math.Abs(float64(int(v) - int(b)))) }
	stroke := make([]bool, cw*ch)
	for i := range cw * ch {
		k := i * 4
		if max(diff(d[k], bg[0]), diff(d[k+1], bg[1]), diff(d[k+2], bg[2])) > strokeDiff {
			stroke[i] = true
		}
	}
	for yy := range ch {
		for xx := range cw {
			hit := false
			for dy := -1; dy <= 1 && !hit; dy++ {
				for dx := -1; dx <= 1 && !hit; dx++ {
					ny, nx := yy+dy, xx+dx
					hit = ny >= 0 && ny < ch && nx >= 0 && nx < cw && stroke[ny*cw+nx]
				}
			}
			if hit {
				k := yy*out.Stride + xx*4
				d[k], d[k+1], d[k+2] = bg[0], bg[1], bg[2]
			}
		}
	}
	return out, bg
}

// patchBitmap：图内翻译补丁的位图缓存（已入历史的补丁不变）。
func (e *shotEditor) patchBitmap(img *image.RGBA) *ui.Bitmap {
	if bm, ok := e.patches[img]; ok {
		return bm
	}
	if e.patches == nil {
		e.patches = map[*image.RGBA]*ui.Bitmap{}
	}
	bm := ui.NewBitmap(img)
	e.patches[img] = bm
	return bm
}
