package main

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (a *app) almaPaneList(c *ui.Context, k tokens, b *terminalBinding) {
	t := &a.fuse.tools
	if slices.Contains(a.store.Settings().ExcludedApps, fuseAlma) {
		fuseTip(c, k, tr("此应用已排除捕获，无法启用规则。"))
		return
	}
	if b.panes == nil && b.issue == "" && !b.busy {
		a.loadAlmaPanes(b)
	}
	ui.Column(c).FillWidth().Padding(0, 11, 8, 11).Children(func() {
		fuseEditorCard(c, k, t.edit, "alma-source", func() {
			ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
				fuseAreaHeading(c, k, "text-cursor-input", trAs("选择 Alma 终端", "Select an Alma terminal"))
				if !b.busy && fuseAreaLink(c, k, "refresh-alma", "refresh-cw", trAs("刷新", "Refresh")) {
					a.loadAlmaPanes(b)
				}
			})
			switch {
			case b.busy:
				fuseTip(c, k, trAs("正在查找本机终端…", "Finding local terminals…"))
			case b.issue != "":
				text(c, b.issue, 12, 18, 450, k.amberText).Wrap()
			case len(b.panes) == 0:
				text(c, trAs("还没有可选的终端。在 Alma 打开本机终端后刷新。", "Open a local terminal in Alma and refresh."), 12, 18, 450, k.muted).Wrap()
			default:
				fuseTip(c, k, trAs("点选后预览末尾 3 行，确认后才会绑定。", "Select to preview 3 lines, then confirm to bind."))
				if len(b.panes) > 1 || b.query != "" {
					ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
						ui.Column(c).Grow(1).Basis(0).Children(func() {
							label := trAs("搜索项目或终端", "Search projects or terminals")
							formInput(c, k, &b.query, label).Label(label)
						})
						if b.query != "" && a.iconButton(c, k, "x", 22, 13, trAs("清空搜索", "Clear search")) {
							b.query = ""
						}
					})
				}
			}
		})
	})
	query := strings.ToLower(strings.TrimSpace(b.query))
	ui.Scroll(c).FillWidth().Grow(1).Basis(0).Scrollbars(false).Key("alma-list-" + query).Children(func() {
		if b.busy || len(b.panes) == 0 {
			return
		}
		ui.Column(c).FillWidth().Padding(0, 11, 6, 11).Gap(3).Children(func() {
			last := ""
			for i := range b.panes {
				p := &b.panes[i]
				if query != "" && !strings.Contains(strings.ToLower(p.project+" "+p.title), query) {
					continue
				}
				if last != p.project {
					last = p.project
					ui.Row(c).Padding(7, 6, 3, 6).AlignItems(ui.Center).Gap(5).Children(func() {
						licon(c, "folder", 13, k.muted)
						tipOf(c, text(c, p.project, 11, 16, 550, k.muted).Grow(1).Basis(0).SingleLine(), p.project)
					})
				}
				row := ui.Row(c).FillWidth().MinHeight(37).Padding(7, 8).Gap(6).Radius(rr(8)).AlignItems(ui.Center).Background(k.card).Key("alma-pane-" + itoa(i)).Role(ui.RoleButton).Label(p.title)
				if row.Hovered() {
					row.Background(fuseBlue(k).Alpha(.09))
				}
				row.Children(func() {
					col := k.muted
					switch p.state {
					case trAs("运行中", "Running"):
						col = fuseBlue(k)
					case trAs("等待输入", "Input needed"):
						col = k.amberText
					case trAs("已完成", "Done"):
						col = k.ok
					}
					if t.edit.Pane == p.key {
						licon(c, "circle-check", 14, k.ok)
					}
					tipOf(c, text(c, p.title, 12, 17, 500, k.fg).Grow(1).Basis(0).Wrap().MaxLines(2), p.title)
					fuseRuleState{label: p.state, ink: col}.badge(c)
					licon(c, "chevron-right", 12, k.muted)
				})
				if row.Clicked() {
					b.selected = p
					a.previewTerminal(b)
				}
			}
			if last == "" {
				fuseTip(c, k, trAs("没有找到匹配的终端，试试项目名称。", "No match. Try a project name."))
			}
		})
	})
	ui.Row(c).FillWidth().Padding(8, 11, 10, 11).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Basis(0).Children(func() {
			label := trAs("框选画面监听", "Select screen area")
			if len(b.panes) == 0 && !b.busy {
				if fuseConfirm(c, k, label) {
					a.fuseStartPick(*t.edit, nil)
				}
			} else {
				ui.Row(c).Children(func() {
					if fuseAreaLink(c, k, "alma-screen", "scan-text", label) {
						a.fuseStartPick(*t.edit, nil)
					}
				})
			}
		})
		if linkButton(c, k, "alma-manual", trAs("手动填写", "Enter manually")) {
			t.binding = &terminalBinding{manual: true, panes: b.panes, query: b.query, fromHome: b.fromHome}
		}
	})
}
