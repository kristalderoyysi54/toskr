package main

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/store"
)

func beginFuseFolder(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	toolsClick(t, tt, label)
	if err := tt.ChooseMenuItem("新建文件夹…"); err != nil {
		t.Fatal(err, tt.Menu())
	}
	tt.Frame()
	tt.Frame()
	if !tt.Focused("文件夹名称") {
		t.Fatal("未聚焦新文件夹名称", tt.Texts())
	}
}

func TestFuseFolderCreate(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	tt.SetSize(327, 490)
	f := a.fuse
	f.cur.Bundle, f.cur.App = "com.openai.codex", "Codex"
	key := f.cur.Bundle
	before := len(a.store.Sections())
	beginFuseFolder(t, tt, "绑定笔记文件夹")
	tt.Type("  项目资料  ")
	tt.Move(319, 52)
	flowShot(t, tt, "folder-new")
	toolsClick(t, tt, "创建并绑定")
	id := a.fuseFolder(key)
	if id == "" || len(a.store.Sections()) != before+1 || a.sectionName(id) != "项目资料" || !tt.HasText("打开") || !tt.HasText("项目资料") {
		t.Fatal(id, tt.Texts())
	}
	flowShot(t, tt, "folder-bound")
	prev := a.store.Settings()
	beginFuseFolder(t, tt, "项目资料")
	tt.Type("构建记录")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	second := a.fuseFolder(key)
	if second == id || a.sectionName(second) != "构建记录" || prev.FusionFolders[key] != id || len(a.store.Sections()) != before+2 || !a.fuseActionGroup(id) {
		t.Fatal("回车切换绑定应保留原文件夹及设置快照")
	}
	if err := a.store.Flush(); err != nil {
		t.Fatal(err)
	}
	reopened, err := store.OpenDir(a.store.Dir(), bytes.Repeat([]byte{1}, 32))
	if err != nil || reopened.Settings().FusionFolders[key] != second || len(reopened.Sections()) != before+2 {
		t.Fatal("创建及绑定未一起保存", err)
	}
	toolsClick(t, tt, "打开")
	if a.page != pageNotes || a.noteFilter != second {
		t.Fatal("未打开刚创建的分组")
	}
}

func TestFuseFolderCancel(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	f := a.fuse
	bundle := f.cur.Bundle
	id := a.store.AddSection("已有文件夹")
	if !a.fuseSetFolder(bundle, id) {
		t.Fatal("准备文件夹失败")
	}
	before := len(a.store.Sections())
	beginFuseFolder(t, tt, "已有文件夹")
	tt.Type("   ")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("请输入文件夹名称") {
		t.Fatal("空名不应提交", tt.Texts())
	}
	tt.Type("已有文件夹")
	toolsClick(t, tt, "创建并绑定")
	if !tt.HasText("名称已被使用，请换个名称") || tt.HasText("请输入文件夹名称") {
		t.Fatal("重名应保留输入框", tt.Texts())
	}
	toolsClick(t, tt, "取消")
	beginFuseFolder(t, tt, "已有文件夹")
	tt.Type("未保存")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !f.open || !f.tools.visible || !tt.HasText("已有文件夹") || tt.HasText("创建并绑定") {
		t.Fatal("Esc 应只退出新建", tt.Texts())
	}
	beginFuseFolder(t, tt, "已有文件夹")
	tt.Type("不要跨应用创建")
	next := &fuseSlot{}
	next.Bundle = "com.openai.codex"
	a.fuseToolsSwitch(f.cur, next)
	f.cur = next
	tt.Frame()
	if tt.HasText("创建并绑定") || a.fuseFolder(next.Bundle) != "" || a.fuseFolder(bundle) != id || len(a.store.Sections()) != before {
		t.Fatal("取消、重名、切窗都应保留原绑定", tt.Texts())
	}
}

func TestFuseFolderRetry(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	tt.SetSize(327, 490)
	key := a.fuse.cur.Bundle
	id := a.store.AddSection("Docs")
	if !a.fuseSetFolder(key, id) {
		t.Fatal("准备文件夹失败")
	}
	before := len(a.store.Sections())
	beginFuseFolder(t, tt, "Docs")
	tt.Type("Plans")
	a.store.SetHold(store.ErrReadOnly)
	toolsClick(t, tt, "创建并绑定")
	if !tt.HasText("无法保存更改") || a.fuseFolder(key) != id || len(a.store.Sections()) != before {
		t.Fatal("无法保存时不应创建或解绑", tt.Texts())
	}
	a.store.SetHold(nil)
	defer langEN.Store(langEN.Load())
	langEN.Store(true)
	tt.Type(" 2026")
	tt.Frame()
	if tt.HasText("无法保存更改") || !tt.Focused("Folder name") {
		t.Fatal("改名应清除提示并保留焦点", tt.Texts())
	}
	flowShot(t, tt, "folder-en")
	toolsClick(t, tt, "Create & link")
	if a.sectionName(a.fuseFolder(key)) != "Plans 2026" || len(a.store.Sections()) != before+1 {
		t.Fatal("重试应使用保留的名字，只创建一次", tt.Texts())
	}
}
