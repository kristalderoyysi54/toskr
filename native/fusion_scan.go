package main

import (
	"crypto/sha256"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

var fuseReadAI = macos.FusionText
var fuseReadOCR = macos.FusionOCR

func (r *fuseRunState) ocrName() string {
	if r.screen.Checked {
		return "PP-OCRv6 + Vision"
	}
	if r.screen.Paddle {
		return "PP-OCRv6"
	}
	return "Apple Vision"
}

func canScope(kind string) bool {
	return kind == fuseArea || kind == fuseAnswer || kind == fuseCarry
}

func validFuseArea(r store.FusionRule) bool {
	b := r.Area
	if b == (store.FusionRect{}) {
		return !r.Follow && (r.Kind != fuseArea || directTerminal(r)) && len(r.Exclude) == 0
	}
	inside := func(x, outer store.FusionRect) bool {
		return x.W > 0 && x.H > 0 && x.X >= outer.X-1e-12 && x.Y >= outer.Y-1e-12 &&
			x.X+x.W <= outer.X+outer.W+1e-12 && x.Y+x.H <= outer.Y+outer.H+1e-12
	}
	if directTerminal(r) || !canScope(r.Kind) || b.X < 0 || b.Y < 0 || !inside(b, store.FusionRect{W: 1, H: 1}) {
		return false
	}
	for _, x := range r.Exclude {
		if !inside(x, b) || x == b {
			return false
		}
	}
	return true
}

type fuseScan struct {
	r                *fuseRunState
	resultFor        *fuseRunState
	prepare, ocr     bool
	moved, lost      bool
	previous, screen macos.FusionOCRState
	issue            string
	lines            []macos.OCRLine
}

func newFuseScan(r *fuseRunState) fuseScan {
	s := fuseScan{r: r, prepare: !r.primed && (isFuseAI(r.source.Bundle) || fuseBrowser(r.source.Bundle))}
	if r.primed && r.ocr {
		s.previous = r.screen
		s.previous.Unchanged = false
	}
	return s
}

var fuseLocatePanel = (*macos.FusionPanel).Bounds

func followIssue() string {
	return trAs("目标被遮住，已暂停", "Target hidden. Paused.")
}

func (s *fuseScan) applyScope(area macos.FusionArea) {
	r := s.r
	if s.ocr && r.ocr && r.screen.Paddle != s.screen.Paddle {
		r.primed = false
	}
	r.panelLost = s.lost
	r.screen = s.screen
	if s.issue != "" {
		r.screen = macos.FusionOCRState{}
	}
	if !s.moved && !s.lost {
		return
	}
	// 重排和重新出现时以当前画面为新基线，不把新露出的旧消息当成新输出。
	r.content, r.prior, r.primed, r.pending, r.marks = macos.Rect{}, nil, false, nil, nil
	if s.lost {
		return
	}
	r.rule.Area = store.FusionRect(area.Limit)
	r.rule.Exclude = nil
	for _, x := range area.Exclude {
		r.rule.Exclude = append(r.rule.Exclude, store.FusionRect(x))
	}
}

// 后台只用不可变的规则快照。没有显式选择范围时绝不读屏。
func fuseScanWindow(pid int32, id uint32, frame macos.Rect, scans []fuseScan, valid func() bool, config macos.FusionOCRConfig) (string, []macos.FusionArea) {
	areas := make([]macos.FusionArea, len(scans))
	prepare := false
	var active []macos.FusionArea
	var indices []int
	for i := range scans {
		s := &scans[i]
		r := s.r
		area := macos.FusionArea{Limit: macos.Rect(r.rule.Area), Pattern: r.re, SelectionOnly: r.rule.Kind == fuseMemory || r.rule.Change}
		if r.rule.Follow {
			if !valid() {
				return "", areas
			}
			area.Limit = fuseLocatePanel(r.anchor, pid, id, frame)
			if area.Limit.W == 0 {
				s.lost, s.issue = true, followIssue()
				continue
			}
			s.moved = area.Limit != macos.Rect(r.rule.Area)
			if s.moved {
				s.previous = macos.FusionOCRState{}
			}
		}
		for _, x := range r.rule.Exclude {
			if s.moved {
				cut := relativeBox(shot.Rect(x), shot.Rect(r.rule.Area))
				x = store.FusionRect(insideBox(cut, shot.Rect(area.Limit)))
			}
			area.Exclude = append(area.Exclude, macos.Rect(x))
		}
		prepare = prepare || s.prepare
		active = append(active, area)
		indices = append(indices, i)
	}
	if len(active) == 0 || !valid() {
		return "", areas
	}
	selected, ok := fuseReadAI(pid, id, frame, prepare, active)
	for j, i := range indices {
		areas[i] = active[j]
	}
	checkPanel := func(i int) bool {
		s := &scans[i]
		if s.r.rule.Follow && fuseLocatePanel(s.r.anchor, pid, id, frame) != areas[i].Limit {
			s.lost, s.issue = true, followIssue()
			return false
		}
		return true
	}
	for i := range scans {
		s, area := &scans[i], &areas[i]
		// Otty 的辅助功能树可能只返回标签标题，终端正文仍需读取选区画面。
		if s.r.rule.Bundle == fuseOtty && area.Limit.W > 0 {
			area.Lines, area.Content, area.Word = nil, macos.Rect{}, macos.FusionWord{}
		}
		if s.lost || ok && !s.r.rule.Change && (len(area.Lines) > 0 || area.Limit.W == 0) {
			continue
		}
		if area.Limit.W == 0 || area.BlockOCR {
			s.issue = trAs("当前窗口不可读", "Window unavailable")
			continue
		}
		if !valid() {
			break
		}
		s.ocr = true
	}
	// 同范围同排除区只做一次 OCR。新增规则或预览需要首屏，不能沿用旧规则的静止结果。
	for i := range scans {
		s, area := &scans[i], &areas[i]
		if !s.ocr || !valid() || !checkPanel(i) {
			continue
		}
		s.screen = s.previous
		s.screen.DigestOnly = s.r.rule.Change
		shared := false
		for j, other := range areas {
			if j == i || scans[j].r.rule.Change != s.r.rule.Change || !scans[j].ocr || scans[j].lost || other.Limit != area.Limit || !slices.Equal(other.Exclude, area.Exclude) {
				continue
			}
			if j < i {
				area.Lines, area.Content = other.Lines, other.Content
				s.screen, s.issue, s.lines = scans[j].screen, scans[j].issue, scans[j].lines
				shared = true
				break
			}
			if scans[j].previous != s.previous {
				s.screen.Digest = [32]byte{}
			}
		}
		if shared {
			continue
		}
		lines, err := fuseReadOCR(pid, id, frame, area.Limit, area.Exclude, &s.screen, config)
		if err != nil {
			s.issue = trAs("无法识别，请检查窗口和范围", "Cannot read this area")
			if err == macos.ErrFusionScreenPermission {
				s.issue = trAs("读不到文字，请开启屏幕录制权限", "No text found. Turn on Screen Recording.")
			}
			continue
		}
		s.lines = lines
		for _, line := range lines {
			if v := strings.TrimSpace(line.Text); v != "" {
				area.Lines = append(area.Lines, v)
				area.Content = area.Limit
			}
		}
	}
	// 读取期间发生重排时丢弃旧坐标的整轮结果。
	for _, i := range indices {
		if !scans[i].lost && valid() {
			if r := scans[i].resultFor; r != nil && r.rule.Web.Page != "" && !macos.FusionWebPage(pid, id, frame, areas[i].Limit, macos.FusionWebTarget(scans[i].r.rule.Web)) {
				scans[i].issue = trAs("网页已变化或无法核对", "Page changed or unavailable")
			}
			checkPanel(i)
		}
	}
	return selected, areas
}

func (a *app) fuseAcceptScan(s fuseScan, area *macos.FusionArea, selected string, batch *fuseActionBatch) (changed bool) {
	r := s.r
	p, event := r.pending, r.event
	defer func() {
		r.observed(p, event, changed, !r.rule.Change && !r.screen.Unchanged && area.Limit.W > 0 && len(area.Lines) == 0)
	}()
	if r.rule.Change {
		return a.fuseAcceptChange(r, s, area, batch)
	}
	if r.screen.Unchanged {
		return false
	}
	if r.pending != nil {
		r.pending.word = macos.Rect{}
	}
	r.issue = s.issue
	if s.issue != "" {
		// 读不到期间出现的内容恢复后不重放：不带上一屏的命中计数。
		r.primed, r.marks = false, nil
		return false
	}
	if r.ocr != s.ocr && r.content.W > 0 {
		// 读取方式改变会改变断行，重新建立基线，避免把同一段文字再次当作新内容。
		r.primed = false
	}
	r.content, r.ocr = area.Content, s.ocr
	changed = !r.primed
	if !area.SelectionOnly {
		var fresh []string
		primed := r.primed
		fresh, changed = r.newLines(strings.Join(area.Lines, "\n"))
		switch r.rule.Kind {
		case fuseArea:
			if !primed {
				var initial, other bool
				if fresh, initial, other = r.rebase(area.Lines); initial || other {
					a.fuseNotedHit(r, fresh, initial)
					fresh = nil
				}
			} else {
				r.marks, r.marksVia = fuseMarks(r.re, fuseLines(strings.Join(area.Lines, "\n"))), r.via()
			}
			if r.rule.Action == fuseHighlight {
				// 先定位再结束本次执行，避免没有坐标时记录成功或继续下一步。
				batch.locate = func(line string) macos.Rect {
					r.pending.wordHash = sha256.Sum256([]byte(line))
					return s.wordBox(area, r.pending)
				}
			}
			a.fuseMatchBatch(r, fresh, batch)
			batch.locate = nil
		case fuseAnswer:
			for j := len(fresh) - 1; j >= 0; j-- {
				if strings.ContainsAny(fresh[j], "?？") && a.fuseConsider(r, fresh[j]) {
					break
				}
			}
		case fuseCarry:
			if r.pending == nil {
				if summary := fuseProgress(fresh); len(summary) >= 2 {
					r.suggest(tr("工作续接"), "", summary)
				}
			}
		}
	}
	r.primed = true
	if area.Limit.W == 0 {
		hash := sha256.Sum256([]byte(selected))
		if selected != "" && len(selected) <= 16384 && hash != r.selected {
			if a.fuseConsider(r, selected) && r.rule.Kind == fuseCarry {
				a.showHUD("info", trAs("已准备选文，切换到目标窗口后确认", "Selection ready. Switch windows to review."))
			}
		}
		changed = changed || hash != r.selected
		r.selected = hash
	}
	if p := r.pending; p != nil && p.excerpt != "" && p.word.W == 0 && !(r.rule.Action == fuseHighlight && p.failed) {
		p.word = s.wordBox(area, p)
	}
	return changed
}

// 命中片段的摘要计数，只留摘要。断行随读法变化，按片段计不受影响。
func fuseMarks(re *regexp.Regexp, lines []string) map[[32]byte]int {
	marks := map[[32]byte]int{}
	if re == nil {
		return marks
	}
	for _, line := range lines {
		for _, m := range re.FindAllString(line, -1) {
			if m != "" {
				marks[sha256.Sum256([]byte(m))]++
			}
		}
	}
	return marks
}

// 读法：辅助功能 0、Apple Vision 1、PP-OCR 2。
func (r *fuseRunState) via() int8 {
	switch {
	case !r.ocr:
		return 0
	case r.screen.Paddle:
		return 2
	}
	return 1
}

// 重建基线这一屏里哪些命中要提醒。刚启用：画面上已有的命中都算（initial，只提醒）；
// 切窗回来、换读法：只算片段计数比之前多出来的；其余（刚恢复读取、范围变了）照旧静默。
// 读法变了（other）多出来的也只提醒：辅助功能不读链接、按钮，最多 24 行，OCR 读整框，多出来的可能一直在屏上。
// 重建时保留新旧计数的较大值：OCR 偶尔认错一个词，换回辅助功能时不把旧命中当成新的。
func (r *fuseRunState) rebase(raw []string) (hits []string, initial, other bool) {
	initial, r.initial = r.initial, false
	if r.re == nil {
		return nil, false, false
	}
	lines := fuseLines(strings.Join(raw, "\n"))
	marks := fuseMarks(r.re, lines)
	old := r.marks
	if initial || old != nil {
		budget := maps.Clone(old)
		// 从首行往下抵消旧计数，同一片段多出来的落在靠后（较新）的行上。
		for _, line := range lines {
			fresh := false
			for _, m := range r.re.FindAllString(line, -1) {
				if m == "" {
					continue
				}
				key := sha256.Sum256([]byte(m))
				if budget[key] > 0 {
					budget[key]--
				} else {
					fresh = true
				}
			}
			if fresh {
				hits = append(hits, line)
			}
		}
	}
	for key, n := range old {
		marks[key] = max(marks[key], n)
	}
	other = old != nil && r.marksVia != r.via()
	r.marks, r.marksVia = marks, r.via()
	return hits, initial, other
}

func (s fuseScan) wordBox(area *macos.FusionArea, p *fuseSuggestion) macos.Rect {
	same := func(line string) bool {
		// 展示用的片段可能截断。跟随滚动时核对原行摘要，不保存原文。
		if p.wordHash != ([32]byte{}) {
			return sha256.Sum256([]byte(line)) == p.wordHash
		}
		return line == p.excerpt
	}
	if !s.ocr && area.Word.Box.W > 0 && area.Word.Box.H > 0 && same(area.Word.Text) {
		return area.Word.Box
	}
	// OCR 只提供行框，不按字宽估算。重复文字取最后一行，与命中顺序一致。
	for i := len(s.lines) - 1; i >= 0; i-- {
		line := s.lines[i]
		if same(strings.TrimSpace(line.Text)) && line.W > 0 && line.H > 0 {
			return macos.Rect{X: line.X, Y: line.Y, W: line.W, H: line.H}
		}
	}
	return macos.Rect{}
}
