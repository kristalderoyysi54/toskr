package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

var exampleApps = []string{fuseAlma, fuseOtty, "com.openai.codex", macos.ClaudeDesktop, egoLite, "com.apple.Terminal", "other.app"}

func TestFuseExampleConditions(t *testing.T) {
	a, _, _, d, clicks := webFixture(t)
	actions := map[string]bool{}
	for _, bundle := range exampleApps {
		a.fuse.cur.Bundle = bundle
		for _, x := range fuseExamples(bundle) {
			for e := &x; e != nil; e = e.next {
				r := e.rule
				actions[r.Action] = true
				if r.Bundle != bundle || r.Kind != fuseArea || r.ID != "" || r.Area.W != 0 || r.Web.Role != "" || r.Note != "" || r.Pane != "" {
					t.Fatal("实例不应自带目标", x.title)
				}
				re, err := fuseCompile(r)
				if err != nil || !r.Change && (!fuseHasMatch(re, e.sample) || fuseHasMatch(re, "unrelated")) {
					t.Fatal(x.title, err)
				}
				if fuseTakesText(r.Action) {
					if result, issue := a.fusePreviewValue(r, re, e.sample); issue != "" || result == "" {
						t.Fatal(x.title, issue)
					}
				}
				r.Area = actionArea().Area
				switch r.Action {
				case fuseSave:
					r.Section = store.SectionInbox
				case fuseReply:
					n := sampleAnswerRule(a)
					r.Note, r.Rows, r.Digest = n.Note, n.Rows, n.Digest
				case fuseWrite, fuseReplaceWrite:
					r.Web = store.FusionWebTarget{Origin: "app", Role: "AXTextArea", Page: strings.Repeat("a", 64), Label: "询问", X: .45, Y: .9}
					if bundle == fuseOtty {
						r.Web = store.FusionWebTarget(testOttyTarget())
					}
				case fuseWebClick, fuseWebEnter, fuseWebSend:
					r.Web = testWebRule(r.Action).Web
				}
				if r.Bark {
					if _, err := a.fuseMakeStep(r, nil, nil, false); err == nil {
						t.Fatal("无设备不应开启推送")
					}
					continue
				}
				if _, err := a.fuseMakeStep(r, nil, nil, false); err != nil {
					t.Fatal(bundle, x.title, err)
				}
			}
		}
	}
	for _, kind := range []string{"", fuseCopy, fuseReplace, fuseReplaceWrite, fuseSave, fuseReply, fuseText, fuseWrite, fuseWebSend, fuseWebEnter, fuseWebClick, fuseReveal, fuseHighlight} {
		if !actions[kind] {
			t.Fatal("缺少动作实例", kind)
		}
	}
	if d.writes != 0 || *clicks != 0 || d.enters != 0 || len(a.fuse.tools.runs) != 0 {
		t.Fatal("实例检查引发实际动作")
	}
}

func TestFuseExampleAreaEditor(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	f := a.fuse
	f.cur.App, f.cur.Bundle, f.cur.Title = "Alma", fuseAlma, "Herdr · 本地开发"
	tt.SetSize(320, 640)
	toolsClick(t, tt, "实例")
	flowShot(t, tt, "examples-alma")
	toolsClick(t, tt, "开发服务 · 复制本地地址")
	u := &f.tools
	if u.examples || u.edit == nil || u.edit.Kind != fuseArea || u.example == "" || u.edit.Action != fuseCopy || !tt.HasText("框选监听区域") {
		t.Fatal(tt.Texts())
	}
	r := actionArea()
	r.Bundle = fuseAlma
	saved, err := a.store.SaveFusionRule(r, nil)
	if err != nil {
		t.Fatal(err)
	}
	a.fuseRuleEdit(saved)
	toolsClick(t, tt, "实例")
	toolsClick(t, tt, "构建出错 · 展开右栏")
	if !u.examples || u.edit.Pattern != r.Pattern {
		t.Fatal("草稿被覆盖")
	}
	toolsClick(t, tt, "替换草稿")
	if u.edit.ID != saved.ID || u.edit.Area != r.Area || !slices.Equal(u.edit.Exclude, r.Exclude) || u.edit.Action != fuseReveal || u.example == "" || len(u.runs) != 0 || a.store.Settings().FusionRules[0].Pattern != saved.Pattern {
		t.Fatal("替换草稿时改变了原规则或范围")
	}
	legacy, err := a.store.SaveFusionRule(store.FusionRule{Kind: fuseTerm, Bundle: fuseAlma, Pattern: "FAIL", Pane: herdrTestID}, nil)
	if err != nil {
		t.Fatal(err)
	}
	u.clearEditor()
	tt.Frame()
	if tt.HasText("终端触发器") {
		t.Fatal("不能从旧规则启动窗格选择")
	}
	toolsClick(t, tt, "改为区域提醒")
	if u.edit.ID != legacy.ID || u.edit.Pattern != "FAIL" || u.edit.Kind != fuseArea || u.edit.Pane != "" || !tt.HasText("框选监听区域") {
		t.Fatal("旧 Alma 规则未转成待框选草稿", tt.Texts())
	}
	toolsClick(t, tt, "删除规则")
	toolsClick(t, tt, "取消")
	if len(a.store.Settings().FusionRules) != 2 {
		t.Fatal("取消转换不得丢失旧规则")
	}
	u.edit.Area = r.Area
	toolsClick(t, tt, "仅保存")
	rules := a.store.Settings().FusionRules
	i := slices.IndexFunc(rules, func(x store.FusionRule) bool { return x.ID == legacy.ID })
	if len(rules) != 2 || i < 0 || rules[i].Pane != "" || rules[i].Kind != fuseArea || rules[i].Pattern != legacy.Pattern {
		t.Fatal("旧规则未原位转换")
	}
}

func TestFuseAnyFlow(t *testing.T) {
	for _, bundle := range exampleApps {
		t.Run(bundle, func(t *testing.T) {
			a, tt, now, d, _ := webFixture(t)
			f := a.fuse
			f.cur.Bundle, d.front.BundleID = bundle, bundle
			u := &f.tools
			tt.SetSize(330, 940)
			a.fuseRuleEdit(actionArea())
			toolsClick(t, tt, "＋ 新建下一步")
			if len(u.plan) != 2 {
				t.Fatal(tt.Texts())
			}
			u.plan[0].sample = "构建成功 #28"
			u.edit.Pattern, u.edit.Action, u.edit.WaitSeconds = "已完成", fuseCopy, 8
			u.plan[1].sample = "已完成"
			if result := a.fuseSimulate(); len(result) != 2 || result[0].issue != "" || result[1].issue != "" || d.writes != 0 {
				t.Fatal(result)
			}
			if err := a.fuseCommitPlan(false); err != nil {
				t.Fatal(err)
			}
			rules := a.store.Settings().FusionRules
			if len(rules) != 2 || rules[0].Next != rules[1].ID {
				t.Fatal("串行关系未保存")
			}
			q := u.runs[rules[0].ID].flow
			batch := &fuseActionBatch{}
			a.fuseMatchBatch(q.steps[1], []string{"已完成"}, batch)
			a.fuseMatchBatch(q.steps[0], []string{"构建成功 #28"}, batch)
			a.fuseMatchBatch(q.steps[1], []string{"已完成"}, batch)
			if q.index != 1 || d.writes != 0 || q.stopped.Load() || !q.until.Equal(now.Add(8*time.Second)) {
				t.Fatal("不能对同一帧连触发")
			}
			a.fuseMatchBatch(q.steps[1], []string{"已完成"}, &fuseActionBatch{})
			if !q.stopped.Load() || d.writes != 1 || d.clip != "已完成" {
				t.Fatal("新输出未完成第二步", q.steps[1].pending)
			}
		})
	}
}

func TestFuseAnyFlowConfirmation(t *testing.T) {
	a, tt, now := fuseToolsFixture(t)
	r := actionArea()
	r.Action, r.Param, r.WaitSeconds = fuseText, "确认后填写", 3
	a.fuseRuleEdit(r)
	a.fusePlanAdd()
	u := &a.fuse.tools
	u.edit.Pattern = "之后"
	if err := a.fuseCommitPlan(false); err != nil {
		t.Fatal(err)
	}
	first := u.runs[a.store.Settings().FusionRules[0].ID]
	a.fuseMatchBatch(first, []string{"构建成功 #28"}, &fuseActionBatch{})
	*now = now.Add(10 * time.Second)
	if first.flow.index != 0 || a.flowExpired(first.flow) || first.pending == nil || !first.needsConfirmation() {
		t.Fatal("确认前不得推进或因未匹配超时", first.pending)
	}
	toolsClick(t, tt, "忽略本次")
	if !first.flow.stopped.Load() || first.flow.index != 0 {
		t.Fatal("忽略后应终止流程")
	}
}
