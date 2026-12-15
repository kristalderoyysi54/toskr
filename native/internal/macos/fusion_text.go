//go:build darwin

package macos

import (
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf16"

	"github.com/ebitengine/purego"
)

// FusionArea 对应一条规则，所有坐标都相对目标窗口。正文仅在本轮读取中使用。
type FusionArea struct {
	Limit, Content          Rect
	Exclude                 []Rect
	SelectionOnly, BlockOCR bool
	Pattern                 *regexp.Regexp
	Word                    FusionWord
	Lines                   []string
}

func (a *FusionArea) contains(r Rect) bool {
	b := a.Limit
	if b.W == 0 {
		return true
	}
	if r.X < b.X || r.Y < b.Y || r.X+r.W > b.X+b.W || r.Y+r.H > b.Y+b.H {
		return false
	}
	for _, x := range a.Exclude {
		if r.X < x.X+x.W && x.X < r.X+r.W && r.Y < x.Y+x.H && x.Y < r.Y+r.H {
			return false
		}
	}
	return true
}

func (a *FusionArea) include(r Rect) {
	b := a.Content
	if b.W == 0 {
		a.Content = r
		return
	}
	x, y := min(b.X, r.X), min(b.Y, r.Y)
	a.Content = Rect{x, y, max(b.X+b.W, r.X+r.W) - x, max(b.Y+b.H, r.Y+r.H) - y}
}

type FusionWord struct {
	Text string
	Box  Rect
}

var (
	fusionWordOnce  sync.Once
	fusionRange     func(int32, *cfRange) uintptr
	fusionCopyRange func(uintptr, uintptr, uintptr, *uintptr) int32
	fusionRect      func(uintptr, int32, *Rect) bool
	fusionValueType func() uint
)

// 正则位置是 UTF-8 字节偏移，辅助功能接口使用 UTF-16 单元。
func fusionWordRange(raw string, p []int) cfRange {
	start := len(raw) - len(strings.TrimLeftFunc(raw, unicode.IsSpace))
	return cfRange{Loc: len(utf16.Encode([]rune(raw[:start+p[0]]))), Len: len(utf16.Encode([]rune(raw[start+p[0] : start+p[1]])))}
}

// 一个静态文本节点可包含整段对话。和规则一样逐行匹配，取末条的第一个词。
func fusionLastWord(pattern *regexp.Regexp, raw string) (string, cfRange) {
	for end := len(raw); end > 0; {
		start := strings.LastIndexByte(raw[:end], '\n') + 1
		line := raw[start:end]
		s := strings.TrimSpace(line)
		if p := pattern.FindStringIndex(s); p != nil && p[0] != p[1] {
			rg := fusionWordRange(line, p)
			rg.Loc += len(utf16.Encode([]rune(raw[:start])))
			return s, rg
		}
		end = start - 1
	}
	return "", cfRange{}
}

// 只在原文节点能返回精确字框时着色。不按字符宽度猜测，也不改原应用选区。
func (a *FusionArea) locate(e uintptr, frame, node Rect, raw string) {
	if a.Pattern == nil || a.Word.Text != "" {
		return
	}
	s, rg := fusionLastWord(a.Pattern, raw)
	if s == "" {
		return
	}
	a.Word.Text = s
	fusionWordOnce.Do(func() {
		purego.RegisterLibFunc(&fusionRange, ax, "AXValueCreate")
		purego.RegisterLibFunc(&fusionCopyRange, ax, "AXUIElementCopyParameterizedAttributeValue")
		purego.RegisterLibFunc(&fusionRect, ax, "AXValueGetValue")
		purego.RegisterLibFunc(&fusionValueType, ax, "AXValueGetTypeID")
	})
	arg := fusionRange(4, &rg)
	if arg == 0 {
		return
	}
	key := cfString("AXBoundsForRange")
	var result uintptr
	rc := fusionCopyRange(e, key, arg, &result)
	CFRelease(key)
	CFRelease(arg)
	if result == 0 {
		return
	}
	var box Rect
	ok := rc == 0 && CFGetTypeID(result) == fusionValueType() && fusionRect(result, 3, &box)
	CFRelease(result)
	if !ok || box.W <= 0 || box.H <= 0 || box.X < node.X-1 || box.Y < node.Y-1 ||
		box.X+box.W > node.X+node.W+1 || box.Y+box.H > node.Y+node.H+1 {
		return
	}
	rel := Rect{(box.X - frame.X) / frame.W, (box.Y - frame.Y) / frame.H, box.W / frame.W, box.H / frame.H}
	if a.contains(rel) {
		a.Word.Box = rel
	}
}

// FusionText 每轮只走一次辅助功能树。先检查每条规则的范围再读文字，
// 框选规则不会借用其他规则的选文，未框选的问答仍只检查正文区。
func FusionText(pid int32, id uint32, expected Rect, prepare bool, areas []FusionArea) (selected string, ok bool) {
	loadWinhost()
	if !AXIsProcessTrustedWithOptions(0) {
		return
	}
	if front, found := Frontmost(); !found || front.PID != pid {
		return
	}
	app := axUIElementCreateApplication(pid)
	if app == 0 {
		return
	}
	defer CFRelease(app)
	axUIElementSetMessagingTimeout(app, axMessagingTimeout)
	win := copyAttr(app, "AXFocusedWindow")
	if win == 0 {
		return
	}
	defer CFRelease(win)
	var n uint32
	if axUIElementGetWindow(win, &n) != 0 || n != id {
		return
	}
	if prepare {
		key := cfString("AXManualAccessibility")
		axSetAttr(app, key, kCFBooleanTrue)
		CFRelease(key)
	}
	remaining, selection := 0, false
	for i := range areas {
		if !areas[i].SelectionOnly {
			remaining++
		}
		selection = selection || areas[i].Limit.W == 0
	}
	focus := copyAttr(app, "AXFocusedUIElement")
	if focus != 0 {
		defer CFRelease(focus)
		if elString(focus, "AXSubrole") == "AXSecureTextField" {
			for i := range areas {
				areas[i].BlockOCR = true
			}
			return
		}
		if selection && !terminalField(focus) {
			selected = elString(focus, "AXSelectedText")
		}
	}
	if remaining == 0 {
		return selected, true
	}
	frame, got := elFrame(win)
	if !got || !snapSameFrame(expected, frame) {
		return "", false
	}
	until := time.Now().Add(430 * time.Millisecond)
	left := 440
	var visit func(uintptr, int)
	visit = func(e uintptr, depth int) {
		if depth > 34 || left <= 0 || time.Now().After(until) {
			return
		}
		left--
		switch elString(e, "AXRole") {
		case "AXTextField", "AXTextArea", "AXButton", "AXToolbar", "AXMenu", "AXListBox", "AXOutline", "AXTabGroup", "AXLink":
			return
		case "AXStaticText":
			r, found := elFrame(e)
			if !found || !rowVisible(r, frame) || r.W <= 0 {
				return
			}
			relative := Rect{(r.X - frame.X) / frame.W, (r.Y - frame.Y) / frame.H, r.W / frame.W, r.H / frame.H}
			var raw, v string
			for i := range areas {
				a := &areas[i]
				if a.SelectionOnly || len(a.Lines) >= 24 || !a.contains(relative) ||
					a.Limit.W == 0 && relative.X+relative.W < .32 {
					continue
				}
				if raw == "" {
					raw = elString(e, "AXValue")
					v = strings.TrimSpace(raw)
					if len(v) == 0 || len(v) > 2400 {
						return
					}
				}
				a.include(relative)
				a.locate(e, frame, r, raw)
				a.Lines = append(a.Lines, v)
				if len(a.Lines) == 24 {
					remaining--
				}
			}
			return
		}
		arr, kids := children(e)
		if arr == 0 {
			return
		}
		defer CFRelease(arr)
		for j := len(kids) - 1; j >= 0 && left > 0 && remaining > 0 && time.Now().Before(until); j-- {
			visit(kids[j], depth+1)
		}
	}
	visit(win, 0)
	if front, found := Frontmost(); !found || front.PID != pid {
		for i := range areas {
			areas[i].BlockOCR = true
		}
		return "", false
	}
	for i := range areas {
		slices.Reverse(areas[i].Lines)
	}
	return selected, true
}
