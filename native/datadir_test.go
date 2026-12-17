package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 切换数据目录：预检空目录 → 迁移 + 写指针 → 启动解析到新目录；指针目录不在了退回默认目录并提示。
func TestDataDirSwitch(t *testing.T) {
	def := t.TempDir()
	defaultDir = func() string { return def }
	t.Cleanup(func() { defaultDir = dataDir })
	a, _ := testApp(t, "要迁移的笔记")
	a.openSettingsState()
	set := ui.NewTester(a.settingsView, 1040, 4000)
	a.setJump = "数据与备份"
	set.Frame()
	set.Frame()
	for _, s := range []string{"数据目录", "更改…", "定期自动备份", "立即备份", "备份位置", "保留份数", "7 份"} {
		if !set.HasText(s) {
			t.Fatalf("缺 %q：%v", s, set.Texts())
		}
	}
	if _, err := a.planDataDir(a.store.Dir()); err == nil {
		t.Fatal("当前目录不能再选")
	}
	target := t.TempDir()
	a.previewDataDir(target)
	if a.dirPlan == nil || a.dirPlan.load {
		t.Fatalf("空目录应是迁移计划：%+v", a.dirPlan)
	}
	set.Frame()
	if !set.HasText("迁移当前数据到新目录") || !set.HasText("迁移并重启") {
		t.Fatal(set.Texts())
	}
	if err := a.applyDataDir(a.dirPlan); err != nil {
		t.Fatal(err)
	}
	if dir, missing := activeDataDir(); dir != filepath.Clean(target) || missing != "" {
		t.Fatalf("指针应指向新目录：%s %s", dir, missing)
	}
	// 再预检同一目录：已有数据 → 加载计划
	a2, _ := testApp(t)
	if p, err := a2.planDataDir(target); err != nil || !p.load || p.info.Notes != len(a.store.Notes()) {
		t.Fatalf("%+v %v", p, err)
	}
	os.RemoveAll(target)
	if dir, missing := activeDataDir(); dir != def || missing != filepath.Clean(target) {
		t.Fatalf("目录不在了应退回默认：%s %s", dir, missing)
	}
	a.dataDirMissing = target
	set.Frame()
	if !set.HasText("自定义数据目录不可用") || !set.HasText("改用默认目录") {
		t.Fatal(set.Texts())
	}
	set.Click("改用默认目录")
	if _, err := os.Stat(filepath.Join(def, dataDirPointer)); !os.IsNotExist(err) {
		t.Fatal("改用默认目录应删除指针")
	}
}

func TestAutoBackupRun(t *testing.T) {
	a, _ := testApp(t, "备份我")
	dir := t.TempDir()
	st := a.store.Settings()
	st.AutoBackupDir, st.AutoBackupKeep = dir, 3
	_ = a.store.SetSettings(st)
	now := time.Now()
	for i := range 5 {
		a.runAutoBackup(true, now.Add(time.Duration(i)*time.Second))
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 3 {
		t.Fatalf("保留 3 份：%v", files)
	}
	if got := a.store.Settings().AutoBackupAt; !got.Equal(now.Add(4 * time.Second)) {
		t.Fatalf("记下上次备份时间：%v", got)
	}
	a.runAutoBackup(false, now.Add(time.Hour)) // 未满 24 小时不备份
	if files, _ = os.ReadDir(dir); len(files) != 3 {
		t.Fatal("未到期不应备份")
	}
	if _, err := a.store.InspectBackup(filepath.Join(dir, files[2].Name())); err != nil {
		t.Fatalf("自动备份应能预检导入：%v", err)
	}
}

// 自定义数据目录没接上：只读打开默认目录，面板顶部横幅说明；复制不入库；「改用默认目录」清指针、解除只读后照常保存。
func TestDataDirMissingHoldsReadOnly(t *testing.T) {
	def := t.TempDir()
	defaultDir = func() string { return def }
	t.Cleanup(func() { defaultDir = dataDir })
	if err := setDataDirPointer(filepath.Join(t.TempDir(), "外置盘", "Toskr")); err != nil {
		t.Fatal(err)
	}
	a, tt := testApp(t, "默认目录里的旧笔记")
	a.dataDirMissing = "/Volumes/外置盘/Toskr"
	a.store.OnError = a.storeError // 正式版在 main 里接上
	a.store.SetHold(store.ErrDirMissing)
	tt.Frame()
	if !tt.HasText("数据只读：自定义数据目录没接上") {
		t.Fatalf("应出现只读横幅 %v", tt.Texts())
	}
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" { // 浅色 + 深色目检
		for _, dark := range []bool{false, true} {
			v := ui.NewTester(a.panelView, 360, 420)
			v.SetDark(dark)
			v.Frame()
			v.Frame()
			save(t, filepath.Join(dir, "dirmissing-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), v.Image())
		}
	}
	if _, _, err := a.store.Add(store.Note{Section: store.SectionInbox, Text: "只读期间的笔记"}); !errors.Is(err, store.ErrDirMissing) {
		t.Fatalf("只读期间不能入库：%v", err)
	}
	if !strings.Contains(a.hudText, "自定义数据目录没接上") {
		t.Fatalf("修改被拒要提醒：%q", a.hudText)
	}
	unfold(tt) // 横幅沿纵向展开（topFold），等它展开完再点
	if err := tt.Click("改用默认目录"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.store.Held() != nil || tt.HasText("数据只读：自定义数据目录没接上") {
		t.Fatal("改用默认目录后解除只读")
	}
	if _, err := os.Stat(filepath.Join(def, dataDirPointer)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("指针应清掉")
	}
	if _, _, err := a.store.Add(store.Note{Section: store.SectionInbox, Text: "解除后的笔记"}); err != nil {
		t.Fatal(err)
	}
	if a.store.Settings().ClipSecretFrom.IsZero() {
		t.Fatal("解除只读时补记含密钥短保留的生效时刻")
	}
}
