package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Alma 的工作区布局决定顺序和名称。列表的第一项不代表当前焦点。
type almaPane struct {
	key, project, title, state string
	tab                        int
}

type almaNode struct {
	Title    string
	Content  struct{ Terminal string }
	Children []almaNode
}

type almaLayout struct {
	Value struct {
		Spaces []struct {
			ID, Name, Folder string
			Tabs             []struct {
				Name string
				Root almaNode
			}
		}
	}
}

func almaProject(name, folder string) string {
	if name = strings.TrimSpace(name); name != "" {
		return name
	}
	if folder != "" && folder != "/" {
		return filepath.Base(folder)
	}
	return trAs("未命名项目", "Untitled project")
}

func almaStatus(t herdrTerminal) string {
	switch t.Status.State {
	case "blocked", "awaiting":
		return trAs("等待输入", "Input needed")
	case "working", "processing":
		return trAs("运行中", "Running")
	case "done":
		return trAs("已完成", "Done")
	case "idle":
		return trAs("空闲", "Idle")
	}
	if t.Foreground.PID == 0 {
		return trAs("在线", "Online")
	}
	if t.Foreground.PID == t.PID {
		return trAs("空闲", "Idle")
	}
	return trAs("运行中", "Running")
}

// 只取本机布局中的存活终端。列表不请求屏幕、历史或订阅，也不保存命令和会话内容。
func readAlmaPanes() ([]almaPane, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, errHerdrOffline
	}
	c, err := openHerdr(home)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	var layout almaLayout
	if err = c.call("doc.get", map[string]string{"name": "herdr-app"}, &layout); err != nil {
		return nil, err
	}
	type livePane struct {
		herdrTerminal
		Name, Title string
	}
	var list struct{ Terminals []livePane }
	if err = c.call("terminal.list", struct{}{}, &list); err != nil {
		return nil, err
	}
	live := map[string]livePane{}
	for _, t := range list.Terminals {
		if t.key(c.core) != "" {
			live[t.Address] = t
		}
	}
	panes := []almaPane{}
	for _, space := range layout.Value.Spaces {
		if space.ID == "" {
			continue
		}
		project := almaProject(space.Name, space.Folder)
		first := len(panes)
		counts := map[string]int{}
		for index, tab := range space.Tabs {
			ordinal := 0
			var visit func(almaNode)
			visit = func(node almaNode) {
				if len(node.Children) > 0 {
					for _, child := range node.Children {
						visit(child)
					}
					return
				}
				ordinal++
				id := node.Content.Terminal
				t, ok := live[id]
				if !ok || t.Labels["herdr.space"] != space.ID {
					return
				}
				delete(live, id)
				name := trAs("终端", "Terminal")
				for _, v := range []string{node.Title, tab.Name, t.Name, t.Title} {
					if v = strings.Join(strings.Fields(v), " "); v != "" {
						name = shortHome(v)
						break
					}
				}
				if len(tab.Root.Children) > 0 {
					name += trAs(" · 窗格 ", " · Pane ") + itoa(ordinal)
				}
				counts[name]++
				panes = append(panes, almaPane{key: t.key(c.core), project: project, title: name, state: almaStatus(t.herdrTerminal), tab: index + 1})
			}
			visit(tab.Root)
		}
		for i := first; i < len(panes); i++ {
			p := &panes[i]
			if counts[p.title] > 1 {
				p.title = trAs("标签 ", "Tab ") + itoa(p.tab) + " · " + p.title
			}
		}
	}
	return panes, nil
}

func (a *app) loadAlmaPanes(b *terminalBinding) {
	f := a.fuse
	slot := f.cur
	pid, id := slot.PID, slot.ID
	if f.tools.binding != b || b.busy || slot.Bundle != fuseAlma || slices.Contains(a.store.Settings().ExcludedApps, fuseAlma) {
		return
	}
	b.busy, b.issue = true, ""
	fuseAsync(func() {
		panes, err := readAlmaPanes()
		a.onMain(func() {
			if a.fuse != f || f.tools.binding != b {
				return
			}
			b.busy = false
			if f.cur != slot || slot.ID != id || slot.PID != pid || slot.Bundle != fuseAlma || slices.Contains(a.store.Settings().ExcludedApps, fuseAlma) {
				return
			}
			b.panes = panes
			if err != nil {
				b.issue = trAs("暂时连不上 Alma。打开本机终端后刷新，或直接框选画面。", "Open a local Alma terminal and refresh, or select a screen area.")
			}
			a.fuseToolsRepaint()
		})
	})
}
