package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// 精确状态：Claude Code / Codex 自己的钩子在「开始干活、停下来等你确认、这一轮做完」时各往一个文件里追加一行，
// 融合开着时读这个文件，区分「运行中」「等你确认」和「已完成」。
//
// 文件 toskr-agent-events（在默认数据目录），一行一个事件：`<来源> <事件> <进程号> <会话号>`。
//   - 来源：claude / codex；事件：run（在跑）、ask（等确认 / 等回答）、done（这一轮完了）、fail（出错停下）、idle（没在跑：刚开、被打断）、end（会话结束）
//     另有 seen：Toskr 自己补的，这个会话的「已完成」「出错停下」用户看过了，重进融合回看时不再标
//   - 进程号是钩子的父进程（Claude Code / Codex 那个进程）：顺着它的父进程往上找，找到哪个停靠应用就归谁
//   - 行里没有提示词、目录、对话内容——钩子命令只从输入里取会话号（agent_hooks.go）
//
// 一个窗口里有几个会话时：有等确认的 → 等你确认；否则有在跑的 → 运行中；否则有出错没看的 → 出错停下；否则有刚做完没看的 → 已完成。
// Claude 和 Codex 桌面端、Antigravity 自带代理可额外核对任务状态，其他没有钩子会话的应用只显示 Dock 新提醒（fusion_status.go）。
// 已知的不准：批准之后没有事件，要等那一步工具跑完才变回运行中；tmux 里的会话父进程链到不了终端，归不到应用。
// Alma 终端（herdr）同样链不到 Alma，按 herdr-core 的进程树归到融合里的 Alma（fusion_herdr.go）。

const (
	agentEventsName = "toskr-agent-events"
	agentTail       = 64 << 10  // 进融合时只回看文件末尾这么多（够重建现在各会话的状态）
	agentChunk      = 256 << 10 // 一次最多读这么多
	agentKeep       = 1 << 20   // 启动时文件超过这么大就清空（没人读的时候它只增不减）
	// 桌面应用和终端可能带着很多辅助进程，查找会话归属时需要覆盖较大的进程树。
	fuseOwnTreeMax = 4096
	// 钩子报「运行中」之后这么久没有任何新事件：标成「久无动静」（多半是收尾事件丢了）。事件只在提交提示词和
	// 每个工具用完时来，所以单个工具跑过这么久（长时间的构建、测试）也会被标上——它只是换个灰标，来了事件就恢复；
	// 桌面端能确认任务还在跑时不降级（stateOf）。等你确认可以等很久，不算。
	fuseStaleAfter = 30 * time.Minute
)

// agentEventsFile：事件文件的位置。测试替换。
var agentEventsFile = func() string { return filepath.Join(dataDir(), agentEventsName) }

// agentTrimEvents：启动时调——事件文件太大就清空。里面只有状态事件，丢了只影响进融合时回看到的旧状态。
func agentTrimEvents() {
	agentHeard() // 清空前先记下哪些工具上报过
	if fi, err := os.Stat(agentEventsFile()); err == nil && fi.Size() > agentKeep {
		_ = os.Truncate(agentEventsFile(), 0)
	}
}

// 哪些工具真的上报过，记在事件文件旁边（事件文件会清空，不能只翻它）：工具 → 从事件文件的哪里起算，agentHeardYes = 已经收到过。
const agentHeardYes = -1

func agentHeardFile() string {
	return filepath.Join(filepath.Dir(agentEventsFile()), "toskr-agent-heard.json")
}

func agentHeardLoad() map[string]int64 {
	m := map[string]int64{}
	if b, err := os.ReadFile(agentHeardFile()); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func agentHeardSave(m map[string]int64) {
	b, _ := json.Marshal(m)
	if err := os.WriteFile(agentHeardFile(), b, 0o600); err != nil {
		diag.Push("钩子: 没能记下哪些工具上报过：%v", err)
	}
}

// agentHeard：各工具收到过上报没有。接入了又没收到过的翻一遍事件文件，翻到就记下来。
func agentHeard() map[string]int64 {
	m, states := agentHeardLoad(), agentHookStates()
	var data []byte
	found := false
	for i := range agentKinds {
		id := agentKinds[i].id
		from := m[id]
		if st := states[id]; from == agentHeardYes || st != agentOn && st != agentStale {
			continue
		}
		if data == nil {
			data, _ = os.ReadFile(agentEventsFile())
		}
		if from < 0 || from > int64(len(data)) { // 事件文件清空过
			from = 0
		}
		if rest := data[from:]; bytes.HasPrefix(rest, []byte(id+" ")) || bytes.Contains(rest, []byte("\n"+id+" ")) {
			m[id], found = agentHeardYes, true
		}
	}
	if found {
		agentHeardSave(m)
	}
	return m
}

// agentForget：移除接入后从头算——事件文件里已有的那些行不再算数。
func agentForget(id string) {
	m := agentHeardLoad()
	m[id] = 0
	if fi, err := os.Stat(agentEventsFile()); err == nil {
		m[id] = fi.Size()
	}
	agentHeardSave(m)
}

type fuseSess struct {
	agent  string
	pid    int32
	state  fuseState
	window uint32
	bound  bool      // 首次定位时同进程有多个窗口则保留 window=0，这一轮不再猜测
	at     time.Time // 最近一次事件。回看事件文件重建的会话记的是进融合的时刻（行里没有时间）
	stale  bool      // 运行中但超过 fuseStaleAfter 没有事件（staleDue 置位，来事件清掉）
	old    bool      // 现在的状态是回看出来的，进融合之前就这样了：不提醒（fusion_ping.go）
	began  time.Time // 这一轮是从什么时候开始的；零 = 没在跑，或者是回看出来的、不知道
	asked  time.Time // 从什么时候起等确认；零同上
}

// mark：状态要变成 st，记下时刻。中途等过确认仍算同一轮；回看事件文件时行里没有时间，留空。
func (s *fuseSess) mark(st fuseState, fresh, replay bool) {
	now := fuseNow()
	if replay {
		now = time.Time{}
	}
	if st != fuseRun && st != fuseAsk {
		s.began, s.asked = time.Time{}, time.Time{}
		return
	}
	if fresh || s.state != fuseRun && s.state != fuseAsk {
		s.began, s.asked = now, time.Time{}
	}
	if st == fuseRun {
		s.asked = time.Time{}
	} else if fresh || s.state != fuseAsk {
		s.asked = now
	}
}

// fuseAgents：钩子报上来的各个会话。界面线程读写。
type fuseAgents struct {
	off   int64                // 事件文件读到哪了
	skip  bool                 // 从文件中间开始读的：第一行多半不完整，丢掉
	sess  map[string]*fuseSess // 来源:会话号 → 会话
	owner map[int32]int32      // 会话进程 → 它所在的停靠应用的进程（后台每两秒核一次；没有 = 还不知道或不在融合里）

	replay bool // 正在回看进融合之前的事件：不知道是什么时候发生的
}

// agentRead：从 off 起读事件文件里完整的行。文件变短了（被清空过）从头读。
func agentRead(path string, off int64) (lines []string, next int64) {
	fi, err := os.Stat(path)
	if err != nil {
		return nil, 0
	}
	if fi.Size() < off {
		off = 0
	}
	if fi.Size() == off {
		return nil, off
	}
	fh, err := os.Open(path)
	if err != nil {
		return nil, off
	}
	defer fh.Close()
	buf := make([]byte, min(fi.Size()-off, agentChunk))
	n, _ := io.ReadFull(io.NewSectionReader(fh, off, int64(len(buf))), buf)
	buf = buf[:n]
	end := bytes.LastIndexByte(buf, '\n')
	if end < 0 {
		if n == agentChunk { // 一整块没有换行：不是我们的格式，跳过去
			return nil, off + int64(n)
		}
		return nil, off
	}
	for _, l := range strings.Split(string(buf[:end]), "\n") {
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines, off + int64(end) + 1
}

const agentSeen = "seen"

// agentKeepSeen：把看过的会话记进事件文件。文件不在就不用记：没有可回看的。测试里 agentEventsFile 指向临时目录。
func agentKeepSeen(lines []string) {
	fh, err := os.OpenFile(agentEventsFile(), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return
	}
	defer fh.Close()
	_, _ = fh.WriteString(strings.Join(lines, "\n") + "\n")
}

var agentEvents = map[string]fuseState{"run": fuseRun, "ask": fuseAsk, "done": fuseDone, "fail": fuseFail, "idle": fuseQuiet}

// 事件缺会话号时只认同来源、同进程的唯一活跃会话。没有活跃任务时，
// 结束事件还可以收尾唯一的已完成会话。多个候选时不改动任何会话。
func (g *fuseAgents) match(agent string, pid int32, closing bool) (string, bool) {
	var active, only string
	count := 0
	for key, s := range g.sess {
		if s.agent != agent || s.pid != pid {
			continue
		}
		count++
		only = key
		if s.state == fuseRun || s.state == fuseAsk {
			if active != "" {
				return "", false
			}
			active = key
		}
	}
	if active == "" && closing && count > 0 {
		return only, count == 1
	}
	return active, true
}

// apply：记一行事件，返回有没有会话的状态变了。格式不对的行不理。
func (g *fuseAgents) apply(line string) bool {
	p := strings.Fields(line)
	if len(p) < 3 || len(p) > 4 || agentKindOf(p[0]) == nil {
		return false
	}
	n, err := strconv.ParseInt(p[2], 10, 32)
	st, ok := agentEvents[p[1]]
	if err != nil || n <= 1 || (!ok && p[1] != "end" && p[1] != agentSeen) {
		return false
	}
	pid := int32(n)
	if p[1] == agentSeen { // 只收掉已经停下的：记下它的时候会话可能已经又跑起来了
		if len(p) != 4 {
			return false
		}
		s := g.sess[p[0]+":"+p[3]]
		if s == nil || s.pid != pid || !s.state.over() {
			return false
		}
		s.state, s.window, s.bound = fuseQuiet, 0, false
		return true
	}
	// 钩子只取字母、数字、下划线和短横线，匿名键与纯数字会话号分开。
	anon := p[0] + ":#" + strconv.FormatInt(n, 10)
	key, renamed := anon, false
	if len(p) == 4 {
		key = p[0] + ":" + p[3]
		// 开始时没带会话号，后续事件补上时沿用原任务和窗口。
		if pending := g.sess[anon]; pending != nil && key != anon {
			old := g.sess[key]
			if old == nil || (old.pid == pid && (old.state == fuseQuiet || old.state.over())) {
				g.sess[key], renamed = pending, true
				delete(g.sess, anon)
			}
		}
	} else if found, ok := g.match(p[0], pid, st != fuseRun && st != fuseAsk); !ok {
		return false
	} else if found != "" {
		key = found
	}
	s := g.sess[key]
	if p[1] == "end" {
		delete(g.sess, key)
		return s != nil
	}
	if s == nil {
		if g.sess == nil {
			g.sess = map[string]*fuseSess{}
		}
		s = &fuseSess{agent: p[0], pid: pid, state: st, at: fuseNow(), old: g.replay}
		s.mark(st, true, g.replay)
		g.sess[key] = s
		return true
	}
	changed := renamed || s.state != st || s.pid != pid
	if s.pid != pid || st == fuseQuiet || (s.state.over() && (st == fuseRun || st == fuseAsk)) {
		s.window, s.bound = 0, false
	}
	changed = changed || s.stale
	s.mark(st, s.pid != pid, g.replay)
	s.state, s.pid, s.at, s.stale, s.old = st, pid, fuseNow(), false, g.replay
	return changed
}

// staleDue：有会话刚越过「久无动静」的线（每个会话只报一次）——外框要重画。fuseHear 每拍调。
func (g *fuseAgents) staleDue() bool {
	due := false
	for _, s := range g.sess {
		if s.state == fuseRun && !s.stale && fuseNow().Sub(s.at) > fuseStaleAfter {
			s.stale, due = true, true
			diag.Push("融合: %s 会话（进程 %d）%d 分钟没有新事件，标为久无动静", s.agent, s.pid, int(fuseStaleAfter.Minutes()))
		}
	}
	return due
}

// 钩子只给进程号。首次能确定唯一窗口才显示，此后切换、排序、加入或分离窗口都不转移这一轮任务（窗口关掉除外，见 release）。
func (g *fuseAgents) bind(slots []*fuseSlot) {
	for _, s := range g.sess {
		pid := g.owner[s.pid]
		if s.bound || s.state == fuseQuiet || pid == 0 {
			continue
		}
		for _, slot := range slots {
			if slot.PID != pid {
				continue
			}
			if s.bound {
				s.window = 0
				break
			}
			s.window, s.bound = slot.ID, true
		}
	}
}

// release：窗口 id 关掉了（不是用户分离）——绑在它上面的会话重新定位。会话可能比窗口活得久（Alma 重启后 herdr 里的会话还在跑），
// 不放开会一直绑着已经不存在的窗口号，重开的窗口永远显示空闲（12-17 实机）。
func (g *fuseAgents) release(id uint32) {
	for _, s := range g.sess {
		if s.bound && s.window == id {
			s.window, s.bound = 0, false
		}
	}
}

// fuseRank：一个窗口里几个会话各有状态时取哪个——等确认压过在跑，在跑压过出错停下，然后是做完、久无动静。
func fuseRank(st fuseState) int {
	switch st {
	case fuseAsk:
		return 5
	case fuseRun:
		return 4
	case fuseFail:
		return 3
	case fuseDone:
		return 2
	case fuseStale:
		return 1
	}
	return 0
}

// 进程归属和窗口号都吻合时才在这个窗口上显示。
func (g *fuseAgents) of(slot *fuseSlot) fuseState {
	best := fuseQuiet
	for _, s := range g.sess {
		st := s.state
		if s.stale && st == fuseRun {
			st = fuseStale
		}
		if s.window == slot.ID && g.owner[s.pid] == slot.PID && fuseRank(st) > fuseRank(best) {
			best = st
		}
	}
	return best
}

// since：slot 里处于 st 的会话最早从什么时候开始；有一个说不清就不说（零）。
func (g *fuseAgents) since(slot *fuseSlot, st fuseState) (at time.Time) {
	for _, s := range g.sess {
		if s.state != st || s.stale || s.window != slot.ID || g.owner[s.pid] != slot.PID {
			continue
		}
		t := s.began
		if st == fuseAsk {
			t = s.asked
		}
		if t.IsZero() {
			return t
		}
		if at.IsZero() || t.Before(at) {
			at = t
		}
	}
	return at
}

// fuseHearStart：进融合时调——从事件文件末尾往回一段读起，重建现在各会话的状态。
func (a *app) fuseHearStart(f *fusion) {
	if fi, err := os.Stat(agentEventsFile()); err == nil && fi.Size() > agentTail {
		f.agents.off, f.agents.skip = fi.Size()-agentTail, true
	}
	f.agents.replay = true
	a.fuseHear()
	f.agents.replay = false
}

// fuseHear：读事件文件里新来的行（fuseTick 每拍调：没有新内容时只问一次文件大小）。会话状态变了外框重画。
func (a *app) fuseHear() {
	f := a.fuse
	g := &f.agents
	lines, next := agentRead(agentEventsFile(), g.off)
	if next < g.off { // 文件被清空过：之前的会话记录还作数，接着从头读
		g.skip = false
	}
	g.off = next
	if g.skip && len(lines) > 0 {
		lines, g.skip = lines[1:], false
	}
	changed, dirty := false, false
	for _, l := range lines {
		before := f.taskStates()
		if !g.apply(l) {
			continue
		}
		dirty = true
		if f.updateTaskStates(before) {
			changed = true
		}
	}
	if dirty {
		f.syncSess()
	}
	if g.staleDue() {
		changed = true
	}
	if changed {
		a.fuseRepaint()
	}
}

func (f *fusion) taskStates() map[uint32]fuseState {
	states := make(map[uint32]fuseState, len(f.slots))
	for _, s := range f.slots {
		states[s.ID] = f.stateOf(s)
	}
	return states
}

// 会话事件和进程归属都可能改变窗口状态，按窗口而非进程比较。
func (f *fusion) updateTaskStates(before map[uint32]fuseState) bool {
	f.agents.bind(f.slots)
	changed := false
	for _, s := range f.slots {
		if st := f.stateOf(s); st != before[s.ID] {
			changed = true
			diag.Push("融合: %s 窗口 %d 的状态 %s → %s（钩子）", s.Bundle, s.ID, fuseStateNames[before[s.ID]], fuseStateNames[st])
		}
	}
	return changed
}

// syncSess：把各会话的进程号交给后台循环（它去核这些进程还在不在、在哪个停靠应用里）。
func (f *fusion) syncSess() {
	pids := make([]int32, 0, len(f.agents.sess))
	for _, s := range f.agents.sess {
		if !slices.Contains(pids, s.pid) {
			pids = append(pids, s.pid)
		}
	}
	f.sessPids.Store(&pids)
}

var (
	// fuseTrees：取一份此刻的进程表，返回「pid 和它的所有子孙进程」的查法。
	fuseTrees = func() func(pid int32) []int32 {
		procs := macos.ProcTable()
		return func(pid int32) []int32 { return procs.Tree(pid, fuseOwnTreeMax) }
	}
	// fuseAlive：进程还在不在（没有权限发信号也算在）。
	fuseAlive = func(pid int32) bool {
		err := syscall.Kill(int(pid), 0)
		return err == nil || err == syscall.EPERM
	}
)

// fuseOwners：后台核一次——各会话进程在哪个停靠应用的进程树里（owner），哪些已经不在了（dead）。
// 应用树里都找不到的，再查 hosted 给的「守护进程 → 代管它的停靠应用」（Alma 终端挂在 herdr-core 下）；没剩下的不调 hosted。
func fuseOwners(sess, apps []int32, hosted func() map[int32]int32) (owner map[int32]int32, dead []int32) {
	owner = map[int32]int32{}
	var left []int32
	for _, p := range sess {
		if fuseAlive(p) {
			left = append(left, p)
		} else {
			dead = append(dead, p)
		}
	}
	treeOf := fuseTrees()
	claim := func(root, app int32) {
		tree := treeOf(root)
		left = slices.DeleteFunc(left, func(p int32) bool {
			if slices.Contains(tree, p) {
				owner[p] = app
				return true
			}
			return false
		})
	}
	for _, app := range apps {
		if len(left) == 0 {
			break
		}
		claim(app, app)
	}
	if len(left) > 0 && hosted != nil {
		for root, app := range hosted() {
			claim(root, app)
		}
	}
	return owner, dead
}

// fuseOwned：后台核回来的结果。进程已经不在的会话丢掉（会话崩了、终端关了，没来得及报结束）。界面线程。
func (a *app) fuseOwned(owner map[int32]int32, dead []int32) {
	f := a.fuse
	g := &f.agents
	before := f.taskStates()
	for k, s := range g.sess {
		if slices.Contains(dead, s.pid) {
			delete(g.sess, k)
		}
	}
	g.owner = owner
	changed := f.updateTaskStates(before)
	if len(dead) > 0 {
		f.syncSess()
	}
	if changed {
		a.fuseRepaint()
	}
}

// 看过当前窗口，不清除同一应用其他窗口的完成、出错标记。返回收掉了哪些，写成事件文件里的行（agentKeepSeen）。
func (g *fuseAgents) seen(slot *fuseSlot) (lines []string) {
	for key, s := range g.sess {
		if s.state.over() && s.window == slot.ID && g.owner[s.pid] == slot.PID {
			s.state, s.window, s.bound = fuseQuiet, 0, false
			agent, sid, _ := strings.Cut(key, ":")
			lines = append(lines, agent+" "+agentSeen+" "+strconv.FormatInt(int64(s.pid), 10)+" "+sid)
		}
	}
	return lines
}
