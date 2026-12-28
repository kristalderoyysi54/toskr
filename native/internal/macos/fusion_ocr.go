//go:build darwin

package macos

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"image"
	"math"
	"strings"
	"sync"
	"unicode"
	"unsafe"

	"github.com/ebitengine/purego"
)

var (
	ErrFusionScreenPermission = errors.New("未授权屏幕录制")
	errFusionCapture          = errors.New("无法读取指定窗口区域")
	fusionBitmapImage         func(ctx uintptr) uintptr
	fusionClearRect           func(ctx uintptr, r cgRect)
	loadFusionMask            = sync.OnceFunc(func() {
		loadWinCapture()
		purego.RegisterLibFunc(&fusionBitmapImage, cg, "CGBitmapContextCreateImage")
		purego.RegisterLibFunc(&fusionClearRect, cg, "CGContextClearRect")
	})
)

type FusionOCRConfig struct {
	Reader    *PPReader
	Threshold float64
}

// FusionOCRState 只保存遮盖后的像素摘要，不保存截图或识别正文。
type FusionOCRState struct {
	Digest     [32]byte
	DigestOnly bool // 只判断画面变化，不运行文字识别
	Unchanged  bool
	Checked    bool
	Paddle     bool // 此帧实际使用的引擎，回退时也要重建文字基线
}

// 复核时允许两个引擎使用不同的空白和全角标点，保留实际输出的排版。
func ppComparable(text string) string {
	return strings.Map(func(c rune) rune {
		if unicode.IsSpace(c) {
			return -1
		}
		if c >= 0xff01 && c <= 0xff5e {
			return c - 0xfee0
		}
		return c
	}, text)
}

// FusionOCR 仅读取已选的当前窗口，不合成其他窗口。frame 是全局点坐标，
// limit、exclude 和返回的文字框均相对该窗口归一化，左上角为原点。
func FusionOCR(pid int32, id uint32, frame, limit Rect, exclude []Rect, state *FusionOCRState, config FusionOCRConfig) ([]OCRLine, error) {
	crop := fusionCrop(frame, limit)
	if pid <= 0 || id == 0 || crop.W <= 0 || crop.H <= 0 {
		return nil, errFusionCapture
	}
	check := func() error {
		if !ScreenCaptureAllowed() {
			return ErrFusionScreenPermission
		}
		front, ok := Frontmost()
		if ok && front.PID == pid && fusionOCRFront(WindowStack(), pid, id, frame) {
			return nil
		}
		return errFusionCapture
	}
	if err := check(); err != nil {
		return nil, err
	}
	const including, ignoreFraming, bestResolution = 1 << 3, 1 << 0, 1 << 3
	img := cgWindowListCreateImage(cgRect(crop), including, id, ignoreFraming|bestResolution)
	if img == 0 {
		return nil, errFusionCapture
	}
	defer CFRelease(img)
	if err := check(); err != nil {
		return nil, err
	}
	lines, err := fusionRecognize(img, frame, crop, exclude, state, config)
	if err != nil {
		return nil, err
	}
	if err := check(); err != nil {
		return nil, err
	}
	return lines, nil
}

// 即使进程没变，也不能在切到它的另一个窗口后继续识别旧窗。
func fusionOCRFront(stack []StackWin, pid int32, id uint32, frame Rect) bool {
	for _, win := range stack {
		if win.PID == pid && win.Layer == 0 && !win.Tiny() {
			return win.ID == id && win.Frame == frame
		}
	}
	return false
}

func fusionNormalized(r Rect) bool {
	return r.X >= 0 && r.Y >= 0 && r.W > 0 && r.H > 0 && r.X+r.W <= 1+1e-12 && r.Y+r.H <= 1+1e-12
}

// 截取边界向内取整，排除边界向外取整，不让缩放时的小数误差带入框外像素。
func fusionCrop(frame, r Rect) Rect {
	if !fusionNormalized(r) || !(frame.W > 0 && frame.H > 0) {
		return Rect{}
	}
	x, y := math.Ceil(frame.X+r.X*frame.W), math.Ceil(frame.Y+r.Y*frame.H)
	return Rect{x, y, math.Floor(frame.X+(r.X+r.W)*frame.W) - x, math.Floor(frame.Y+(r.Y+r.H)*frame.H) - y}
}

// 受保护的窗口可能只返回全透明图。用小位图检查，保留真实的纯黑或纯白空屏。
func fusionHasPixels(img uintptr) bool {
	loadWinCapture()
	ctx := cgBitmapContextCreate(nil, 8, 8, 8, 32, wcSRGB, 1)
	if ctx == 0 {
		return false
	}
	defer CFRelease(ctx)
	cgContextDrawImage(ctx, cgRect{0, 0, 8, 8}, img)
	pix := unsafe.Slice((*byte)(cgBitmapContextGetData(ctx)), 8*8*4)
	for i := 3; i < len(pix); i += 4 {
		if pix[i] > 0 {
			return true
		}
	}
	return false
}

// 两个引擎共用同一块已遮盖的位图，调用方负责释放上下文。
func fusionMaskedBitmap(img uintptr, box Rect, exclude []Rect, state *FusionOCRState) (bitmap uintptr) {
	state.Unchanged = false
	loadFusionMask()
	pw, ph := cgImageGetWidth(img), cgImageGetHeight(img)
	ctx := cgBitmapContextCreate(nil, pw, ph, 8, pw*4, wcSRGB, 1)
	if ctx == 0 {
		return 0
	}
	defer func() {
		if bitmap == 0 {
			CFRelease(ctx)
		}
	}()
	w, h := float64(pw), float64(ph)
	cgContextDrawImage(ctx, cgRect{0, 0, w, h}, img)
	for _, r := range exclude {
		if !fusionNormalized(r) {
			return 0
		}
		// Core Graphics 以左下为原点，转成截取后位图的实际像素（包括 Retina）。
		x := math.Floor((r.X - box.X) * w / box.W)
		y := math.Floor((r.Y - box.Y) * h / box.H)
		right := math.Ceil((r.X + r.W - box.X) * w / box.W)
		bottom := math.Ceil((r.Y + r.H - box.Y) * h / box.H)
		fusionClearRect(ctx, cgRect{x, h - bottom, right - x, bottom - y})
	}
	// 明确行宽，避免对齐填充字节造成误判。尺寸不同即使字节相同也要重识别。
	hash := sha256.New()
	var size [16]byte
	binary.LittleEndian.PutUint64(size[:8], uint64(pw))
	binary.LittleEndian.PutUint64(size[8:], uint64(ph))
	hash.Write(size[:])
	hash.Write(unsafe.Slice((*byte)(cgBitmapContextGetData(ctx)), pw*ph*4))
	digest := [32]byte(hash.Sum(nil))
	if state.Digest == digest {
		state.Unchanged = true
		return 0
	}
	state.Digest = digest
	return ctx
}

func fusionRecognize(img uintptr, frame, crop Rect, exclude []Rect, state *FusionOCRState, config FusionOCRConfig) ([]OCRLine, error) {
	if !fusionHasPixels(img) {
		return nil, errFusionCapture
	}
	box := Rect{(crop.X - frame.X) / frame.W, (crop.Y - frame.Y) / frame.H, crop.W / frame.W, crop.H / frame.H}
	ctx := fusionMaskedBitmap(img, box, exclude, state)
	if state.Unchanged {
		return nil, nil
	}
	if ctx == 0 {
		return nil, errFusionCapture
	}
	defer CFRelease(ctx)
	if state.DigestOnly {
		return nil, nil
	}
	var lines []OCRLine
	var err error
	if config.Reader != nil {
		w, h := int(cgImageGetWidth(img)), int(cgImageGetHeight(img))
		pixels := unsafe.Slice((*byte)(cgBitmapContextGetData(ctx)), w*h*4)
		lines = config.Reader.read(&image.RGBA{Pix: pixels, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}, config.Threshold)
	}
	state.Paddle = len(lines) > 0
	state.Checked = false
	for _, line := range lines {
		if ppAlternative(line.Text) != "" {
			state.Checked = true
			break
		}
	}
	if !state.Paddle || state.Checked {
		masked := fusionBitmapImage(ctx)
		if masked == 0 {
			return nil, errFusionCapture
		}
		defer CFRelease(masked)
		vision, readErr := ocrLines("", masked, 1, 1, false)
		if !state.Paddle {
			lines, err = vision, readErr
		} else if readErr == nil && len(lines) == len(vision) {
			// 只在同一行其他字符完全一致时更正，保留原空白和行框。
			for i, line := range lines {
				alt := ppAlternative(line.Text)
				if alt != "" && ppComparable(alt) == ppComparable(vision[i].Text) {
					lines[i].Text = alt
				}
			}
		}
	}
	// 两侧文字可能被拼成一行，再检查整行边界。
	area := FusionArea{Limit: box, Exclude: exclude}
	out := lines[:0]
	for _, line := range lines {
		line.X, line.Y = box.X+line.X*box.W, box.Y+line.Y*box.H
		line.W, line.H = line.W*box.W, line.H*box.H
		if area.contains(Rect{line.X, line.Y, line.W, line.H}) {
			out = append(out, line)
		}
	}
	return out, err
}
