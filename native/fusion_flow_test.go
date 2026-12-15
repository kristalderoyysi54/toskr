package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

func TestFuseWebPickRetainsSelection(t *testing.T) {
	a, tt, _, _, _ := webFixture(t)
	f := a.fuse
	start := testWebRule(fuseWebClick)
	a.fuseRuleEdit(start)
	r := f.tools.edit
	q := &fuseRegionPick{draft: r, web: true, frame: f.markBounds(), box: shot.Rect{X: 194, Y: 304, W: 12, H: 12}}
	old := fuseAsync
	defer func() { fuseAsync = old }()
	var jobs []func()
	fuseAsync = func(job func()) { jobs = append(jobs, job) }
	a.fusePickWeb(q, 400, 500)
	if r.Web != start.Web {
		t.Error("核对新位置期间丢失了原目标")
	}
	tt.Frame()
	if slices.Contains(tt.Texts(), "仅保存") || slices.Contains(tt.Texts(), "启用一次") {
		t.Error("目标核对中仍可提交")
	}
	inspectFuseWeb = func(int32, uint32, macos.Rect, float64, float64) (macos.FusionWebTarget, bool) {
		return macos.FusionWebTarget{}, false
	}
	jobs[0]()
	if r.Web != start.Web {
		t.Error("重新选取失败清空了已确认目标")
	}
	inspectFuseWeb = func(_ int32, _ uint32, _ macos.Rect, x, y float64) (macos.FusionWebTarget, bool) {
		return macos.FusionWebTarget{Role: "AXButton", Label: "运行", Origin: "https://example.test", Page: "page", X: x, Y: y}, true
	}
	a.fusePickWeb(q, 400, 500)
	jobs[1]()
	r.Pattern = "确认提交"
	if r.Web.X != .5 || r.Web.Y != .62 || r.Web.Label != "运行" {
		t.Fatal("回填目标不符", r.Web)
	}
	fuseAsync = old
	toolsClick(t, tt, "仅保存")
	if len(a.store.Settings().FusionRules) != 1 {
		t.Fatal("选取后未能保存")
	}
	saved := a.store.Settings().FusionRules[0]
	a.fuseRuleEdit(saved)
	if f.tools.edit.Web != r.Web || saved.Pattern != "确认提交" {
		t.Fatal("重开后目标丢失")
	}
}

func TestFuseWebPickLatestWins(t *testing.T) {
	a, _, _, _, _ := webFixture(t)
	f := a.fuse
	r := testWebRule(fuseWebClick)
	r.Web = store.FusionWebTarget{}
	a.fuseRuleEdit(r)
	old := fuseAsync
	defer func() { fuseAsync = old }()
	var jobs []func()
	fuseAsync = func(job func()) { jobs = append(jobs, job) }
	for _, x := range []float64{4, 14} {
		a.fusePickWeb(&fuseRegionPick{draft: f.tools.edit, web: true, frame: f.markBounds(), box: shot.Rect{X: x, Y: 14, W: 12, H: 12}}, 100, 100)
	}
	jobs[1]()
	jobs[0]()
	if f.tools.edit.Web.X != .2 {
		t.Fatal("旧回调覆盖了新目标")
	}
}
func flowShot(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		for _, mode := range []string{"light", "dark"} {
			settled(tt, mode == "dark")
			save(t, filepath.Join(dir, name+"-"+mode+".png"), tt.Image())
		}
		settled(tt, false)
	}
}

func TestFuseWebPointDraft(t *testing.T) {
	a, tt, _, _, clicks := webFixture(t)
	tt.SetSize(327, 740)
	u := &a.fuse.tools
	start := testWebRule(fuseWebClick)
	start.Web = store.FusionWebTarget{}
	a.fuseRuleEdit(start)
	old := inspectFuseWeb
	inspectFuseWeb = func(int32, uint32, macos.Rect, float64, float64) (macos.FusionWebTarget, bool) {
		return macos.FusionWebTarget{}, false
	}
	a.fusePickWeb(&fuseRegionPick{draft: u.edit, web: true, frame: a.fuse.markBounds(), box: shot.Rect{X: 12, Y: 16, W: 12, H: 12}}, 100, 100)
	tt.Frame()
	flowShot(t, tt, "point")
	toolsClick(t, tt, "仅保存")
	if len(a.store.Settings().FusionRules) != 1 {
		t.Fatal("未保存位置")
	}
	r := a.store.Settings().FusionRules[0]
	if r.Web.X != .18 || r.Web.Y != .22 || *clicks != 0 {
		t.Fatal(r)
	}
	a.fuseResumeRule(r)
	if len(u.runs) > 0 || u.edit == nil {
		t.Fatal("未核对的位置不能执行")
	}
	inspectFuseWeb = old
	toolsClick(t, tt, "重新核对")
	if u.edit.Web.Label != "查看结果" || u.edit.Web.X != .18 {
		t.Fatal(u.edit)
	}
	toolsClick(t, tt, "启用一次")
	if len(u.runs) != 1 || *clicks != 0 {
		t.Fatal("重新核对后应就绪")
	}
}

func TestFusePlanOrderAndSave(t *testing.T) {
	a, tt, _, _, _ := webFixture(t)
	tt.SetSize(327, 990)
	u := &a.fuse.tools
	start := testWebRule(fuseWebClick)
	start.Pattern = "检查就绪"
	a.fuseRuleEdit(start)
	toolsClick(t, tt, "＋ 新建下一步")
	u.edit.Pattern = "构建已结束"
	toolsClick(t, tt, "＋ 新建下一步")
	if len(u.plan) != 3 {
		t.Fatal("追加步骤失败")
	}
	toolsClick(t, tt, "仅保存")
	if len(a.store.Settings().FusionRules) > 0 {
		t.Fatal("不完整流程不应写入")
	}
	*u.edit = testWebRule(fuseWebSend)
	u.edit.Confirm = true
	u.edit.Success, u.edit.Failure = "提交成功", "提交失败"
	tt.Frame()
	flowShot(t, tt, "sequence")
	drag(t, tt, "拖动步骤 3", "编辑步骤 2", 0)
	if u.planIndex() != 1 {
		t.Fatal("拖动顺序未更新", u.planIndex())
	}
	toolsClick(t, tt, "编辑步骤 1")
	if u.edit.Pattern != "检查就绪" {
		t.Fatal("步骤切换失败")
	}
	toolsClick(t, tt, "仅保存")
	saved := a.store.Settings().FusionRules
	if len(saved) != 3 || saved[0].Next != saved[1].ID || saved[1].Next != saved[2].ID || saved[2].Next != "" || saved[1].Action != fuseWebSend || saved[1].Success != "提交成功" {
		t.Fatalf("顺序或配置丢失 %+v", saved)
	}
	a.fuseRuleEdit(saved[0])
	if len(u.plan) != 3 {
		t.Fatal("重开后未展现所有步骤")
	}
	tt.SetSize(327, 490)
	flowShot(t, tt, "short")
	toolsClick(t, tt, "编辑步骤 2")
	u.edit.Pattern = "不该落盘"
	toolsClick(t, tt, "返回融合工具")
	if a.store.Settings().FusionRules[1].Pattern == "不该落盘" {
		t.Fatal("退出时误改原配置")
	}
	a.fuseResumeRule(saved[0])
	first := u.runs[saved[0].ID]
	if first == nil || len(first.flow.steps) != 3 || first.flow.steps[1].receipt == nil {
		t.Fatal("执行顺序丢失")
	}
}

func TestFusePlanShared(t *testing.T) {
	a, _, _, _, _ := webFixture(t)
	saveRule := func(pattern, next string) store.FusionRule {
		r := testWebRule(fuseWebClick)
		r.Pattern, r.Next = pattern, next
		out, err := a.store.SaveFusionRule(r, nil)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	b := saveRule("共享", "")
	first := saveRule("第一条", b.ID)
	second := saveRule("第二条", b.ID)
	a.fuseRuleEdit(first)
	a.fusePlanAdd()
	a.fuse.tools.edit.Pattern = "新增"
	if err := a.fuseCommitPlan(true); err != nil {
		t.Fatal(err)
	}
	saved := a.store.Settings().FusionRules
	if len(saved) != 5 || saved[0].Next != "" || saved[1].Next == b.ID || saved[2].Next != b.ID || saved[2].ID != second.ID {
		t.Fatal("改写了另一流程", saved)
	}
}

func TestFuseReceiptFlow(t *testing.T) {
	for _, mode := range []string{"成功", "失败优先", "超时", "暂停", "不可读"} {
		t.Run(mode, func(t *testing.T) {
			a, tt, now, d, _ := webFixture(t)
			tt.SetSize(327, 490)
			u := &a.fuse.tools
			old := fuseReadAI
			t.Cleanup(func() { core.WaitIdle(); fuseReadAI = old })
			sample, result := "等待", "发送成功"
			resultArea := store.FusionRect{X: .05, Y: .08, W: .9, H: .12}
			fuseReadAI = func(_ int32, _ uint32, _ macos.Rect, _ bool, areas []macos.FusionArea) (string, bool) {
				for i := range areas {
					area := &areas[i]
					if area.Limit == macos.Rect(resultArea) {
						if mode == "不可读" {
							area.BlockOCR = true
							continue
						}
						if len(area.Exclude) != 0 {
							t.Fatal("结果区继承了触发区排除")
						}
						area.Lines = strings.Split(result, "\n")
					} else {
						area.Lines = []string{sample}
					}
					area.Content = area.Limit
				}
				return "", true
			}
			next := actionArea()
			next.Bundle, next.Pattern, next.Regex = egoLite, "归档", false
			saved, err := a.store.SaveFusionRule(next, nil)
			if err != nil {
				t.Fatal(err)
			}
			rule := testWebRule(fuseWebSend)
			rule.Next, rule.Confirm, rule.Success, rule.Failure, rule.ResultArea = saved.ID, true, "发送成功", "发送失败", resultArea
			r := fuseActivate(t, a, rule, nil)
			tick := func() { *now = now.Add(2 * time.Second); a.fuseToolsTick(d.front); core.WaitIdle() }
			tick()
			sample = "构建成功 #128"
			tick()
			if mode == "不可读" {
				if d.enters != 0 || !r.flow.stopped.Load() {
					t.Fatal("未建立结果基线不应发送", r.pending, d.enters)
				}
				return
			}
			if d.enters != 1 || !r.waitingResult() {
				t.Fatal("未等待结果", r.pending, d.enters)
			}
			r.pending = nil // 关闭状态卡不能取消结果等待
			sample = "构建成功 #129"
			tick()
			if d.enters != 1 || r.flow.index != 0 || !r.waitingResult() {
				t.Fatal("旧回执或重复触发")
			}
			switch mode {
			case "成功":
				result += "\n发送成功"
				sample = "归档本次"
				tick()
				if r.flow.index != 1 || r.flow.stopped.Load() || r.pending.failed {
					t.Fatal("成功未推进或重复消费", r.pending)
				}
				sample = "归档下一条"
				tick()
				if !r.flow.stopped.Load() || len(u.history) != 2 {
					t.Fatal("未记录两步")
				}
			case "失败优先":
				result += "\n发送成功\n发送失败"
				tick()
			case "超时":
				*now = now.Add(time.Minute)
				tick()
			case "暂停":
				a.fusePauseRule(r)
			}
			if d.enters != 1 || !r.flow.stopped.Load() || r.pending == nil || (mode != "成功" && (!r.pending.failed || r.flow.index != 0)) {
				t.Fatal(d.enters, r.flow, r.pending)
			}
			toolsClick(t, tt, "执行记录")
			if tt.HasText("128") || tt.HasText("构建成功") || tt.HasText("example.test") || !tt.HasText("发送文本") {
				t.Fatal("记录内容不符", tt.Texts())
			}
			if mode == "成功" {
				flowShot(t, tt, "history")
			}
			if mode == "超时" {
				flowShot(t, tt, "timeout")
			}
		})
	}
}

func TestFuseHistoryLimits(t *testing.T) {
	a, tt, _, _, _ := webFixture(t)
	r := testWebRule("")
	run := fuseActivate(t, a, r, nil)
	for i := 0; i < 53; i++ {
		a.fuseConsider(run, "构建成功 #128")
	}
	if len(a.fuse.tools.history) != 50 {
		t.Fatal("超过上限")
	}
	a.fuse.cur.Bundle = "other"
	toolsClick(t, tt, "执行记录")
	if tt.HasText("已提醒") {
		t.Fatal("跨应用展示了记录")
	}
}
func (s *webTestInput) SetAddress(pid int32, value string) bool {
	if s.drop {
		return false
	}
	s.value = value
	return true
}

func TestFuseWebAddressBar(t *testing.T) {
	const old = "https://example.test/"
	for _, mode := range []string{"点击", "回车", "导航", "手动编辑", "脚本", "不完整网址", "拒绝写入"} {
		t.Run(mode, func(t *testing.T) {
			a, tt, _, d, clicks := webFixture(t)
			r := testWebRule(fuseWebSend)
			r.Web.Role, r.Web.Label, r.Web.Page = macos.FusionAddressBar, "地址栏和搜索栏", macos.WebPageHash(old)
			r.Param = "https://example.test/report"
			d.value = "example.test"
			switch mode {
			case "点击":
				r.Action = fuseWebClick
			case "回车":
				r.Action = fuseWebEnter
			case "手动编辑":
				d.value = "正在输入的文本"
			case "脚本", "不完整网址":
				r.Param = "javascript:void(0)"
				if mode == "不完整网址" {
					r.Param = "foo"
				}
				if _, err := a.fuseMakeRun(r, nil, nil); err == nil {
					t.Fatal("非法网址被接受")
				}
				return
			case "拒绝写入":
				d.drop = true
			}
			tt.SetSize(327, 760)
			a.fuseRuleEdit(r)
			tt.Frame()
			if !tt.HasText("浏览器地址栏") {
				t.Fatal(tt.Texts())
			}
			if mode == "点击" {
				flowShot(t, tt, "address")
			}
			toolsClick(t, tt, "仅保存")
			rule := a.store.Settings().FusionRules[0]
			if rule.Web != r.Web {
				t.Fatal("地址栏保存错误")
			}
			a.fuseResumeRule(rule)
			run := a.fuse.tools.runs[rule.ID]
			a.fuseConsider(run, "构建成功 #128")
			if d.writes > 0 {
				t.Fatal("地址栏操作不应覆盖剪贴板")
			}
			switch mode {
			case "点击":
				if *clicks != 1 || d.enters != 0 {
					t.Fatal("聚焦不应跳转")
				}
			case "回车", "导航":
				if d.enters != 1 || run.pending.failed || mode == "导航" && d.value != r.Param {
					t.Fatal("回车未通过", run.pending)
				}
			default:
				if d.enters != 0 || !run.pending.failed || mode == "手动编辑" && d.value != "正在输入的文本" {
					t.Fatal("不应导航或覆盖用户输入")
				}
			}
		})
	}
}

func TestFuseReceiptAreaPick(t *testing.T) {
	a, tt, _, _, _ := webFixture(t)
	tt.SetSize(327, 860)
	r := testWebRule(fuseWebSend)
	r.Confirm, r.Success = true, "已受理"
	a.fuseRuleEdit(r)
	toolsClick(t, tt, "框选结果区")
	f := a.fuse
	q := f.tools.picking
	if q == nil || !q.result {
		t.Fatal("未进入结果选区")
	}
	q.box = shot.Rect{X: 40, Y: 90, W: 160, H: 80}
	a.fuseApplyArea(q, 400, 500)
	f.cancelScope()
	a.fuseToolsOpen(false)
	toolsClick(t, tt, "仅保存")
	saved := a.store.Settings().FusionRules[0]
	if saved.ResultArea != (store.FusionRect{X: .1, Y: .18, W: .4, H: .16}) || saved.Web != r.Web || saved.Area != r.Area || len(saved.Exclude) != 1 {
		t.Fatal("结果区覆盖触发区", saved)
	}
}
