package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// 设3：删掉昨天以前的图片笔记后，恢复点还在就不回收它的图；旧恢复点没有清单的先补上；轮换掉之后才清。
func TestRecoveryPointKeepsItsImages(t *testing.T) {
	s, dir := open(t)
	name, err := s.SaveImage([]byte("一张旧图"))
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "media", name)
	old := time.Now().Add(-48 * time.Hour)
	_ = os.Chtimes(file, old, old)
	n, _, _ := s.Add(Note{Section: SectionInbox, Kind: "image", Text: "图片", ImageFile: name})
	_ = s.Flush()
	p, err := s.WriteRecoveryPoint("launch", time.Now())
	if err != nil || p == "" {
		t.Fatal(p, err)
	}
	if _, err := os.Stat(p + ".media"); err != nil {
		t.Fatal("写恢复点时要在旁边存图片清单")
	}
	_ = os.Remove(p + ".media") // 旧版写的恢复点没有清单
	s.Delete(n.ID)
	if s.GCMedia() != 0 {
		t.Fatal("恢复点还引用这张图，不能回收")
	}
	if h := s.CheckHealth(); h.OrphanMedia != 0 {
		t.Fatal("恢复点要用的图不算孤立")
	}
	if err := s.RestoreRecoveryPoint(p); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadImage(name); err != nil || len(s.Notes()) != 1 {
		t.Fatalf("恢复后图要在：%v", err)
	}
	if _, _, missing := s.MediaStats(); missing != 0 {
		t.Fatal(missing)
	}

	s.Delete(n.ID)
	for i := range RecoveryKeep { // 引用它的恢复点全部轮换掉
		s.Add(Note{Section: SectionInbox, Text: "新内容" + string(rune('a'+i))})
		_ = s.Flush()
		if _, err := s.WriteRecoveryPoint("launch", time.Now().Add(time.Duration(i+1)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	if lists, _ := filepath.Glob(filepath.Join(dir, "recovery", "*.media")); len(lists) != RecoveryKeep {
		t.Fatalf("清单跟着恢复点一起删，剩 %d", len(lists))
	}
	if s.GCMedia() != 1 {
		t.Fatal("没有恢复点再引用时照常回收")
	}
}
