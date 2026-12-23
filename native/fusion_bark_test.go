package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

type fakeBarkVault struct {
	value string
	err   error
}

func (v *fakeBarkVault) Get(string) ([]byte, error) {
	if v.err != nil {
		return nil, v.err
	}
	if v.value == "" {
		return nil, mygo.ErrSecretNotFound
	}
	return []byte(v.value), nil
}
func (v *fakeBarkVault) Set(_ string, b []byte) error {
	if v.err == nil {
		v.value = string(b)
	}
	return v.err
}
func (v *fakeBarkVault) Delete(string) error {
	v.value = ""
	return nil
}

// 只连接测试进程自己的 TLS 服务，绝不调用系统钥匙串或真实 Bark。
func barkFixture(t *testing.T, response string) (*fakeBarkVault, string, chan map[string]string) {
	t.Helper()
	sent := make(chan map[string]string, 16)
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.RequestURI() != "/push" || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			t.Error("推送地址或方法不符")
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		sent <- body
		if response == "redirect" {
			http.Redirect(w, r, "/elsewhere", http.StatusTemporaryRedirect)
			return
		}
		_, _ = io.WriteString(w, response)
	}))
	old, client := barkVault, barkClient
	v := &fakeBarkVault{}
	copyClient := *barkClient
	copyClient.Transport = s.Client().Transport
	barkVault, barkClient = v, &copyClient
	t.Cleanup(func() { s.Close(); barkVault, barkClient = old, client })
	return v, s.URL + "/test-device", sent
}

func TestFuseBarkEditor(t *testing.T) {
	agentTestHome(t)
	v, addr, sent := barkFixture(t, "{\"code\":200}")
	a, tt, now := fuseToolsFixture(t)
	u := &a.fuse.tools
	tt.SetSize(327, 740)
	a.fuseRuleEdit(actionArea())
	flowShot(t, tt, "bark-off")
	if tt.HasText("手机推送（Bark）") || a.bark.loaded {
		t.Fatal("普通步骤不应常驻 Bark 设置或读取设备")
	}
	toolsClick(t, tt, "通知")
	if u.edit.Bark || !tt.HasText("手机推送（Bark）") {
		t.Fatal("选择通知不应自动开启手机推送", tt.Texts())
	}
	toolsClick(t, tt, "手机推送（Bark）")
	if !u.edit.Bark || !a.bark.loaded {
		t.Fatal("未开启推送")
	}
	if _, err := a.fuseMakeRun(*u.edit, nil, nil); err == nil {
		t.Fatal("缺密钥不应启用")
	}
	flowShot(t, tt, "bark-new")
	if tt.HasText("保存设备") || tt.HasText("测试推送") {
		t.Fatal("规则不应包含设备管理")
	}
	u.edit.BarkText = "编译完成，回来查看"
	draft := u.edit
	a.setQuery = "其他"
	toolsClick(t, tt, "去设置")
	if a.setJump != "融合" {
		t.Fatal("未跳转到融合设置")
	}
	settings := ui.NewTester(a.settingsView, 1040, 720)
	settings.Frame()
	flowShot(t, settings, "bark-settings-new")
	toolsClick(t, settings, "粘贴 Bark 推送地址或设备密钥")
	settings.Type(addr + "/示例标题/正文?url=ignored")
	settings.Frame()
	toolsClick(t, settings, "保存设备")
	if a.bark.host == "" || a.bark.input != "" || v.value != addr || len(sent) != 0 {
		t.Fatal("未保存设备或保存时发生外发")
	}
	tt.Frame()
	if u.edit != draft || u.edit.BarkText != "编译完成，回来查看" || !tt.HasText(a.bark.host) || a.setQuery != "" {
		t.Fatal("跳转后应保留草稿并立即显示新设备", tt.Texts())
	}
	flowShot(t, settings, "bark-settings")
	u.example = "构建成功 #42 敏感的屏幕原文"
	toolsClick(t, tt, "试跑")
	if !strings.Contains(u.feedback, "Bark") || len(sent) != 0 {
		t.Fatal("试跑不得推送", u.feedback)
	}
	toolsClick(t, tt, "清除并收起试跑")
	flowShot(t, tt, "bark-on")
	toolsClick(t, tt, "设备设置")
	toolsClick(t, settings, "测试推送")
	if len(sent) != 1 || (<-sent)["body"] != "Bark 测试通知" {
		t.Fatal("测试通知只允许固定样例")
	}
	flowShot(t, settings, "bark-test")
	toolsClick(t, tt, "开始监听")
	rule := a.store.Settings().FusionRules[0]
	r := u.runs[rule.ID]
	if !rule.Bark || rule.BarkText != "编译完成，回来查看" || r == nil {
		t.Fatal(rule)
	}
	area := macos.FusionArea{Limit: macos.Rect(rule.Area), Lines: []string{"构建成功 #0"}}
	tick := func() { a.fuseAcceptScan(newFuseScan(r), &area, "", &fuseActionBatch{}) }
	tick()
	if len(sent) != 0 || r.pending == nil || !r.pending.noted {
		t.Fatal("首屏已有的命中只在本机提醒，不推送")
	}
	area.Lines = append(area.Lines, "构建成功 #1", "构建成功 #2 私密内容")
	tick()
	tick()
	if len(sent) != 1 || r.pending.hits != 2 || r.event.bark.failed {
		t.Fatal("同批重复或未发送", r.event)
	}
	body := <-sent
	if len(body) != 4 || body["device_key"] != "test-device" || body["title"] != "Toskr · Claude" || body["body"] != rule.BarkText || body["group"] != "Toskr" {
		t.Fatal("推送中混入原文或不应发送的参数")
	}
	flowShot(t, tt, "bark-hit")
	a.fuseConsider(r, "构建成功 #3")
	if len(sent) != 0 || !strings.Contains(r.event.bark.text, "1 分钟") {
		t.Fatal("重复通知未限频")
	}
	*now = now.Add(time.Minute)
	a.fuseConsider(r, "构建成功 #4")
	if len(sent) != 1 {
		t.Fatal("冷却结束后没有恢复推送")
	}
	a.fusePauseRule(r)
	if err := a.store.Flush(); err != nil {
		t.Fatal(err)
	}
	reopened, err := store.OpenDir(a.store.Dir(), bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	st := reopened.Settings()
	raw, _ := json.Marshal(st)
	if bytes.Contains(raw, []byte("test-device")) || bytes.Contains(raw, []byte("私密内容")) || st.FusionRules[0].BarkText != rule.BarkText || !st.FusionRules[0].Bark {
		t.Fatal("规则持久化或密钥隔离失败")
	}
	a.fuseRuleEdit(rule)
	toolsClick(t, settings, "移除设备")
	toolsClick(t, settings, "确认移除")
	tt.Frame()
	if !tt.HasText("去设置") || !u.edit.Bark || u.edit.BarkText != rule.BarkText {
		t.Fatal("移除后规则应保留配置并提示绑定设备")
	}
	if v.value != "" || a.bark.host != "" {
		t.Fatal("未移除")
	}
}

// 从框选区域的「文字识别设置」跳过来：这一行滚到看得见的地方。
func TestFuseSettingsJumpToRow(t *testing.T) {
	a, _, _ := fuseToolsFixture(t)
	a.setJump, a.localOCR.jump = "融合", true
	set := ui.NewTester(a.settingsView, 1040, 560)
	for range 40 {
		set.Frame()
	}
	at, ok := set.Find("离线文字识别")
	if !ok || at.Y < 0 || at.Y+at.H > 560 || a.localOCR.jump {
		t.Fatal("应滚到这一行", at, ok)
	}
}

// 设置 › 融合 › 规则：没设置过 Bark 时行右只有「设置」，不常驻输入框和说明；点「设置」才展开，「取消」收起；
// 保存后显示推送服务、测试推送，和下一步「在规则的「通知」里开启推送」。
func TestFuseBarkSettingsSetUp(t *testing.T) {
	agentTestHome(t)
	v, addr, sent := barkFixture(t, "{\"code\":200}")
	a, _, _ := fuseToolsFixture(t)
	a.fuseLoadBark()
	if !a.bark.loaded || a.bark.host != "" {
		t.Fatal("没设置过时应读完且没有设备")
	}
	a.setJump = "融合"
	set := ui.NewTester(a.settingsView, 1040, 900)
	set.Frame()
	if _, ok := set.Find("手机推送（Bark）"); !ok {
		t.Fatal(set.Texts())
	}
	for _, gone := range []string{"粘贴 Bark 推送地址或设备密钥", "保存设备", "钥匙串", "在规则的「通知」里开启推送"} {
		if set.HasText(gone) {
			t.Fatalf("没设置时不应出现 %q：%v", gone, set.Texts())
		}
	}
	flowShot(t, set, "bark-settings-unset")
	toolsClick(t, set, "设置")
	if !set.HasText("粘贴 Bark 推送地址或设备密钥") || !set.HasText("保存设备") {
		t.Fatalf("点「设置」后应展开输入框：%v", set.Texts())
	}
	toolsClick(t, set, "取消")
	if set.HasText("粘贴 Bark 推送地址或设备密钥") {
		t.Fatal("「取消」应收起输入框")
	}
	toolsClick(t, set, "设置")
	toolsClick(t, set, "粘贴 Bark 推送地址或设备密钥")
	set.Type(addr)
	set.Frame()
	toolsClick(t, set, "保存设备")
	if a.bark.host == "" || v.value != addr || len(sent) != 0 || a.hudText != "已保存设备" {
		t.Fatalf("保存失败或保存时有外发：%q", a.hudText)
	}
	if !set.HasText("在规则的「通知」里开启推送") || !set.HasText("测试推送") || set.HasText("粘贴 Bark 推送地址或设备密钥") {
		t.Fatalf("保存后应收起输入框并显示设备：%v", set.Texts())
	}
	if _, ok := set.Find("设置"); ok {
		t.Fatal("设置好后不应再有「设置」按钮")
	}
}

func TestFuseBarkGuards(t *testing.T) {
	for _, raw := range []string{"", "http://example.test/mykey", "https://foo@example.test/secret", "https://example.test", "https://example.test/push", "https://example.test/a%2fb", "a b", "https://example.test//key", "https://example.test:65536/key", "https://example.test:0/key"} {
		if _, ok := parseBarkTarget(raw); ok {
			t.Fatal("错误的配置被接受", raw)
		}
	}
	if dst, ok := parseBarkTarget(" test_device-1 "); !ok || dst.host != "api.day.app" {
		t.Fatal("不能读取设备密钥")
	}
	for _, response := range []string{"redirect", "invalid", "{\"code\":400,\"message\":\"test-device\"}"} {
		t.Run(response, func(t *testing.T) {
			v, addr, sent := barkFixture(t, response)
			v.value = addr
			a, sys := draftTestApp(t)
			a.fuseLoadBark()
			rule := actionArea()
			rule.Action, rule.Bark, rule.Param = fuseCopy, true, "构建 \\1"
			r := fuseActivate(t, a, rule, nil)
			a.fuseConsider(r, "构建成功 #62")
			if len(sent) != 1 || !r.event.bark.failed || strings.Contains(r.event.bark.text, "test-device") || sys.clip != "构建 62" || r.pending.failed || r.event.failed {
				t.Fatal("失败不得泄露密钥或打断本地复制", r.event)
			}
		})
	}
}

func TestFuseBarkPause(t *testing.T) {
	v, addr, sent := barkFixture(t, "{\"code\":200}")
	v.value = addr
	a, _, _ := fuseToolsFixture(t)
	a.fuseLoadBark()
	rule := actionArea()
	rule.Bark = true
	r := fuseActivate(t, a, rule, nil)
	old := fuseAsync
	t.Cleanup(func() { fuseAsync = old })
	var jobs []func()
	fuseAsync = func(job func()) { jobs = append(jobs, job) }
	a.fuseConsider(r, "构建成功 #1")
	if len(jobs) != 1 {
		t.Fatal(jobs)
	}
	a.fusePauseRule(r)
	jobs[0]()
	if len(sent) != 0 || !strings.Contains(r.event.bark.text, "取消") {
		t.Fatal("暂停后仍然外发")
	}
	fuseAsync = old
	v.err = errors.New("test-device")
	r = fuseActivate(t, a, rule, nil)
	a.fuseConsider(r, "构建成功 #2")
	if !r.event.bark.failed || strings.Contains(r.event.bark.text, "test-device") || len(sent) != 0 {
		t.Fatal("读取失败后应拦截")
	}
}

func TestFuseBarkHerdrAndFlow(t *testing.T) {
	v, addr, sent := barkFixture(t, "{\"code\":200}")
	v.value = addr
	a, _, _ := fuseToolsFixture(t)
	a.fuseLoadBark()
	f := a.fuse
	f.cur.App, f.cur.Bundle = "Alma", fuseAlma
	rule := store.FusionRule{Kind: fuseTerm, Pane: herdrTestID, Pattern: "FAIL", Bark: true}
	r := fuseActivate(t, a, rule, nil)
	w := &herdrWatch{hits: map[*fuseRunState]*herdrHits{r: {}}, ready: true, cancel: func() {}}
	f.tools.watches = map[string]*herdrWatch{rule.Pane: w}
	for range 50 {
		w.line("FAIL local command", false)
	}
	a.fuseWatchTick()
	if len(sent) != 1 || r.pending.hits != 50 || (<-sent)["body"] != "终端规则已命中" {
		t.Fatal("终端批量命中只应推送一次固定提醒")
	}
	a.fusePauseRule(r)
	a, _, _, _, clicks := webFixture(t)
	a.fuseLoadBark()
	u := &a.fuse.tools
	first, second := testWebRule(fuseWebClick), testWebRule("")
	first.Bark, second.Bark = true, true
	first.BarkText, second.BarkText = "开始", "结束"
	u.edit = &first
	u.plan = []fusePlanStep{{rule: &first, sample: "构建成功 #1"}, {rule: &second, sample: "构建成功 #2"}}
	if results := a.fuseSimulate(); len(results) != 2 || results[1].issue != "" || len(sent) != 0 || *clicks != 0 {
		t.Fatal("流程模拟不可发送", results)
	}
	if err := a.fuseCommitPlan(false); err != nil {
		t.Fatal(err)
	}
	for _, r := range u.runs {
		if r.rule.Next != "" {
			a.fuseConsider(r, "构建成功 #1")
			a.fuseConsider(r.flow.steps[1], "构建成功 #2")
			break
		}
	}
	if len(sent) != 2 || (<-sent)["body"] != "开始" || (<-sent)["body"] != "结束" || *clicks != 1 {
		t.Fatal("流程每条规则独立限频，不应吞掉其他规则的通知")
	}
}

func TestFuseBarkCompact(t *testing.T) {
	v, _, sent := barkFixture(t, "")
	v.value = "test-device"
	a, tt, _ := fuseToolsFixture(t)
	tt.SetSize(327, 490)
	a.fuseRuleEdit(actionArea())
	toolsClick(t, tt, "通知")
	toolsClick(t, tt, "手机推送（Bark）")
	u := &a.fuse.tools
	if a.bark.host != "api.day.app" || len(sent) != 0 {
		t.Fatal("没有复用钥匙串保存的设备")
	}
	flowShot(t, tt, "bark-small")
	if b, ok := tt.Find("设备设置"); !ok || b.Y+b.H > 441 {
		t.Fatal("开启后设备连接行被底栏挡住", b)
	}
	tt.SetSize(327, 690)
	toolsClick(t, tt, "高亮")
	if u.edit.Bark || tt.HasText("手机推送（Bark）") {
		t.Fatal("改成高亮时应退出独立通知")
	}
	chooseMoreAction(t, tt, "同时通知")
	toolsClick(t, tt, "手机推送（Bark）")
	u.edit.BarkText = "构建完成，可以查看结果了"
	flowShot(t, tt, "bark-highlight")
	en := langEN.Load()
	defer langEN.Store(en)
	langEN.Store(true)
	flowShot(t, tt, "bark-en")
	langEN.Store(en)
	toolsClick(t, tt, "手机推送（Bark）")
	toolsClick(t, tt, "仅保存")
	saved := a.store.Settings().FusionRules[0]
	if saved.Bark || saved.BarkText != "" || saved.Action != fuseHighlight {
		t.Fatal("关闭推送应保留主动作，清空提醒语")
	}
}

func TestFuseBarkIdle(t *testing.T) {
	v, addr, sent := barkFixture(t, `{"code":200}`)
	v.value = addr
	old := barkIdleSeconds
	t.Cleanup(func() { barkIdleSeconds = old })
	idle := float64(59)
	barkIdleSeconds = func() float64 { return idle }
	a, sys := draftTestApp(t)
	a.fuseLoadBark()
	rule := actionArea()
	rule.Bark, rule.BarkOptions.IdleSeconds, rule.Action, rule.Param = true, 60, fuseCopy, "构建 \\1"
	r := fuseActivate(t, a, rule, nil)
	a.fuseConsider(r, "构建成功 #1")
	if len(sent) != 0 || sys.clip != "构建 1" || !strings.Contains(r.event.bark.text, "使用中") {
		t.Fatal("活动期间应只执行本地动作", r.event)
	}
	idle = 60
	a.fuseConsider(r, "构建成功 #2")
	if len(sent) != 1 || sys.clip != "构建 2" {
		t.Fatal("空闲阈值到达后应立即推送")
	}
}

func TestFuseBarkResults(t *testing.T) {
	for _, mode := range []string{"success", "failure", "timeout", "cancel", "disabled", "initial-timeout", "expiry-after-switch"} {
		t.Run(mode, func(t *testing.T) {
			v, addr, sent := barkFixture(t, `{"code":200}`)
			v.value = addr
			a, _, now, _, _ := webFixture(t)
			a.fuseLoadBark()
			last, err := a.store.SaveFusionRule(testWebRule(""), nil)
			if err != nil {
				t.Fatal(err)
			}
			rule := testWebRule(fuseWebClick)
			rule.Bark = true
			rule.BarkOptions = store.FusionBarkOptions{Results: true, Success: "完成", Failure: "失败", Timeout: "超时"}
			if mode == "disabled" {
				rule.BarkOptions.Failure = ""
			}
			rule.Next, rule.Confirm, rule.Success, rule.Failure, rule.WaitSeconds = last.ID, true, "成功", "网页失败", 12
			r := fuseActivate(t, a, rule, nil)
			q := r.flow
			expire := func() {
				*now = q.until
				if !a.flowExpired(q) || a.flowExpired(q) {
					t.Fatal("单次超时")
				}
			}
			if mode == "initial-timeout" {
				expire()
			} else {
				r.receipt.read.primed = true
				a.fuseConsider(r, "构建成功 #1")
				if len(sent) != 0 || !r.waitingResult() {
					t.Fatal("等待回执期间不应发送", r.pending)
				}
				switch mode {
				case "cancel":
					a.fusePauseRule(r)
				case "expiry-after-switch":
					a.fuse.tools.stopFlow(q, "切窗")
					*now = q.until
					a.flowExpired(q)
				case "failure", "disabled":
					a.fuseAcceptResult(r, fuseScan{}, macos.FusionArea{Lines: []string{"成功", "网页失败"}}, &fuseActionBatch{})
				case "success", "timeout":
					a.fuseAcceptResult(r, fuseScan{}, macos.FusionArea{Lines: []string{"成功"}}, &fuseActionBatch{})
					if len(sent) != 0 || q.index != 1 {
						t.Fatal("流程中途误发")
					}
					if mode == "timeout" {
						expire()
					} else {
						a.fuseConsider(q.steps[1], "构建成功 #2")
					}
				}
			}
			want := map[string]string{"success": "完成", "failure": "失败", "timeout": "超时", "initial-timeout": "超时"}[mode]
			if want == "" {
				if len(sent) != 0 {
					t.Fatal("误发")
				}
				return
			}
			if len(sent) != 1 || (<-sent)["body"] != want {
				t.Fatal("结果通知不符", want)
			}
		})
	}
}

func TestFuseBarkLocalResults(t *testing.T) {
	v, addr, sent := barkFixture(t, `{"code":200}`)
	v.value = addr
	a, _ := draftTestApp(t)
	a.fuseLoadBark()
	for _, action := range []string{fuseCopy, fuseHighlight} {
		rule := actionArea()
		rule.Action, rule.Bark = action, true
		rule.BarkOptions = store.FusionBarkOptions{Results: true, Success: "完成", Failure: "失败"}
		r := fuseActivate(t, a, rule, nil)
		a.fuseConsider(r, "构建成功 #22")
		if len(sent) != 1 || (<-sent)["body"] != map[string]string{fuseCopy: "完成", fuseHighlight: "失败"}[action] {
			t.Fatal("本地动作结果不符", r.pending)
		}
	}
}

func TestFuseBarkFrequency(t *testing.T) {
	for _, mode := range []string{"first", "every", "", "digest", "pause", "back"} {
		t.Run("rate-"+mode, func(t *testing.T) {
			v, addr, sent := barkFixture(t, `{"code":200}`)
			v.value = addr
			a, _, now := fuseToolsFixture(t)
			a.fuseLoadBark()
			rule := actionArea()
			rule.Bark, rule.BarkText = true, "完成"
			o := &rule.BarkOptions
			o.Frequency, o.Seconds = mode, 12
			idle := 100.
			if mode == "pause" || mode == "back" {
				old := barkIdleSeconds
				t.Cleanup(func() { barkIdleSeconds = old })
				barkIdleSeconds = func() float64 { return idle }
				o.Frequency, o.IdleSeconds = "digest", 60
			}
			r := fuseActivate(t, a, rule, nil)
			a.fuseHit(r, "构建成功 #01", 3, &fuseActionBatch{})
			*now = now.Add(11 * time.Second)
			a.fuseHit(r, "构建成功 #02", 2, &fuseActionBatch{})
			a.fuseFlushBark()
			if o.Frequency == "digest" && len(sent) != 0 {
				t.Fatal("提前汇总")
			}
			if mode == "pause" {
				a.fusePauseRule(r)
			}
			if mode == "back" {
				idle = 0
			}
			*now = now.Add(time.Second)
			a.fuseFlushBark()
			a.fuseFlushBark()
			if o.Frequency != "digest" {
				a.fuseConsider(r, "构建成功 #03")
			}
			if want := map[string]int{"first": 1, "every": 3, "": 2, "digest": 1}[mode]; len(sent) != want {
				t.Fatal(mode, len(sent), want)
			}
			if mode == "digest" && (<-sent)["body"] != "完成 × 5" {
				t.Fatal("应累计同批所有命中次数")
			}
			if mode == "first" {
				a.fusePauseRule(r)
				a.fuseResumeRule(r.rule)
				a.fuseConsider(a.fuse.tools.runs[r.rule.ID], "构建成功 #4")
				if len(sent) != 2 {
					t.Fatal("重新启用后首次未重置")
				}
			}
		})
	}
}

func TestFuseBarkOptionsUI(t *testing.T) {
	v, _, sent := barkFixture(t, `{"code":200}`)
	v.value = "test-device"
	a, tt, _, _, _ := webFixture(t)
	tt.SetSize(327, 770)
	rule := testWebRule(fuseWebClick)
	rule.Confirm = true
	rule.Success = "已收到"
	a.fuseRuleEdit(rule)
	chooseMoreAction(t, tt, "同时通知")
	toolsClick(t, tt, "手机推送（Bark）")
	toolsClick(t, tt, "推送时机")
	toolsClick(t, tt, "离开电脑才推送")
	toolsClick(t, tt, "5 分钟")
	toolsClick(t, tt, "按结果")
	toolsClick(t, tt, "失败提醒语")
	tt.Type("提交失败，请查看")
	tt.Frame()
	toolsClick(t, tt, "超时提醒语")
	tt.Type("还没收到回执")
	tt.Frame()
	tt.Scroll(140, 454, 0, 170)
	toolsClick(t, tt, "汇总")
	toolsClick(t, tt, "推送间隔秒数")
	tt.Type("120")
	tt.Frame()
	flowShot(t, tt, "bark-options")
	en := langEN.Load()
	defer langEN.Store(en)
	langEN.Store(true)
	flowShot(t, tt, "bark-options-en")
	langEN.Store(en)
	u := &a.fuse.tools
	if len(sent) != 0 {
		t.Fatal("编辑中外发")
	}
	o := u.edit.BarkOptions
	if o.IdleSeconds != 300 || !o.Results || o.Failure != "提交失败，请查看" || o.Timeout != "还没收到回执" || o.Frequency != "digest" || o.Seconds != 120 {
		t.Fatal(o)
	}
	tt.SetSize(327, 490)
	tt.Scroll(134, 304, 0, 300)
	toolsClick(t, tt, "每次")
	toolsClick(t, tt, "冷却")
	flowShot(t, tt, "bark-options-small")
	toolsClick(t, tt, "仅保存")
	o.Frequency = ""
	if rules := a.store.Settings().FusionRules; len(rules) != 1 || rules[0].BarkOptions != o {
		t.Fatal("设置未保存", rules, u.feedback)
	}
}

func TestFuseBarkValidationAndSharedStep(t *testing.T) {
	v, addr, sent := barkFixture(t, `{"code":200}`)
	v.value = addr
	a, _, _, _, _ := webFixture(t)
	a.fuseLoadBark()
	first := testWebRule(fuseWebClick)
	first.Bark = true
	for _, o := range []store.FusionBarkOptions{{Seconds: -1}, {Seconds: 86401}, {IdleSeconds: 7}, {Results: true, Failure: "  "}, {Results: true, Timeout: strings.Repeat("超", 81)}, {Frequency: "unknown"}} {
		first.BarkOptions = o
		if _, err := a.fuseMakeRun(first, nil, nil); err == nil {
			t.Fatal("应拒绝无效策略", o)
		}
	}
	save := func(rule store.FusionRule) store.FusionRule {
		out, err := a.store.SaveFusionRule(rule, nil)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	base := testWebRule(fuseWebClick)
	shared := save(base)
	base.Next = shared.ID
	original := save(base)
	base.Pattern = "另一组"
	save(base)
	a.fuseRuleEdit(original)
	step := a.fuse.tools.plan[1].rule
	step.Bark = true
	step.BarkOptions = store.FusionBarkOptions{Results: true, Success: "已完成", Frequency: "digest", Seconds: 11, IdleSeconds: 30}
	if err := a.fuseCommitPlan(true); err != nil {
		t.Fatal(err)
	}
	if err := a.store.Flush(); err != nil {
		t.Fatal(err)
	}
	st, err := store.OpenDir(a.store.Dir(), bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	rules := st.Settings().FusionRules
	if len(rules) != 4 || rules[0].Bark || rules[1].Next != rules[3].ID || rules[2].Next != shared.ID || rules[3].BarkOptions != step.BarkOptions || len(sent) != 0 {
		t.Fatal("改动向其他流程传播或未保存", rules)
	}
}

func TestFuseBarkSettingsWithoutFusion(t *testing.T) {
	agentTestHome(t)
	v, addr, sent := barkFixture(t, `{"code":200}`)
	v.value = "existing-device"
	a, _, _, _ := fuseTestApp(t)
	if a.fuse != nil {
		t.Fatal("应从未融合状态开始")
	}
	a.fuseLoadBark()
	a.openSettings()
	a.setQuery = "bark"
	tt := ui.NewTester(a.settingsView, 880, 620)
	tt.Frame()
	if !tt.HasText("api.day.app") || tt.HasText("existing-device") {
		t.Fatal("搜索设置应只显示原有服务域名", tt.Texts())
	}
	toolsClick(t, tt, "更换")
	toolsClick(t, tt, "粘贴 Bark 推送地址或设备密钥")
	tt.Type(addr)
	tt.Frame()
	rule := actionArea()
	rule.Bark = true
	if a.bark.check(&rule) != nil || v.value != "existing-device" {
		t.Fatal("编辑中的新设备不能影响已保存设备")
	}
	a.bark.resetForm() // 关闭设置
	tt.Frame()
	if a.bark.input != "" || !tt.HasText("api.day.app") || a.bark.changing {
		t.Fatal("关闭后不应保留密钥草稿")
	}
	toolsClick(t, tt, "更换")
	toolsClick(t, tt, "粘贴 Bark 推送地址或设备密钥")
	tt.Type(addr)
	tt.Frame()
	toolsClick(t, tt, "保存设备")
	if a.bark.input != "" || v.value != addr || len(sent) != 0 {
		t.Fatal("未融合时应可单独更新设备")
	}
	a.fuseEnterTarget()
	run := fuseActivate(t, a, rule, nil)
	a.fuseConsider(run, "构建成功 #2")
	if len(sent) != 1 || (<-sent)["device_key"] != "test-device" {
		t.Fatal("进入融合后没有使用已保存的设备")
	}
}

func TestFuseBarkDeviceSwitch(t *testing.T) {
	v, addr, sent := barkFixture(t, `{"code":200}`)
	v.value = addr
	a, _, now := fuseToolsFixture(t)
	a.fuseLoadBark()
	rule := actionArea()
	rule.Bark = true
	rule.BarkOptions.Frequency = "digest"
	run := fuseActivate(t, a, rule, nil)
	a.fuseConsider(run, "构建成功 #1")
	if run.bark.digest == nil {
		t.Fatal("缺少待发汇总")
	}
	old := fuseAsync
	t.Cleanup(func() { fuseAsync = old })
	var save func()
	fuseAsync = func(job func()) { save = job }
	a.bark.input = strings.Replace(addr, "test-device", "next-device", 1)
	a.fuseSaveBark(false)
	if run.bark.digest != nil || a.bark.check(&rule) == nil {
		t.Fatal("切换时应撤销汇总并暂停推送")
	}
	a.fuse = nil
	save()
	if err := a.bark.check(&rule); err != nil || a.bark.busy {
		t.Fatal("切换期间退出融合不应丢失设备", err)
	}
	fuseAsync = old
	a.fuseEnterTarget()
	*now = now.Add(time.Minute)
	a.fuseFlushBark()
	if len(sent) != 0 {
		t.Fatal("汇总不应转发给新设备")
	}
	rule.BarkOptions.Frequency = "every"
	next := fuseActivate(t, a, rule, nil)
	a.fuseConsider(next, "构建成功 #2")
	if len(sent) != 1 || (<-sent)["device_key"] != "next-device" {
		t.Fatal("新监听未使用切换后的设备")
	}
}

func TestFuseBarkNotificationStep(t *testing.T) {
	v, _, sent := barkFixture(t, `{"code":200}`)
	v.value = "test-device"
	a, tt, _, _, clicks := webFixture(t)
	u := &a.fuse.tools
	tt.SetSize(320, 760)
	first := testWebRule(fuseWebClick)
	a.fuseRuleEdit(first)
	tt.Frame()
	if tt.HasText("手机推送（Bark）") {
		t.Fatal("普通网页操作常驻了推送")
	}
	a.fusePlanAdd()
	u.edit.Pattern = "已下载"
	toolsClick(t, tt, "通知")
	toolsClick(t, tt, "手机推送（Bark）")
	u.edit.BarkText = "下载结束"
	a.fusePlanSelect(0)
	tt.Frame()
	if u.edit.Bark || u.bark.open || tt.HasText("推送时机") || !tt.HasText("手机推送（Bark）") || u.edit.Web != first.Web || u.edit.Action != fuseWebClick { // 摘要取 fuseActionName（fusion_action_view.go）
		t.Fatal("第一步只应显示第二步的通知摘要", tt.Texts())
	}
	flowShot(t, tt, "notify-first")
	a.fusePlanSelect(1)
	tt.Frame()
	if !u.edit.Bark || u.edit.Action != "" || !tt.HasText("推送时机") {
		t.Fatal("切回通知步骤时未显示配置", tt.Texts())
	}
	flowShot(t, tt, "notify-flow")
	if err := a.fuseCommitPlan(true); err != nil {
		t.Fatal(err)
	}
	rules := a.store.Settings().FusionRules
	if len(rules) != 2 {
		t.Fatal(rules)
	}
	for _, r := range rules {
		if r.Pattern == "已下载" {
			if !r.Bark || r.BarkText != "下载结束" || r.Action != "" {
				t.Fatal(r)
			}
		} else if r.Bark || r.Web != first.Web || r.Action != first.Action || r.Next == "" {
			t.Fatal(r)
		}
	}
	if len(sent) != 0 || *clicks != 0 {
		t.Fatal("仅保存时不应执行")
	}
}

func TestFuseBarkExistingCombined(t *testing.T) {
	v, _, sent := barkFixture(t, `{"code":200}`)
	v.value = "test-device"
	a, tt, _, _, clicks := webFixture(t)
	tt.SetSize(327, 740)
	rule := testWebRule(fuseWebClick)
	rule.Bark, rule.BarkText = true, "发布完成"
	rule.BarkOptions.IdleSeconds = 60
	a.fuseRuleEdit(rule)
	tt.Frame()
	if tt.HasText("手机推送（Bark）") {
		t.Fatal("组合规则默认收起推送设置")
	}
	toolsClick(t, tt, "通知")
	if !tt.HasText("推送时机") {
		t.Fatal(tt.Texts())
	}
	toolsClick(t, tt, "通知")
	if tt.HasText("推送时机") {
		t.Fatal("无法折叠通知")
	}
	toolsClick(t, tt, "仅保存")
	rules := a.store.Settings().FusionRules
	if len(rules) != 1 || !rules[0].Bark || rules[0].BarkText != rule.BarkText || rules[0].BarkOptions.IdleSeconds != 60 || rules[0].Action != rule.Action || rules[0].Web != rule.Web || *clicks != 0 || len(sent) > 0 {
		t.Fatal(rules)
	}
}

func TestFuseBarkTerminalEvent(t *testing.T) {
	v, _, sent := barkFixture(t, `{"code":200}`)
	v.value = "test-device"
	a, tt, _ := fuseToolsFixture(t)
	a.fuse.cur.Bundle, a.fuse.cur.App = fuseAlma, "Alma"
	tt.SetSize(320, 660)
	a.fuseRuleEdit(store.FusionRule{Kind: fuseArea, Pane: herdrTestID, TerminalEvent: termDone})
	toolsClick(t, tt, "通知")
	toolsClick(t, tt, "手机推送（Bark）")
	if !a.fuse.tools.edit.Bark || a.fuse.tools.edit.TerminalEvent != termDone {
		t.Fatal(a.fuse.tools.edit)
	}
	flowShot(t, tt, "notify-terminal")
	toolsClick(t, tt, "复制")
	if tt.HasText("手机推送（Bark）") || a.fuse.tools.edit.Bark || len(sent) != 0 {
		t.Fatal("通知不应随动作残留")
	}
}
