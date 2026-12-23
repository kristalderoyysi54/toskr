package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
)

// 启用一次的规则碰上切窗：还在等的停掉并当场说，能一键切回启用；已有结果的不弹、结果留着。
func TestFuseLeaveOneShotRules(t *testing.T) {
	setup := func(t *testing.T) (*app, *ui.Tester, *time.Time, *fuseSlot, *fuseSlot, *fuseRunState) {
		a, tt, now, _, _ := webFixture(t)
		tt.SetSize(327, 740)
		src := a.fuse.cur
		other := &fuseSlot{fuseDock: fuseDock{ID: 8, PID: 43, App: "Chrome", Bundle: "com.google.Chrome", Title: "Chrome"}}
		a.fuse.host.(*fuseOwnHost).fuseHost.(*fakeFuseHost).add(macos.Win{ID: 8, PID: 43, App: "Chrome", Bundle: other.Bundle, Title: "Chrome", Frame: a.fuse.stage})
		a.fuse.slots = append(a.fuse.slots, other)
		r := fuseActivate(t, a, testWebRule(fuseWebSend), nil)
		a.hudKind, a.hudText = "", ""
		return a, tt, now, src, other, r
	}

	t.Run("等待中", func(t *testing.T) {
		a, tt, _, src, other, r := setup(t)
		id := r.rule.ID
		a.fuseSetCur(other, "测试")
		if a.fuse.tools.runs[id] != nil || a.hudKind != "warn" || !strings.Contains(a.hudText, "切走后停掉「构建成功") || a.hudActLabel != "切回并启用" {
			t.Fatal("还在等的规则应停下并提示", a.hudKind, a.hudText, a.hudActLabel)
		}
		shotHUD(t, a, "leave-hud")
		act := a.hudAct
		a.hudActNow()
		if run := a.fuse.tools.runs[id]; a.fuse.cur != src || run == nil || run == r || run.flow.stopped.Load() {
			t.Fatal("「切回并启用」应回到来源窗口并重新启用")
		}
		// 再切走一次，自己切回来：灰点写原因和时间；手动暂停仍是「已暂停」。
		a.fuseSetCur(other, "测试")
		a.fuseSetCur(src, "测试")
		s := a.fuse.idleState(tokens{}, id)
		if s.label != "已停止" || !strings.HasSuffix(s.detail, "切走了窗口") {
			t.Fatal(s)
		}
		tt.Move(318, 50)
		flowShot(t, tt, "leave-dot")
		a.fuseResumeRule(r.rule)
		a.fusePauseRule(a.fuse.tools.runs[id])
		if s := a.fuse.idleState(tokens{}, id); s.label != "已暂停" {
			t.Fatal(s)
		}
		// 规则已经自己启用过，迟到的点击不重复启用。
		a.fuseResumeRule(r.rule)
		live := a.fuse.tools.runs[id]
		act()
		if a.fuse.tools.runs[id] != live {
			t.Fatal("已启用的规则被重新启用")
		}
	})

	t.Run("两条", func(t *testing.T) {
		a, _, _, src, other, _ := setup(t)
		second := testWebRule(fuseWebClick)
		second.Pattern, second.Regex = "部署完成", false
		fuseActivate(t, a, second, nil)
		a.fuseSetOpen(false)
		a.fuseSetCur(other, "测试")
		if !strings.Contains(a.hudText, "切走后停掉 2 条规则") || a.hudActLabel != "查看" {
			t.Fatal(a.hudText, a.hudActLabel)
		}
		a.hudActNow()
		if a.fuse.cur != src || !a.fuse.open || !a.fuse.tools.visible || len(a.fuse.tools.runs) != 0 {
			t.Fatal("「查看」应切回并打开右栏，不自动启用")
		}
	})

	for name, failed := range map[string]bool{"已跑完": false, "已失败": true} {
		t.Run(name, func(t *testing.T) {
			a, tt, now, src, other, r := setup(t)
			if failed {
				*now = now.Add(10 * time.Minute)
				r.flow.until = now.Add(-time.Second)
				if !a.flowExpired(r.flow) {
					t.Fatal("没有超时")
				}
			} else {
				a.fuse.tools.recordStart(r)
				r.pending = &fuseSuggestion{outcome: "已执行", result: "已发送"}
				r.recordEnd()
				r.flow.stopped.Store(true)
			}
			a.hudKind, a.hudText = "", ""
			a.fuseSetCur(other, "测试")
			if a.hudText != "" {
				t.Fatal("已有结果的不该提示", a.hudText)
			}
			if _, n := a.fuseToolsBadge(); n != 0 {
				t.Fatal("别的窗口上不该算它的角标", n)
			}
			// 同一应用的另一个窗口：没读的结果不算「其他窗口在运行」，可以在这里启用。
			other.Bundle = src.Bundle
			if a.fuse.runHere(r.rule.ID) != nil {
				t.Fatal("跑完的规则不该占着另一个窗口")
			}
			other.Bundle = "com.google.Chrome"
			a.fuseSetCur(src, "测试")
			if _, n := a.fuseToolsBadge(); n != 1 || a.fuse.tools.runs[r.rule.ID] != r {
				t.Fatal("切回来结果应还在", n)
			}
			toolsClick(t, tt, "标为已读")
			if _, n := a.fuseToolsBadge(); n != 0 {
				t.Fatal("标为已读后应清掉", n)
			}
			a.fuseSetCur(other, "测试")
			if a.fuse.tools.runs[r.rule.ID] != nil {
				t.Fatal("读过的跑完规则切走后应释放")
			}
		})
	}
}

// 并排里的窗口要等摆好才成为当前窗口：等到了才启用，等太久或去了别处作废。
func TestFuseReturnWaitsForWindow(t *testing.T) {
	a, _, now, _, _ := webFixture(t)
	f := a.fuse
	src, other := f.cur, &fuseSlot{fuseDock: fuseDock{ID: 8, PID: 43, App: "Chrome", Bundle: "com.google.Chrome"}}
	f.slots = append(f.slots, other)
	n := 0
	arm := func() { f.tools.back = &fuseReturn{src, fuseNow().Add(5 * time.Second), func() { n++ }} }
	f.cur = other
	arm()
	a.fuseSetCur(src, "测试")
	if n != 1 || f.tools.back != nil {
		t.Fatal("到了来源窗口应接着做一次", n)
	}
	arm()
	*now = now.Add(6 * time.Second)
	a.fuseSetCur(other, "测试")
	arm()
	*now = now.Add(6 * time.Second)
	a.fuseSetCur(src, "测试")
	if n != 1 {
		t.Fatal("等太久或去了别处不该再做", n)
	}
}
