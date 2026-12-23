//go:build darwin

package macos

import (
	"errors"
	"math"
	"strings"
	"sync"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

var visionOnce sync.Once

// OCR 用 Vision 的 VNRecognizeTextRequest 识别图片文字（精确模式 + 语言校正），
// 按行拼接。对应 Rust 版 screenshot/ocr.rs。任意线程可调。
func OCR(path string, languages []string) (string, error) {
	load()
	var loadErr error
	visionOnce.Do(func() {
		_, loadErr = purego.Dlopen("/System/Library/Frameworks/Vision.framework/Vision", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	})
	if loadErr != nil {
		return "", loadErr
	}
	var lines []string
	var err error
	withPool(func() {
		url := class("NSURL").Send(sel("fileURLWithPath:"), nsString(path))
		opts := class("NSDictionary").Send(sel("dictionary"))
		handler := class("VNImageRequestHandler").Send(sel("alloc")).Send(sel("initWithURL:options:"), url, opts)
		defer handler.Send(sel("release"))
		req := class("VNRecognizeTextRequest").Send(sel("alloc")).Send(sel("init"))
		defer req.Send(sel("release"))
		req.Send(sel("setRecognitionLevel:"), 0) // VNRequestTextRecognitionLevelAccurate
		req.Send(sel("setUsesLanguageCorrection:"), true)
		if len(languages) > 0 {
			ids := make([]objc.ID, len(languages))
			for i, l := range languages {
				ids[i] = nsString(l)
			}
			arr := class("NSArray").Send(sel("arrayWithObjects:count:"), unsafe.Pointer(&ids[0]), len(ids))
			req.Send(sel("setRecognitionLanguages:"), arr)
		}
		reqs := class("NSArray").Send(sel("arrayWithObject:"), req)
		var nserr objc.ID
		if !objc.Send[bool](handler, sel("performRequests:error:"), reqs, unsafe.Pointer(&nserr)) {
			err = errors.New("文字识别失败：" + goString(uintptr(nserr.Send(sel("localizedDescription")))))
			return
		}
		results := req.Send(sel("results"))
		n := objc.Send[uint](results, sel("count"))
		for i := range n {
			cands := results.Send(sel("objectAtIndex:"), i).Send(sel("topCandidates:"), 1)
			if objc.Send[uint](cands, sel("count")) == 0 {
				continue
			}
			lines = append(lines, goString(uintptr(cands.Send(sel("firstObject")).Send(sel("string")))))
		}
	})
	return strings.Join(lines, "\n"), err
}

// OCRLine 是一行识别结果，框为图片像素坐标（原点左上）。
type OCRLine struct {
	Text       string
	X, Y, W, H float64
	Runes      [][2]float64 // 每个字的左右边（像素），只有 OCRLinesRunes 给；{0, 0} = 系统没给（空格就没有）
}

// Span：Text[start:end]（字节下标）在图里的左右边。没有逐字的框、或其中有字缺框时给整行——宁可多盖不能漏。
func (l OCRLine) Span(start, end int) (x0, x1 float64) {
	x0, x1 = math.Inf(1), math.Inf(-1)
	i := utf8.RuneCountInString(l.Text[:start])
	for _, r := range l.Text[start:end] {
		switch {
		case i < len(l.Runes) && l.Runes[i] != [2]float64{}:
			x0, x1 = min(x0, l.Runes[i][0]), max(x1, l.Runes[i][1])
		case !unicode.IsSpace(r):
			return l.X, l.X + l.W
		}
		i++
	}
	if x0 > x1 {
		return l.X, l.X + l.W
	}
	return x0, x1
}

// runeBoxes：识别结果里每个字的左右边（归一化）。系统按 UTF-16 区间给框，一个字约 20 微秒。
func runeBoxes(cand objc.ID, s string) [][2]float64 {
	type nsRange struct{ loc, n uint }
	out := make([][2]float64, 0, len(s))
	at := uint(0)
	for _, r := range s {
		n := uint(max(utf16.RuneLen(r), 1))
		var box [2]float64
		var nserr objc.ID
		if o := cand.Send(sel("boundingBoxForRange:error:"), nsRange{at, n}, unsafe.Pointer(&nserr)); o != 0 {
			b := objc.Send[cgRect](o, sel("boundingBox"))
			box = [2]float64{b.X, b.X + b.W}
		}
		out = append(out, box)
		at += n
	}
	return out
}

// OCRLines 同 OCR，但逐行带位置（图内翻译要把译文盖回原处）；w/h 为图片像素尺寸。
// 语言固定简体中文 + 英文（与 Rust ocr.rs 一致）。
func OCRLines(path string, w, h int) ([]OCRLine, error) {
	return ocrTall(path, w, h, false, nil)
}

// OCRLinesRunes 同 OCRLines，另带每个字的左右边：打码要按字的真实位置盖。step 报进度（第几段、共几段），只在图高得要分段时调用。
func OCRLinesRunes(path string, w, h int, step func(i, n int)) ([]OCRLine, error) {
	return ocrTall(path, w, h, true, step)
}

// 系统一次认不全很高的图，还不报错（1600 宽、高 17640 的一行都认不出）：高过 ocrTallH 就分段认，段间重叠 ocrOverlap，
// 重叠要盖住两行大字，跨段的那行在另一段里是完整的。
const (
	ocrTallH   = 2000
	ocrSegH    = 1600
	ocrOverlap = 240
)

// ocrSegments：高 h 的图分成的各段 [上, 下)。
func ocrSegments(h int) (out [][2]int) {
	if h <= ocrTallH {
		return [][2]int{{0, h}}
	}
	for y := 0; ; y += ocrSegH - ocrOverlap {
		if y+ocrSegH >= h {
			return append(out, [2]int{max(0, h-ocrSegH), h})
		}
		out = append(out, [2]int{y, y + ocrSegH})
	}
}

// mergeOCRLines：把下一段（范围 seg）的结果并进来。重叠处两段都认出的同一行只留一份：贴着自己那段边缘的是被切断的，留另一份；都完整时留宽的。
func mergeOCRLines(all, next []OCRLine, prevEnd, segTop int) []OCRLine {
	cut := func(l OCRLine, edge float64) bool { return l.Y <= edge+3 && l.Y+l.H >= edge-3 }
	kept := len(all)
	for _, l := range next {
		dup := false
		for i := 0; i < kept; i++ {
			o := all[i]
			w := min(o.X+o.W, l.X+l.W) - max(o.X, l.X)
			h := min(o.Y+o.H, l.Y+l.H) - max(o.Y, l.Y)
			if w <= 0 || h <= 0 || h < min(o.H, l.H)/2 || w < min(o.W, l.W)/2 {
				continue
			}
			dup = true
			if oCut, lCut := cut(o, float64(prevEnd)), cut(l, float64(segTop)); oCut && !lCut || oCut == lCut && l.W > o.W {
				all[i] = l
			}
			break
		}
		if !dup {
			all = append(all, l)
		}
	}
	return all
}

var (
	cgImageCrop        func(img uintptr, r cgRect) uintptr
	imageSourceFromURL func(url objc.ID, opts uintptr) uintptr
	imageSourceImageAt func(src uintptr, i uintptr, opts uintptr) uintptr
	loadImageIO        = sync.OnceValue(func() error {
		loadScreen()
		purego.RegisterLibFunc(&cgImageCrop, cg, "CGImageCreateWithImageInRect")
		io, err := purego.Dlopen("/System/Library/Frameworks/ImageIO.framework/ImageIO", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err == nil {
			purego.RegisterLibFunc(&imageSourceFromURL, io, "CGImageSourceCreateWithURL")
			purego.RegisterLibFunc(&imageSourceImageAt, io, "CGImageSourceCreateImageAtIndex")
		}
		return err
	})
)

// ocrTall：不高的图一次认完，高的分段认，位置都按整张图算。
func ocrTall(path string, w, h int, runes bool, step func(i, n int)) ([]OCRLine, error) {
	segs := ocrSegments(h)
	if len(segs) == 1 {
		return ocrLines(path, 0, w, h, runes)
	}
	if err := loadImageIO(); err != nil {
		return nil, err
	}
	var img uintptr
	withPool(func() {
		if src := imageSourceFromURL(class("NSURL").Send(sel("fileURLWithPath:"), nsString(path)), 0); src != 0 {
			img = imageSourceImageAt(src, 0, 0)
			CFRelease(src)
		}
	})
	if img == 0 {
		return nil, errors.New("图片读取失败")
	}
	defer CFRelease(img)
	var all []OCRLine
	for i, s := range segs {
		if step != nil {
			step(i+1, len(segs))
		}
		part := cgImageCrop(img, cgRect{Y: float64(s[0]), W: float64(w), H: float64(s[1] - s[0])})
		if part == 0 {
			return nil, errors.New("图片读取失败")
		}
		lines, err := ocrLines("", part, w, s[1]-s[0], runes)
		CFRelease(part)
		if err != nil {
			return nil, err
		}
		for j := range lines {
			lines[j].Y += float64(s[0])
		}
		if i == 0 {
			all = lines
		} else {
			all = mergeOCRLines(all, lines, segs[i-1][1], s[0])
		}
	}
	return all, nil
}

// 融合监听直接传入已遮盖的 CGImage，不经文件或剪贴板。
func ocrLines(path string, img uintptr, w, h int, runes bool) ([]OCRLine, error) {
	load()
	var loadErr error
	visionOnce.Do(func() {
		_, loadErr = purego.Dlopen("/System/Library/Frameworks/Vision.framework/Vision", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	})
	if loadErr != nil {
		return nil, loadErr
	}
	var out []OCRLine
	var err error
	withPool(func() {
		opts := class("NSDictionary").Send(sel("dictionary"))
		handler := class("VNImageRequestHandler").Send(sel("alloc"))
		if img != 0 {
			handler = handler.Send(sel("initWithCGImage:options:"), img, opts)
		} else {
			url := class("NSURL").Send(sel("fileURLWithPath:"), nsString(path))
			handler = handler.Send(sel("initWithURL:options:"), url, opts)
		}
		defer handler.Send(sel("release"))
		req := class("VNRecognizeTextRequest").Send(sel("alloc")).Send(sel("init"))
		defer req.Send(sel("release"))
		req.Send(sel("setRecognitionLevel:"), 0)
		ids := []objc.ID{nsString("zh-Hans"), nsString("en-US")}
		req.Send(sel("setRecognitionLanguages:"), class("NSArray").Send(sel("arrayWithObjects:count:"), unsafe.Pointer(&ids[0]), len(ids)))
		reqs := class("NSArray").Send(sel("arrayWithObject:"), req)
		var nserr objc.ID
		if !objc.Send[bool](handler, sel("performRequests:error:"), reqs, unsafe.Pointer(&nserr)) {
			err = errors.New("文字识别失败：" + goString(uintptr(nserr.Send(sel("localizedDescription")))))
			return
		}
		results := req.Send(sel("results"))
		for i := range objc.Send[uint](results, sel("count")) {
			obs := results.Send(sel("objectAtIndex:"), i)
			cands := obs.Send(sel("topCandidates:"), 1)
			if objc.Send[uint](cands, sel("count")) == 0 {
				continue
			}
			cand := cands.Send(sel("firstObject"))
			s := goString(uintptr(cand.Send(sel("string"))))
			if strings.TrimSpace(s) == "" {
				continue
			}
			b := objc.Send[cgRect](obs, sel("boundingBox")) // 归一化、原点左下
			fw, fh := float64(w), float64(h)
			l := OCRLine{Text: s, X: b.X * fw, Y: (1 - b.Y - b.H) * fh, W: b.W * fw, H: b.H * fh}
			if runes {
				l.Runes = runeBoxes(cand, s)
				for i := range l.Runes {
					l.Runes[i][0] *= fw
					l.Runes[i][1] *= fw
				}
			}
			out = append(out, l)
		}
	})
	return out, err
}

// DetectBarcodes 识别图片里的二维码 / 条码，返回各自的文本内容（去重，保持识别顺序）。
func DetectBarcodes(path string) ([]string, error) {
	load()
	var loadErr error
	visionOnce.Do(func() {
		_, loadErr = purego.Dlopen("/System/Library/Frameworks/Vision.framework/Vision", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	})
	if loadErr != nil {
		return nil, loadErr
	}
	var out []string
	var err error
	withPool(func() {
		url := class("NSURL").Send(sel("fileURLWithPath:"), nsString(path))
		opts := class("NSDictionary").Send(sel("dictionary"))
		handler := class("VNImageRequestHandler").Send(sel("alloc")).Send(sel("initWithURL:options:"), url, opts)
		defer handler.Send(sel("release"))
		req := class("VNDetectBarcodesRequest").Send(sel("alloc")).Send(sel("init"))
		defer req.Send(sel("release"))
		reqs := class("NSArray").Send(sel("arrayWithObject:"), req)
		var nserr objc.ID
		if !objc.Send[bool](handler, sel("performRequests:error:"), reqs, unsafe.Pointer(&nserr)) {
			err = errors.New("二维码识别失败：" + goString(uintptr(nserr.Send(sel("localizedDescription")))))
			return
		}
		results := req.Send(sel("results"))
		for i := range objc.Send[uint](results, sel("count")) {
			p := results.Send(sel("objectAtIndex:"), i).Send(sel("payloadStringValue"))
			if p == 0 {
				continue
			}
			s := strings.TrimSpace(goString(uintptr(p)))
			dup := false
			for _, x := range out {
				dup = dup || x == s
			}
			if s != "" && !dup {
				out = append(out, s)
			}
		}
	})
	return out, err
}
