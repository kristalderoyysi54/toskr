package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var rescueAt = time.Date(2026, 12, 23, 20, 15, 30, 0, time.Local)

func brokenDir(t *testing.T) (dir, img string, bad []byte) {
	t.Helper()
	dir = t.TempDir()
	s, _ := OpenDir(dir, key)
	img, _ = s.SaveImage([]byte("img"))
	_, _, _ = s.Add(Note{Section: SectionInbox, Text: "旧的", ImageFile: img})
	_ = s.Flush()
	if _, err := s.WriteRecoveryPoint("launch", rescueAt.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	_, _, _ = s.Add(Note{Section: SectionInbox, Text: "新的"})
	_ = s.Flush()
	if _, err := s.WriteRecoveryPoint("launch", rescueAt.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, DataFile))
	bad = raw[:len(raw)/2]
	if err := os.WriteFile(filepath.Join(dir, DataFile), bad, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenDir(dir, key); !errors.Is(err, ErrCorrupt) {
		t.Fatal("应打不开", err)
	}
	return dir, img, bad
}

// 数据文件只剩一半：用最近一个打得开的恢复点换上，坏文件原样留着，图片还在。
func TestRescueFromPoint(t *testing.T) {
	dir, img, bad := brokenDir(t)
	points := (&Store{dir: dir}).RecoveryPoints()
	if p := FindRescuePoint(dir, key); p.Path != points[1] || p.Notes != 2 {
		t.Fatal("应取最新的一份", p.Path, p.Notes)
	}
	if p := FindRescuePoint(dir, otherKey); p.Path != "" {
		t.Fatal("密钥不对时没有能用的恢复点")
	}
	_ = os.WriteFile(points[1], []byte("坏了"), 0o600)
	p := FindRescuePoint(dir, key)
	if p.Path != points[0] || p.Notes != 1 {
		t.Fatal("最新的坏了应退到上一份", p.Path)
	}
	old, err := RescueFromPoint(dir, key, p, rescueAt)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(old, DataFile)); !bytes.Equal(got, bad) {
		t.Fatal("坏文件应原样留着")
	}
	s, err := OpenDir(dir, key)
	if err != nil || len(s.Section(SectionInbox)) != 1 || s.Section(SectionInbox)[0].Text != "旧的" {
		t.Fatal("应是恢复点里的内容", err)
	}
	if got, err := s.LoadImage(img); err != nil || string(got) != "img" {
		t.Fatal("图片应还能打开", err)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "new-data-*")); len(left) != 0 || len(s.RecoveryPoints()) != 2 {
		t.Fatal("恢复点留在原处，临时目录应清掉", left)
	}
}

// 密钥没了：用带密码的备份在新密钥下重建，旧数据、图片、恢复点一起移走留着。
func TestRescueFromBackupNewKey(t *testing.T) {
	src, _ := OpenDir(t.TempDir(), key)
	img, _ := src.SaveImage([]byte("备份里的图"))
	_, _, _ = src.Add(Note{Section: SectionInbox, Text: "备份里的", ImageFile: img})
	st := src.Settings()
	st.Language, st.AutoBackupDir = "en", "/tmp/x"
	_ = src.SetSettings(st)
	_ = src.SetBackupPassword("correct horse")
	path := filepath.Join(t.TempDir(), "b.toskr-backup")
	if _, err := src.ExportBackup(path); err != nil {
		t.Fatal(err)
	}
	if _, err := InspectBackupFor(nil, path, ""); !errors.Is(err, ErrBackupPassword) {
		t.Fatal(err)
	}
	p, err := InspectBackupFor(nil, path, "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	dir, oldImg, bad := brokenDir(t)
	old, err := RescueFromBackup(dir, otherKey, p, true, rescueAt)
	if err != nil {
		t.Fatal(err)
	}
	s, err := OpenDir(dir, otherKey)
	if err != nil || len(s.Section(SectionInbox)) != 1 || s.Section(SectionInbox)[0].Text != "备份里的" {
		t.Fatal(err)
	}
	if got, err := s.LoadImage(img); err != nil || string(got) != "备份里的图" {
		t.Fatal(err)
	}
	if set := s.Settings(); set.Language != "en" || set.AutoBackupDir != "/tmp/x" || set.TauriMigration != "done" {
		t.Fatal("设置应来自备份，且不再自动接续旧版", set.Language, set.TauriMigration)
	}
	if got, _ := os.ReadFile(filepath.Join(old, DataFile)); !bytes.Equal(got, bad) {
		t.Fatal("旧数据应原样留着")
	}
	for _, f := range []string{filepath.Join("media", oldImg), "recovery"} {
		if _, err := os.Stat(filepath.Join(old, f)); err != nil {
			t.Fatal("旧图片和恢复点应移到同一个文件夹", err)
		}
	}
	if len(s.RecoveryPoints()) != 0 {
		t.Fatal("旧恢复点不该留在新目录里")
	}
}

// 从空白开始也留着旧文件；换不成时一切回到原样。
func TestRescueEmptyAndRollback(t *testing.T) {
	dir, img, bad := brokenDir(t)
	if err := os.WriteFile(filepath.Join(dir, "old-data-"+rescueAt.Format("20060102-150405")), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := RescueFromBackup(dir, otherKey, nil, true, rescueAt); err == nil {
		t.Fatal("旧文件夹建不出来应中止")
	}
	same := func() {
		t.Helper()
		if got, _ := os.ReadFile(filepath.Join(dir, DataFile)); !bytes.Equal(got, bad) {
			t.Fatal("失败时数据文件应没动")
		}
		if _, err := os.Stat(filepath.Join(dir, "media", img)); err != nil || FindRescuePoint(dir, key).Path == "" {
			t.Fatal("失败时图片和恢复点应在原处", err)
		}
	}
	same()
	at := rescueAt.Add(time.Second)
	if err := os.Mkdir(filepath.Join(dir, backupKeyFile), 0o500); err != nil { // 移不走的一项：让换到一半时失败
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(dir, backupKeyFile), 0o700) })
	if _, err := RescueFromBackup(dir, otherKey, nil, true, at); err == nil {
		t.Skip("这台机器上只读文件夹也能移动，回退没测到")
	}
	same()
	if _, err := os.Stat(filepath.Join(dir, "old-data-"+at.Format("20060102-150405"))); err == nil {
		t.Fatal("失败时不该留下空文件夹")
	}
	_ = os.Chmod(filepath.Join(dir, backupKeyFile), 0o700)
	old, err := RescueFromBackup(dir, otherKey, nil, true, at)
	if err != nil {
		t.Fatal(err)
	}
	if s, err := OpenDir(dir, otherKey); err != nil || len(s.Notes()) != 0 || len(FindRescuePoint(old, key).Path) == 0 {
		t.Fatal("空白打开，旧恢复点还能用原来的密钥读", err)
	}
}
