package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

const fuseOtty = "io.appmakes.otty"
const ottyCLI = "/Applications/Otty.app/Contents/MacOS/otty-cli"

func ottyWrite(r store.FusionRule) bool { return r.Bundle == fuseOtty && fuseWrites(r.Action) }

var ottyCapture = regexp.MustCompile(`\\[0-9]`)
var ottyID = regexp.MustCompile("^p_[a-zA-Z0-9_-]{1,120}$")

func ottyTarget(t macos.FusionWebTarget) bool {
	return t.Origin == "otty" && t.Role == "pane" && ottyID.MatchString(t.Label) && len(t.Page) == 64
}

// 只通过 stdin 传递已展开的文本。禁止 CLI 二次解释捕获内容中的反斜杠。
func ottyCommand(input string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, ottyCLI, args...)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + os.Getenv("HOME")}
	cmd.Stdin = strings.NewReader(input)
	return cmd.Output()
}

// 各个标签都可能有 active 的窗格，只接受当前前台窗口的实际焦点窗格。
type ottyPaneInfo struct {
	ID         string
	Window     string `json:"window_id"`
	Tab        string `json:"tab_id"`
	Active     bool
	CWD        string
	AgentState string `json:"agent_state"`
	Cols, Rows int
}

func (p ottyPaneInfo) target() macos.FusionWebTarget {
	sum := sha256.Sum256([]byte(p.Window + "\x00" + p.Tab + "\x00" + p.ID))
	return macos.FusionWebTarget{Origin: "otty", Role: "pane", Label: p.ID, Page: fmt.Sprintf("%x", sum)}
}

var currentOttyPane = func(pid int32, window uint32) (macos.FusionWebTarget, bool) {
	p, ok := activeOttyInfo(pid, window)
	if !ok {
		return macos.FusionWebTarget{}, false
	}
	return p.target(), true
}

var activeOttyInfo = func(pid int32, window uint32) (ottyPaneInfo, bool) {
	var zero ottyPaneInfo
	front, ok := macos.Frontmost()
	if !ok || front.BundleID != fuseOtty || front.PID != pid || window == 0 {
		return zero, false
	}
	target := macos.NewPasteTarget(front, window)
	defer target.Close()
	if !target.Valid() {
		return zero, false
	}
	var w struct {
		OK   bool
		Data struct {
			ID      string
			Focused bool
		}
	}
	var p struct {
		OK   bool
		Data ottyPaneInfo
	}
	raw, err := ottyCommand("", "--json", "window", "show")
	if err != nil || json.Unmarshal(raw, &w) != nil || !w.OK || !w.Data.Focused || w.Data.ID == "" {
		return zero, false
	}
	raw, err = ottyCommand("", "--json", "pane", "show")
	if err != nil || json.Unmarshal(raw, &p) != nil || !p.OK || !p.Data.Active || p.Data.Window != w.Data.ID || p.Data.Tab == "" || !ottyID.MatchString(p.Data.ID) || !target.Valid() {
		return zero, false
	}
	return p.Data, true
}

func ottyPaneKey(t macos.FusionWebTarget) string { return "otty:" + t.Label + ":" + t.Page }

func ottyPaneTarget(key string) macos.FusionWebTarget {
	rest, ok := strings.CutPrefix(key, "otty:")
	id, page, valid := strings.Cut(rest, ":")
	if !ok || !valid {
		return macos.FusionWebTarget{}
	}
	return macos.FusionWebTarget{Origin: "otty", Role: "pane", Label: id, Page: page}
}

// 只读取已确认的窗格当前可见内容，绝不回退到焦点窗格或历史。
var captureOttyScreen = func(id string) (string, error) {
	raw, err := ottyCommand("", "pane", "capture", "--pane", id, "--scope", "viewport", "--trim")
	if err != nil {
		return "", fmt.Errorf("%s", trAs("无法读取 Otty 当前屏，请重新核对窗格", "Cannot read the Otty viewport. Check the pane."))
	}
	return string(raw), nil
}

var writeOttyPane = func(id, text string) error {
	_, err := ottyCommand(text, "pane", "send-text", "--pane", id, "--stdin", "--no-escape", "--raw-newlines")
	return err
}

func performOtty(slot fuseDock, rule store.FusionRule, value string, current func() bool) (bool, string) {
	blocked := trAs("Otty 窗格已切换或不可用，未写入", "Otty pane unavailable or changed. Nothing typed.")
	expected := macos.FusionWebTarget(rule.Web)
	if slot.Bundle != fuseOtty || !ottyWrite(rule) || !ottyTarget(expected) || value == "" || !current() {
		return false, blocked
	}
	now, ok := currentOttyPane(slot.PID, slot.ID)
	if !ok || now != expected || !current() {
		return false, blocked
	}
	if strings.IndexFunc(value, ottyControl) >= 0 || !validFuseKey(rule) {
		return false, blocked
	}
	switch rule.AfterKey {
	case "enter":
		value += "\r"
	case "tab":
		value += "\t"
	case "escape":
		value += "\x1b"
	}
	if err := writeOttyPane(expected.Label, value); err != nil {
		if e, ok := err.(*exec.ExitError); ok && strings.Contains(string(e.Stderr), "ipc-allow-send-keys") {
			return false, trAs("Otty 未开放写入，请检查 ipc-allow-send-keys", "Otty input disabled. Check ipc-allow-send-keys.")
		}
		return false, trAs("无法确认 Otty 写入结果，已停止，不重试", "Could not verify delivery to Otty. Stopped without retrying.")
	}
	if rule.AfterKey != "" {
		return true, trAs("已向 Otty 写入并按", "Typed in Otty and pressed ") + fuseKeyLabel(rule.AfterKey)
	}
	return true, trAs("已向 Otty 写入，未回车", "Typed in Otty without Return")
}

func ottyControl(c rune) bool { return unicode.IsControl(c) || c == '\u2028' || c == '\u2029' }

// 回显只对照实际写入的正文，避免短回答 y 误过滤 ready。
func ottyEcho(line, value string) bool {
	value = strings.TrimSpace(value)
	prefix, ok := strings.CutSuffix(strings.TrimSpace(line), value)
	return value != "" && ok && (prefix == "" || strings.TrimRight(prefix, " :：>$#%❯") != prefix)
}

func (a *app) fuseReuseOttyPane(r *store.FusionRule) {
	if directTerminal(*r) && ottyWrite(*r) {
		r.Web = store.FusionWebTarget(ottyPaneTarget(r.Pane))
		return
	}
	if !ottyWrite(*r) || r.Web.Role != "" {
		return
	}
	for _, s := range a.fuse.tools.plan {
		if ottyWrite(*s.rule) && ottyTarget(macos.FusionWebTarget(s.rule.Web)) {
			r.Web = s.rule.Web
			return
		}
	}
}

func (a *app) bindOtty(r *store.FusionRule) {
	f := a.fuse
	t, slot := &f.tools, f.cur
	if t.checking != nil || t.edit != r || slot.Bundle != fuseOtty || !ottyWrite(*r) {
		return
	}
	if !f.canMark() || slices.Contains(a.store.Settings().ExcludedApps, slot.Bundle) {
		a.showHUD("warn", trAs("请检查捕获权限并等窗口停稳", "Check capture permissions and wait for the window"))
		return
	}
	t.checking = &fuseRegionPick{draft: r, frame: f.markBounds(), awaitOtty: true}
	t.webIssue, t.feedback = "", ""
	if a.panel != nil && !a.panel.IsFocused() {
		a.panel.Focus()
	}
	a.fuseToolsRepaint()
}

// 右栏点击会拿走键盘。等用户直接点入终端，利用面板失焦核对该窗格，不模拟点击。
func (a *app) pickOttyPane(q *fuseRegionPick) {
	f := a.fuse
	t, slot, r := &f.tools, f.cur, q.draft
	q.awaitOtty = false
	pt := fuseCursor()
	x, y := float64(pt.X)-q.frame.X, float64(pt.Y)-q.frame.Y
	if !f.canMark() || f.markBounds() != q.frame || x < 0 || y < 0 || x >= q.frame.W || y >= q.frame.H || t.edit != r || !ottyWrite(*r) || slot.Bundle != fuseOtty {
		t.checking = nil
		a.showHUD("info", trAs("未选择窗格，请点击融合中的 Otty 文字区", "Click inside the fused Otty pane"))
		a.fuseToolsRepaint()
		return
	}
	pid, id := slot.PID, slot.ID
	a.fuseToolsRepaint()
	fuseAsync(func() {
		var target macos.FusionWebTarget
		var ok bool
		// Otty 收到点击后，焦点和 CLI 的 active 状态可能晚一拍。
		for attempt := 0; attempt < 3; attempt++ {
			a.sys.Sleep(100 * time.Millisecond)
			target, ok = currentOttyPane(pid, id)
			if ok {
				break
			}
		}
		a.onMain(func() {
			if a.fuse != f || t.checking != q {
				return
			}
			t.checking = nil
			defer a.fuseToolsRepaint()
			if t.edit != r || f.cur != slot || slot.ID != id || slot.PID != pid || !ottyWrite(*r) || !t.visible || !f.open || slices.Contains(a.store.Settings().ExcludedApps, slot.Bundle) {
				return
			}
			if !ok || !ottyTarget(target) || !f.canMark() || f.markBounds() != q.frame {
				// 重新选取失败后，不能因切换步骤而静默启用旧目标。
				r.Web = store.FusionWebTarget{}
				t.webIssue = trAs("未核对到窗格。请重新选择，点击终端文字区后稍候。", "Pane not verified. Select again, click the terminal text area and wait.")
				if _, err := os.Stat(ottyCLI); os.IsNotExist(err) {
					t.webIssue = trAs("未找到 Otty CLI，请安装含 CLI 的 Otty。", "Otty CLI missing. Install Otty with its CLI.")
				}
				return
			}
			r.Web = store.FusionWebTarget(target)
			for _, step := range t.plan {
				if ottyWrite(*step.rule) {
					step.rule.Web = r.Web
				}
			}
			a.showHUD("ok", trAs("已绑定 Otty 窗格 ", "Otty pane bound ")+ottyPaneLabel(target.Label))
		})
	})
}

func (a *app) fuseSafeAction(r store.FusionRule, value string) (string, string) {
	if fuseFill(r.Action) {
		if len(value) > fuseTextLimit {
			return "", trAs("填入内容过长，已停止", "Text too long to fill")
		}
		if ottyWrite(r) && strings.IndexFunc(value, ottyControl) >= 0 {
			return "", trAs("终端文本包含换行或控制字符，未写入", "Terminal line breaks and control characters blocked")
		}
	}
	safe, issue := a.fuseDraftText(value)
	if ottyWrite(r) && issue == "" && safe != value {
		return "", trAs("终端文本经隐私处理后有变化，已停止", "Privacy filtering changed the text. Stopped.")
	}
	return safe, issue
}

func ottyPaneLabel(id string) string {
	return "…" + id[max(0, len(id)-7):]
}

func (a *app) ottyTargetEditor(c *ui.Context, k tokens, r *store.FusionRule) {
	t := &a.fuse.tools
	if !directTerminal(*r) {
		icon, ink, label, action := "text-cursor-input", k.muted, trAs("写入窗格 · 未绑定", "No input pane"), trAs("选择", "Choose")
		if t.checking != nil {
			icon, ink, action = "mouse-pointer-click", fuseBlue(k), ""
			label = trAs("正在核对 Otty 窗格…", "Checking Otty pane…")
			if t.checking.awaitOtty {
				label = trAs("在左侧点一下要写入的文字区", "Click the target terminal text area")
			}
		} else if ottyTarget(macos.FusionWebTarget(r.Web)) {
			icon, ink, label, action = "circle-check", k.ok, fuseTargetName(*r), trAs("重新绑定", "Rebind")
		}
		row := ui.Row(c).FillWidth().Height(32).AlignItems(ui.Center).Gap(6).Padding(0, 8).Radius(rr(7)).Background(k.track).Key("otty-target")
		if action != "" {
			row.Role(ui.RoleButton).Label(action)
			if row.Hovered() {
				row.Background(fuseBlue(k).Alpha(.1))
			}
		}
		row.Children(func() {
			licon(c, icon, 14, ink)
			text(c, label, 12, 17, 550, k.fg).Grow(1).SingleLine()
			if action != "" {
				text(c, action, 11, 16, 550, fuseBlue(k))
			}
		})
		if action != "" && row.Clicked() {
			a.bindOtty(r)
		}
	}
	if t.webIssue != "" {
		text(c, t.webIssue, 11, 16, 500, k.amberText).Wrap()
	}
	if fuseFill(r.Action) {
		fuseTip(c, k, trAs("追加到当前输入行，不按键。遇换行或控制字符跳过。", "Appends without a key. Skips line breaks and control characters."))
	} else if r.AfterKey == "enter" {
		text(c, trAs("回车会执行当前输入行，请先清空。仅支持固定文本。", "Return may run a command. Clear the prompt. Fixed text only."), 11, 16, 550, k.amberText).Wrap()
	} else if r.AfterKey != "" {
		fuseTip(c, k, trAs("在当前行追加文本后按键。仅支持固定文本。", "Appends text before the key. Fixed text only."))
	} else {
		fuseTip(c, k, trAs("写入内容将追加到当前输入行。", "Text is appended to the current prompt."))
	}
}
