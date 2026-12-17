package main

import (
	"slices"
	"strings"
	"time"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func isFuseAI(bundle string) bool {
	return bundle == "com.anthropic.claudefordesktop" || bundle == "com.openai.codex"
}

// fuseDraftText 给预览、复制与填入共用。需要隐私预检的文字留给原面板处理。
func (a *app) fuseDraftText(text string) (safe, reason string) {
	if strings.TrimSpace(text) == "" {
		return "", tr("没有可填入的内容")
	}
	safe = a.aliasNotes([]store.Note{{Text: text}})[0].Text
	rules := a.scanRules()
	if !rules.Off && !core.ScanComplete(safe) {
		return "", trAs("内容过长", "Content too long")
	}
	if len(core.Scan(safe, rules)) != 0 {
		return "", trAs("含敏感内容，请在面板里发送", "Contains sensitive content. Send it from the panel.")
	}
	return safe, ""
}

type fuseDraftField interface {
	Value(pid int32, window uint32) (string, bool)
	Paste(pid int32)
	Close()
}

var newFuseDraftField = func() fuseDraftField { return &macos.DraftField{} }

// fuseInsertDraft 仅在用户确认后调用。不能走 send，后者会按方案回车、记录发送并把原笔记标成已完成。
func (a *app) fuseInsertDraft(s *fuseSlot, text string, done func(ok bool, message string)) {
	f := a.fuse
	if f == nil || s == nil || f.cur != s || s.away || s.ID == 0 || s.PID <= 0 || f.want != nil || !isFuseAI(s.Bundle) {
		done(false, tr("请先切到目标 Claude 或 Codex 窗口"))
		return
	}
	if slices.Contains(a.store.Settings().ExcludedApps, s.Bundle) {
		done(false, tr("该应用已排除，未填入"))
		return
	}
	if a.deliverBusy || a.fanout != nil || len(a.pending) > 0 || len(a.enterAsk) > 0 {
		done(false, tr("请先处理正在进行的发送"))
		return
	}
	safe, reason := a.fuseDraftText(text)
	if reason != "" {
		done(false, reason)
		return
	}
	target := s.fuseDock
	a.deliverBusy = true
	a.fuseYieldKey()
	fuseAsync(func() {
		ok, msg := pasteFuseDraft(a.sys, f, target, safe)
		diag.Push("融合: 草稿填入 窗口=%d 已核实=%v", target.ID, ok)
		a.onMain(func() {
			a.deliverBusy = false
			done(ok, msg)
		})
	})
}

func pasteFuseDraft(sys core.System, f *fusion, target fuseDock, text string) (bool, string) {
	field := newFuseDraftField()
	defer field.Close()
	current := func() bool {
		front, ok := sys.Frontmost()
		return ok && front.PID == target.PID && front.BundleID == target.Bundle &&
			!f.done.Load() && f.curID.Load() == target.ID
	}
	read := func() (string, bool) {
		if !current() {
			return "", false
		}
		value, ok := field.Value(target.PID, target.ID)
		return value, ok && current()
	}
	ready := func() bool {
		value, ok := read()
		return ok && value == ""
	}
	sys.Sleep(100 * time.Millisecond) // 等面板交还键盘焦点
	err := core.PasteDraft(sys, text, ready, func() { field.Paste(target.PID) })
	if err == core.ErrTargetFocus {
		return false, tr("未填入，请点回目标窗口的空输入框后重试")
	}
	if err != nil {
		return false, tr(err.Error())
	}
	sys.Sleep(250 * time.Millisecond)
	if value, ok := read(); !ok || value != text {
		return false, tr("已尝试粘贴，未能核实，请先检查输入框")
	}
	return true, tr("已填入草稿，未发送")
}
