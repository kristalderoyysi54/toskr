package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 秒切工作台：按一次全局快捷键，系统静音、隐藏私密应用和钉图，工作组合铺满屏幕；再按一次原样切回。
// 没指定工作组合时留下现在的融合（没开就打开上一次的），其余应用全部隐藏（用户 2026-12-22：不用先去设置也能用）。
// 不走「打开组合」那条路：它会开选窗和总览、启动没在运行的应用，都要等。

type fuseBoss struct {
	scene  *fuseScene // 切过来之前的现场
	from   *fusion    // 切过来之前开着的融合
	last   *fuseSet   // 切过来之前的「上次组合」
	mute   macos.MuteRecord
	pins   []*pinWin // 替用户收起的钉图
	kept   *fusion   // 本来就开着工作组合（或融合里没有私密应用）：没退出它，只是铺满
	grown  bool      // kept 是我们铺满的
	opened bool      // 替用户打开了工作组合：切回时由我们退出
	away   bool      // 在工作台上（或正在切过去）；false = 正在切回
	busy   bool      // 正在切：不画飞行色块和淡出，它们带着原来那些应用的图标
	turn   int
}

const fuseBossTries = 100 // 等正在进行的发送：最多 5 秒

var fuseAudio = macos.SystemOutput // 测试替换：不碰真实的声音

// next 开始新的一程（切过去 / 切回）；返回的函数在又按了一次之后变成 false。界面线程。
func (b *fuseBoss) next(a *app, away bool) (live func() bool) {
	b.turn++
	b.away, b.busy = away, true
	n := b.turn
	return func() bool { return a.boss == b && b.turn == n }
}

// fuseSwapped：屏上是替用户换上来的组合（在工作台上，或专注时切到了心流组合），含正在切过去、正在换回。
// 期间不覆盖磁盘上的「上次融合」、不弹介绍和节日气泡、不自动编组（fuseGroupTick 会动鼠标）、不封存和恢复现场。专注不用避人：照常画飞行色块，那几处只看 a.boss。
func (a *app) fuseSwapped() bool { return a.boss != nil || a.flock != nil && a.flock.scene != nil }

func (a *app) fuseBossBusy() bool { return a.boss != nil && a.boss.busy }

// fuseBossKey：快捷键。切到一半再按就掉头，现场始终是第一次按下时的那份。
func (a *app) fuseBossKey() {
	switch b := a.boss; {
	case b == nil:
		a.fuseBossStart()
	case b.away:
		a.fuseBossBack()
	default:
		a.fuseBossGo(b)
	}
}

func (a *app) fuseBossStart() {
	h := a.fuseDragHost()
	private := func(bundle string) bool { return len(h.Running(bundle)) > 0 }
	if a.fuseRoleSet(fuseRoleWork) == nil && !a.bossHasFusion() && !slices.ContainsFunc(a.store.Settings().PrivateApps, private) {
		diag.Push("秒切工作台: 没指定工作组合、没有融合可以留下，也没有要隐藏的应用")
		a.showHUD("info", trAs("先打开一次融合，这个键才知道该留下哪些窗口", "Open a Fusion once, so this key knows which windows to keep"))
		return
	}
	a.fuseClearWay()
	a.fuseSnapshot()
	b := &fuseBoss{scene: a.fuseSceneTake(), from: a.fuse, last: a.fuseLastSet()}
	a.boss = b
	if l := a.flock; l != nil && l.phase == lockBack { // 专注刚结束、正摆回原来的窗口：没摆完的由这边切回时一起摆
		a.focusHandOver(l, b, l.ours)
	}
	a.fuseBossGo(b)
}

// fuseClearWay：整组换窗口之前，收掉对着现在这些窗口的事。
func (a *app) fuseClearWay() {
	a.endShot(true) // 正在截图：先收掉，它藏起的钉图和面板放回来
	if len(a.pending) > 0 {
		a.cancelPending() // 等确认的发送对着原来的窗口，换了窗口就不作数；笔记还在队列里
	}
	if len(a.enterAsk) > 0 {
		a.cancelEnterAsk()
	}
	a.fuseDismissBatch()
	a.sceneStop() // 正在恢复的现场不往下摆了，卡片还留着
}

// fuseBossGo：切到工作台。先记好现场再隐藏（fusion_scene.go 说了为什么）。
func (a *app) fuseBossGo(b *fuseBoss) {
	live, start := b.next(a, true), fuseNow()
	h, f, st := a.fuseDragHost(), a.fuse, a.store.Settings()
	a.shelf.view = nil // 开着的快照抽屉不带到工作台的面板上
	a.fuseBossMute(b)

	ns := a.fuseRoleSet(fuseRoleWork)
	stay := ns == nil && (b.scene.fused() || len(b.last.Members) > 0)
	if (ns != nil || stay) && !h.Trusted() {
		a.showHUD("warn", tr("融合需要辅助功能授权"))
		ns, stay = nil, false
	}
	var q fuseQuietOpen
	hide := slices.Concat(st.PrivateApps, a.fuseHideLeft(fuseHideBoss)) // 切回、专注放回到一半的重新藏好
	switch {
	case ns != nil:
		q = fuseQuietOpen{set: ns.Set, titles: ns.Titles, named: ns.Name}
	case stay:
		q = b.stay(st.PrivateApps)
		hide = append(hide, fuseRegulars()...)
	}
	inWork := func(bundle string) bool {
		return slices.ContainsFunc(q.set.Members, func(m fuseMember) bool { return m.Bundle == bundle })
	}
	hide = slices.DeleteFunc(hide, inWork) // 工作组合里正在用的不藏

	work := fuseWorkArea(fuseCursor())
	b.kept, b.grown = nil, false
	if f != nil {
		work = f.frameWork()
		if f == b.from && f.bossKeeps(ns, inWork, hide) { // 切回到一半又掉头的，是恢复到一半的另一份
			b.kept = f
		} else {
			a.fuseExit("秒切工作台")
		}
	}
	b.opened = b.kept == nil && len(q.set.Members) > 0
	n := a.fuseHideApps(fuseHideBoss, hide, a.fuseBossHid(b))
	b.pins = append(b.pins, a.hideAllPins()...)
	a.miniHold(miniForBoss)
	diag.Push("秒切工作台: 切过去，工作组合=%v 没指定、留下融合=%v 沿用现在的融合=%v 隐藏应用 %d 个 钉图 %d 张", ns != nil, stay, b.kept != nil, n, len(b.pins))

	if !b.opened {
		b.busy = false
		if b.kept != nil && (ns != nil || stay) && !fuseFills(f.frame, work) {
			b.grown = a.fuseZoomBy(f, work, "秒切工作台")
		}
		return
	}
	q.set.Members = slices.Clone(q.set.Members)
	if q.set.Unzoom.Width == 0 {
		q.set.Unzoom = q.set.Frame // 双击外框还能还原成存的大小
	}
	q.set.Frame = work
	// 私密名单里的应用也在工作组合里时，标题认不准就当它暂缺，不能把私密的那扇摆上来
	q.guess = func(bundle string) bool { return !slices.Contains(st.PrivateApps, bundle) }
	a.fuseWhenFree(fuseBossTries, live, func() {
		a.fuseOpenQuiet(q, live, func(slots []*fuseSlot) {
			b.busy = false
			switch {
			case a.fuse != nil:
			case a.deliverBusy: // 等了 5 秒还没发完：融合这时不接新的窗口
				a.showHUD("warn", trAs("正在发送，工作组合没能打开", "Still sending. The work set was not opened."))
			case stay:
				a.showHUD("warn", trAs("上次融合的窗口都没打开", "No windows from your last Fusion are open"))
			default:
				a.showHUD("warn", trAs("工作组合的窗口都没打开", "No windows from the work set are open"))
			}
			diag.Push("秒切工作台: 工作组合已打开=%v 用时 %dms", a.fuse != nil, fuseNow().Sub(start).Milliseconds())
		})
	})
}

// fuseRegulars：有 Dock 图标的运行中应用（包标识，不含 Toskr 自己）。测试替换。
var fuseRegulars = func() (bundles []string) {
	for _, app := range macos.RegularApps() {
		bundles = append(bundles, app.BundleID)
	}
	return bundles
}

// bossHasFusion：开着融合，或记着上一次的。
func (a *app) bossHasFusion() bool { return a.fuse != nil || len(a.fuseLastSet().Members) > 0 }

// stay：没指定工作组合时留下哪些窗口——切过来之前的融合，没开就是上一次的；private 里的应用不留。
func (b *fuseBoss) stay(private []string) fuseQuietOpen {
	q := fuseQuietOpen{set: *b.last}
	if sc := b.scene; sc.fused() {
		q = fuseQuietOpen{set: sc.Set, wins: sc.Wins[:len(sc.Set.Members)], named: sc.Named}
		for _, w := range q.wins {
			q.titles = append(q.titles, w.Title)
		}
	}
	all := q
	out := func(m fuseMember) bool { return slices.Contains(private, m.Bundle) }
	if !slices.ContainsFunc(all.set.Members, out) {
		return q
	}
	q.set.Members, q.wins, q.titles = nil, nil, nil
	q.set.Active, q.set.Split, q.set.Pages = 0, fuseSavedSplit{}, nil // 横排按成员下标记着：少了成员就不摆，切回时按现场原样摆
	for i, m := range all.set.Members {
		if out(m) {
			continue
		}
		if i == all.set.Active {
			q.set.Active = len(q.set.Members)
		}
		q.set.Members = append(q.set.Members, m)
		if len(all.wins) > 0 {
			q.wins, q.titles = append(q.wins, all.wins[i]), append(q.titles, all.titles[i])
		}
	}
	return q
}

// fuseBossHid：这一程里隐藏完应用之后做的。
func (a *app) fuseBossHid(b *fuseBoss) func(failed []string) {
	n := b.turn
	return func(failed []string) {
		if a.boss != b || b.turn != n {
			return
		}
		if len(failed) > 0 { // 不说是哪个应用：这时候屏幕正被人看着
			a.showHUD("warn", trAs("有应用没能隐藏", "Some apps could not be hidden"))
		}
		a.fuseBossFocus() // 隐藏最前面的应用时，系统会自己挑一个置前
	}
}

// bossKeeps：切到工作台时不用退出这份融合——开着的就是工作组合、没混进别的窗口和笔记；没指定工作组合时，里面没有要藏的应用。
func (f *fusion) bossKeeps(ns *fuseNamedSet, inWork func(string) bool, hide []string) bool {
	if ns == nil {
		return !slices.ContainsFunc(f.slots, func(s *fuseSlot) bool { return slices.Contains(hide, s.Bundle) })
	}
	return strings.EqualFold(f.named, ns.Name) && len(f.stash) == 0 &&
		!slices.ContainsFunc(f.slots, func(s *fuseSlot) bool { return s.own != nil || !inWork(s.Bundle) })
}

// fuseBossFocus：键盘应在融合的当前窗口上；不在就再请它置前一次。
func (a *app) fuseBossFocus() {
	f := a.fuse
	if f == nil || f.cur.own != nil {
		return
	}
	if front, ok := a.sys.Frontmost(); !ok || int32(front.PID) != f.cur.PID {
		a.fuseRaiseJoined()
	}
}

// fuseWhenFree：等正在进行的发送做完（期间不接新的窗口）、窗口都放回原位，再做 next。
// 不用 fuseAfterGiving：它只留最后一个等着的，别处也在等时会把这边顶掉。
func (a *app) fuseWhenFree(tries int, live func() bool, next func()) {
	if !live() {
		return
	}
	if a.fuseGiving || a.deliverBusy && tries > 0 {
		fuseAsync(func() {
			fuseSleep(fuseSceneWait)
			a.onMain(func() { a.fuseWhenFree(tries-1, live, next) })
		})
		return
	}
	next()
}

// fuseBossBack：原样切回。
func (a *app) fuseBossBack() {
	b := a.boss
	live, sc := b.next(a, false), b.scene
	a.restoreHiddenPins(b.pins)
	b.pins = nil
	a.miniUnhold(miniForBoss)
	// 融合没换过，或者本来没开、我们也没替用户开（这期间用户自己开的归用户）：不用重摆
	same := b.kept != nil && a.fuse == b.kept || !b.opened && !sc.fused()
	if !same {
		a.fuseExit("切回")
	}
	diag.Push("秒切工作台: 切回，之前开着融合=%v", sc.fused())
	a.fuseShowApps(fuseHideBoss, func() {
		a.fuseWhenFree(fuseBossTries, live, func() {
			switch {
			case same && b.grown:
				a.fuseSceneIdle(live, func() { // 可能还在铺满的途中
					if f := a.fuse; f != nil && f == b.kept && fuseFills(f.frame, f.frameWork()) { // 这期间用户自己改过大小就不动
						a.fuseZoomBy(f, f.frameWork(), "切回")
					}
					a.fuseBossDone(b, true)
				})
			case same || !sc.fused():
				a.fuseBossDone(b, true)
			default:
				a.fuseSceneRestore(a.focusSceneNow(sc), live, func(complete bool) { a.fuseBossDone(b, complete) })
			}
		})
	})
}

func (a *app) fuseBossDone(b *fuseBoss, complete bool) {
	a.boss, a.lastSet = nil, b.last
	// 在工作台上时关了总开关的，这时才让出组合键
	a.bossKeySync()
	if l := a.flock; l != nil && b.from != nil && b.from == l.flow { // 还在专注：摆回来的是新的一份，专注结束时要认得它
		l.flow = a.fuse
	}
	a.focusTakeScene(b)
	a.fuseSnapshot()
	fuseUnmute(b.mute)
	a.fuseBossFront(b.scene)
	if !complete {
		a.showHUD("info", trAs("有窗口没能找回", "Some windows could not be found"))
	}
}

// fuseBossFront：切过来之前最前面的窗口不在融合里时，把它放回最前面。
func (a *app) fuseBossFront(sc *fuseScene) {
	w := sc.Front
	if w.ID == 0 || w.PID == int32(a.sys.SelfPID()) || slices.ContainsFunc(sc.Wins, func(o fuseSceneWin) bool { return o.ID == w.ID }) {
		return
	}
	h := a.fuseDragHost()
	fuseAsync(func() {
		if pid, ok := h.Owner(w.ID); ok && pid == w.PID {
			if err := h.Raise(w.ID); err != nil {
				diag.Push("秒切工作台: 原来的窗口没能置前: %v", err)
			}
		}
	})
}

// —— 静音：先落盘再静音，崩溃、被强杀后下次启动还原 ——

func fuseMutePath() string { return filepath.Join(filepath.Dir(fuseRestorePath()), "fusion-mute.json") }

// fuseSaveMute：不是我们静的就删掉记录。
func fuseSaveMute(m macos.MuteRecord) error {
	err := error(nil)
	if m.ByUs {
		raw, _ := json.Marshal(m)
		err = fuseReplaceFile(fuseMutePath(), raw)
	} else if err = os.Remove(fuseMutePath()); errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	if err != nil {
		diag.Push("秒切工作台: 静音记录没写成: %v", err)
	}
	return err
}

// fuseReplaceFile：整份换掉 path。先写旁边的临时文件再改名，写到一半崩溃时原来那份还在。
func fuseReplaceFile(path string, raw []byte) error {
	if err := os.WriteFile(path+".tmp", raw, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

func (a *app) fuseBossMute(b *fuseBoss) {
	m, err := macos.MuteOutput(fuseAudio, fuseSaveMute)
	if err == nil && m.ByUs { // 切回到一半又切过来时声音还没还原：留着第一次的记录
		b.mute = m
	}
	if err == nil {
		return
	}
	_ = fuseSaveMute(b.mute)
	diag.Push("秒切工作台: 没静音: %v", err)
	if errors.Is(err, macos.ErrNoMute) {
		a.showHUD("warn", trAs("当前输出设备无法静音", "This output device can't be muted"))
	} else {
		a.showHUD("warn", trAs("未能静音", "Could not mute"))
	}
}

// fuseUnmute：满足条件才取消静音（MuteRecord.Restore）；读不到设备时记录留着，下次启动再试。
func fuseUnmute(m macos.MuteRecord) {
	if !m.ByUs {
		return
	}
	did, err := m.Restore(fuseAudio)
	diag.Push("秒切工作台: 还原声音=%v err=%v", did, err)
	if err == nil {
		_ = fuseSaveMute(macos.MuteRecord{})
	}
}

// fuseMuteRecover：上次没来得及还原的静音（崩溃、被强杀）。启动时调。
func fuseMuteRecover() {
	var m macos.MuteRecord
	if raw, err := os.ReadFile(fuseMutePath()); err == nil && json.Unmarshal(raw, &m) == nil {
		fuseUnmute(m)
	}
}

// fuseBossQuit：退出应用时还原声音；应用和窗口由 fuseQuit、fuseHideQuit 放回。
func (a *app) fuseBossQuit() {
	if a.boss != nil {
		fuseUnmute(a.boss.mute)
	}
}

// setBossEnabled：总开关。关掉时把组合键让给别的应用；人还在工作台上就先切回，否则没有键可按了。
func (a *app) setBossEnabled(on bool) {
	a.patchSettings(func(s *store.Settings) { s.BossOff = !on })
	if !on && a.boss != nil && a.boss.away {
		a.fuseBossBack()
	}
	a.bossKeySync()
}
