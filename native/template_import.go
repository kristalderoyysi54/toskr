package main

import (
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

var openTemplatesPath = func(a *app) (string, error) { // 测试替换
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.settingsWin, Title: trAs("选择模板文件", "Choose a template file"),
		Filters: []mygo.FileFilter{{Name: tr("Toskr 提示词模板"), Extensions: []string{"json"}}}})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

// importTemplates：读「导出所有模板」的文件，先列出新增和重名的，确认后才加；重名默认跳过。
func (a *app) importTemplates() {
	path, err := openTemplatesPath(a)
	if err != nil || path == "" {
		return
	}
	in, groups, err := store.ReadPromptTemplates(path)
	if err != nil {
		a.showHUD("warn", trAs("没有导入：", "Not imported: ")+errText(err))
		return
	}
	fresh, dup := store.SplitImport(a.store.Settings().PromptSnippets, in)
	if len(fresh) == 0 && len(dup) == 0 {
		return
	}
	names := func(ss []store.PromptSnippet) string {
		var out []string
		for _, s := range ss[:min(len(ss), 6)] {
			out = append(out, preview(s.Label, 14))
		}
		s := strings.Join(out, tr("、"))
		if len(ss) > 6 {
			s += "…"
		}
		return s
	}
	both := len(fresh) == 0
	s := confirmSpec{icon: "file-text", title: trAs("导入模板", "Import templates"), body: trAs("加到「其他模板」末尾，现有的不变。", "Added to the end of your list. Existing templates stay as they are."), ok: trAs("导入", "Import")}
	if len(fresh) > 0 {
		s.facts = append(s.facts, confirmFact{label: trn("新增 %d 个", len(fresh)), value: names(fresh)})
	}
	if len(dup) > 0 {
		s.facts = append(s.facts, confirmFact{label: trn("重名 %d 个", len(dup)), value: names(dup)})
		if len(fresh) == 0 {
			s.body = trAs("这些名字你都有了，要再加一份吗？", "You already have templates with these names. Add another copy?")
		} else {
			s.form = func(c *ui.Context, k tokens) (changed, submit bool) {
				if fuseCheckLine(c, k, "dup", trAs("重名的也加进来（原来的保留）", "Add the duplicates too (keeps yours)"), both) {
					both = !both
				}
				return false, false
			}
		}
	}
	openSheet(s, func(ok bool) {
		if !ok {
			return
		}
		a.onMain(func() {
			add := slices.Clone(fresh)
			if both {
				add = append(add, dup...)
			}
			for i := range add {
				add[i].IsCommon = false
			}
			var ids []string
			a.patchSettings(func(x *store.Settings) { ids = x.ImportSnippets(add, groups, a.now()) })
			a.redrawSettings()
			a.showHUDUndo("ok", trn("已导入 %d 个模板", len(ids)), func() {
				a.editSnippets(func(ss []store.PromptSnippet) []store.PromptSnippet {
					return slices.DeleteFunc(ss, func(x store.PromptSnippet) bool { return slices.Contains(ids, x.ID) })
				})
				a.redrawSettings()
			})
		})
	})
}

func init() {
	for k, v := range map[string]string{
		"新增 %d 个": "New: %d", "重名 %d 个": "Same name: %d", "已导入 %d 个模板": "Imported %d {template|templates}",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
