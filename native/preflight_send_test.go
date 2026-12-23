package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

const pfMail = "li.lei" + "@corp.io"

func pfLong() string {
	return "周报\n第一段\n第二段\n联系人 " + pfMail + "，有事找他\n第四段\n第五段\n第六段\n第七段\n密钥 " +
		strings.Join([]string{"sk-", "proj-", strings.Repeat("Ab3", 10)}, "") + " 别外传\n第九段\n第十段\n第十一段"
}

// 主按钮「全部替换并发送」：替换全部命中后直接发；方案会按回车时写明；连按 ⌘⏎ 不会一下替换并发出去。
func TestPreflightReplaceAllAndSend(t *testing.T) {
	a, sys := openCheck(t, pfLong())
	a.cancelPending()
	a.target = macos.FrontApp{PID: 42, Name: "Terminal", BundleID: "com.apple.Terminal"}
	tt := ui.NewTester(a.panelView, 380, 760)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	if len(a.pending) == 0 || len(sys.sent()) != 0 {
		t.Fatal("连按 ⌘⏎ 要停在预检上")
	}
	tt.Advance(time.Second)
	tt.Frame()
	for _, w := range []string{"发送到 Terminal", "2 处要处理：邮箱 1、密钥/凭据 1", "全部替换并发送", "还有 8 行"} {
		if !tt.HasText(w) {
			t.Fatalf("缺 %q：%v", w, tt.Texts())
		}
	}
	shotLD(t, a, tt, "pf-hits")
	mustClick(t, tt, "逐项处理")
	tt.Frame()
	tt.Frame()
	if !tt.HasText("第 5 行") || !tt.HasText("第 10 行") {
		t.Fatalf("逐项列表要写在第几行（代码块的 ``` 占一行） %v", tt.Texts())
	}
	shotLD(t, a, tt, "pf-items")

	a.setRule(func(o *store.RuleOverrides) { o.EnterPolicy = "allow" })
	tt.Frame()
	if !tt.HasText("全部替换、粘贴并回车") {
		t.Fatalf("会按回车要写明 %v", tt.Texts())
	}
	for _, it := range a.pf.items { // 保留了密钥：不会按回车
		if it.block() {
			a.pf.kept[it.id] = true
		}
	}
	tt.Frame()
	if tt.HasText("全部替换、粘贴并回车") || !tt.HasText("全部替换并发送") {
		t.Fatalf("保留高风险原文后不按回车 %v", tt.Texts())
	}
	a.pf.kept = map[string]bool{}
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyEnter)
	waitFor(t, func() bool { return len(sys.sent()) == 1 })
	if got := sys.sent()[0]; strings.Contains(got, pfMail) || strings.Contains(got, "sk-proj") || !strings.Contains(got, "[EMAIL_01]") {
		t.Fatalf("应全部替换 %q", got)
	}
}

// 正文里标出敏感处，点一处可单独替换 / 保留；占位符也标出来。
func TestPreflightPreviewMarks(t *testing.T) {
	a, _ := openCheck(t, pfLong())
	tt := ui.NewTester(a.panelView, 380, 760)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if n := len(a.pfMarks()); n != 2 {
		t.Fatalf("两处要标 %+v", a.pfMarks())
	}
	mustClick(t, tt, "处理这一处：邮箱")
	if m := strings.Join(tt.Menu(), "|"); !strings.HasPrefix(m, "替换|保留原文") || !strings.Contains(m, "加入词典") {
		t.Fatalf("菜单 %q", m)
	}
	if err := tt.ChooseMenuItem("替换"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if len(a.pf.items) != 1 || !strings.Contains(a.pf.final, "[EMAIL_01]") {
		t.Fatalf("只替换这一处 %q", a.pf.final)
	}
	if ms := a.pfMarks(); len(ms) != 2 || !ms[0].ph || ms[1].ph || !ms[1].block {
		t.Fatalf("占位符与密钥各一处 %+v", ms)
	}
	mustClick(t, tt, "还有 6 行")
	tt.Frame()
	if !tt.HasText("第十一段") || !tt.HasText("收起") {
		t.Fatalf("点开露出全部 %v", tt.Texts())
	}
	shotLD(t, a, tt, "pf-all-lines")
	mustClick(t, tt, "内容")
	tt.Frame()
	tt.Frame()
	shotLD(t, a, tt, "pf-content")
}

// 改过的正文：关掉预检可以找回；再打开同一批卡时能用上次的；目标变化没发成时直接带上。
func TestPreflightKeepsEdits(t *testing.T) {
	a, sys := openCheck(t, "早上好")
	edit := func(s string) {
		a.pf.final, a.pf.edited = s, true
		a.pfScan()
	}
	tt := ui.NewTester(a.panelView, 380, 760)
	tt.Frame()
	edit("早上好，改过")
	tt.Key(0, ui.KeyEscape)
	if len(a.pending) != 0 || a.hudActLabel != "找回" {
		t.Fatalf("关掉后气泡带「找回」%q", a.hudActLabel)
	}
	a.hudActNow()
	if len(a.pending) == 0 || a.pf.final != "早上好，改过" || !a.pf.edited {
		t.Fatalf("找回 %q", a.pf.final)
	}
	a.dismissPending()
	a.checkSend(a.store.Notes())
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if a.pf.edited || !tt.HasText("上次改过的内容还在") {
		t.Fatalf("再打开时先给原文，提示有上次的 %v", tt.Texts())
	}
	shotLD(t, a, tt, "pf-stash")
	mustClick(t, tt, "用上次的")
	tt.Frame()
	if a.pf.final != "早上好，改过" || tt.HasText("上次改过的内容还在") {
		t.Fatalf("用上次的 %q", a.pf.final)
	}
	a.target = macos.FrontApp{PID: 77, Name: "Notes"} // 目标变了：不发，正文留着
	submitPending(a)
	drainHeadless()
	if len(sys.sent()) != 0 || !a.pfStash.auto {
		t.Fatalf("目标变化应中止并留下正文 %+v", a.pfStash)
	}
	a.send(a.store.Notes())
	if len(a.pending) == 0 || a.pf.final != "早上好，改过" {
		t.Fatalf("重新发送直接带上 %q", a.pf.final)
	}
	submitPending(a)
	waitFor(t, func() bool { return len(sys.sent()) == 1 })
	deliverSettled(t, a)
	if a.pfStash.key != "" {
		t.Fatal("发成后清掉")
	}
}

// 重新检测：改过的正文先按化名词典替换，气泡写实际结果。
func TestPreflightRescanAppliesAliases(t *testing.T) {
	a, _ := openCheck(t, "早上好")
	_ = a.addAliasEntity("PROJECT", "星河项目")
	a.pf.final, a.pf.edited = "说说星河项目", true
	a.pfRescan()
	if strings.Contains(a.pf.final, "星河项目") || !strings.Contains(a.hudText, "已替换 1 处，未发现敏感内容") {
		t.Fatalf("%q %q", a.pf.final, a.hudText)
	}
}
