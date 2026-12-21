package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 专注自动锁社交：开始专注时切到心流组合、隐藏社交应用；结束时都放回来，并说漏了几条消息。
// 漏了几条靠比较前后两次 Dock 角标，不截屏；数不准的只说哪个应用有新消息，读不到就不提。

type focusLock struct {
	phase lockPhase
	turn  int
	apps  []string          // 藏起来的社交应用，只看它们的角标
	base  map[string]string // 开始时的角标（包标识 → 文字）；nil = 没读到
	hid   int               // 藏了几个正在运行的

	scene *fuseScene // 切到心流组合之前的现场；nil = 没切（没绑组合、已经开着它、在工作台上开始的）
	last  *fuseSet   // 切过去之前的「上次融合」
	flow  *fusion    // 替用户打开的心流组合
	ours  bool       // 放回时由我们退出心流组合、摆回现场；false = 这期间用户自己另开了融合，归用户

	// 没切组合时，社交应用若在现在的并排里，藏起来会把并排拆掉：记着原样，放回后重新摆
	from  *fusion
	split *fuseSplit
}

type lockPhase int

const (
	lockOn     lockPhase = iota // 锁着
	lockEnding                  // 专注结束了，正在读角标
	lockBack                    // 正在放回
)

var focusBadges = macos.DockBadgeTexts // 测试替换

func init() { en["期间有 %d 条聊天消息"] = "%d new chat {message|messages}" }

// next 进入下一步；返回的函数在又往下走了一步、或锁已经交出去之后变成 false。界面线程。
func (l *focusLock) next(a *app, phase lockPhase) (live func() bool) {
	l.turn++
	l.phase = phase
	n := l.turn
	return func() bool { return a.flock == l && l.turn == n }
}

// focusLockSoon：startFocus 调。它在画界面的途中被点到，换窗口推到这一帧之后。
func (a *app) focusLockSoon() {
	if a.store.Settings().FocusHideSocial {
		fuseAsync(func() { a.onMain(a.focusLockOn) })
	}
}

// focusLockOn：锁上。已经锁着（专注中换了任务）什么都不做：现场和角标都以第一次开始时为准。
// 上一次还在放回时也先不动，放完后 focusLockDone 会再来。
func (a *app) focusLockOn() {
	st := a.store.Settings()
	if a.focus == nil || a.flock != nil || !st.FocusHideSocial {
		return
	}
	h, f := a.fuseDragHost(), a.fuse
	use := a.fuseRoleSet(fuseRoleFlow) // 专注期间摆在屏上的那份组合，里面的应用不藏
	if a.boss != nil {                 // 在工作台上：只藏应用，不动工作组合
		use = a.fuseRoleSet(fuseRoleWork)
	} else if use != nil && !slices.ContainsFunc(use.Set.Members, func(m fuseMember) bool { return len(h.Running(m.Bundle)) > 0 }) {
		a.showHUD("info", trAs("心流组合的应用都没在运行", "No apps from the flow set are running"))
		use = nil
	} else if use != nil && !h.Trusted() {
		a.showHUD("warn", tr("融合需要辅助功能授权"))
		use = nil
	}
	inUse := func(bundle string) bool {
		return use != nil && slices.ContainsFunc(use.Set.Members, func(m fuseMember) bool { return m.Bundle == bundle })
	}
	hide := slices.DeleteFunc(slices.Clone(st.SocialApps), inUse)
	swap := a.boss == nil && use != nil && (f == nil || !f.bossKeeps(use, inUse, hide))
	if !swap && len(hide) == 0 {
		return
	}

	l := &focusLock{apps: hide}
	a.flock = l
	live := l.next(a, lockOn)
	fuseAsync(func() {
		base := focusBadges()
		a.onMain(func() {
			if live() {
				l.base = base
			}
		})
	})
	if swap { // 先记现场再隐藏（fusion_scene.go 说了为什么）
		a.fuseClearWay()
		a.fuseSnapshot()
		l.scene, l.last = a.fuseSceneTake(), a.fuseLastSet()
		a.fuseExit("开始专注")
	} else if a.boss == nil && f != nil && f.split != nil {
		p := f.split
		l.from, l.split = f, &fuseSplit{slots: slices.Clone(p.slots), shares: slices.Clone(p.shares), joined: slices.Clone(p.joined), last: p.last}
	}
	l.hid = a.fuseHideApps(fuseHideFocus, hide, func(failed []string) {
		if live() && len(failed) > 0 {
			a.showHUD("warn", fmt.Sprintf(trAs("%s 没能隐藏", "Could not hide %s"), a.focusNames(failed)))
		}
	})
	diag.Push("专注: 锁上，切到心流组合=%v 隐藏应用 %d 个 在工作台上=%v", swap, l.hid, a.boss != nil)
	if !swap {
		return
	}
	set := use.Set
	set.Members = slices.Clone(set.Members)
	q := fuseQuietOpen{set: set, titles: use.Titles, named: use.Name, guess: func(string) bool { return true }}
	on := func() bool { return live() && a.boss == nil } // 还没打开就去了工作台：不打开了
	a.fuseWhenFree(fuseBossTries, on, func() {
		a.fuseOpenQuiet(q, on, func([]*fuseSlot) {
			l.flow = a.fuse
			switch {
			case a.fuse != nil:
			case a.deliverBusy:
				a.showHUD("warn", trAs("正在发送，心流组合没能打开", "Still sending. The flow set was not opened."))
			default:
				a.showHUD("warn", trAs("心流组合的窗口都没打开", "No windows from the flow set are open"))
			}
		})
	})
}

// focusUnlock：专注结束，放回。返回 true = 结束气泡由这边弹。可能在画界面的途中被调，这里只起后台步骤。
func (a *app) focusUnlock(why focusWhy) bool {
	l := a.flock
	if l == nil || l.phase != lockOn {
		return false
	}
	live := l.next(a, lockEnding)
	fuseAsync(func() {
		now := focusBadges() // 先读角标再放回：聊天窗口一露出来，未读数就可能清掉
		a.onMain(func() {
			if live() {
				a.focusUnlockWith(l, now, func(text string) {
					if why == focusUp { // 到点是提醒，隐身模式下也要看得见
						a.showHUDForce("ok", text)
					} else {
						a.showHUD("ok", text)
					}
				}, why)
			}
		})
	})
	return true
}

// focusLockQuit：专注中关掉了总开关：应用和窗口马上放回，专注继续，不弹气泡。
func (a *app) focusLockQuit() {
	if l := a.flock; l != nil && l.phase == lockOn {
		a.focusUnlockWith(l, nil, func(string) {}, focusCancel)
	}
}

func (a *app) focusUnlockWith(l *focusLock, now map[string]string, say func(string), why focusWhy) {
	n, vague := focusMissed(l.apps, l.base, now)
	diag.Push("专注: 解锁（%d），新消息 %d 条，数不出条数的应用 %d 个，角标读到=%v/%v，在工作台上=%v", why, n, len(vague), l.base != nil, now != nil, a.boss != nil)
	if b := a.boss; b != nil { // 在工作台上：聊天先不露出来，切回时一起放回
		a.focusHandOver(l, b, l.scene != nil && (b.from == nil || b.from == l.flow))
		say(a.focusEndText(l, why, n, vague))
		if !b.away { // 正在切回：按新的现场重来
			a.fuseBossBack()
		} else if left := a.fuseHideLeft(fuseHideBoss); len(left) > 0 { // 专注那边还没藏好就停手了：由工作台接着藏
			a.fuseHideApps(fuseHideBoss, left, a.fuseBossHid(b))
		}
		return
	}
	live := l.next(a, lockBack)
	if l.ours = l.scene != nil && (a.fuse == nil || a.fuse == l.flow); l.ours {
		a.fuseClearWay()
		a.fuseExit("专注结束")
	}
	say(a.focusEndText(l, why, n, vague)) // 不等放完再说：放回的途中切去工作台，后面的步骤就不做了
	a.fuseShowApps(fuseHideFocus, func() {
		if !live() {
			return
		}
		done := func() { a.focusLockDone(l) }
		if !l.ours {
			a.focusResplit(l, fuseSceneTries, live, done)
			return
		}
		a.fuseWhenFree(fuseBossTries, live, func() {
			if !l.scene.fused() || a.fuse != nil { // 原来没开融合，或者等的时候用户自己开了
				done()
				return
			}
			a.fuseSceneRestore(l.scene, live, func(complete bool) {
				diag.Push("专注: 已摆回专注前的窗口，都在=%v", complete) // 专注期间关掉窗口很平常，不弹提示
				done()
			})
		})
	})
}

func (a *app) focusLockDone(l *focusLock) {
	a.flock = nil
	if l.scene != nil {
		a.lastSet = l.last
		a.fuseSnapshot()
	}
	a.focusLockOn() // 放回的途中又开始了新的专注
}

// focusHandOver：把还没放回的交给工作台，切回时由它一起放。ours = 切回时摆的是专注前的现场，不是切过去那一刻的。
func (a *app) focusHandOver(l *focusLock, b *fuseBoss, ours bool) {
	a.flock = nil
	if l.scene != nil {
		b.last = l.last // 磁盘上的「上次融合」还是这一份
	}
	if ours {
		b.opened = b.opened || b.kept != nil // 工作台沿用着心流组合：切回时也要退出它
		b.scene, b.from, b.kept, b.grown = l.scene, nil, nil, false
	}
	a.fuseHideMove(fuseHideFocus, fuseHideBoss)
}

// holds：现场里的这一扇是不是专注藏着的。
func (l *focusLock) holds(w fuseSceneWin) bool {
	return w.Bundle != "" && slices.Contains(l.apps, w.Bundle)
}

// focusSceneNow：工作台切回时现在能摆的现场：在工作台上开始的专注还藏着其中几扇，记成不在，不等它们。
func (a *app) focusSceneNow(sc *fuseScene) *fuseScene {
	l := a.flock
	if l == nil || !slices.ContainsFunc(sc.Wins, l.holds) {
		return sc
	}
	cp := *sc
	cp.Wins = slices.Clone(sc.Wins)
	for i, w := range cp.Wins {
		cp.Wins[i].Away = w.Away || l.holds(w)
	}
	return &cp
}

// focusTakeScene：工作台切回完了，现场里还有几扇被专注藏着：完整的现场交给专注，结束时再摆一次。
func (a *app) focusTakeScene(b *fuseBoss) {
	if l := a.flock; l != nil && l.scene == nil && slices.ContainsFunc(b.scene.Wins, l.holds) {
		l.scene, l.last, l.flow = b.scene, b.last, a.fuse
	}
}

// focusResplit：没切组合时，藏社交应用拆掉了它那一扇，按原样摆回。这期间用户自己改过并排就不动。
func (a *app) focusResplit(l *focusLock, tries int, live func() bool, done func()) {
	if !live() {
		return
	}
	f, p := a.fuse, l.split
	if f == nil || f != l.from || slices.ContainsFunc(p.slots, func(s *fuseSlot) bool { return !slices.Contains(f.slots, s) }) {
		done()
		return
	}
	left := slices.DeleteFunc(slices.Clone(p.slots), func(s *fuseSlot) bool { return slices.Contains(l.apps, s.Bundle) })
	switch {
	case len(left) == len(p.slots), len(left) < 2 && f.split != nil, len(left) >= 2 && (f.split == nil || !slices.Equal(f.split.slots, left)):
		done()
	case tries > 0 && (f.placing || f.aligning || slices.ContainsFunc(p.slots, func(s *fuseSlot) bool { return s.away })): // 等窗口回到屏上
		fuseAsync(func() {
			fuseSleep(fuseSceneWait)
			a.onMain(func() { a.focusResplit(l, tries-1, live, done) })
		})
	case !p.has(f.cur): // 正看着别的窗口：收成一页，换到其中一扇时整页打开
		f.pages = append(f.pages, p)
		f.prunePages()
		a.fuseRepaint()
		done()
	default:
		a.fusePlaceSplitAs(f, p, f.cur, true, func(ok bool, why string) {
			diag.Push("专注: 摆回并排=%v %s", ok, why)
			done()
		})
	}
}

// —— 漏了几条 ——

// badgeCount：角标文字至少表示几条。exact = 就是这么多；「99+」给 99、红点给 0，都不是准数。没有角标是准确的 0 条。
func badgeCount(label string) (low int, exact bool) {
	if label = strings.TrimSpace(label); label == "" {
		return 0, true
	}
	label = strings.ReplaceAll(label, ",", "")
	digits := strings.TrimRight(label, "+")
	n, err := strconv.Atoi(digits)
	if err != nil || n < 0 {
		return 0, false
	}
	return n, digits == label
}

// focusMissed：比较专注前后的角标。n = 各应用的数字一共涨了几条；vague = 有新消息但数不出几条的应用。
// 任一次没读到（nil）都当没有；数字变小了是在别处看过，不算；变成红点算有新消息。
func focusMissed(apps []string, base, now map[string]string) (n int, vague []string) {
	if base == nil || now == nil {
		return 0, nil
	}
	for _, b := range apps {
		if base[b] == now[b] {
			continue
		}
		from, sure := badgeCount(base[b])
		to, exact := badgeCount(now[b])
		switch {
		case now[b] == "":
		case to == 0 && !exact: // 红点
			vague = append(vague, b)
		case to < from:
		case sure && exact:
			n += to - from
		default:
			vague = append(vague, b)
		}
	}
	return n, vague
}

func (a *app) focusNames(bundles []string) string {
	names := make([]string, len(bundles))
	for i, b := range bundles {
		names[i] = a.appName(b)
	}
	return joinNames(names)
}

func (a *app) focusEndText(l *focusLock, why focusWhy, n int, vague []string) string {
	head, tail := trAs("专注结束，休息 5 分钟", "Focus done, take 5 minutes"), ""
	if why == focusCancel {
		head = trAs("已结束专注", "Focus ended")
	}
	switch {
	case n > 0:
		tail = trn("期间有 %d 条聊天消息", n)
	case len(vague) > 0 && a.boss != nil: // 工作台上屏幕可能正被人看着：不说是哪个应用
		tail = trAs("有新消息", "New messages")
	case len(vague) > 2:
		tail = fmt.Sprintf(trAs("%s 等 %d 个应用有新消息", "New messages in %s and others (%d apps)"), a.focusNames(vague[:2]), len(vague))
	case len(vague) > 0:
		tail = fmt.Sprintf(trAs("%s 有新消息", "New messages in %s"), a.focusNames(vague))
	case l.hid > 0 && a.boss == nil:
		tail = trAs("聊天已放回原位", "Chats are back")
	}
	if tail == "" {
		return head
	}
	return head + " · " + tail
}
