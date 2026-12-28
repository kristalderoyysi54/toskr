package main

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 这里按应用取快捷文件夹，不改恢复整个融合组合时打开的分组。
func (a *app) fuseFolder(bundle string) string {
	id := a.store.Settings().FusionFolders[bundle]
	if id != "" && a.fuseActionGroup(id) {
		return id
	}
	return ""
}

func (a *app) fuseSetFolder(bundle, id string) bool {
	if a.fuse == nil || a.fuse.cur == nil || a.fuse.cur.Bundle != bundle || bundle == "" || id != "" && !a.fuseActionGroup(id) {
		return false
	}
	if err := a.store.SetFusionFolder(bundle, id); err != nil {
		a.showHUD("warn", tr("无法保存更改"))
		return false
	}
	a.fuseToolsRepaint()
	return true
}

func (a *app) fuseOpenFolder(id string) {
	if !a.fuseActionGroup(id) {
		return
	}
	a.searchOpen, a.query = false, ""
	a.fuseShowMain(pageNotes, id == store.SectionInbox)
	if id != store.SectionInbox {
		a.pickNoteGroup(id)
		a.scrollPageTop(pageNotes)
		a.reload()
	}
}

func (a *app) fuseFolderView(c *ui.Context, k tokens, bundle string) {
	id := a.fuseFolder(bundle)
	t := &a.fuse.tools
	text(c, trAs("快捷笔记", "Quick notes"), 13, 18, 600, k.fg)
	todayCard(c, k, "folder-"+bundle, func() {
		if t.newFolder != nil {
			a.fuseNewFolderView(c, k, bundle)
			return
		}
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
			licon(c, "folder", 16, fuseBlue(k))
			label := trAs("绑定笔记文件夹", "Link a note folder")
			if id != "" {
				label = a.sectionName(id)
			} else if a.store.Settings().FusionFolders[bundle] != "" {
				label = trAs("文件夹不可用，请重新绑定", "Relink unavailable folder")
			}
			ui.Column(c).Grow(1).Basis(0).Children(func() {
				formSelect(c, k, "folder-"+bundle, label, 0, func(m *ui.Menu) {
					if m.Item(trAs("新建文件夹…", "New folder…")).ID("new-folder").Chosen() {
						t.newFolder = &fuseFolderDraft{}
						a.fuseToolsRepaint()
					}
					if a.store.Settings().FusionFolders[bundle] != "" {
						if m.Item(trAs("取消绑定", "Unlink")).Chosen() {
							a.fuseSetFolder(bundle, "")
						}
					}
					m.Separator()
					for _, g := range a.store.Sections() {
						if !g.Blur && g.ID != store.SectionClipboard && m.Item(sectionName(g)).ID("folder-"+g.ID).Checked(g.ID == id).Chosen() {
							a.fuseSetFolder(bundle, g.ID)
						}
					}
				})
			})
			if id != "" && linkButton(c, k, "open-folder", trAs("打开", "Open")) {
				a.fuseOpenFolder(id)
			}
		})
		if id == "" {
			return
		}
		notes := a.store.FusionShortcuts(id)
		for _, n := range notes {
			name := fuseNoteName(n)
			row := ui.Row(c).FillWidth().Height(25).Radius(rr(5)).AlignItems(ui.Center).Gap(7).Padding(0, 5).Key("shortcut-" + n.ID).Role(ui.RoleButton).Label(trAs("复制 ", "Copy ") + name)
			if row.Hovered() {
				row.Background(k.track)
			}
			row.Children(func() {
				licon(c, "notebook-pen", 13, k.muted)
				text(c, name, 12, 17, 400, k.fg).Grow(1).Basis(0).SingleLine()
				licon(c, copyIcon(c, "folder:"+n.ID, "copy"), 13, k.muted)
			})
			if row.Clicked() {
				safe, issue := a.fuseDraftText(n.Text)
				if issue != "" {
					a.showHUD("warn", issue)
				} else if a.deliverBusy || !core.TryWriteOwn(a.sys, []macos.Item{{macos.TypeString: []byte(safe)}}) {
					a.showHUD("warn", trAs("剪贴板忙，请重试", "Clipboard busy. Try again."))
				} else {
					copyBy(c, "folder:"+n.ID, func() { a.saidCopied(tr("已复制，未发送")) })
				}
			}
		}
	})
}

type fuseFolderDraft struct {
	name, issue string
}

func (a *app) fuseNewFolderView(c *ui.Context, k tokens, bundle string) {
	f := a.fuse
	t := &f.tools
	d := t.newFolder
	save := func(name string) {
		if a.fuse != f || f.cur == nil || f.cur.Bundle != bundle || !t.visible || t.newFolder != d {
			return
		}
		name = strings.TrimSpace(name)
		if name == "" {
			d.issue = trAs("请输入文件夹名称", "Enter a folder name")
			return
		}
		for _, g := range a.store.Sections() {
			if strings.EqualFold(sectionName(g), name) {
				d.issue = trAs("名称已被使用，请换个名称", "This name is taken. Try another.")
				return
			}
		}
		if _, err := a.store.AddSectionForApp(name, bundle); err != nil {
			d.issue = tr("无法保存更改")
			return
		}
		t.newFolder = nil
		a.fuseToolsRepaint()
	}
	ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
		licon(c, "folder-plus", 16, fuseBlue(k))
		text(c, trAs("新建文件夹", "New folder"), 12, 17, 550, k.fg).Grow(1)
		if linkButton(c, k, "cancel-folder", tr("取消")) {
			t.newFolder = nil
			a.fuseToolsRepaint()
		}
	})
	ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Basis(0).Children(func() {
			label := trAs("文件夹名称", "Folder name")
			input := formInput(c, k, &d.name, label).Label(label).Focus()
			if input.Changed() {
				d.issue = ""
			}
			input.OnTextKey(func(key ui.TextKey) bool {
				switch key.Key {
				case ui.KeyEnter:
					save(key.Text())
					return true
				case ui.KeyEscape:
					t.newFolder = nil
					return true
				}
				return false
			})
		})
		if primaryButton(c, k, "create-folder", trAs("创建并绑定", "Create & link")) {
			save(d.name)
		}
	})
	if d.issue != "" {
		text(c, d.issue, 11, 16, 400, k.danger).Wrap()
	}
}
