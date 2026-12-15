package main

import (
	"strings"
	"testing"
)

func TestFuseSampleTrial(t *testing.T) {
	a, tt, _, d, clicks := webFixture(t)
	tt.SetSize(327, 740)
	r := testWebRule(fuseWebSend)
	a.fuseRuleEdit(r)
	u := &a.fuse.tools
	u.startSample(a.fuse.cur)
	p := u.sample
	line := "构建成功 #123"
	p.accept(fuseScan{}, []string{"检查依赖", line, "准备发布"})
	toolsClick(t, tt, line)
	if !u.trialOpen || u.example != line || len(u.trial.ranges) != 1 || !strings.Contains(u.feedback, "请检查构建 123") || p.held {
		t.Fatalf("点击高亮行未试跑 %v %v %q %q %v", u.trialOpen, u.trial, u.example, u.feedback, tt.Texts())
	}
	flowShot(t, tt, "preview-trial")
	toolsClick(t, tt, "检查依赖")
	if u.example != "检查依赖" || len(u.trial.ranges) != 0 || u.feedback != "样例未命中" {
		t.Fatal(u.example, u.feedback, tt.Texts())
	}
	if u.edit.Pattern != r.Pattern || !u.edit.Regex || *clicks != 0 || d.enters != 0 || d.clip != "原剪贴板" || len(u.runs) != 0 || len(a.store.Settings().FusionRules) != 0 {
		t.Fatal("试跑不应修改条件、启用规则或发送内容")
	}
	u.edit.Pattern = "["
	toolsClick(t, tt, "准备发布")
	if u.example != "准备发布" || !strings.Contains(u.feedback, "请检查正则表达式") {
		t.Fatal("错误条件应返回同样的试跑反馈", u.feedback)
	}
}

func TestFuseSampleTrialGesture(t *testing.T) {
	a, tt, _, _, _ := webFixture(t)
	tt.SetSize(327, 490)
	a.fuseRuleEdit(actionArea())
	u := &a.fuse.tools
	u.startSample(a.fuse.cur)
	p := u.sample
	line := "构建成功 #123"
	p.accept(fuseScan{}, []string{"准备编译", line, "完成"})
	tt.Frame()
	b, ok := tt.Find(line)
	if !ok {
		t.Fatal(tt.Texts())
	}
	y := b.Y + b.H/2
	tt.Press(b.X+2, y)
	tt.Move(b.X+40, y)
	tt.Release(b.X+40, y)
	tt.Frame()
	if !p.held || !tt.HasText("替换为关键词") || u.trialOpen || u.example != "" || u.feedback != "" {
		t.Fatal("拖选不应触发试跑", tt.Texts())
	}
	toolsClick(t, tt, "取消")
	tt.Press(b.X+2, y)
	tt.Release(b.X+2, b.Y+b.H+8)
	tt.Frame()
	if u.trialOpen || u.example != "" || u.feedback != "" {
		t.Fatal("跨行松开不应试跑")
	}
	if p.held {
		toolsClick(t, tt, "取消")
	}
	tt.Press(b.X+38, y)
	p.accept(fuseScan{}, []string{"准备编译", "构建成功 #999", "完成"})
	tt.Release(b.X+38, y)
	tt.Frame()
	if u.trialOpen || u.example != "" || u.feedback != "" {
		t.Fatal("按下后行已变化，不应拿新内容试跑")
	}
}

func TestFuseSampleTrialOriginalLine(t *testing.T) {
	a, tt, _, _, _ := webFixture(t)
	tt.SetSize(327, 740)
	a.fuseRuleEdit(actionArea())
	u := &a.fuse.tools
	u.startSample(a.fuse.cur)
	line := strings.Repeat("log ", 42) + "构建成功 #312"
	u.sample.accept(fuseScan{}, []string{line})
	re, _ := fuseCompile(*u.edit)
	excerpt := fuseMatches(re, line).excerpt
	toolsClick(t, tt, excerpt)
	if excerpt == line || u.example != line || len(u.trial.ranges) != 1 {
		t.Fatal("试跑应使用完整原文", u.example, excerpt)
	}
	u.sample.accept(fuseScan{}, []string{"另一行"})
	tt.Frame()
	if u.example != line || !strings.Contains(u.feedback, "样例命中") {
		t.Fatal("后续预览不能覆盖已有试跑样例", u.feedback)
	}
	a.fusePlanAdd()
	if u.example != "" || u.trialOpen || u.feedback != "" || u.sample != nil {
		t.Fatal("试跑不应跨步骤保留")
	}
	u.edit.Change = true
	u.startSample(a.fuse.cur)
	u.sample.accept(fuseScan{}, []string{line})
	tt.Frame()
	if tt.HasText(excerpt) || !tt.HasText("只比对框内画面，不识别文字。预览不执行动作。") {
		t.Fatal("画面变化不展示文字试跑", tt.Texts())
	}
}
