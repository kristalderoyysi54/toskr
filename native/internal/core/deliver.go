package core

import (
	"errors"
	"slices"
	"time"

	"github.com/toskr/native/internal/macos"
)

var (
	ErrClipboardChanged = errors.New("剪贴板已变化，已停止后续粘贴，请核对目标内容")
	ErrPasteWrite       = errors.New("写入剪贴板失败，已停止粘贴")
	ErrClaudeInput      = errors.New("未能定位 Claude 输入框，请点回对话输入框后重试")
	ErrNoTarget         = errors.New("没有可发送的目标应用")
	ErrTargetFocus      = errors.New("目标应用未能回到前台，已中止发送（未粘贴、未标记完成）")
	ErrTargetExited     = errors.New("发送中止：目标应用已退出（未粘贴、未标记完成）")
	ErrTargetChanged    = errors.New("目标应用已重启（进程身份变化），已中止发送：请切回目标后重新唤出面板")
	ErrEmpty            = errors.New("没有可发送的内容")
	ErrFocusDrift       = errors.New("发送中途目标应用失去前台，已停止后续粘贴（未标记完成）")
	// ErrPrivacyIncomplete 同 Tauri PrivacyIncomplete：隐私检查开着，但文本超出本地扫描上限，无法在发送前复核。
	ErrPrivacyIncomplete = errors.New("发送中止：文本超出本地隐私扫描上限，无法在发送前复核")
)

const (
	focusWait = 900 * time.Millisecond
	focusPoll = 30 * time.Millisecond
	pasteGap  = 60 * time.Millisecond
	// 同 Tauri runtime.pause(180)：目标到前台后再等一会儿，Electron / WebView 类应用要异步把键盘焦点还给输入框，
	// 过早的 ⌘V 会落空（Alma 实测：60ms 时读不到焦点输入框，粘贴丢失）
	activateSettle = 180 * time.Millisecond
	focusReadyWait = 360 * time.Millisecond // 读得到焦点输入框（AX）之前最多再等这么久；读不到的应用（终端等）照常粘贴
	stepGap        = 350 * time.Millisecond // 多段粘贴之间：等目标应用把上一段（尤其图片）落进输入框
	enterGap       = 120 * time.Millisecond // 等目标应用把粘贴内容落进输入框再回车
	verifyWait     = 250 * time.Millisecond
	verifyMore     = 450 * time.Millisecond // 没变化时再等这么久复核一次
)

// Payload 是一次发送的内容：文本，或图片（PNG，同时附文本作回退）。
type Payload struct {
	Text string
	PNG  []byte
	// Steps 非空时按序逐段粘贴（同 Tauri delivery segments）：每段单独写剪贴板再 ⌘V，文字与图片交错；
	// 文字和图片放进同一个剪贴板条目时，目标应用只会取其中一种（能贴图的只贴图），文字就丢了。
	Steps []Step
}

// Step 是一段粘贴：文字或一张图。
type Step struct {
	Text string
	PNG  []byte
}

func (p Payload) steps() []Step {
	if len(p.Steps) > 0 {
		return p.Steps
	}
	return []Step{{p.Text, p.PNG}}
}

func (s Step) item() macos.Item {
	item := macos.Item{}
	if s.Text != "" {
		item[macos.TypeString] = []byte(s.Text)
	}
	if len(s.PNG) > 0 {
		item[macos.TypePNG] = s.PNG
	}
	return item
}

// Options 是发送方案。
type Options struct {
	WindowID  uint32      // 仅在发送给当前融合窗口时指定
	Current   func() bool // 后台核对融合窗口仍为同一扇
	OnStep    func()      // 一次粘贴按键已经发出，不能作为目标已接收的凭据
	Activate  func()      // 代替默认的切到前台：只把键盘交给目标窗口、不置前（拖文字到融合左栏图标）。nil = 默认
	Unkey     func()      // 目标到了前台后、粘贴前调用：键盘还在发送方自己的窗口上时交还给目标（否则 ⌘V 落在发送方）
	Enter     bool        // 粘贴后补回车
	Firewall  bool        // 隐私检查开着：实发文字超出扫描上限即中止（同 Tauri firewall_text_enabled，最后一道闸）
	StartedMs int64       // 目标进程启动时刻（面板唤出时锁定）；非 0 时发送前核对，防 pid 复用 / 目标重启
	// OnClipboard 报告剪贴板还原结果（同 Tauri ClipboardOutcome）：restored | skippedUserChanged | nothingToRestore。
	// 粘贴成功时在后台还原后才回调（另一个 goroutine）。
	OnClipboard func(string)
	// StepGap 多段粘贴之间的等待（0 = 默认 350ms）：网页对话框贴图慢时调大，避免下一段在上一张图落地前粘进去。
	StepGap time.Duration
	// Trace 写诊断日志（逐段粘贴、焦点就绪），nil 不记。
	Trace func(format string, args ...any)
	// ExpectCaret 目标应用以前发送时读到过焦点输入框：这次读不到就报 CheckNoCaret（照常粘贴，不中止）。
	ExpectCaret bool
}

func (o Options) trace(format string, args ...any) {
	if o.Trace != nil {
		o.Trace(format, args...)
	}
}

func (o Options) clip(result string) {
	if o.OnClipboard != nil {
		o.OnClipboard(result)
	}
}

// Check 是粘贴结果核验结论。
type Check string

const (
	CheckVerified  Check = "verified"  // 焦点输入框内容已变化
	CheckUnchanged Check = "unchanged" // 读得到输入框但内容没变：可能没粘进去
	CheckUnknown   Check = "unknown"   // 目标不暴露 AXValue（终端、画布类），无法核验
	CheckNoCaret   Check = "nocaret"   // 该应用以前读得到焦点输入框，这次读不到：多半没有光标，内容可能没粘进去
)

// identity 与 valueReader 是可选能力（真实系统实现，测试替身可不实现）。
type identity interface{ ProcessStartMs(pid int32) int64 }
type valueReader interface{ FocusedValue() (string, bool) }
type pasteWriter interface {
	WritePaste([]macos.Item) (int, bool)
}

// 只在需要锁定窗口或编辑控件时创建。Ready 可在首段前尝试恢复焦点，之后只读核对。
type pasteTarget interface {
	Ready() bool
	Valid() bool
	PostKey(uint16, uint64)
	Close()
}
type targetSystem interface {
	pasteTarget(macos.FrontApp, uint32) pasteTarget
}

// KeyReturn 是回车键的虚拟键码（kVK_Return）。
const KeyReturn = 36

// Deliver 把 text 发回 target：写剪贴板 → 激活目标 → 确认目标在前台 → ⌘V →
// 1.5s 后若剪贴板未被他人改动则还原原内容。目标未就绪必须中止且不粘贴。
func Deliver(sys System, target macos.FrontApp, text string) error {
	_, err := DeliverWith(sys, target, Payload{Text: text}, Options{})
	return err
}

// DeliverWith 同 Deliver，可发图片，带发送方案；返回粘贴结果核验结论。
func DeliverWith(sys System, target macos.FrontApp, p Payload, opt Options) (Check, error) {
	if target.PID == 0 || target.PID == sys.SelfPID() {
		opt.clip("nothingToRestore")
		return CheckUnknown, ErrNoTarget
	}
	steps := slices.DeleteFunc(slices.Clone(p.steps()), func(s Step) bool { return normalize(s.Text) == "" && len(s.PNG) == 0 })
	if len(steps) == 0 {
		opt.clip("nothingToRestore")
		return CheckUnknown, ErrEmpty
	}
	if opt.Firewall { // 按实发总量算：套模板 / 多卡拼接后可能超限，而每张卡单独扫描时都没超
		total := 0
		for _, s := range steps {
			total += len(s.Text)
		}
		if total > maxScanBytes {
			opt.clip("nothingToRestore")
			return CheckUnknown, ErrPrivacyIncomplete
		}
	}
	if id, ok := sys.(identity); ok && opt.StartedMs != 0 {
		if started := id.ProcessStartMs(target.PID); started == 0 { // 进程已不在（同 Tauri TargetReason::TargetExited）
			opt.clip("nothingToRestore")
			return CheckUnknown, ErrTargetExited
		} else if started != opt.StartedMs {
			opt.clip("nothingToRestore")
			return CheckUnknown, ErrTargetChanged
		}
	}
	pbMu.Lock()
	originalCount := sys.ChangeCount()
	written := originalCount
	original := sys.Snapshot()
	owned := false
	stop := func(err error) (Check, error) {
		opt.trace("发送: 已停止 %v", err)
		if owned {
			restoreClipboard(sys, original, originalCount, written, opt, 0)
		} else {
			pbMu.Unlock()
			opt.clip("nothingToRestore")
		}
		return CheckUnknown, err
	}
	current := func() bool { return opt.Current == nil || opt.Current() }
	front := func() bool {
		f, ok := sys.Frontmost()
		return ok && f.PID == target.PID && current()
	}
	if !current() {
		return stop(ErrTargetFocus)
	}
	if opt.Activate != nil {
		opt.Activate()
	} else {
		sys.Activate(target.PID)
	}
	for waited := time.Duration(0); !front(); waited += focusPoll {
		if waited >= focusWait || !current() {
			return stop(ErrTargetFocus)
		}
		sys.Sleep(focusPoll)
	}
	if opt.Unkey != nil {
		opt.Unkey()
	}
	var dest pasteTarget
	post := sys.PostKey
	if host, ok := sys.(targetSystem); ok {
		dest = host.pasteTarget(target, opt.WindowID)
		if dest != nil {
			defer dest.Close()
			post = dest.PostKey
		}
	}
	sys.Sleep(activateSettle)
	if dest != nil {
		until := time.Now().Add(1500 * time.Millisecond)
		for waited := time.Duration(0); ; waited += focusPoll {
			if !front() {
				return stop(ErrTargetFocus)
			}
			if dest.Ready() {
				break
			}
			if waited >= 1500*time.Millisecond || time.Now().After(until) {
				if target.BundleID == macos.ClaudeDesktop {
					return stop(ErrClaudeInput)
				}
				return stop(ErrTargetFocus)
			}
			sys.Sleep(focusPoll)
		}
	}
	vr, canVerify := sys.(valueReader)
	if reader, ok := dest.(valueReader); ok {
		vr, canVerify = reader, true
	}
	before, hasBefore := "", false
	if canVerify {
		for waited := time.Duration(0); ; waited += focusPoll {
			if before, hasBefore = vr.FocusedValue(); hasBefore || waited >= focusReadyWait {
				break
			}
			sys.Sleep(focusPoll)
		}
	}
	opt.trace("发送: 目标就绪 段数=%d 焦点输入框可读=%v 窗口=%d 定向=%v", len(steps), hasBefore, opt.WindowID, dest != nil)
	gap := opt.StepGap
	if gap <= 0 {
		gap = stepGap
	}
	// 不能用前台进程替代键盘焦点。写前、按键前和回车前分别核对，期间不再抢回焦点。
	guard := func(posted int) error {
		if (dest != nil && !dest.Valid()) || !front() {
			if posted == 0 {
				return ErrTargetFocus
			}
			return ErrFocusDrift
		}
		if sys.ChangeCount() != written {
			return ErrClipboardChanged
		}
		return nil
	}
	for i, s := range steps {
		if i > 0 || len(s.PNG) > 0 {
			sys.Sleep(gap)
		}
		if err := guard(i); err != nil {
			return stop(err)
		}
		items := []macos.Item{s.item()}
		if writer, ok := sys.(pasteWriter); ok {
			var success bool
			written, success = writer.WritePaste(items)
			owned = true
			if !success {
				return stop(ErrPasteWrite)
			}
		} else {
			written = sys.Write(items, true)
			owned = written >= 0
			if !owned {
				return stop(ErrPasteWrite)
			}
		}
		markOwn(written)
		sys.Sleep(pasteGap)
		if err := guard(i); err != nil {
			return stop(err)
		}
		post(macos.KeyV, macos.FlagCommand)
		if opt.OnStep != nil {
			opt.OnStep()
		}
		kind := "文字"
		if len(s.PNG) > 0 {
			kind = "图片"
		}
		opt.trace("发送: 第 %d/%d 段（%s）已发出粘贴按键", i+1, len(steps), kind)
	}
	check := CheckUnknown
	if canVerify && !hasBefore && opt.ExpectCaret {
		check = CheckNoCaret
	}
	if hasBefore {
		sys.Sleep(verifyWait)
		if front() && (dest == nil || dest.Valid()) {
			after, ok := vr.FocusedValue()
			if ok && after == before { // 反应慢的应用可能还没显示出来：再等一会儿看一次才下结论
				sys.Sleep(verifyMore)
				after, ok = vr.FocusedValue()
			}
			if ok {
				check = CheckUnchanged
				if after != before {
					check = CheckVerified
				}
			}
		}
	}
	var err error
	if opt.Enter {
		pause := enterGap
		if len(steps[len(steps)-1].PNG) > 0 {
			pause = max(pause, gap)
		}
		sys.Sleep(pause)
		if err = guard(len(steps)); err == nil {
			post(KeyReturn, 0)
		} else {
			opt.trace("发送: 回车前检查未通过，不回车 %v", err)
		}
	}
	go restoreClipboard(sys, original, originalCount, written, opt, restoreDelay)
	return check, err
}

// PasteDraft 只向已在前台的输入框填一段文字，不抢焦点，不排队。写入前和按键前都要核对同一空输入框。
func PasteDraft(sys System, text string, ready func() bool, paste func()) error {
	if !ready() {
		return ErrTargetFocus
	}
	if !pbMu.TryLock() {
		return errors.New("剪贴板正在使用，请稍后再试")
	}
	before := sys.ChangeCount()
	original := sys.Snapshot()
	if sys.ChangeCount() != before {
		pbMu.Unlock()
		return errors.New("剪贴板已变化，请重新确认")
	}
	written := sys.Write([]macos.Item{{macos.TypeString: []byte(text)}}, true)
	markOwn(written)
	sys.Sleep(pasteGap)
	if value, _ := sys.ReadString(); value != text || sys.ChangeCount() != written {
		restoreClipboard(sys, original, before, written, Options{}, 0)
		return errors.New("剪贴板已变化，请重新确认")
	}
	if !ready() || sys.ChangeCount() != written {
		restoreClipboard(sys, original, before, written, Options{}, 0)
		return ErrTargetFocus
	}
	paste()
	go restoreClipboard(sys, original, before, written, Options{}, restoreDelay)
	return nil
}

func restoreClipboard(sys System, original []macos.Item, originalCount, written int, opt Options, delay time.Duration) {
	defer pbMu.Unlock()
	sys.Sleep(delay)
	if sys.ChangeCount() == written { // 期间用户没复制别的，才还原
		n := sys.Write(original, true)
		if n < 0 {
			opt.trace("发送: 原剪贴板还原失败")
			opt.clip("restoreFailed")
			return
		}
		if len(original) > 0 {
			if _, transient := original[0][macos.TypeTransient]; !transient || originalCount > 0 && originalCount == restoredPlain {
				restoredPlain = n
			}
		}
		markOwn(n)
		opt.clip("restored")
	} else {
		opt.clip("skippedUserChanged")
	}
}

// WaitIdle 等待进行中的剪贴板事务结束（测试与退出时用）。
func WaitIdle() { pbMu.Lock(); pbMu.Unlock() }
