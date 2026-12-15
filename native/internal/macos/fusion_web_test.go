//go:build darwin

package macos

import (
	"math"
	"testing"
)

func TestFusionWebTarget(t *testing.T) {
	if got := webOrigin("https://Example.COM:8443/report?secret=123#a"); got != "https://example.com:8443" {
		t.Fatal(got)
	}
	r := FusionWebTarget{Origin: "http://localhost:3000", Role: "AXButton", Label: "提交", X: .5, Y: .3}
	if !r.Valid() || r.Editable() {
		t.Fatal(r)
	}
	for _, v := range []string{"", "javascript:alert(1)", "file:///x", "https://", "https://a?secret=123", "https://a/", "https://a:65536", "http://user:pw@example.com", "https://a@other.example", "https://example.com:abc", "https://a#path"} {
		b := r
		b.Origin = v
		if b.Valid() {
			t.Fatal(v)
		}
	}
	for _, v := range []float64{-1, 1, math.NaN(), math.Inf(1)} {
		b := r
		b.Y = v
		if b.Valid() {
			t.Fatal(v)
		}
	}
	r.Label = " "
	if r.Valid() {
		t.Fatal("匿名按钮不可点击")
	}
	r.Role = "AXTextArea"
	if !r.Valid() || !r.Editable() {
		t.Fatal("允许无标题的普通网页输入区")
	}
	r.Role = "AXSecureTextField"
	if r.Valid() || r.Editable() {
		t.Fatal("禁止安全输入区")
	}
}

// 用 CFString 作为模拟 AX 节点。只替换读取接口，不接触真实网页。
func mockWebNodes(t *testing.T) map[string]map[string]string {
	loadFusionWeb()
	oldGet, oldFrame, oldWindow, oldTimeout := AXUIElementCopyAttributeValue, axValueGetValue, axUIElementGetWindow, axUIElementSetMessagingTimeout
	t.Cleanup(func() {
		AXUIElementCopyAttributeValue, axValueGetValue, axUIElementGetWindow, axUIElementSetMessagingTimeout = oldGet, oldFrame, oldWindow, oldTimeout
	})
	const site = "https://example.test"
	nodes := map[string]map[string]string{
		"文字": {"AXRole": "AXStaticText", "AXParent": "控件"},
		"控件": {"AXRole": "AXButton", "AXParent": "正文", "AXPosition": "控件", "AXSize": "控件", "AXTitle": "继续", "AXEnabled": "true"},
		"正文": {"AXRole": "AXWebArea", "AXURL": site + "/report?a=b", "AXParent": "窗口"},
		"窗口": {"AXRole": "AXWindow", "AXPosition": "窗口", "AXSize": "窗口", "AXDocument": site + "/report"},
	}
	axUIElementSetMessagingTimeout = func(uintptr, float32) int32 { return 0 }
	axUIElementGetWindow = func(_ uintptr, id *uint32) int32 { *id = 7; return 0 }
	AXUIElementCopyAttributeValue = func(el, attr uintptr, out *uintptr) int32 {
		key := goString(attr)
		if key == "AXValue" {
			t.Fatal("定位不应读取输入内容")
		}
		v, ok := nodes[goString(el)][key]
		if !ok {
			return -1
		}
		if v == "true" {
			*out = CFRetain(kCFBooleanTrue)
		} else {
			*out = cfString(v)
		}
		return 0
	}
	axValueGetValue = func(v uintptr, typ int32, out *[2]float64) bool {
		r := Rect{-900, 20, 800, 600}
		if goString(v) == "控件" {
			r = Rect{-550, 280, 100, 80}
		}
		if typ == 1 {
			*out = [2]float64{r.X, r.Y}
		} else {
			*out = [2]float64{r.W, r.H}
		}
		return true
	}
	return nodes
}

func TestFusionWebControl(t *testing.T) {
	const site = "https://example.test"
	nodes := mockWebNodes(t)
	probe := func(ok bool) {
		t.Helper()
		match, el := webControl.nodeAt(cfString("文字"), 7, Rect{-900, 20, 800, 600}, .5, .5)
		if el != 0 {
			defer CFRelease(el)
		}
		if (el != 0) != ok || ok && (match.Origin != site || match.Label != "继续" || goString(el) != "控件") {
			t.Fatalf("匹配目标错误 %+v", match)
		}
	}
	probe(true)
	original, el := webControl.nodeAt(cfString("文字"), 7, Rect{-900, 20, 800, 600}, .5, .5)
	defer CFRelease(el)
	// 提示文字的父级不需要可点击；WebKit 窗口可以不提供 AXDocument。
	doc := nodes["窗口"]["AXDocument"]
	delete(nodes["窗口"], "AXDocument")
	page, control := webPage.nodeAt(cfString("正文"), 7, Rect{-900, 20, 800, 600}, .5, .5)
	if control != 0 || page.Page != original.Page {
		t.Fatal("未核对内容区网址")
	}
	nodes["窗口"]["AXDocument"] = doc
	nodes["正文"]["AXURL"] = site + "/other"
	other, el := webControl.nodeAt(cfString("文字"), 7, Rect{-900, 20, 800, 600}, .5, .5)
	defer CFRelease(el)
	if original.Page == "" || original.Page == other.Page {
		t.Fatal("同网站的不同页面必须可区分")
	}
	nodes["正文"]["AXURL"] = site + "/report?a=b"
	for _, row := range [][3]string{
		{"控件", "AXTitle", ""}, {"控件", "AXEnabled", "false"}, {"控件", "AXParent", "窗口"},
		{"正文", "AXURL", "https://other.example"}, {"正文", "AXRole", "AXToolbar"}, {"正文", "AXHidden", "true"},
		{"窗口", "AXDocument", "https://example.test.evil"},
	} {
		m := nodes[row[0]]
		old := m[row[1]]
		m[row[1]] = row[2]
		probe(false)
		m[row[1]] = old
	}
	nodes["控件"]["AXRole"] = "AXTextField"
	probe(true)
	nodes["控件"]["AXSubrole"] = "AXSecureTextField"
	probe(false)
	nodes["控件"]["AXSubrole"] = "AXSearchField"
	probe(false)
	delete(nodes["控件"], "AXSubrole")
	nodes["控件"]["AXTitle"] = "地址栏和搜索栏"
	within, el := webControl.nodeAt(cfString("控件"), 7, Rect{-900, 20, 800, 600}, .5, .5)
	if el == 0 || within.Role != "AXTextField" {
		t.Fatal("网页内同名控件不能变成地址栏")
	}
	CFRelease(el)
	nodes["正文"]["AXRole"] = "AXToolbar"
	bar, el := webControl.nodeAt(cfString("控件"), 7, Rect{-900, 20, 800, 600}, .5, .5)
	if el == 0 || bar.Role != FusionAddressBar || !bar.Valid() || bar.Page != WebPageHash(doc) {
		t.Fatal("工具栏地址框无法识别", bar)
	}
	CFRelease(el)
	nodes["控件"]["AXTitle"] = "搜索"
	probe(false)
	nodes["控件"]["AXTitle"] = "Address and search bar"
	delete(nodes["窗口"], "AXDocument")
	probe(false)
}

func TestFusionInput(t *testing.T) {
	nodes := mockWebNodes(t)
	nodes["控件"]["AXRole"] = "AXTextArea"
	nodes["控件"]["AXPlaceholderValue"] = "发送消息"
	nodes["正文"]["AXURL"] = "app://chat/123"
	delete(nodes["窗口"], "AXDocument")
	probe := func(ok bool) FusionWebTarget {
		t.Helper()
		match, el := appInput.nodeAt(cfString("文字"), 7, Rect{-900, 20, 800, 600}, .5, .5)
		if el != 0 {
			defer CFRelease(el)
		}
		if ok != (el != 0) || ok && (!match.ValidInput() || match.Valid() || match.Label != "发送消息" || len(match.Page) != 64) {
			t.Fatalf("输入目标错误 %+v, 预期是否匹配 %v", match, ok)
		}
		return match
	}
	original := probe(true)
	nodes["正文"]["AXURL"] = "app://chat/456"
	if probe(true) == original {
		t.Fatal("切换会话后不能命中原目标")
	}
	for _, row := range [][3]string{
		{"控件", "AXRole", "AXButton"}, {"控件", "AXRole", "AXSearchField"}, {"控件", "AXSubrole", "AXSecureTextField"},
		{"控件", "AXSubrole", "AXSearchField"}, {"控件", "AXDescription", "Terminal input"}, {"控件", "AXEnabled", "false"},
		{"控件", "AXReadOnly", "true"}, {"控件", "AXProtectedContent", "true"},
		{"正文", "AXRole", "AXToolbar"}, {"正文", "AXHidden", "true"}, {"正文", "AXURL", ""},
	} {
		m := nodes[row[0]]
		old := m[row[1]]
		m[row[1]] = row[2]
		probe(false)
		m[row[1]] = old
	}
	nodes["控件"]["AXParent"] = "子页面"
	nodes["子页面"] = map[string]string{"AXRole": "AXWebArea", "AXParent": "正文", "AXURL": "https://example.test"}
	probe(false)
	nodes["控件"]["AXParent"] = "窗口"
	nodes["控件"]["AXRole"] = "AXTextField"
	native := probe(true)
	nodes["控件"]["AXIdentifier"] = "other-field"
	if probe(true) == native {
		t.Fatal("同名文本输入框身份变化")
	}
	for _, target := range []FusionWebTarget{
		{Origin: "app", Role: FusionAddressBar}, {Origin: "app", Role: "AXTextField", X: math.NaN()},
		{Origin: "app", Role: "AXTextArea", Y: 1}, {Origin: "https://example.test", Role: "AXTextArea"},
	} {
		if target.ValidInput() {
			t.Fatal("非法输入目标", target)
		}
	}
}

func TestFusionEmptyInput(t *testing.T) {
	loadFusionWeb()
	prev := AXUIElementCopyAttributeValue
	t.Cleanup(func() { AXUIElementCopyAttributeValue = prev })
	for _, value := range []string{"", "草稿", " ", "不可读", "类型不符"} {
		AXUIElementCopyAttributeValue = func(el, attr uintptr, out *uintptr) int32 {
			if goString(attr) != "AXValue" || value == "不可读" {
				return -1
			}
			if value == "类型不符" {
				*out = CFRetain(kCFBooleanTrue)
			} else {
				*out = cfString(value)
			}
			return 0
		}
		if emptyInput(1) != (value == "") {
			t.Fatal("仅可聚焦已核实为空的输入框", value)
		}
	}
}

func TestFusionInputNoReturn(t *testing.T) {
	loadFusionWeb()
	originalPost, originalSet := draftPost, axSetAttr
	t.Cleanup(func() { draftPost, axSetAttr = originalPost, originalSet })
	draftPost = func(int32, uintptr) { t.Fatal("桌面输入框不能按回车") }
	axSetAttr = func(uintptr, uintptr, uintptr) int32 { t.Fatal("桌面输入框不能当作地址栏"); return 0 }
	f := FusionWebField{field: cfString("输入框"), readyPID: 42, desktop: true}
	defer f.Close()
	if f.SetAddress(42, "https://example.test") {
		t.Fatal("桌面输入框不能设置网址")
	}
	f.Enter(42)
	if f.readyPID != 0 {
		t.Fatal("不能保留按键授权")
	}
}

func TestFusionCodexEmptyParagraph(t *testing.T) {
	loadFusionWeb()
	old := AXUIElementCopyAttributeValue
	t.Cleanup(func() { AXUIElementCopyAttributeValue = old })
	field, paragraph, prose, other := cfString("editor"), cfString("paragraph"), cfString("ProseMirror"), cfString("Other")
	for _, v := range []uintptr{field, paragraph, prose, other} {
		defer CFRelease(v)
	}
	one := func(v uintptr) uintptr { return cfArrayCreate(0, &v, 1, 0) }
	classes, unknown, children, leaf := one(prose), one(other), one(paragraph), cfArrayCreate(0, nil, 0, 0)
	for _, v := range []uintptr{classes, unknown, children, leaf} {
		defer CFRelease(v)
	}
	for _, tc := range []struct {
		name, value string
		empty       bool
	}{
		{"空段落", "\n", true}, {"普通空串", "", true}, {"草稿", "请继续", false}, {"尾换行", "请继续\n", false},
		{"空格", " ", false}, {"空格换行", " \n", false}, {"多行", "\n\n", false}, {"零宽", "\u200b", false},
		{"非 Codex", "\n", false}, {"网页", "\n", false}, {"单行框", "\n", false}, {"其他编辑器", "\n", false},
		{"段落有内容", "\n", false}, {"存在子元素", "\n", false}, {"段落不可读", "\n", false}, {"无段落", "\n", false},
		{"无法读取", "\n", false}, {"错误类型", "\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			AXUIElementCopyAttributeValue = func(el, attr uintptr, out *uintptr) int32 {
				switch goString(attr) {
				case "AXValue":
					if el == field {
						if tc.name == "无法读取" {
							return -1
						}
						if tc.name == "错误类型" {
							*out = CFRetain(kCFBooleanTrue)
							return 0
						}
						*out = cfString(tc.value)
					} else if tc.name == "段落有内容" {
						*out = cfString("draft")
					} else {
						*out = cfString("")
					}
				case "AXDOMClassList":
					*out = CFRetain(classes)
					if tc.name == "其他编辑器" {
						CFRelease(*out)
						*out = CFRetain(unknown)
					}
				case "AXRole":
					*out = cfString("AXGroup")
				case "AXChildren":
					if el == field && tc.name != "无段落" || el == paragraph && tc.name == "存在子元素" {
						*out = CFRetain(children)
					} else if tc.name == "段落不可读" {
						return -1
					} else {
						*out = CFRetain(leaf)
					}
				default:
					return -1
				}
				return 0
			}
			bundle := "com.openai.codex"
			target := FusionWebTarget{Origin: "app", Role: "AXTextArea"}
			switch tc.name {
			case "非 Codex":
				bundle = "com.anthropic.claudefordesktop"
			case "网页":
				target.Origin = "https://example.test"
			case "单行框":
				target.Role = "AXTextField"
			}
			got, ok := target.inputValue(field, bundle)
			if (ok && got == "") != tc.empty || ok && !tc.empty && got != tc.value || ok == (tc.name == "无法读取" || tc.name == "错误类型") {
				t.Fatal("空值判断或原文读回错误", ok)
			}
		})
	}
}

func TestFusionFieldExplicitKey(t *testing.T) {
	loadFusionWeb()
	old := draftPost
	t.Cleanup(func() { draftPost = old })
	var events int
	var want int64
	draftPost = func(pid int32, ev uintptr) {
		if pid != 42 || CGEventGetIntegerValueField(ev, fieldKeycode) != want || CGEventGetIntegerValueField(ev, fieldSourceUser) != SynthMarker || CGEventGetFlags(ev) != 0 {
			t.Fatal("错误的进程、按键或合成事件标志")
		}
		events++
	}
	f := FusionWebField{field: cfString("editor"), desktop: true}
	defer f.Close()
	if f.Press(42, "enter") {
		t.Fatal("没有复核不能按键")
	}
	for _, key := range []string{"", "unsupported"} {
		f.readyPID = 42
		if f.Press(42, key) || f.readyPID != 0 {
			t.Fatal("不应允许未设置或未知按键")
		}
	}
	f.readyPID = 42
	if f.Press(41, "enter") || f.readyPID != 0 || events != 0 {
		t.Fatal("不能切换目标进程")
	}
	for key, code := range map[string]int64{"enter": 36, "tab": 48, "escape": 53} {
		f.readyPID, want, events = 42, code, 0
		if !f.Press(42, key) || events != 2 || f.Press(42, key) || events != 2 {
			t.Fatal("一次核对只能派发一对按键事件", key)
		}
	}
}
