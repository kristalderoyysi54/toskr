package main

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 给这一份融合绑定一个笔记分组：恢复这份融合时面板切到笔记页并只看那一组。
// 绑定随「上次融合」一起保存（fuseSet.Section）；新开的融合没有绑定。

// fuseBindMenu：融合选项菜单里的「绑定笔记分组 ▸」。剪贴板不是笔记分组，不列。
func (a *app) fuseBindMenu(m *ui.Menu) {
	f := a.fuse
	m.Submenu(tr("绑定笔记分组"), func(m *ui.Menu) {
		if m.Item(tr("不绑定")).Checked(f.bind == "").Chosen() {
			a.fuseBind("")
		}
		m.Separator()
		for _, s := range a.store.Sections() {
			if s.ID == store.SectionClipboard {
				continue
			}
			if m.Item(sectionName(s)).ID("fuse-bind-" + s.ID).Checked(f.bind == s.ID).Chosen() {
				a.fuseBind(s.ID)
			}
		}
	})
}

// fuseBind：绑到分组 id（空 = 取消），立刻存进这一份融合，并把面板切过去。
func (a *app) fuseBind(id string) {
	f := a.fuse
	if f == nil || f.bind == id {
		return
	}
	f.bind = id
	a.fuseSnapshot()
	if id == "" {
		diag.Push("融合: 取消绑定笔记分组")
		a.showHUD("ok", tr("已取消绑定笔记分组"))
		return
	}
	name := a.fuseBindShow(id)
	diag.Push("融合: 绑定笔记分组 %s", id)
	a.showHUD("ok", fmt.Sprintf(tr("已绑定「%s」，恢复这份融合时面板切到它"), name))
}

// fuseBindShow：面板切到笔记页、只看分组 id，返回分组名。分组已经删了就不动（返回空）。
func (a *app) fuseBindShow(id string) string {
	secs := a.store.Sections()
	i := slices.IndexFunc(secs, func(s store.Section) bool { return s.ID == id })
	if id == "" || i < 0 {
		return ""
	}
	a.switchPage(pageNotes)
	a.pickNoteGroup(id)
	return sectionName(secs[i])
}

// fuseBindRestore：恢复上次融合时把它的绑定带回来，面板切过去。
func (a *app) fuseBindRestore(f *fusion, id string) {
	if id == "" {
		return
	}
	if a.fuseBindShow(id) == "" {
		diag.Push("融合: 绑定的笔记分组 %s 已不存在，当作没绑", id)
		return
	}
	f.bind = id
}
