package main

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"
)

// 同一窗格共用一条只读连接。后台逐行匹配，前台每拍只取次数和最后一条，
// 即使输出刷过几千行也不会排几千个界面回调。
type herdrWatch struct {
	cancel  context.CancelFunc
	mu      sync.Mutex
	hits    map[*fuseRunState]*herdrHits
	ready   bool
	err     error
	parser  herdrLines
	changed time.Time
}

type herdrHits struct {
	last     string
	count    int
	partial  bool
	activity bool
}

func (w *herdrWatch) line(s string, partial bool) {
	s = strings.TrimSpace(s)
	for r, h := range w.hits {
		if r.rule.TerminalEvent == termQuiet {
			continue
		}
		h.activity = h.activity || s != ""
		if !h.partial && s != "" && fuseHasMatch(r.re, s) {
			h.last = s
			h.count++
			h.partial = partial
		}
		if !partial {
			h.partial = false
		}
	}
}

func (w *herdrWatch) read(ctx context.Context, pane string) {
	err := observeHerdr(ctx, pane, func() {
		w.mu.Lock()
		w.ready = true
		w.mu.Unlock()
	}, func(data []byte) {
		w.mu.Lock()
		if len(data) > 0 {
			for r, h := range w.hits {
				if r.rule.TerminalEvent == termQuiet {
					h.activity = true
				}
			}
		}
		w.parser.feed(data, func(s string) { w.line(s, false) })
		if data == nil {
			w.line("", false)
		}
		w.changed = time.Now()
		w.mu.Unlock()
	})
	w.mu.Lock()
	w.err = err
	w.mu.Unlock()
}

func (t *fuseTools) stopWatch(pane string) {
	if w := t.watches[pane]; w != nil {
		w.cancel()
		delete(t.watches, pane)
	}
}

func (t *fuseTools) stopWatches() {
	for pane := range t.watches {
		t.stopWatch(pane)
	}
}

func (t *fuseTools) stopRun(id string) {
	if r := t.runs[id]; r != nil {
		if seq := r.flow; seq != nil {
			t.stopFlow(seq, trAs("窗口或规则已变更，流程停止", "Window or rule changed"))
			for _, s := range seq.steps {
				s.stopBark()
				t.stopWatch(s.rule.Pane)
				delete(t.runs, s.rule.ID)
			}
		} else {
			r.stopBark()
			t.stopWatch(r.rule.Pane)
			delete(t.runs, id)
		}
		if r.rule.Kind != fuseTerm {
			t.revision.Add(1)
		}
	}
}

// 主线程核对引用，规则更换、窗口分离后，旧连接未交付的结果随连接一起丢弃。
func (a *app) fuseWatchTick() {
	f := a.fuse
	t := &f.tools
	if f.parked || f.shot {
		t.stopWatches()
		return
	}
	if len(t.runs) == 0 {
		return
	}
	excluded := a.store.Settings().ExcludedApps
	eligible := func(r *fuseRunState) bool {
		return herdrStream(r.rule) && !r.poll && !r.paneLost && !r.source.away && (r.rule.Kind == fuseTerm || r.source == f.cur && (r.flow == nil || !r.flow.stopped.Load()))
	}
	for id, r := range t.runs {
		if !herdrStream(r.rule) || r.poll || r.paneLost {
			continue
		}
		pane := r.rule.Pane
		if slices.Contains(excluded, r.source.Bundle) {
			t.stopRun(id)
			a.fuseToolsRepaint()
			continue
		}
		if w := t.watches[pane]; w != nil {
			// 同一窗格可能由多个 Alma 窗口共用，仅在订阅成员变化时重建。
			active := w.hits[r] != nil
			if active == eligible(r) {
				continue
			}
			t.stopWatch(pane)
		}
		if !eligible(r) || fuseNow().Before(r.retry) {
			r.primed = false
			continue
		}
		ctx, cancel := context.WithCancel(context.Background())
		w := &herdrWatch{cancel: cancel, hits: make(map[*fuseRunState]*herdrHits)}
		for _, peer := range t.runs {
			if peer.rule.Pane == pane && eligible(peer) {
				peer.primed = false
				peer.terminal = terminalState{}
				w.hits[peer] = &herdrHits{}
			}
		}
		if t.watches == nil {
			t.watches = make(map[string]*herdrWatch)
		}
		t.watches[pane] = w
		go w.read(ctx, pane)
	}
	var matched map[*fuseRunState]herdrHits
	for pane, w := range t.watches {
		if !w.mu.TryLock() {
			continue
		}
		if len(w.parser.line) > 0 && !w.changed.IsZero() && time.Since(w.changed) > 200*time.Millisecond {
			w.line(string(w.parser.line), true) // 没有换行的提示
			w.changed = time.Time{}
		}
		update := false
		for r, h := range w.hits {
			if w.ready && !r.primed {
				r.primed, r.issue = true, ""
				update = true
			}
			if w.ready && w.err == nil && r.rule.TerminalEvent == termQuiet {
				if r.quietHit(h.activity) {
					h.last, h.count = fuseCondition(r.rule), 1
				}
			}
			if h.count == 0 && h.activity && w.err == nil {
				r.noteDecision(decisionMiss)
				update = update || r.showDecisions
			}
			h.activity = false
			if h.count > 0 {
				if matched == nil {
					matched = make(map[*fuseRunState]herdrHits)
				}
				matched[r] = *h
				h.last, h.count = "", 0
				update = true
			}
			if w.err != nil {
				r.primed = false
				r.poll = w.err == errHerdrLegacy
				if !r.poll {
					r.noteDecision(decisionUnreadable)
					r.issue = tr(w.err.Error())
					r.paneLost = w.err == errHerdrChanged
					r.retry = fuseNow().Add(1500 * time.Millisecond)
				}
				update = true
			}
		}
		if w.err != nil {
			t.stopWatch(pane)
		}
		w.mu.Unlock()
		if update {
			a.fuseToolsRepaint()
		}
	}
	// 持有输出流的锁时不操作界面、剪贴板和笔记库。
	if len(matched) > 0 {
		var batch fuseActionBatch
		for _, rule := range a.store.Settings().FusionRules {
			r := t.runs[rule.ID]
			if h, ok := matched[r]; ok {
				a.fuseHit(r, h.last, h.count, &batch)
			}
		}
	}
}
