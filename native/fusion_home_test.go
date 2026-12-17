package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
)

func TestFuseHomePriority(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	f := a.fuse
	f.cur.Bundle, f.cur.App, f.cur.Title = "com.openai.codex", "Codex", "查看当前功能修改 (2)"
	f.seenID, f.seen = f.cur.ID, macos.Rect{W: 950, H: 747}
	tt.SetSize(327, 544)
	tt.Move(319, 52)
	flowShot(t, tt, "home-empty")
	above := func(first, last string) {
		t.Helper()
		tt.Frame()
		x, ok := tt.Find(first)
		y, found := tt.Find(last)
		if !ok || !found || x.Y+x.H > y.Y {
			t.Errorf("%s 应在 %s 上方，实际 %v、%v", first, last, x, y)
		}
	}
	above("框选区域", "绑定笔记文件夹")
	if !a.fuseSetFolder(f.cur.Bundle, a.store.AddSection("Codex")) {
		t.Fatal("准备文件夹失败")
	}
	rule := actionArea()
	rule.Pattern, rule.Regex, rule.Action, rule.Exclude = "步骤", false, fuseReveal, nil
	r := fuseActivate(t, a, rule, nil)
	r.primed = true
	flowShot(t, tt, "home-live")
	a.fuseHit(r, "— 将第一步提取的订单号、构建编号等直接用于后续步骤。", 5, &fuseActionBatch{})
	flowShot(t, tt, "home-hit")
	above("标为已读", "正在监听")
	above("正在监听", "打开")
	if !tt.HasText("共 5 次") || tt.HasText("忽略本次") {
		t.Fatal("普通提醒只保留一个已读操作，并显示该规则的命中次数", tt.Texts())
	}
	toolsClick(t, tt, "标为已读")
	if r.pending != nil || f.tools.runs[r.rule.ID] != r || len(f.tools.history) != 1 {
		t.Fatal("读完提醒后应保留监听和执行记录")
	}
	toolsClick(t, tt, "暂停")
	flowShot(t, tt, "home-paused")
	toolsClick(t, tt, "启用")
	if f.tools.runs[r.rule.ID] == nil {
		t.Fatal("无法从首页恢复监听")
	}
}

func TestFuseHomeReview(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	tt.SetSize(327, 490)
	rule := actionArea()
	alert := fuseActivate(t, a, rule, nil)
	rule.Pattern, rule.Regex, rule.Action, rule.Param = "请回复", false, fuseText, "已收到"
	draft := fuseActivate(t, a, rule, nil)
	alert.primed, draft.primed = true, true
	a.fuseConsider(alert, "构建成功 #128")
	a.fuseConsider(draft, "请回复")
	tt.Move(318, 50)
	flowShot(t, tt, "home-review")
	tt.Frame()
	confirm, ok := tt.Find("确认填入 Claude")
	read, found := tt.Find("标为已读")
	if !ok || !found || confirm.Y >= read.Y {
		t.Fatal("待确认项应先于普通提醒", tt.Texts())
	}
	toolsClick(t, tt, "忽略本次")
	if draft.pending != nil || alert.pending == nil {
		t.Fatal("忽略填入不应清掉其他命中")
	}
	a.fuseConsider(draft, "请回复")
	if draft.pending == nil {
		t.Fatal("第二次命中未出现")
	}
	draft.pending.failed, draft.pending.result = true, "内容有变化，请重新选择"
	tt.Move(318, 50)
	flowShot(t, tt, "home-failure")
	toolsClick(t, tt, "标为已读")
	if draft.pending != nil || alert.pending == nil {
		t.Fatal("首先处理失败的动作，保留普通提醒")
	}
}

func TestFuseHomeEnglish(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	defer langEN.Store(langEN.Load())
	langEN.Store(true)
	tt.SetSize(327, 490)
	tt.Move(318, 50)
	flowShot(t, tt, "home-start-en")
	toolsClick(t, tt, "Select an area")
	if a.fuse.tools.picking == nil {
		t.Fatal("新用户应直接进入框选")
	}
	a.fuse.cancelScope()
	rule := actionArea()
	rule.Pattern, rule.Regex, rule.Action = "Build completed successfully on the target platform", false, fuseReveal
	r := fuseActivate(t, a, rule, nil)
	r.primed = true
	a.fuseHit(r, rule.Pattern+" — all 24 checks passed.", 125, &fuseActionBatch{})
	flowShot(t, tt, "home-en")
	toolsClick(t, tt, "Mark as read")
	if r.pending != nil {
		t.Fatal("英文窄栏无法标记已读")
	}
}

// 空状态只剩一句用途和一个全宽主按钮：没有外层卡片、图标徽章和「规则保存在本机…」那句小字。
func TestFuseHomeEmptyState(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	tt.SetSize(327, 490)
	tt.Frame()
	for _, gone := range []string{"规则保存在本机", "区域提醒", "指定关键词或画面变化"} {
		if tt.HasText(gone) {
			t.Fatal("空状态不应再有", gone, tt.Texts())
		}
	}
	line, ok := tt.Find("窗口里出现指定内容时提醒你")
	button, found := tt.Find("框选区域")
	if !ok || !found || button.W < 290 || button.Y < line.Y+line.H {
		t.Fatal("一句话在上，下面是全宽主按钮", line, button)
	}
	// 终端里「终端直连」是主按钮下面的文字链接，不是第二个同款按钮。
	a.fuse.cur.Bundle, a.fuse.cur.App = fuseAlma, "Alma"
	tt.Frame()
	link, linked := tt.Find("终端直连")
	if !linked || link.Y < button.Y+button.H || link.W > button.W/2 {
		t.Fatal("终端直连应是主按钮下方的文字链接", link, button)
	}
	flowShot(t, tt, "home-empty-terminal")
}

// 规则行：状态只剩行首的小圆点；暂停、编辑平时不画，指针停在行上或键盘焦点进到行里时才出现。
func TestFuseRuleRowStatusDot(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	tt.SetSize(327, 490)
	tt.UseScreenReader()
	r := fuseActivate(t, a, actionArea(), nil)
	r.primed = true
	tt.Move(5, 480)
	settled(tt, false)
	dot, ok := tt.Find("正在监听")
	if !ok || dot.W > 10 || dot.H > 10 {
		t.Fatal("状态应是行首的小圆点，不是胶囊", dot, tt.Texts())
	}
	edit, found := tt.Find("编辑规则")
	if !found {
		t.Fatal(tt.Texts())
	}
	ink := func() int {
		img := tt.Image()
		s := img.Bounds().Dx() / 327
		bg := img.RGBAAt(int(edit.X)*s+1, int(edit.Y)*s+1)
		n := 0
		for y := int(edit.Y) * s; y < int(edit.Y+edit.H)*s; y++ {
			for x := int(edit.X) * s; x < int(edit.X+edit.W)*s; x++ {
				p := img.RGBAAt(x, y)
				d := int(p.R) - int(bg.R)
				if d < 0 {
					d = -d
				}
				if d > 40 {
					n++
				}
			}
		}
		return n
	}
	if ink() != 0 {
		t.Fatal("指针不在行上时不应画出操作")
	}
	tt.Move(dot.X+80, dot.Y+dot.H/2)
	settled(tt, false)
	if ink() == 0 {
		t.Fatal("指针停在行上时应出现操作")
	}
	tt.Move(5, 480)
	settled(tt, false)
	for range 40 {
		if tt.Focused("编辑规则") {
			break
		}
		tt.Key(0, ui.KeyTab)
		tt.Frame()
	}
	settled(tt, false)
	if !tt.Focused("编辑规则") || ink() == 0 {
		t.Fatal("键盘焦点进到行里时操作应出现", tt.Focused("编辑规则"))
	}
	toolsClick(t, tt, "暂停")
	if a.fuse.tools.runs[r.rule.ID] != nil {
		t.Fatal("悬停出现的暂停应能点")
	}
	tt.Frame()
	if paused, ok := tt.Find("已暂停"); !ok || paused.W > 10 {
		t.Fatal("暂停后状态点应换成已暂停", paused)
	}
}
