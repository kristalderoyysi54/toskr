//go:build darwin

package macos

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ebitengine/purego"
)

// FusionWebTarget 只保留来源、控件身份和窗口相对位置，不保留页面路径或输入值。
type FusionWebTarget struct {
	Origin, Role, Label, Page string
	X, Y                      float64
}

// 地址栏必须来自浏览器自己的工具栏。仅凭名称无法区分网页内的搜索框。
const FusionAddressBar = "addressBar"

func addressLabel(label string) bool {
	name := strings.ToLower(label)
	return strings.Contains(name, "地址") && strings.Contains(name, "搜索") ||
		strings.Contains(name, "網址") && strings.Contains(name, "搜尋") ||
		strings.Contains(name, "address") && strings.Contains(name, "search")
}

func (t FusionWebTarget) Editable() bool {
	return t.Role == "AXTextArea" || t.Role == "AXTextField" || t.Role == FusionAddressBar
}

// ValidInput 只接受桌面应用的文本框。网页操作仍须通过 Valid 校验来源。
func (t FusionWebTarget) ValidInput() bool {
	return t.Origin == "app" && (t.Role == "AXTextArea" || t.Role == "AXTextField") &&
		t.X >= 0 && t.X < 1 && t.Y >= 0 && t.Y < 1
}

func (t FusionWebTarget) Valid() bool {
	if t.Role == FusionAddressBar && (len(t.Page) != sha256.Size*2 || !addressLabel(t.Label)) {
		return false
	}
	return t.X >= 0 && t.X < 1 && t.Y >= 0 && t.Y < 1 && t.Origin != "" && webOrigin(t.Origin) == t.Origin &&
		(t.Editable() || (t.Role == "AXButton" || t.Role == "AXLink") && strings.TrimSpace(t.Label) != "")
}

func webOrigin(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.Hostname() == "" || strings.HasSuffix(u.Host, ":") {
		return ""
	}
	if port := u.Port(); port != "" {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 {
			return ""
		}
	}
	return u.Scheme + "://" + strings.ToLower(u.Host)
}

var (
	webOnce      sync.Once
	webHit       func(app uintptr, x, y float32, out *uintptr) int32
	webURLType   func() uint
	webURLString func(uintptr) uintptr
)

func loadFusionWeb() {
	loadDraft()
	webOnce.Do(func() {
		purego.RegisterLibFunc(&webHit, ax, "AXUIElementCopyElementAtPosition")
		purego.RegisterLibFunc(&webURLType, cf, "CFURLGetTypeID")
		purego.RegisterLibFunc(&webURLString, cf, "CFURLGetString")
	})
}

func webAddress(el uintptr, key string) string {
	v := copyAttr(el, key)
	if v == 0 {
		return ""
	}
	defer CFRelease(v)
	switch CFGetTypeID(v) {
	case webURLType():
		return goString(webURLString(v))
	case CFStringGetTypeID():
		return goString(v)
	}
	return ""
}

func webLabel(el uintptr) string {
	for _, key := range []string{"AXTitle", "AXDescription", "AXPlaceholderValue", "AXHelp"} {
		if s := strings.TrimSpace(elString(el, key)); s != "" {
			return s
		}
	}
	return ""
}

type fusionTargetKind int

const (
	webControl fusionTargetKind = iota
	webPage
	appInput
)

// 选点时 Toskr 的遮罩可以在前台。执行时必须重新命中同一窗口中的相同控件。
func (kind fusionTargetKind) inspect(pid int32, id uint32, frame Rect, x, y float64, expected *FusionWebTarget, visit func(FusionWebTarget, string, uintptr, uintptr) bool) bool {
	if pid <= 0 || id == 0 || !(x >= 0 && x < 1 && y >= 0 && y < 1 && frame.W > 0 && frame.H > 0) {
		return false
	}
	loadFusionWeb()
	if owner, ok := WindowOwner(id); !ok || owner != pid || !WindowOnScreen(id) || !AXTrusted(false) {
		return false
	}
	app := NewPasteTarget(FrontApp{PID: pid}, id)
	defer app.Close()
	if app.app == 0 {
		return false
	}
	if expected == nil {
		for _, name := range []string{"AXManualAccessibility", "AXEnhancedUserInterface"} {
			key := cfString(name)
			axSetAttr(app.app, key, kCFBooleanTrue)
			CFRelease(key)
		}
	}
	px, py := frame.X+x*frame.W, frame.Y+y*frame.H
	var node uintptr
	if webHit(app.app, float32(px), float32(py), &node) != 0 || node == 0 {
		return false
	}
	t, control := kind.nodeAt(node, id, frame, x, y)
	if kind == webPage {
		if t.Page == "" || t.Origin == "" {
			return false
		}
	} else {
		if control == 0 {
			return false
		}
		defer CFRelease(control)
	}
	bundle := ""
	if expected != nil {
		if t != *expected || !app.Valid() {
			return false
		}
		front, ok := Frontmost()
		if !ok || front.PID != pid {
			return false
		}
		bundle = front.BundleID
	}
	return visit(t, bundle, app.app, control)
}

// 消耗命中节点，返回保留的操作控件。命中图标、文字时向上查找所属控件。
func (kind fusionTargetKind) nodeAt(node uintptr, id uint32, frame Rect, x, y float64) (FusionWebTarget, uintptr) {
	pageOnly := kind == webPage
	px, py := frame.X+x*frame.W, frame.Y+y*frame.H
	t := FusionWebTarget{X: x, Y: y}
	var control uintptr
	seenWeb := false
	until := time.Now().Add(400 * time.Millisecond)
	for depth := 0; node != 0; depth++ {
		defer CFRelease(node)
		if depth >= 48 || time.Now().After(until) {
			return FusionWebTarget{}, 0
		}
		axUIElementSetMessagingTimeout(node, .08)
		if elBool(node, "AXHidden") {
			return FusionWebTarget{}, 0
		}
		role := elString(node, "AXRole")
		switch role {
		case "", "AXMenu", "AXSheet", "AXSecureTextField", "AXSearchField":
			return FusionWebTarget{}, 0
		case "AXToolbar":
			if kind != webControl || seenWeb || t.Role != "AXTextField" || !addressLabel(t.Label) {
				return FusionWebTarget{}, 0
			}
			t.Role = FusionAddressBar
		case "AXTextArea", "AXTextField", "AXButton", "AXLink":
			if !pageOnly && control == 0 {
				r, ok := elFrame(node)
				if !ok || px < r.X || py < r.Y || px >= r.X+r.W || py >= r.Y+r.H || !elBool(node, "AXEnabled") {
					return FusionWebTarget{}, 0
				}
				t.Role = role
				if t.Editable() {
					switch elString(node, "AXSubrole") {
					case "AXSecureTextField", "AXSearchField":
						return FusionWebTarget{}, 0
					}
					if terminalField(node) {
						return FusionWebTarget{}, 0
					}
				}
				if kind == appInput {
					if !t.Editable() || elBool(node, "AXReadOnly") || elBool(node, "AXProtectedContent") {
						return FusionWebTarget{}, 0
					}
					t.Label = elString(node, "AXPlaceholderValue")
				} else {
					t.Label = webLabel(node)
				}
				control = node
			}
		case "AXWebArea":
			if t.Role == FusionAddressBar || !pageOnly && control == 0 {
				return FusionWebTarget{}, 0
			}
			raw := webAddress(node, "AXURL")
			if kind == appInput {
				// Electron 可以使用 app:// 等私有协议。只核对页面摘要，不允许跨嵌套页面。
				if seenWeb {
					return FusionWebTarget{}, 0
				}
				t.Page, seenWeb = raw, true
				break
			}
			origin := webOrigin(raw)
			if raw != "" && origin == "" || seenWeb && (origin == "" || origin != t.Origin) {
				return FusionWebTarget{}, 0
			}
			t.Origin, seenWeb = origin, true
			if raw != "" {
				t.Page = fmt.Sprintf("%x", sha256.Sum256([]byte(raw)))
			}
		case "AXWindow":
			var n uint32
			r, ok := elFrame(node)
			if !ok || !snapSameFrame(frame, r) || axUIElementGetWindow(node, &n) != 0 || n != id {
				return FusionWebTarget{}, 0
			}
			if kind == appInput {
				t.Origin = "app"
				if control == 0 || !t.ValidInput() {
					return FusionWebTarget{}, 0
				}
				doc := webAddress(node, "AXDocument")
				if seenWeb && t.Page == "" && doc == "" {
					return FusionWebTarget{}, 0
				}
				identity := strings.Join([]string{t.Page, doc, elString(control, "AXIdentifier"), elString(control, "AXDOMIdentifier")}, "\x00")
				t.Page = fmt.Sprintf("%x", sha256.Sum256([]byte(identity)))
				return t, CFRetain(control)
			}
			if !seenWeb && t.Role != FusionAddressBar {
				return FusionWebTarget{}, 0
			}
			if doc := webAddress(node, "AXDocument"); doc != "" {
				origin := webOrigin(doc)
				if origin == "" || t.Origin != "" && t.Origin != origin {
					return FusionWebTarget{}, 0
				}
				t.Origin = origin
				if t.Page == "" {
					t.Page = fmt.Sprintf("%x", sha256.Sum256([]byte(doc)))
				}
			}
			if pageOnly {
				return t, 0
			}
			if !t.Valid() {
				return FusionWebTarget{}, 0
			}
			return t, CFRetain(control)
		}
		node = copyAttr(node, "AXParent")
	}
	return FusionWebTarget{}, 0
}

func InspectFusionWeb(pid int32, id uint32, frame Rect, x, y float64) (FusionWebTarget, bool) {
	return webControl.pick(pid, id, frame, x, y)
}

func InspectFusionInput(pid int32, id uint32, frame Rect, x, y float64) (FusionWebTarget, bool) {
	return appInput.pick(pid, id, frame, x, y)
}

func (kind fusionTargetKind) pick(pid int32, id uint32, frame Rect, x, y float64) (FusionWebTarget, bool) {
	var t FusionWebTarget
	// 首次打开辅助功能树时网页节点可能还未就绪。只重试定位，绝不重放操作。
	find := func() bool {
		return kind.inspect(pid, id, frame, x, y, nil, func(match FusionWebTarget, _ string, _, _ uintptr) bool { t = match; return true })
	}
	ok := find()
	for i := 0; i < 2 && !ok; i++ {
		time.Sleep(500 * time.Millisecond)
		ok = find()
	}
	return t, ok
}

func (t FusionWebTarget) revisit(pid int32, id uint32, frame Rect, visit func(FusionWebTarget, string, uintptr, uintptr) bool) bool {
	kind := webControl
	if t.ValidInput() {
		kind = appInput
	} else if !t.Valid() {
		return false
	}
	return kind.inspect(pid, id, frame, t.X, t.Y, &t, visit)
}

func emptyInput(el uintptr) bool {
	value := copyAttr(el, "AXValue")
	if value == 0 {
		return false
	}
	defer CFRelease(value)
	return CFGetTypeID(value) == CFStringGetTypeID() && CFStringGetLength(value) == 0
}

func (t FusionWebTarget) inputValue(el uintptr, bundle string) (string, bool) {
	v := copyAttr(el, "AXValue")
	if v == 0 {
		return "", false
	}
	defer CFRelease(v)
	if CFGetTypeID(v) != CFStringGetTypeID() {
		return "", false
	}
	text := goString(v)
	if text == "\n" && bundle == "com.openai.codex" && t.ValidInput() && t.Role == "AXTextArea" && codexEmptyParagraph(el) {
		return "", true
	}
	return text, true
}

// Codex 的空 ProseMirror 会返回一个换行。仅当它是唯一的空段落，且没有子内容时才接受。
func codexEmptyParagraph(el uintptr) bool {
	if !hasEditorClass(el, "prosemirror") {
		return false
	}
	arr, groups := children(el)
	if arr == 0 {
		return false
	}
	defer CFRelease(arr)
	if len(groups) != 1 || elString(groups[0], "AXRole") != "AXGroup" || !emptyInput(groups[0]) {
		return false
	}
	items, leaves := children(groups[0])
	if items == 0 {
		return false
	}
	defer CFRelease(items)
	return len(leaves) == 0
}

var (
	ErrFusionFieldBusy       = errors.New("输入框已有内容")
	ErrFusionFieldUnreadable = errors.New("无法读取输入框")
	ErrFusionFieldFocus      = errors.New("无法聚焦输入框")
	ErrFusionFieldChanged    = errors.New("输入目标已变化")
)

// 聚焦前先查空，并将同一个控件保留到粘贴后复核。
func (f *FusionWebField) FocusInput(pid int32, id uint32, frame Rect, t FusionWebTarget) error {
	if !t.ValidInput() || f.field != 0 {
		return ErrFusionFieldChanged
	}
	issue := ErrFusionFieldChanged
	ok := t.revisit(pid, id, frame, func(_ FusionWebTarget, bundle string, _, el uintptr) bool {
		value, readable := t.inputValue(el, bundle)
		if !readable {
			issue = ErrFusionFieldUnreadable
			return false
		}
		if value != "" {
			issue = ErrFusionFieldBusy
			return false
		}
		if !focusFusionField(el) {
			issue = ErrFusionFieldFocus
			return false
		}
		f.field = CFRetain(el)
		f.desktop = true
		return true
	})
	if !ok {
		return issue
	}
	return nil
}

func focusFusionField(el uintptr) bool {
	attr := cfString("AXFocused")
	defer CFRelease(attr)
	return axSetAttr(el, attr, kCFBooleanTrue) == 0
}

func (t FusionWebTarget) Click(pid int32, id uint32, frame Rect) bool {
	if t.ValidInput() {
		var field FusionWebField
		defer field.Close()
		return field.FocusInput(pid, id, frame, t) == nil
	}
	return t.revisit(pid, id, frame, func(_ FusionWebTarget, _ string, _, el uintptr) bool {
		if t.Editable() {
			return focusFusionField(el)
		}
		action := cfString("AXPress")
		defer CFRelease(action)
		return axPerformAction(el, action) == 0
	})
}

// FusionWebField 一次粘贴与回车事务始终锁在原输入框。每次发键前必须再次核对。
type FusionWebField struct {
	field    uintptr
	readyPID int32
	desktop  bool
}

func (f *FusionWebField) Value(pid int32, id uint32, frame Rect, t FusionWebTarget) (string, bool) {
	f.readyPID = 0
	var text string
	ok := t.Editable() && t.revisit(pid, id, frame, func(_ FusionWebTarget, bundle string, app, el uintptr) bool {
		focus := copyAttr(app, "AXFocusedUIElement")
		if focus == 0 {
			return false
		}
		defer CFRelease(focus)
		if !draftEqual(focus, el) || f.field != 0 && !draftEqual(f.field, el) {
			return false
		}
		var readable bool
		text, readable = t.inputValue(el, bundle)
		if !readable {
			return false
		}
		if f.field == 0 {
			f.field = CFRetain(el)
		}
		f.readyPID = pid
		f.desktop = t.ValidInput()
		return true
	})
	return text, ok
}

func (f *FusionWebField) Paste(pid int32) {
	if pid > 0 && f.readyPID == pid {
		postToPID(pid, KeyV, FlagCommand)
	}
	f.readyPID = 0
}

// Press 只消费一次对当前焦点输入框的核对。只有显式按键规则可用于桌面控件。
func (f *FusionWebField) Press(pid int32, key string) bool {
	ready := pid > 0 && f.readyPID == pid && f.field != 0
	f.readyPID = 0
	if !ready {
		return false
	}
	switch key {
	case "enter":
		return postToPID(pid, 36, 0)
	case "tab":
		return postToPID(pid, 48, 0)
	case "escape":
		return postToPID(pid, 53, 0)
	}
	return false
}

func (f *FusionWebField) Enter(pid int32) {
	if !f.desktop && pid > 0 && f.readyPID == pid {
		postToPID(pid, 36, 0)
	}
	f.readyPID = 0
}

func (f *FusionWebField) Close() {
	if f.field != 0 {
		CFRelease(f.field)
	}
	*f = FusionWebField{}
}

// 回执出现时原控件可能已消失，但仍须在原窗口、原网址中读取。
func FusionWebPage(pid int32, id uint32, frame, area Rect, target FusionWebTarget) bool {
	page := target.Page
	loadFusionWeb()
	app := NewPasteTarget(FrontApp{PID: pid}, id)
	defer app.Close()
	front, ok := Frontmost()
	if !ok || front.PID != pid || !app.Valid() || page == "" {
		return false
	}
	if target.Role == FusionAddressBar {
		win := app.focusedWindow()
		if win == 0 {
			return false
		}
		defer CFRelease(win)
		return PageMatches(webAddress(win, "AXDocument"), page)
	}
	x, y := area.X+area.W/2, area.Y+area.H/2
	var node uintptr
	if webHit(app.app, float32(frame.X+x*frame.W), float32(frame.Y+y*frame.H), &node) != 0 || node == 0 {
		return false
	}
	current, _ := webPage.nodeAt(node, id, frame, x, y)
	return current.Page == page
}

// 地址栏只接受用户在规则里预先填写的标准网址，不把命中行解释成导航指令。
func WebPageHash(address string) string {
	if webOrigin(address) == "" || strings.ContainsAny(address, "\\ \t\r\n") {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(address)))
}

func PageMatches(address, hash string) bool {
	if hash == "" || address == "" {
		return false
	}
	// Chromium 聚焦前可能省略协议和根路径末尾的斜杠。
	for _, prefix := range []string{"", "https://", "http://"} {
		raw := prefix + address
		if WebPageHash(raw) == hash || raw == webOrigin(raw) && WebPageHash(raw+"/") == hash {
			return true
		}
	}
	return false
}

func (f *FusionWebField) SetAddress(pid int32, value string) bool {
	if f.desktop || f.field == 0 || f.readyPID != pid || WebPageHash(value) == "" {
		return false
	}
	f.readyPID = 0
	key, v := cfString("AXValue"), cfString(value)
	defer CFRelease(key)
	defer CFRelease(v)
	return axSetAttr(f.field, key, v) == 0
}
