package core

import (
	"bytes"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/toskr/native/internal/macos"
)

// pbMu 串行化所有剪贴板事务（捕获 / 发送 / 监听跳过自写），对应 Rust 版 pasteboard::try_claim。
var pbMu sync.Mutex

// ownWrites 记录本应用写入后的 changeCount，剪贴板监听据此跳过自身写入。
var ownWrites = struct {
	sync.Mutex
	counts []int
}{}

func markOwn(n int) {
	ownWrites.Lock()
	ownWrites.counts = append(ownWrites.counts, n)
	if len(ownWrites.counts) > 32 {
		ownWrites.counts = ownWrites.counts[16:]
	}
	ownWrites.Unlock()
}

// WriteOwn 以普通内容写剪贴板（别的剪贴板工具照常能收），并登记为本应用写入，剪贴板监听不再收它。
// 给「自己已经入库、又要放进剪贴板」的写入用：监听器只按前台应用排除自身，浮窗 / 遮罩不激活本应用时前台是别的应用。
func WriteOwn(sys System, items []macos.Item) int {
	n := sys.Write(items, false)
	markOwn(n)
	return n
}

// TryWriteOwn 自动复制遇到正在进行的捕获或投递直接跳过，不打断剪贴板还原。
func TryWriteOwn(sys System, items []macos.Item) bool {
	if !pbMu.TryLock() {
		return false
	}
	defer pbMu.Unlock()
	return WriteOwn(sys, items) >= 0
}

func isOwn(n int) bool {
	ownWrites.Lock()
	defer ownWrites.Unlock()
	return slices.Contains(ownWrites.counts, n) || lateCopy.on && n > lateCopy.after
}

// lateCopy：捕获按下 ⌘C 到还原原剪贴板之间（⌘C 没及时生效时延长到宽限期结束，见 watchLateCopy），
// 剪贴板的任何变化都是这次捕获写的，算本应用写入：监听不收它。
var lateCopy struct {
	on    bool
	after int
}

func setLateCopy(on bool, after int) {
	ownWrites.Lock()
	lateCopy.on, lateCopy.after = on, after
	ownWrites.Unlock()
}

type Captured struct {
	Text, HTML string
	SourceURL  string // 复制来源网页（富文本图片的 Referer / 拒绝 file:// 判据）
	PNG        []byte // 选中的是图片（没有文字时）
	W, H       int
	Source     macos.FrontApp
	Warning    string // 剪贴板未能还原等，提示用户
}

const (
	copyWait      = 350 * time.Millisecond
	lateCopyGrace = 1200 * time.Millisecond // 从按 ⌘C 起算：慢应用迟到的复制在这之内到达就还原、不入库
	copyPoll      = 15 * time.Millisecond
	restoreDelay  = 1500 * time.Millisecond
)

// typeWebCustom：Chromium 系存网页自定义数据的类型。VS Code / Cursor 没选文字时按 ⌘C 会复制整行，并在这里注明是空选区。
const typeWebCustom = "org.chromium.web-custom-data"

var emptySelMark = utf16le(`"isFromEmptySelection":true`)

func utf16le(s string) []byte {
	out := make([]byte, 0, len(s)*2)
	for _, b := range []byte(s) { // 只用于 ASCII
		out = append(out, b, 0)
	}
	return out
}

// Capture 读取前台应用的选中内容：先 AX 直读，再走「⌘C + 剪贴板快照还原」拿富文本；
// AX 报空不可信（部分终端从不填充），照样走剪贴板路径。没有选中内容返回 ok=false。
func Capture(sys System, front macos.FrontApp) (Captured, bool) {
	kind, axText := sys.SelectedText()
	axText = normalize(axText)
	out := Captured{Source: front}
	if !pbMu.TryLock() {
		if kind == macos.SelText && axText != "" {
			out.Text = axText
			return out, true
		}
		return out, false
	}
	held := true
	defer func() {
		if held {
			pbMu.Unlock()
		}
	}()
	original := sys.Snapshot()
	before := sys.ChangeCount()
	setLateCopy(true, before) // 从按 ⌘C 起，剪贴板的变化都是这次捕获的：监听不收（到还原为止）
	sys.PostKey(macos.KeyC, macos.FlagCommand)
	changed := false
	for waited := time.Duration(0); waited < copyWait; waited += copyPoll {
		sys.Sleep(copyPoll)
		if sys.ChangeCount() != before {
			changed = true
			break
		}
	}
	if changed {
		text, html := sys.ReadString()
		out.Text, out.HTML = normalize(text), html
		if r, ok := sys.(interface{ ReadSourceURL() string }); ok && html != "" {
			out.SourceURL = r.ReadSourceURL()
		}
		var copied []macos.Item // 要在还原之前读出来
		if types := sys.Types(); slices.Contains(types, typeWebCustom) ||
			out.Text == "" && (slices.Contains(types, macos.TypePNG) || slices.Contains(types, TypeTIFF)) {
			copied = sys.Snapshot()
		}
		// 还原用户原剪贴板（带临时标记，监听不会把还原当成新复制）
		markOwn(sys.Write(original, true))
		setLateCopy(false, 0)
		if len(copied) > 0 && bytes.Contains(copied[0][typeWebCustom], emptySelMark) {
			return Captured{Source: front}, false // 编辑器自己说没有选中：复制来的是光标所在行
		}
		if out.Text == "" && axText == "" {
			if ev, ok := ClipImage(copied); ok {
				out.PNG, out.W, out.H = ev.PNG, ev.W, ev.H
				return out, true
			}
		}
	} else { // ⌘C 没及时生效：慢应用可能稍后才写，宽限期里守着（锁交给后台，期间别的剪贴板事务排队）
		held = false
		go watchLateCopy(sys, original, before)
	}
	if out.Text == "" {
		out.Text, out.HTML = axText, ""
	}
	if out.Text == "" {
		return out, false
	}
	return out, true
}

// watchLateCopy：宽限期内剪贴板变了（目标应用迟到的复制）就还原用户原剪贴板——不然原剪贴板被覆盖、迟到的内容
// 还会被剪贴板监听收成一条历史。宽限期里用户自己复制的也会被还原（双击修饰键后一秒内另行复制，极少见）。
func watchLateCopy(sys System, original []macos.Item, before int) {
	defer pbMu.Unlock()
	defer setLateCopy(false, 0) // 先于解锁：还原写入已登记为本应用写入
	for waited := copyWait; waited < lateCopyGrace; waited += copyPoll {
		sys.Sleep(copyPoll)
		if sys.ChangeCount() != before {
			markOwn(sys.Write(original, true))
			if OnLateCopy != nil {
				OnLateCopy()
			}
			return
		}
	}
}

// OnLateCopy：迟到的复制被还原时回调（诊断日志用；后台线程）。
var OnLateCopy func()

func normalize(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimRight(s, " \t\n")
	if strings.TrimSpace(s) == "" {
		return ""
	}
	return s
}
