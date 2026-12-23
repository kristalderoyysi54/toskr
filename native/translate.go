package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/ai"
	"github.com/toskr/native/internal/diag"
)

var langPackHinted atomic.Bool

// 本机中英互译（同 Tauri screenshot.rs translate_local）：经包内 Swift 辅助程序调系统翻译框架（macOS 15+，离线语言包），
// 比 AI 快一个量级且不联网。辅助程序缺失、系统低于 15、语言包未装或超时都返回错误，由调用方退回 AI。
// 辅助程序源码在 helpers/translate-helper/main.swift，由 script/translate-helper.sh 构建后拷进 resources/darwin。

const translateHelperName = "toskr-translate-helper"

var errTranslateHelperMissing = errors.New("translate helper missing")

// localTranslateReason：本机翻译用不了的原因（同 Rust LocalTranslate::from_error）。
type localTranslateReason int

const (
	localUnknown localTranslateReason = iota
	localDownload
	localUnsupported
)

func translateReason(err error) localTranslateReason {
	switch err.Error() {
	case "language pack not installed":
		return localDownload
	case "language pair unsupported", "macOS 15 required":
		return localUnsupported
	}
	return localUnknown
}

// translateLocal 可替换（测试）。
var translateLocal = func(lines []string, target string) ([]string, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	helper := filepath.Join(filepath.Dir(exe), "..", "Resources", translateHelperName)
	if _, err := os.Stat(helper); err != nil {
		return nil, errTranslateHelperMissing
	}
	return runTranslateHelper(helper, lines, target)
}

func runTranslateHelper(helper string, lines []string, target string) ([]string, error) {
	in, _ := json.Marshal(map[string]any{"target": target, "lines": lines})
	// 辅助程序自身 8 秒超时，这里多留余量；系统翻译服务偶尔不应答，不能让图内翻译一直挂着
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, helper)
	cmd.Stdin = bytes.NewReader(in)
	out, runErr := cmd.Output()
	if ctx.Err() != nil {
		return nil, errors.New("helper timeout")
	}
	var reply struct {
		Lines []string `json:"lines"`
		Error string   `json:"error"`
	}
	if err := json.Unmarshal(out, &reply); err != nil {
		if runErr != nil {
			return nil, runErr // 低于 macOS 15 时 dyld 直接拒绝加载，走这里
		}
		return nil, err
	}
	if reply.Error != "" {
		return nil, errors.New(reply.Error)
	}
	if len(reply.Lines) != len(lines) {
		return nil, errors.New("bad reply")
	}
	return reply.Lines, nil
}

// translateTexts：先本机，用不了再退回 AI（同 Tauri screenshot_translate + App.tsx 代办）。
// 返回译文，或遮罩上短提示 errMsg；hint 为遮罩关掉后弹的引导（缺离线语言包）。
func translateTexts(cfg ai.Config, texts []string) (out []string, errMsg, hint string) {
	started := time.Now()
	to, back := "zh-Hans", "en"
	if langEN.Load() {
		to, back = back, to
	}
	out, err := translateLocal(texts, to)
	if err == nil && slices.Equal(out, texts) { // 没有外语行：整块都是界面语言，换个方向
		out, err = translateLocal(texts, back)
	}
	if err == nil {
		diag.Push("图内翻译走本机 %d 行 %dms", len(texts), time.Since(started).Milliseconds())
		return translateRest(cfg, texts, slices.Clone(out))
	}
	diag.Push("本机翻译不可用（%v），改用 AI", err)
	needsPack := translateReason(err) == localDownload
	out, err = translateLines(cfg, texts)
	switch {
	case err == nil && slices.Equal(out, texts):
		return nil, trAs("没有需要翻译的文字", "Nothing to translate"), ""
	case err == nil:
		// AI 顶上了：只提醒一次可改走本机（Tauri 记在 localStorage，原生按进程记）
		if needsPack && langPackHinted.CompareAndSwap(false, true) {
			hint = tr("图内翻译这次用了 AI；下载系统离线语言包后更快且不联网：系统设置 → 通用 → 语言与地区 → 翻译语言")
		}
		return out, "", hint
	case needsPack && errors.Is(err, ai.ErrNoKey):
		return nil, tr("未安装离线翻译语言包，关闭截图后按提示下载"), tr("图内翻译需要系统离线语言包：系统设置 → 通用 → 语言与地区 → 翻译语言")
	case errors.Is(err, ai.ErrNoKey):
		return nil, err.Error(), ""
	}
	diag.Push("图内翻译失败：%v", err)
	return nil, tr("翻译失败"), ""
}

// translateRest：本机只管中英两种，其余语言的行交给 AI；AI 用不了就说明，已经翻好的照样给。
func translateRest(cfg ai.Config, texts, out []string) ([]string, string, string) {
	var rest []int
	var sub []string
	for i, t := range texts {
		if out[i] == t && otherLanguage(t) {
			rest, sub = append(rest, i), append(sub, t)
		}
	}
	msg := ""
	if len(rest) > 0 {
		got, err := translateLines(cfg, sub)
		for j := range got {
			out[rest[j]] = got[j]
		}
		if err != nil {
			diag.Push("图内翻译：%d 行不是中英文，AI 没翻成：%v", len(rest), err)
			msg = trAs("本机只能翻中英文", "On-device translation covers Chinese and English only")
		}
	}
	if slices.Equal(out, texts) {
		if msg == "" {
			msg = trAs("没有需要翻译的文字", "Nothing to translate")
		}
		return nil, msg, ""
	}
	return out, msg, ""
}

// otherLanguage：有中文、英文之外的文字（假名、韩文、西里尔、带重音的拉丁字母等）。
func otherLanguage(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool {
		return r > unicode.MaxASCII && unicode.IsLetter(r) && !unicode.Is(unicode.Han, r) && (r < 0xFF21 || r > 0xFF5A) // 全角字母不算
	})
}

// ---- 设置页「本机翻译」状态（同 Tauri local_translate_status + SettingsView LocalTranslateRow）----

// 本机翻译状态：ready / download（系统支持但语言包没下载）/ unsupported / unknown。
const (
	ltChecking    = ""
	ltReady       = "ready"
	ltDownload    = "download"
	ltUnsupported = "unsupported"
	ltUnknown     = "unknown"
)

// localTranslateStatus 只查语言包（不翻译）；prepare 时缺包就让辅助程序弹系统下载确认框，等用户处理完（最长 10 分钟）。
var localTranslateStatus = func(prepare bool) string {
	exe, err := os.Executable()
	if err != nil {
		return ltUnknown
	}
	helper := filepath.Join(filepath.Dir(exe), "..", "Resources", translateHelperName)
	if _, err := os.Stat(helper); err != nil {
		return ltUnknown
	}
	return helperStatus(helper, prepare)
}

func helperStatus(helper string, prepare bool) string {
	target := "zh-Hans"
	if langEN.Load() {
		target = "en"
	}
	timeout := 8 * time.Second
	if prepare {
		timeout = 610 * time.Second
	}
	in, _ := json.Marshal(map[string]any{"target": target, "prepare": prepare})
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, helper)
	cmd.Stdin = bytes.NewReader(in)
	out, err := cmd.Output()
	var reply struct {
		Status string `json:"status"`
		Error  string `json:"error"`
	}
	if json.Unmarshal(out, &reply) != nil {
		if err != nil {
			return ltUnsupported // 低于 macOS 15 时辅助程序加载不了
		}
		return ltUnknown
	}
	switch reply.Status {
	case "installed":
		return ltReady
	case "supported":
		return ltDownload
	case "unsupported":
		return ltUnsupported
	}
	if translateReason(errors.New(reply.Error)) == localUnsupported {
		return ltUnsupported
	}
	diag.Push("本机翻译状态未知：%s", out)
	return ltUnknown
}

// refreshLocalTranslate：后台查一次状态，查完刷新设置窗（打开设置窗 / 设置窗回到前台时调用）。
func (a *app) refreshLocalTranslate(prepare bool) {
	if prepare {
		a.ltPreparing = true
	}
	win := a.settingsWin // 先取出：换配色会重建设置窗，后台线程上读到的可能是 nil
	work := func() {
		st := localTranslateStatus(prepare)
		upd := func() {
			a.ltStatus = st
			if prepare {
				a.ltPreparing, a.ltFailed = false, st == ltDownload
			}
			a.redrawSettings()
		}
		if win != nil {
			win.Update(upd)
		} else {
			upd()
		}
	}
	if win == nil {
		work() // 无设置窗（测试）同步查
		return
	}
	go work()
}

func (a *app) localTranslateHint() string {
	switch a.ltStatus {
	case ltChecking:
		return tr("检查中…")
	case ltReady:
		return "● " + tr("图内翻译用系统离线语言包中英互译，不联网")
	case ltDownload:
		switch {
		case a.ltOpened:
			return "● " + tr("在打开的「语言与地区」底部点「翻译语言…」，下载「中文（简体）」和「英语」")
		case a.ltFailed:
			return "● " + tr("没有完成下载，可到系统设置里手动下载")
		}
		return "● " + tr("未下载离线语言包，图内翻译会改用 AI（需已配置）")
	case ltUnsupported:
		return "● " + tr("需要 macOS 15 或更高；图内翻译会改用 AI（需已配置）")
	}
	return tr("无法检测本机翻译；不可用时图内翻译改用 AI")
}

// localTranslateButton：缺语言包时「去下载」（弹系统下载确认框）；没下完再给「打开系统设置」。
func (a *app) localTranslateButton(c *ui.Context, s settingsTokens) {
	if a.ltStatus != ltDownload {
		return
	}
	if a.ltFailed {
		if button(c, s, "打开系统设置") {
			a.ltOpened = true
			_ = exec.Command("open", "x-apple.systempreferences:com.apple.Localization-Settings.extension?translation").Start()
		}
		return
	}
	label := "去下载"
	if a.ltPreparing {
		label = "等待系统确认…"
	}
	if button(c, s, label) && !a.ltPreparing {
		a.refreshLocalTranslate(true)
	}
}
