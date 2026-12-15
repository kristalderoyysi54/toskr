package store

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPasteStepPerApp(t *testing.T) {
	key, dir := bytes.Repeat([]byte{1}, 32), t.TempDir()
	// 上一版无单应用档位，原有全局设置保持。
	st := DefaultSettings()
	st.PasteStepMs = 350
	data, err := json.Marshal(snapshot{Version: 12, Settings: st})
	if err != nil {
		t.Fatal(err)
	}
	blob, err := Seal(key, PurposeData, data)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, DataFile), blob, 0600); err != nil {
		t.Fatal(err)
	}
	s, err := OpenDir(dir, key)
	if err != nil || s.Newer() {
		t.Fatalf("不能读写旧数据 %v", err)
	}
	st = s.Settings()
	if got := st.PasteStepFor("a", 3); got != 350*time.Millisecond {
		t.Fatalf("原全局手动档 %v", got)
	}
	st.SetPasteStepFor("a", 1000)
	previous := st
	st.SetPasteStepFor("b", 200)
	st.SetPasteStepFor("c", 600)
	if previous.PasteStepByApp["b"] != 0 {
		t.Fatal("串改旧快照")
	}
	if err = s.SetSettings(st); err != nil {
		t.Fatal(err)
	}
	if err = s.Flush(); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenDir(dir, key)
	if err != nil {
		t.Fatal(err)
	}
	st = reopened.Settings()
	for bundle, ms := range map[string]int{"a": 1000, "b": 200, "c": 600, "d": 350} {
		if got := st.PasteStepFor(bundle, 3); got != time.Duration(ms)*time.Millisecond {
			t.Fatalf("重新打开 %s %v", bundle, got)
		}
	}
	st.SetPasteStepFor("a", 0)
	st.PasteStepMs = 0
	if st.PasteStepFor("a", 1) != 350*time.Millisecond || st.PasteStepFor("a", 2) != 600*time.Millisecond || st.PasteStepFor("b", 2) != 200*time.Millisecond {
		t.Fatal("单独恢复跟随，默认间隔和其他应用应保持")
	}
}
