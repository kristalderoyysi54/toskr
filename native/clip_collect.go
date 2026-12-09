package main

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// ---- A3 采集模式：连续摘录拼成一条 ----
//
// 开启后，接下来复制的文字 / 链接 / 图片依次追加进同一张置顶剪贴卡（第一次复制时建卡），不再各自成条；
// 每段后面带一行出处（与上一段同一出处不重复写）。结束时：发送、移入笔记，或留在剪贴页。状态只在内存里，重启即结束。

type collectState struct {
	mu      sync.Mutex
	on      bool
	id      string // 采集卡（第一段到来前为空）
	n       int    // 已收段数
	lastSrc string // 上一段的出处
	started time.Time
}

func (s *collectState) snapshot() (on bool, id string, n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.on, s.id, s.n
}

// startCollect / stopCollect：主线程调用（⌘K、托盘、状态条）。
func (a *app) startCollect() {
	a.collect.mu.Lock()
	a.collect.on, a.collect.id, a.collect.n, a.collect.lastSrc, a.collect.started = true, "", 0, "", a.now()
	a.collect.mu.Unlock()
	a.showHUD("info", tr("采集中：接下来复制的内容会拼成一条"))
	a.refreshTray()
	diag.Push("采集: 开始")
}

func (a *app) stopCollect() {
	a.collect.mu.Lock()
	n := a.collect.n
	a.collect.on, a.collect.id, a.collect.n = false, "", 0
	a.collect.mu.Unlock()
	a.refreshTray()
	diag.Push("采集: 结束 %d 段", n)
}

// collectClip：剪贴板监听收到新内容时先问采集（监听 goroutine）。采集中就并进采集卡并返回 true，不再另建一条。
func (a *app) collectClip(ev core.ClipEvent, src string) bool {
	s := &a.collect
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.on {
		return false
	}
	// 含密钥的一段不并进采集卡（采集卡是置顶的，置顶的不按短保留删）：单独成一条普通剪贴，照「含密钥的条目」设置删
	if ev.PNG == nil {
		if mode := a.store.Settings().ClipSecretTTL; mode != "normal" && heldSecret(store.Note{Text: ev.Text}, a.scanRules()) {
			msg := tr("含密钥，没并入采集：单独一条，10 分钟后删除")
			if mode == "once" {
				msg = tr("含密钥，没并入采集：单独一条，用一次就删")
			}
			a.onMain(func() { a.showHUD("info", msg) })
			diag.Push("采集: 含密钥的一段单独成条")
			return false
		}
	}
	var blocks []store.ContentBlock
	if s.id != "" {
		if n, ok := a.store.Note(s.id); ok {
			blocks = n.ContentBlocks()
		} else {
			s.id, s.n, s.lastSrc = "", 0, "" // 采集卡被删了：重新建一张
		}
	}
	switch {
	case ev.PNG != nil:
		name, err := a.store.SaveImage(ev.PNG)
		if err != nil {
			diag.Push("采集: 存图失败 %v", err)
			return true
		}
		blocks = append(blocks, store.ContentBlock{Type: "image", File: name, Width: ev.W, Height: ev.H})
	default:
		t := strings.TrimSpace(ev.Text)
		if t == "" {
			return true
		}
		if src != "" && src != s.lastSrc {
			t += "\n—— " + src
		}
		if len(blocks) > 0 {
			t = "\n\n" + t // 段与段之间空一行（TextFromBlocks 只补单个换行）
		}
		blocks = append(blocks, store.ContentBlock{Type: "text", Text: t})
	}
	if src != "" {
		s.lastSrc = src
	}
	if s.id == "" {
		n := store.Note{Section: store.SectionClipboard, Kept: true, Blocks: blocks, Text: store.TextFromBlocks(blocks),
			Title: fmt.Sprintf(tr("采集 · %s"), s.started.Format("15:04")), SourceApp: ev.Source.Name, BundleID: ev.Source.BundleID}
		added, _, err := a.store.Add(n)
		if err != nil {
			diag.Push("采集: 建卡失败 %v", err)
			return true
		}
		s.id = added.ID
	} else if _, err := a.store.SetBlocks(s.id, blocks); err != nil {
		diag.Push("采集: 追加失败 %v", err)
		return true
	}
	s.n++
	cnt := s.n
	a.onMain(func() { a.showHUD("added", fmt.Sprintf(tr("已加入采集 · 第 %d 段"), cnt)) })
	return true
}

// collectSource：采集段落后面那行出处——网页「标题 · 地址」，其余「应用 · 窗口标题」。
func collectSource(app, srcURL, srcTitle string) string {
	switch {
	case srcURL != "" && srcTitle != "":
		return srcTitle + " · " + srcURL
	case srcURL != "":
		return srcURL
	case srcTitle != "":
		return app + " · " + srcTitle
	}
	return app
}

// collectStrip：采集中时剪贴页顶部的状态条：采集卡标题 · 段数，右端发送 / 移入笔记 / 结束。
func (a *app) collectStrip(c *ui.Context, k tokens) {
	on, id, cnt := a.collect.snapshot()
	if !on {
		return
	}
	msg := tr("采集中 · 复制的内容会拼成一条")
	n, ok := a.store.Note(id)
	if ok {
		msg = fmt.Sprintf(tr("采集中 · %d 段"), cnt)
	}
	var links []stripLink
	if ok {
		links = append(links,
			stripLink{"send", tr("发送"), func() { a.stopCollect(); a.clipDo(n, "send") }},
			stripLink{"keep", tr("移入笔记"), func() { a.stopCollect(); a.moveClipsTo([]store.Note{n}, store.SectionInbox) }})
	}
	links = append(links, stripLink{"stop", tr("结束"), func() {
		a.stopCollect()
		if ok {
			a.showHUD("ok", tr("采集已结束，留在剪贴页置顶"))
		}
	}})
	a.clipStrip(c, k, "clip-collect", "circle-dot", k.violetIcon, msg, links...)
}

func init() {
	for k, v := range map[string]string{
		"采集中：接下来复制的内容会拼成一条": "Collecting: your next copies join into one clip",
		"采集 · %s":          "Collection · %s",
		"已加入采集 · 第 %d 段":   "Added to collection · part %d",
		"采集中 · 复制的内容会拼成一条": "Collecting · copies join into one clip",
		"采集中 · %d 段":       "Collecting · %d parts",
		"移入笔记":             "Move to notes",
		"结束":               "Finish",
		"采集已结束，留在剪贴页置顶":    "Collection finished, pinned in Clipboard",
		"开始采集":             "Start collecting",
		"结束采集":             "Stop collecting",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
