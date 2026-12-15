package main

import (
	"strings"
	"testing"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

type fakeDraftField struct {
	nopSys
	front                      macos.FrontApp
	window                     uint32
	value, clip                string
	writes                     int
	afterWrite                 func()
	pastedTo                   int32
	unreadable, drop, released bool
}

func (s *fakeDraftField) Frontmost() (macos.FrontApp, bool) { return s.front, true }
func (s *fakeDraftField) Value(pid int32, id uint32) (string, bool) {
	return s.value, pid == s.front.PID && id == s.window && !s.unreadable
}
func (s *fakeDraftField) Close()                 { s.released = true }
func (s *fakeDraftField) PostKey(uint16, uint64) { panic("融合草稿不应发送全局按键") }
func (s *fakeDraftField) Activate(int32) bool    { panic("融合草稿不应抢焦点") }
func (s *fakeDraftField) ChangeCount() int       { return s.writes }
func (s *fakeDraftField) Snapshot() []macos.Item {
	return []macos.Item{{macos.TypeString: []byte(s.clip)}}
}
func (s *fakeDraftField) ReadString() (string, string) { return s.clip, "" }
func (s *fakeDraftField) Write(items []macos.Item, _ bool) int {
	s.clip = string(items[0][macos.TypeString])
	s.writes++
	n := s.writes
	if n == 1 && s.afterWrite != nil {
		s.afterWrite()
	}
	return n
}
func (s *fakeDraftField) Paste(pid int32) {
	s.pastedTo = pid
	if !s.drop {
		s.value = s.clip
	}
}

func draftTestApp(t *testing.T) (*app, *fakeDraftField) {
	t.Helper()
	core.WaitIdle()
	a, _, _, _ := fuseTestApp(t, "测试内容")
	a.fuseEnterTarget()
	a.fuse.cur.Bundle = "com.openai.codex"
	sys := &fakeDraftField{front: macos.FrontApp{PID: 42, BundleID: a.fuse.cur.Bundle}, window: 7, clip: "原剪贴板"}
	a.sys = sys
	prev := newFuseDraftField
	newFuseDraftField = func() fuseDraftField { return sys }
	t.Cleanup(func() { core.WaitIdle(); newFuseDraftField = prev })
	return a, sys
}

func TestFuseInsertDraft(t *testing.T) {
	a, sys := draftTestApp(t)
	if !isFuseAI("com.anthropic.claudefordesktop") || !isFuseAI("com.openai.codex") {
		t.Fatal("应允许 Claude 和 Codex 桌面版")
	}
	called := 0
	a.fuseInsertDraft(a.fuse.cur, "测试内容", func(ok bool, message string) {
		called++
		if !ok || !strings.Contains(message, "未发送") {
			t.Fatalf("草稿状态错误 %v %q", ok, message)
		}
	})
	core.WaitIdle()
	if called != 1 || sys.pastedTo != 42 || sys.value != "测试内容" || sys.clip != "原剪贴板" || !sys.released || a.deliverBusy {
		t.Fatalf("完成回调=%d，投递状态=%+v", called, sys)
	}
	if len(a.store.Deliveries()) != 0 || a.store.Notes()[0].Done || a.store.Notes()[0].SendCount != 0 {
		t.Fatal("填入草稿不能记录成已发送或完成")
	}
}

func TestFuseDraftRejectsWrongFocus(t *testing.T) {
	for _, scenario := range []string{"终端", "Alma", "已排除", "已占用", "输入框不可读", "别的窗口", "重复点击", "写入后切换窗口", "写入后改焦点", "写入后退出融合", "写入后切终端", "写入后用户复制", "按键未落地"} {
		t.Run(scenario, func(t *testing.T) {
			a, sys := draftTestApp(t)
			switch scenario {
			case "终端":
				a.fuse.cur.Bundle, sys.front.BundleID = "com.googlecode.iterm2", "com.googlecode.iterm2"
			case "Alma":
				a.fuse.cur.Bundle, sys.front.BundleID = "com.example.alma", "com.example.alma"
			case "已排除":
				st := a.store.Settings()
				st.ExcludedApps = []string{a.fuse.cur.Bundle}
				if err := a.store.SetSettings(st); err != nil {
					t.Fatal(err)
				}
			case "输入框不可读":
				sys.unreadable = true
			case "已占用":
				sys.value = "保留手写输入"
			case "别的窗口":
				sys.window = 8
			case "重复点击":
				a.deliverBusy = true
			case "写入后切换窗口":
				sys.afterWrite = func() { sys.window = 8 }
			case "写入后改焦点":
				sys.afterWrite = func() { sys.value = "刚输入" }
			case "写入后退出融合":
				sys.afterWrite = func() { a.fuse.done.Store(true) }
			case "写入后切终端":
				sys.afterWrite = func() { sys.front = macos.FrontApp{PID: 43, BundleID: "com.apple.Terminal"} }
			case "写入后用户复制":
				sys.afterWrite = func() { sys.writes++; sys.clip = "用户新复制" }
			case "按键未落地":
				sys.drop = true
			}
			called := false
			a.fuseInsertDraft(a.fuse.cur, "测试内容", func(ok bool, message string) {
				called = true
				if ok || message == "" || strings.Contains(message, "已填入") {
					t.Fatalf("不应报告成功 %v %q", ok, message)
				}
			})
			core.WaitIdle()
			wantClip := "原剪贴板"
			if scenario == "写入后用户复制" {
				wantClip = "用户新复制"
			}
			if !called || (sys.pastedTo != 0 && !sys.drop) || sys.clip != wantClip {
				t.Fatalf("完成回调=%v，投递状态=%+v", called, sys)
			}
		})
	}
}

func TestFuseDraftPrivacy(t *testing.T) {
	a, sys := draftTestApp(t)
	st := a.store.Settings()
	st.FirewallCustomFields = []string{"customer_id"}
	st.AliasEntities = []store.AliasEntity{{OriginalText: "甲公司", Placeholder: "[ORG_01]"}}
	if err := a.store.SetSettings(st); err != nil {
		t.Fatal(err)
	}
	if safe, reason := a.fuseDraftText("交给甲公司"); safe != "交给[ORG_01]" || reason != "" {
		t.Fatalf("没有沿用原化名词典 %q %q", safe, reason)
	}
	for _, text := range []string{" ", "customer_id=4487163", strings.Repeat("x", (2<<20)+1)} {
		if safe, reason := a.fuseDraftText(text); safe != "" || reason == "" {
			t.Fatalf("应阻止 %d 字节内容", len(text))
		}
		a.fuseInsertDraft(a.fuse.cur, text, func(ok bool, _ string) {
			if ok || sys.writes != 0 {
				t.Fatal("预检未通过不能写剪贴板")
			}
		})
	}
}
