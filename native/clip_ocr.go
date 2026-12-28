package main

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// ---- A2 剪贴图片自动识别文字 + 搜索命中时在图上框出位置 ----

// 测试里换成桩：不调 Vision、同步执行。
var (
	ocrLinesFn = macos.OCRLines
	ocrAsync   = func(f func()) { go f() }
)

// ocrSweep：每次数据变化时看一遍剪贴页里的图片——1 小时内新捕获、没模糊、还没识别过的，排进后台识别（同链接卡补抓标题的做法，
// 历史图片不回填）。识别结果存在 Note.OCR，不进正文：标题、搜索、速览用它，发送 / 复制图片的行为不变。
func (a *app) ocrSweep(notes []store.Note) {
	now := a.now()
	for _, n := range notes {
		if n.Section != store.SectionClipboard || n.Kind != "image" || n.ImageFile == "" || n.Blur || n.ImageW <= 0 || n.ImageH <= 0 ||
			(n.OCR != nil && n.OCR.File == n.ImageFile) || now.Sub(n.CreatedAt) > time.Hour {
			continue
		}
		if a.ocrSeen == nil {
			a.ocrSeen = map[string]string{}
		}
		if a.ocrSeen[n.ID] == n.ImageFile {
			continue
		}
		a.ocrSeen[n.ID] = n.ImageFile
		id, file, w, h := n.ID, n.ImageFile, n.ImageW, n.ImageH
		rules := a.scanRules()
		ocrAsync(func() {
			a.ocrMu.Lock()
			defer a.ocrMu.Unlock()
			lines, err := a.ocrImageFile(file, w, h)
			if err != nil {
				diag.Push("剪贴识别文字失败: %v", err)
				return
			}
			if slices.ContainsFunc(core.Scan(joinOCR(lines), rules), func(f core.Finding) bool { return secretCats[f.Category] }) { // 图里有密钥：不留识别文字（记空结果，免得反复识别）；邮箱、手机号这类照留，不然整张图都搜不到
				lines = nil
			}
			if a.store.SetOCR(id, file, lines) {
				diag.Push("剪贴识别文字: %d 行", len(lines))
			}
		})
	}
}

// ocrImageFile：解密到临时文件后逐行识别，位置换成相对图片宽高的 0–1。
func (a *app) ocrImageFile(file string, w, h int) ([]store.TextLine, error) {
	var raw []macos.OCRLine
	var ocrErr error
	if err := a.withTempImage(file, func(p string) { raw, ocrErr = ocrLinesFn(p, w, h) }); err != nil {
		return nil, err
	}
	if ocrErr != nil {
		return nil, ocrErr
	}
	var out []store.TextLine
	for _, l := range raw {
		if t := strings.TrimSpace(l.Text); t != "" {
			out = append(out, store.TextLine{Text: t, X: float32(l.X / float64(w)), Y: float32(l.Y / float64(h)), W: float32(l.W / float64(w)), H: float32(l.H / float64(h))})
		}
	}
	return out, nil
}

func joinOCR(ls []store.TextLine) string {
	parts := make([]string, len(ls))
	for i, l := range ls {
		parts[i] = l.Text
	}
	return strings.Join(parts, "\n")
}

// ocrTitle：图片行 / 速览没有标题与备注时，用识别出的第一行有意义的字（≥ 2 个字）当标题。
func ocrTitle(n store.Note) string {
	for _, l := range n.OCRLines() {
		if len([]rune(l.Text)) >= 2 {
			return preview(l.Text, 40)
		}
	}
	return ""
}

// ocrHitLine：搜索命中识别文字的那一行（行上第二行换成它）。
func ocrHitLine(n store.Note, q string) string {
	if q == "" {
		return ""
	}
	for _, l := range n.OCRLines() {
		if hasHit(l.Text, q) {
			return l.Text
		}
	}
	return ""
}

// ocrBoxes：在速览大图上框出命中搜索词的行。box 是放图的格子（图按 Contain 居中），iw / ih 是图的尺寸。
func ocrBoxes(c *ui.Context, k tokens, n store.Note, q string, bw, bh, iw, ih float32) {
	if q == "" || iw <= 0 || ih <= 0 {
		return
	}
	s := min(bw/iw, bh/ih)
	dw, dh := iw*s, ih*s
	ox, oy := (bw-dw)/2, (bh-dh)/2
	for i, l := range n.OCRLines() {
		if !hasHit(l.Text, q) {
			continue
		}
		ui.Box(c).Absolute().Left(ox+l.X*dw-2).Top(oy+l.Y*dh-2).Size(l.W*dw+4, l.H*dh+4).Radius(3).
			Border(1.5, k.amberBar).Background(k.amberBar.Alpha(0.16)).PassThrough().Key("ocr-hit-" + itoa(i))
	}
}

// cpOCRText：速览里图片下方的识别文字（可滚动、搜索词高亮），带「复制文字」。
func (a *app) cpOCRText(c *ui.Context, k tokens, n store.Note) {
	ls := n.OCRLines()
	if len(ls) == 0 || n.Blur {
		return
	}
	key := "ocr:" + n.ID
	ui.Row(c).Padding(8, 8, 0, 12).Gap(4).AlignItems(ui.Center).Children(func() {
		licon(c, "scan-text", 11, k.muted).Shrink(0)
		text(c, trAs("识别文字", "Recognized text")+" · "+trn("%d 行", len(ls)), 10.5, 14, 500, k.muted).SingleLine()
		ui.Box(c).Grow(1)
		if linkButton(c, k, "cp-ocr-copy-"+n.ID, copyLabel(c, key, tr("复制文字"))) {
			copyBy(c, key, func() {
				core.WriteOwn(a.sys, []macos.Item{{macos.TypeString: []byte(n.OCRText())}}) // 从已有条目取出来的字：不再收成一条新剪贴
				a.saidCopied(tr("已复制识别文字"))
			})
		}
	})
	a.cpScroll(c, k, n, 96, k.card, func() {
		ui.Column(c).Padding(4, 14, 10, 14).Children(func() {
			sweepText(c, highlightText(c, k, n.OCRText(), a.query, 11.5, 17, k.fg).Wrap(), key)
		})
	})
}

func init() {
	for k, v := range map[string]string{
		"识别文字":    "Recognized text",
		"复制文字":    "Copy text",
		"已复制识别文字": "Recognized text copied",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
