package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
)

// stubSaveDialog：替换系统保存面板；记下它打开时的默认路径。
func stubSaveDialog(t *testing.T, answer func(def string) string) *[]string {
	t.Helper()
	var asked []string
	orig := saveShotDialog
	t.Cleanup(func() { saveShotDialog = orig })
	saveShotDialog = func(o mygo.SaveDialogOptions) (string, error) {
		asked = append(asked, o.DefaultPath)
		return answer(o.DefaultPath), nil
	}
	return &asked
}

// 截1：遮罩里「另存为…」后在系统面板点取消——图和标注能撤销找回，放进编辑窗。
func TestShotSaveAsCancelCanRestore(t *testing.T) {
	stubSaveDialog(t, func(string) string { return "" })
	a, d, tt := shotTest(t)
	got := stubLongEditor(t)
	shotSelect(t, tt, d)
	_ = tt.Click("矩形")
	tt.Frame()
	dragOn(tt, 40, 80, 120, 140)
	sel := *d.ed.sel
	a.shotConfirm(d, shotSaveAs, "")
	waitFor(t, func() bool { return a.hudText == "图片没有保存" && a.hudUndo != nil })
	a.hudUndo()
	le := *got
	if le == nil || len(le.d.ed.hist.Shapes) != 1 || le.d.W != sel.W || le.d.H != sel.H || a.longGone != nil {
		t.Fatalf("撤销应把选区原图和标注放回编辑窗 %+v", le)
	}
}

// 截1：编辑窗里另存为，写入失败同样能找回；保存成功后下次面板直接打开上次的文件夹。
func TestLongEditorSaveAsFailureAndLastFolder(t *testing.T) {
	dir := t.TempDir()
	path := fuseRestorePath
	t.Cleanup(func() { fuseRestorePath = path })
	fuseRestorePath = func() string { return filepath.Join(dir, fuseRestoreFile) }
	target := filepath.Join(dir, "没有这个文件夹", "a.png")
	asked := stubSaveDialog(t, func(string) string { return target })
	a, le, _ := longTest(t, nil)
	got := stubLongEditor(t)
	a.longFinishNow(le, shotSaveAs, "")
	waitFor(t, func() bool { return a.hudUndo != nil })
	if a.hudKind != "warn" {
		t.Fatalf("写入失败要用警告 %q %q", a.hudKind, a.hudText)
	}
	a.hudUndo()
	if *got == nil || (*got).d.img != le.d.img {
		t.Fatal("撤销应重开编辑窗")
	}
	target = filepath.Join(dir, "a.png")
	for range 2 {
		a.showHUD("info", "")
		(*got).closed = false
		a.longFinishNow(*got, shotSaveAs, "")
		waitFor(t, func() bool { return a.hudText == "已保存「a.png」" })
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatal(err)
	}
	if n := len(*asked); n != 3 || filepath.Dir((*asked)[2]) != dir {
		t.Fatalf("第二次保存应直接打开上次的文件夹 %v", *asked)
	}
}
