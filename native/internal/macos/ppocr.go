//go:build darwin

package macos

import (
	"errors"
	"image"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"golang.org/x/image/draw"
)

// PP-OCRv6 Small 的 Core ML 转换把最后的线性层拆到了 head.bin。
// 只加载已校验的模型数据，计算使用系统 Core ML 和 Accelerate。
const (
	ppClasses  = 18710
	ppFeatures = 120
)

type ppPlane struct {
	data                    unsafe.Pointer
	height, width, rowBytes uintptr
}

var ppHalf func(*ppPlane, *ppPlane, uint32) int64
var ppMultiply func(int32, int32, int32, int32, int32, int32, float32, *float32, int32, *float32, int32, float32, *float32, int32)
var loadPP = sync.OnceValue(func() error {
	loadWinCapture()
	if _, err := purego.Dlopen("/System/Library/Frameworks/CoreML.framework/CoreML", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		return err
	}
	lib, err := purego.Dlopen("/System/Library/Frameworks/Accelerate.framework/Accelerate", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return err
	}
	purego.RegisterLibFunc(&ppHalf, lib, "vImageConvert_Planar16FtoPlanarF")
	purego.RegisterLibFunc(&ppMultiply, lib, "cblas_sgemm")
	return nil
})

func ppFloats(p unsafe.Pointer, h, w, stride int) []float32 {
	if p == nil || stride < w {
		return nil
	}
	dst := make([]float32, w*h)
	src := ppPlane{p, uintptr(h), uintptr(w), uintptr(stride * 2)}
	out := ppPlane{unsafe.Pointer(&dst[0]), uintptr(h), uintptr(w), uintptr(w * 4)}
	if ppHalf(&src, &out, 0) != 0 {
		return nil
	}
	return dst
}

type PPReader struct {
	model objc.ID
	chars []string
	head  []float32
}

func OpenPPReader(dir string) (*PPReader, error) {
	if err := loadPP(); err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(filepath.Join(dir, "characters.txt"))
	if err != nil {
		return nil, err
	}
	chars := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	head, err := os.ReadFile(filepath.Join(dir, "head.bin"))
	if err != nil {
		return nil, err
	}
	if len(chars) != ppClasses-2 || len(head) != ppClasses*(ppFeatures+1)*2 {
		return nil, errors.New("PP-OCRv6 数据不完整")
	}
	r := &PPReader{chars: append(chars, " "), head: ppFloats(unsafe.Pointer(&head[0]), 1, len(head)/2, len(head)/2)}
	if len(r.head) == 0 {
		return nil, errors.New("PP-OCRv6 权重读取失败")
	}
	withPool(func() {
		src := class("NSURL").Send(sel("fileURLWithPath:"), nsString(filepath.Join(dir, "rec.mlpackage")))
		compiled := class("MLModel").Send(sel("compileModelAtURL:error:"), src, uintptr(0))
		if compiled == 0 {
			return
		}
		cfg := class("MLModelConfiguration").Send(sel("new"))
		defer cfg.Send(sel("release"))
		cfg.Send(sel("setComputeUnits:"), 3) // CPU 和神经网络引擎
		r.model = class("MLModel").Send(sel("modelWithContentsOfURL:configuration:error:"), compiled, cfg, uintptr(0)).Send(sel("retain"))
		class("NSFileManager").Send(sel("defaultManager")).Send(sel("removeItemAtURL:error:"), compiled, uintptr(0))
	})
	if r.model == 0 {
		return nil, errors.New("Core ML 无法加载此模型")
	}
	runtime.AddCleanup(r, func(m objc.ID) { withPool(func() { m.Send(sel("release")) }) }, r.model)
	return r, nil
}

func (r *PPReader) predict(img *image.RGBA, box image.Rectangle, dark bool) (string, float64) {
	defer runtime.KeepAlive(r)
	w := (box.Dx()*48 + box.Dy() - 1) / box.Dy()
	width := 640
	if w > width {
		width = 1280
	}
	if w < 1 || w > width {
		return "", 0
	}
	scaled := image.NewRGBA(image.Rect(0, 0, w, 48))
	draw.BiLinear.Scale(scaled, scaled.Bounds(), img, box, draw.Src, nil)
	ids := []objc.ID{}
	for _, n := range []int{1, 3, 48, width} {
		ids = append(ids, class("NSNumber").Send(sel("numberWithInt:"), int32(n)))
	}
	shape := class("NSArray").Send(sel("arrayWithObjects:count:"), unsafe.Pointer(&ids[0]), len(ids))
	input := class("MLMultiArray").Send(sel("alloc")).Send(sel("initWithShape:dataType:error:"), shape, 0x10020, uintptr(0))
	if input == 0 {
		return "", 0
	}
	defer input.Send(sel("release"))
	ptr := objc.Send[unsafe.Pointer](input, sel("dataPointer"))
	if ptr == nil {
		return "", 0
	}
	data := unsafe.Slice((*float32)(ptr), width*48*3)
	clear(data)
	for y := range 48 {
		for x := range w {
			pix := scaled.Pix[(y*w+x)*4:]
			for c := range 3 {
				v := float32(pix[2-c])/127.5 - 1
				if dark {
					v = -v
				}
				data[c*width*48+y*width+x] = v
			}
		}
	}
	dict := class("NSDictionary").Send(sel("dictionaryWithObject:forKey:"), input, nsString("x"))
	provider := class("MLDictionaryFeatureProvider").Send(sel("alloc")).Send(sel("initWithDictionary:error:"), dict, uintptr(0))
	if provider == 0 {
		return "", 0
	}
	defer provider.Send(sel("release"))
	output := r.model.Send(sel("predictionFromFeatures:error:"), provider, uintptr(0)).Send(sel("featureValueForName:"), nsString("features")).Send(sel("multiArrayValue"))
	rows := width / 8
	if output == 0 || int(output.Send(sel("dataType"))) != 0x10010 || int(output.Send(sel("count"))) != rows*ppFeatures {
		return "", 0
	}
	optr := objc.Send[unsafe.Pointer](output, sel("dataPointer"))
	stride := int(output.Send(sel("strides")).Send(sel("objectAtIndex:"), 1).Send(sel("integerValue")))
	feat := ppFloats(optr, rows, ppFeatures, stride)
	if feat == nil {
		return "", 0
	}
	scores := make([]float32, rows*ppClasses)
	// 行主序，features × headᵀ，最后 ppClasses 个权重是偏置。
	ppMultiply(101, 111, 112, int32(rows), ppClasses, ppFeatures, 1, &feat[0], ppFeatures, &r.head[0], ppFeatures, 0, &scores[0], ppClasses)
	return r.decode(scores)
}

func (r *PPReader) decode(scores []float32) (string, float64) {
	bias := r.head[ppFeatures*ppClasses:]
	var buf strings.Builder
	var conf float64
	prev, count := 0, 0
	for len(scores) >= ppClasses {
		row := scores[:ppClasses]
		scores = scores[ppClasses:]
		best := 0
		for i := range row {
			row[i] += bias[i]
			if row[i] > row[best] {
				best = i
			}
		}
		emit := best != 0 && best != prev
		prev = best
		if !emit {
			continue
		}
		buf.WriteString(r.chars[best-1])
		var sum float64
		for _, v := range row {
			sum += math.Exp(float64(v - row[best]))
		}
		conf += 1 / sum
		count++
	}
	return strings.TrimSpace(buf.String()), conf / float64(max(1, count))
}

// 大写词中的孤立 0 容易与 O 混淆。只提议独立单词，不改路径、端口或含其他数字的标识。
var ppWordZero = regexp.MustCompile(`(?:^|\s)[\[(]?(?:[A-Z]{3,}0[A-Z]*|[A-Z]{2}0[A-Z]+)[\]):!]*(?:$|\s)`)

func ppAlternative(text string) string {
	if pos := ppWordZero.FindStringIndex(text); pos != nil {
		i := pos[0] + strings.IndexByte(text[pos[0]:pos[1]], '0')
		return text[:i] + "O" + text[i+1:]
	}
	return ""
}

// 仅对纯色底、少行横排文字走轻量识别。复杂布局交回 Vision。
// 输入是遮盖之后的像素，透明区不参与背景统计和行分割。
func ppRows(img *image.RGBA) ([]image.Rectangle, bool) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	if w < 12 || h < 8 || w > 4096 || h > 2048 {
		return nil, false
	}
	var bins [16]int
	lum := func(p []byte) int { return (int(p[0])*3 + int(p[1])*6 + int(p[2])) / 10 }
	total, bg := 0, 0
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i+3] < 240 {
			continue
		}
		k := lum(img.Pix[i:]) >> 4
		bins[k]++
		total++
		if bins[k] > bins[bg] {
			bg = k
		}
	}
	if total < 80 || bins[bg]*2 < total {
		return nil, false
	}
	dark := bg < 8
	var rows []image.Rectangle
	for y := range h {
		l, u, n := w, 0, 0
		for x := range w {
			p := img.Pix[y*img.Stride+4*x:]
			if p[3] < 240 {
				continue
			}
			diff := lum(p) - (bg*16 + 8)
			if dark && diff > 52 || !dark && diff < -52 {
				l = min(l, x)
				u = x + 1
				n++
			}
		}
		if n < 2 {
			continue
		}
		if n*10 > w*9 {
			return nil, false
		}
		line := image.Rect(l, y, u, y+1)
		if i := len(rows) - 1; i >= 0 && y-rows[i].Max.Y < 3 {
			rows[i] = rows[i].Union(line)
		} else {
			rows = append(rows, line)
		}
		if len(rows) > 4 {
			return nil, false
		}
	}
	for _, box := range rows {
		if box.Dy() < 7 || box.Dy() > 100 || box.Dx() < box.Dy() || box.Dx() > box.Dy()*35 {
			return nil, false
		}
	}
	return rows, dark
}

func (r *PPReader) read(img *image.RGBA, threshold float64) []OCRLine {
	boxes, dark := ppRows(img)
	if len(boxes) == 0 {
		return nil
	}
	var out []OCRLine
	withPool(func() {
		w, h := float64(img.Rect.Dx()), float64(img.Rect.Dy())
		for _, box := range boxes {
			crop := box.Inset(-max(2, (box.Dy()+2)/4)).Intersect(img.Rect)
			text, conf := r.predict(img, crop, dark)
			if text == "" || !(conf >= threshold) {
				out = nil
				return
			}
			out = append(out, OCRLine{Text: text, X: float64(box.Min.X) / w, Y: float64(box.Min.Y) / h, W: float64(box.Dx()) / w, H: float64(box.Dy()) / h})
		}
	})
	return out
}
