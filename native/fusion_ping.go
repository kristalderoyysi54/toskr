package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/toskr/native/internal/diag"
)

// AI 停下来等你、做完、出错停下时弹一次气泡，点「去看看」切到那扇窗口。左栏角标照旧亮，这里只管要不要弹：
//   - 等确认：马上弹，挂到答了、切过去看了或者用户关掉；几扇窗口一起等时合成一条
//   - 做完、出错停下：先等 pingSettle，还停着才弹（AI 常常停一下又接着干），pingHold 后自己收
//   - 正看着那扇、隐身模式、进融合之前就停着的：不弹
//   - 同一扇窗口又停在同一种状态，中间没去看过、又没过 pingEvery：不再弹
//   - 有程序在看屏幕、正截图、总览开着、锁着屏：先记着，忙完还停着再弹
//
// 防打扰的规则参考 alma 的 desktop-native/internal/herdr/notifier.go。
const (
	pingSettle = 2500 * time.Millisecond
	pingHold   = 5 * time.Second
	pingEvery  = 2 * time.Minute
)

const (
	pingOff  uint8 = iota // 不用提醒
	pingNew               // 还没弹过
	pingTold              // 弹过了，还在等用户处理（只有等确认的会停在这一步）
)

// fusePing：一扇窗口提醒到哪一步。
type fusePing struct {
	known  bool // 记过它刚进融合时的状态：那一次不提醒
	st     fuseState
	at     time.Time // 这一次是什么时候停下的；零 = 没停，或者进融合之前就停着
	who    string    // 哪个 AI 停的
	step   uint8
	said   fuseState // 上次弹的是什么、什么时候；看过这扇就清掉
	saidAt time.Time
}

// fuseBell：正挂着的那条气泡。
type fuseBell struct {
	gen   int // 气泡的代次（hudGen）；对不上 = 已经不是它了
	st    fuseState
	slots []*fuseSlot
	held  string // 为什么先不弹（只为日志）
}

// halted：slot 里处于 st 的会话，最近停下的那个是谁、什么时候停的。回看事件文件重建出来的不算。
func (g *fuseAgents) halted(slot *fuseSlot, st fuseState) (agent string, at time.Time) {
	for _, s := range g.sess {
		if s.state != st || s.old || s.window != slot.ID || g.owner[s.pid] != slot.PID {
			continue
		}
		t := s.at
		if st == fuseAsk { // 同一次等确认可能报两遍（提问的工具和批准请求各一次）
			t = s.asked
		}
		if t.After(at) {
			agent, at = s.agent, t
		}
	}
	return agent, at
}

// fusePingTick：看各扇窗口有没有新停下的，该弹就弹，处理完了就收。fuseTick 每拍调，外框不在当前桌面时也调。
func (a *app) fusePingTick(f *fusion) {
	now, b := fuseNow(), &f.bell
	var ask, over []*fuseSlot
	for _, s := range f.slots {
		p, st := &s.ping, f.stateOf(s)
		who, at := "", time.Time{}
		if st == fuseAsk || st.over() {
			if who, at = f.agents.halted(s, st); at.IsZero() && st == fuseDone && s.claudeDone {
				who, at = "claude", s.claudeDoneAt
			}
		}
		if !p.known || st != p.st || !at.Equal(p.at) {
			tell := p.known && !at.IsZero() && (p.said != st || now.Sub(p.saidAt) >= pingEvery)
			p.known, p.st, p.at, p.who, p.step = true, st, at, who, pingOff
			if tell {
				p.step = pingNew
			}
		}
		if s == f.cur && !s.away && (p.step != pingOff || p.said != fuseQuiet) && a.fuseWatched(s.PID) {
			p.step, p.said = pingOff, fuseQuiet
		}
		switch {
		case p.step == pingOff:
		case st == fuseAsk:
			ask = append(ask, s)
		case now.Sub(p.at) >= pingSettle:
			over = append(over, s)
		}
	}
	slices.SortStableFunc(ask, func(x, y *fuseSlot) int { return x.ping.at.Compare(y.ping.at) })
	mine := b.gen != 0 && b.gen == a.hudGen
	if mine && (b.st == fuseAsk && len(ask) == 0 || b.st != fuseAsk && b.slots[0].ping.st != b.st) {
		a.dismissHUD() // 答了、看过了、窗口移出去了
		return
	}
	show := ask
	if len(show) == 0 {
		if mine || len(over) == 0 { // 做完的一条一条来
			return
		}
		show = over[:1]
	}
	if mine && slices.Equal(b.slots, show) {
		return
	}
	why := a.pingBusy(f, show, !mine && a.hud != nil && !a.hudLeaving && a.hud.IsVisible())
	if why != b.held && why != "" {
		diag.Push("融合: 有 AI 停下了，%s，先不弹", why)
	}
	if b.held = why; why == "" {
		a.fusePingShow(f, show)
	}
}

// pingBusy：这会儿不弹的原因；空 = 可以弹。other：屏上正有一条别的气泡。
func (a *app) pingBusy(f *fusion, show []*fuseSlot, other bool) string {
	switch {
	case f.overview != nil:
		return "总览开着"
	case f.host.Locked():
		return "锁着屏"
	case other && (a.hudHover || len(a.hudDue)+len(a.hudBills) == 0 || show[0].ping.step == pingTold):
		return "屏上还有别的气泡" // 到期提醒收起后自己会回来，没弹过的可以先顶掉它
	}
	return a.busyWhy()
}

// fusePingShow：弹出来。slots 都处于同一种状态，等得最久的在前。
func (a *app) fusePingShow(f *fusion, slots []*fuseSlot) {
	s, st, stealth := slots[0], slots[0].ping.st, a.store.Settings().Stealth
	for _, o := range slots {
		o.ping.said, o.ping.saidAt, o.ping.step = st, fuseNow(), pingOff
		if st == fuseAsk && !stealth {
			o.ping.step = pingTold
		}
	}
	if stealth {
		diag.Push("隐身: %s 窗口 %d %s，只亮角标", s.Bundle, s.ID, fuseStateNames[st])
		return
	}
	kind, say := "ask", trAs("%s 在等你确认", "%s is waiting for you")
	switch st {
	case fuseDone:
		kind, say = "aidone", trAs("%s 做完了", "%s is done")
	case fuseFail:
		kind, say = "aifail", trAs("%s 出错停下了", "%s stopped with an error")
	}
	who, where := a.pingWho(f, s)
	say = fmt.Sprintf(say, who)
	if len(slots) > 1 {
		say = fmt.Sprintf(trAs("%d 个 AI 在等你确认", "%d agents are waiting for you"), len(slots))
		names := make([]string, len(slots))
		for i, o := range slots {
			if names[i] = a.slotName(o); f.multiWindow(o) && !a.shadeHides(o) {
				names[i] = clipRunes(o.Title, 14)
			}
		}
		where = strings.Join(names, tr("、"))
	}
	a.showHUDForce(kind, say)
	a.hudSub = where
	a.hudOfferAction(trAs("去看看", "Show"), "eye", func() {
		for _, o := range slots[1:] { // 其余的还在等：看完这扇再出来
			if o.ping.st == fuseAsk {
				o.ping.step = pingTold
			}
		}
		a.fuseSwitch(s)
	})
	f.bell = fuseBell{gen: a.hudGen, st: st, slots: slots}
	diag.Push("融合: %s 窗口 %d %s，弹出提醒（一共 %d 扇）", s.Bundle, s.ID, fuseStateNames[st], len(slots))
}

// agentWho：哪个 AI，「Claude Code」只写 Claude。不知道是谁、私密窗口遮着时写那一格的名字。
func (a *app) agentWho(s *fuseSlot, agent string) string {
	k := agentKindOf(agent)
	if k == nil || a.shadeHides(s) {
		return a.slotName(s)
	}
	who, _, _ := strings.Cut(k.name, " ")
	return who
}

// pingWho：哪个 AI、在哪扇窗口。
func (a *app) pingWho(f *fusion, s *fuseSlot) (who, where string) {
	who = a.agentWho(s, s.ping.who)
	if a.shadeHides(s) {
		return who, ""
	}
	if s.App != who {
		where = s.App
	}
	if f.multiWindow(s) {
		where = strings.TrimPrefix(where+" · "+s.Title, " · ")
	}
	return who, where
}

// fusePingClosed：用户自己关掉或点开了那条气泡，里面的几扇不再提醒。
func (a *app) fusePingClosed() {
	if f := a.fuse; f != nil && f.bell.gen != 0 && f.bell.gen == a.hudGen {
		for _, s := range f.bell.slots {
			s.ping.step = pingOff
		}
	}
}

// fusePingEnd：融合关了，挂着的那条一起收。
func (a *app) fusePingEnd(f *fusion) {
	if f.bell.gen != 0 && f.bell.gen == a.hudGen {
		a.dismissHUD()
	}
}
