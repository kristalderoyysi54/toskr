package main

import (
	"fmt"
	"slices"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 按了没反应的快捷键：被别的应用独占，或者和系统快捷键相同。设置 › 快捷键 里键帽描琥珀色边，说明换成原因。
// 别的应用只是也注册了同一个组合键时查不出来，那种情况按一下两边都会响。

// keyMark：记下这个快捷键注册上没有。
func (a *app) keyMark(id, acc string, failed bool) {
	if !failed {
		delete(a.keyFailed, id)
		return
	}
	if a.keyFailed == nil {
		a.keyFailed = map[string]string{}
	}
	a.keyFailed[id] = acc
}

// keyDead：acc 是这个快捷键现在的组合键，但上次没注册上。
func (a *app) keyDead(s hotkeySlot, acc string) bool {
	return acc != "" && (a.keyFailed[s.id] == acc || s.id == "boss" && a.bossFailed == acc)
}

// keyTrouble：这个快捷键为什么按了没反应；没问题为空。
func (a *app) keyTrouble(s hotkeySlot) string {
	acc := s.get(a.store.Settings())
	if name := a.keySys[acc]; name != "" {
		return fmt.Sprintf(trAs("系统「%s」在用，请换一个", "macOS uses this for “%s”. Choose another."), tr(name))
	}
	if a.keyDead(s, acc) {
		return trAs("被别的应用占用了，请换一个", "Taken by another app")
	}
	return ""
}

// keyLive：这个快捷键现在该占着。只在融合里用的，融合开着才占。
func (a *app) keyLive(s hotkeySlot, st store.Settings) bool {
	return !s.off(st) && (!s.fused() || a.fuse != nil)
}

// retryKeys：没注册上的再试一次，占着它的应用可能已经退出。换前台应用、回到设置窗时调。界面线程。
func (a *app) retryKeys() {
	if a.bossFailed == "" && len(a.keyFailed) == 0 {
		return
	}
	st := a.store.Settings()
	for _, s := range slotsOf(st) {
		acc := s.get(st)
		if !a.keyDead(s, acc) || slices.ContainsFunc(s.keys(acc), func(key string) bool {
			return !slices.Contains(a.digitHeld, key) && hotkeyTaken(key) // 数字键里注册上了的几个是自己占着
		}) {
			continue
		}
		a.keyMark(s.id, acc, false)
		switch {
		case s.id == "boss":
			a.bossFailed = ""
			a.bossKeySync()
		case !a.keyLive(s, st):
		case s.id == fuseDigitsID:
			a.fuseDigitsSync()
		default:
			_ = a.bindHotkey(s, acc)
		}
		diag.Push("%s快捷键 %s 重试，注册上=%v", s.logName(), acc, !a.keyDead(s, acc))
	}
}

// checkSysKeys：读一遍系统快捷键配置（要起一个进程，放后台），记下和我们撞了的。
func (a *app) checkSysKeys() {
	go func() {
		if user := readSymbolicHotkeys(); user != nil { // 读不到就不标：默认值可能早被用户改了
			a.onMain(func() {
				a.markSysKeys(user)
				a.invalidateAll()
			})
		}
	}()
}

func (a *app) markSysKeys(user map[int]symEntry) {
	st := a.store.Settings()
	a.keySys = map[string]string{}
	for _, s := range slotsOf(st) {
		acc := s.get(st)
		for _, key := range s.keys(acc) {
			if code, flags, ok := accelKeycode(key); ok {
				if name := sysKeyOwner(code, flags, user); name != "" {
					a.keySys[acc] = name
				}
			}
		}
	}
}
