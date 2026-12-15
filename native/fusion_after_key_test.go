package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func TestFuseWriteAfterKey(t *testing.T) {
	for _, mode := range []string{"默认", "显式回车", "替换后回车", "Tab", "Esc", "非空", "失焦", "未写入", "未知按键"} {
		t.Run(mode, func(t *testing.T) {
			a, _, _, field, _ := webFixture(t)
			r := testWebRule(fuseWrite)
			r.Param, r.AfterKey = "demo\\n", "enter"
			switch mode {
			case "默认":
				r.AfterKey = ""
			case "Tab":
				r.AfterKey = "tab"
			case "Esc":
				r.AfterKey = "escape"
			case "替换后回车":
				r.Action, r.Param = fuseReplaceWrite, "构建 \\1"
			case "非空":
				field.value = "原有内容"
			case "失焦":
				field.afterWrite = func() { field.window++ }
			case "未写入":
				field.drop = true
			case "未知按键":
				r.AfterKey = "unknown"
				if _, err := a.fuseMakeRun(r, nil, nil); err == nil {
					t.Fatal("未知按键不应启用")
				}
				return
			}
			run := fuseActivate(t, a, r, nil)
			a.fuseConsider(run, "构建成功 #128")
			a.fuseConsider(run, "构建成功 #129")
			core.WaitIdle()
			if len(field.keys) > 1 || field.enters != 0 || field.clip != "原剪贴板" || !run.flow.stopped.Load() {
				t.Fatal("误发、重试或污染剪贴板")
			}
			switch mode {
			case "显式回车", "替换后回车", "Tab", "Esc":
				if !slices.Equal(field.keys, []string{r.AfterKey}) || run.event.failed || !strings.Contains(run.event.status, fuseKeyLabel(r.AfterKey)) {
					t.Fatal(field.keys, run.pending)
				}
			case "默认":
				if len(field.keys) != 0 || field.value != "demo\\n" || run.event.failed {
					t.Fatal(field.keys, field.value)
				}
			default:
				if len(field.keys) != 0 || !run.event.failed {
					t.Fatal("核对失败仍按键")
				}
			}
		})
	}
}

func TestFuseCodexKeyEditor(t *testing.T) {
	a, tt, _, field, _ := webFixture(t)
	tt.SetSize(320, 815)
	f := a.fuse
	f.cur.Bundle, f.cur.App, field.front.BundleID = "com.openai.codex", "Codex", "com.openai.codex"
	r := actionArea()
	r.Action, r.Param = fuseWrite, "请继续"
	r.Web = store.FusionWebTarget{Origin: "app", Role: "AXTextArea", Page: strings.Repeat("a", 64), X: .51, Y: .91}
	clickFuseWeb = func(v macos.FusionWebTarget, _ int32, _ uint32, _ macos.Rect) bool {
		return v == macos.FusionWebTarget(r.Web)
	}
	a.fuseRuleEdit(r)
	u := &f.tools
	if u.edit.AfterKey != "" {
		t.Fatal("新规则不得默认发送")
	}
	for _, k := range []struct{ label, key string }{{"Tab", "tab"}, {"Esc", "escape"}} {
		toolsClick(t, tt, k.label)
		if u.edit.AfterKey != k.key {
			t.Fatal("按键与选择不符", k.label)
		}
	}
	toolsClick(t, tt, "回车")
	if u.edit.AfterKey != "enter" {
		t.Fatal("未设置回车")
	}
	flowShot(t, tt, "key-codex")
	toolsClick(t, tt, "仅保存")
	if err := a.store.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := a.store.ReloadFromDisk(); err != nil {
		t.Fatal(err)
	}
	saved := a.store.Settings().FusionRules[0]
	if saved.AfterKey != "enter" || saved.Param != r.Param || len(field.keys) != 0 {
		t.Fatal("保存不能执行按键")
	}
	a.fuseRuleEdit(saved)
	toolsClick(t, tt, "不按键")
	if u.edit.AfterKey != "" {
		t.Fatal("取消回车无效")
	}
	toolsClick(t, tt, "回车")
	toolsClick(t, tt, "复制")
	if u.edit.AfterKey != "" {
		t.Fatal("切换动作必须清空按键")
	}
	u.clearEditor()
	a.fuseResumeRule(saved)
	a.fuseConsider(u.runs[saved.ID], "构建成功 #128")
	core.WaitIdle()
	if !slices.Equal(field.keys, []string{"enter"}) || field.value != r.Param || field.enters != 0 {
		t.Fatal(field.keys, field.value)
	}
}

func TestFuseOttyExplicitKey(t *testing.T) {
	a, tt, _, field, _ := webFixture(t)
	f := a.fuse
	f.cur.Bundle, field.front.BundleID = fuseOtty, fuseOtty
	target := testOttyTarget()
	oldPane, oldWrite := currentOttyPane, writeOttyPane
	t.Cleanup(func() { currentOttyPane, writeOttyPane = oldPane, oldWrite })
	currentOttyPane = func(_ int32, _ uint32) (macos.FusionWebTarget, bool) { return target, true }
	var writes []string
	writeOttyPane = func(id, text string) error {
		if id != target.Label {
			t.Fatal("目标窗格不符")
		}
		writes = append(writes, text)
		return nil
	}
	r := actionArea()
	r.Bundle, r.Action, r.Web = fuseOtty, fuseWrite, store.FusionWebTarget(target)
	r.Param = "one\\ntwo\\n"
	for _, key := range []string{"", "enter", "tab", "escape"} {
		r.AfterKey = key
		run := fuseActivate(t, a, r, nil)
		a.fuseConsider(run, "构建成功 #128")
		if run.pending.failed {
			t.Fatal(run.pending)
		}
	}
	if !slices.Equal(writes, []string{r.Param, r.Param + "\r", r.Param + "\t", r.Param + "\x1b"}) {
		t.Fatal(writes)
	}
	r.AfterKey = "enter"
	for _, bad := range []string{"\\0", "\\1", "demo\n", "demo\r", "demo\t", "demo\x1b", ""} {
		r.Param = bad
		if _, err := a.fuseMakeRun(r, nil, nil); err == nil {
			t.Fatalf("不应接受 %q", bad)
		}
	}
	r.Action, r.Param = fuseReplaceWrite, "固定替换"
	if _, err := a.fuseMakeRun(r, nil, nil); err == nil {
		t.Fatal("不能将替换后的终端输出自动回车")
	}
	r.AfterKey = ""
	tt.SetSize(320, 815)
	a.fuseRuleEdit(r)
	tt.Frame()
	if tt.HasText("写入后") || !tt.HasText("终端窗格") {
		t.Fatal("终端替换结果不能提供自动按键", tt.Texts())
	}
}
