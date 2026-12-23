package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/store"
)

// 预检里说「以后不再提醒这个值」：只放过完全相同的值，别的照常；高风险没有这一项；能撤销，能在设置里删；数据里不存原值。
func TestAllowValueFromPreflight(t *testing.T) {
	ip, other := "192.168.1"+".20", "192.168.1"+".21"
	a, _ := openCheck(t, "连 "+ip+" 看日志，密钥 sk-proj-"+strings.Repeat("a1B2", 10))
	tt := ui.NewTester(a.panelView, 380, 760)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	n := len(a.pf.items)
	mustClick(t, tt, "处理这一处：IP 地址")
	if err := tt.ChooseMenuItem("以后不再提醒这个值"); err != nil {
		t.Fatal(err, tt.Menu())
	}
	tt.Frame()
	tt.Frame()
	got := a.store.Settings().FirewallAllowed
	if len(got) != 1 || strings.Contains(got[0].Masked, ip) || got[0].Masked != "192•••20" || len(a.pf.items) != n-1 || a.hudText != "以后不再提醒 192•••20" {
		t.Fatalf("%+v %d %q", got, len(a.pf.items), a.hudText)
	}
	if len(core.Scan("x "+ip, a.scanRules())) != 0 || len(core.Scan("x "+other, a.scanRules())) != 1 {
		t.Fatal("只放过完全相同的值")
	}
	for _, it := range a.pf.items {
		if it.block() {
			mustClick(t, tt, "处理这一处："+tr(it.f.Kind))
			if strings.Contains(strings.Join(tt.Menu(), "|"), "以后不再提醒") {
				t.Fatal("高风险不给放行")
			}
			break
		}
	}
	a.hudUndo()
	tt.Frame()
	if len(a.store.Settings().FirewallAllowed) != 0 || len(a.pf.items) != n {
		t.Fatal("撤销后应重新提醒")
	}

	a.patchSettings(func(x *store.Settings) {
		x.Allow("ipAddress", ip, time.Now())
		x.Allow("phone", "138001"+"38000", time.Now())
		x.Allow("email", "carol"+"@corp.io", time.Now())
	})
	set := settingsAt(t, a, "粘贴与隐私")
	a.setJump = "隐私保护"
	a.fw.allowOpen, a.fw.catsOpen = true, true
	set.Frame()
	set.Frame()
	if !set.HasText("3 个") || !set.HasText("car•••io") || !set.HasText("内网地址也提醒") {
		t.Fatal(set.Texts())
	}
	flowShot(t, set, "fw-allow")
	mustClick(t, set, "恢复提醒") // 最近加的在最上面
	if got := a.store.Settings().FirewallAllowed; len(got) != 2 || got[1].Category != "phone" {
		t.Fatalf("%+v", got)
	}
}

func TestLocalAndLANAddresses(t *testing.T) {
	lan := "10.0.2" + ".7"
	if len(core.Preflight("打开 127.0.0.1:3000")) != 0 || len(core.Preflight("连 "+lan)) != 1 {
		t.Fatal("127 开头不算敏感，内网默认仍提醒")
	}
	if len(core.Scan("连 "+lan+" 和 8.8.4"+".4", core.Rules{SkipLAN: true})) != 1 {
		t.Fatal("关掉后只剩公网地址")
	}
}
