package store

import (
	"testing"
	"time"
)

// 存盘时要拿着 mu 把全部数据转成 JSON，界面一帧里每行都在读设置：读的一方不能跟着等。
func TestSettingsReadWhileSaving(t *testing.T) {
	s, _ := open(t)
	st := s.Settings()
	st.DraftText = "改过"
	if err := s.SetSettings(st); err != nil {
		t.Fatal(err)
	}
	got := make(chan string, 2)
	s.mu.Lock()
	go func() {
		got <- s.Settings().DraftText
		s.View(func(st *Settings) { got <- st.DraftText })
	}()
	for range 2 {
		select {
		case v := <-got:
			if v != "改过" {
				t.Errorf("读到的不是刚改的 %q", v)
			}
		case <-time.After(time.Second):
			t.Error("锁被占着时，读设置在等")
		}
	}
	s.mu.Unlock()
}

// 读的是另外一份，所以每条改设置的路都要换到：重新打开、别处改过后重新读盘、只改其中一项的入口。
func TestSettingsReadIsCurrent(t *testing.T) {
	a, dir := open(t)
	st := a.Settings()
	st.DraftText = "一"
	_ = a.SetSettings(st)
	if err := a.Flush(); err != nil {
		t.Fatal(err)
	}
	b, err := OpenDir(dir, key)
	if err != nil || b.Settings().DraftText != "一" {
		t.Fatal("重新打开", err, b.Settings().DraftText)
	}
	st.DraftText = "二"
	_ = b.SetSettings(st)
	if err := b.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := a.ReloadFromDisk(); err != nil || a.Settings().DraftText != "二" {
		t.Fatal("重新读盘", err, a.Settings().DraftText)
	}
	a.SetOutcomeRetention(7, time.Now())
	_ = a.SetFusionFolder("com.example.x", SectionInbox)
	r, err := a.SaveFusionRule(FusionRule{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	a.View(func(st *Settings) {
		if st.OutcomeRetention != 7 || st.FusionFolders["com.example.x"] != SectionInbox || len(st.FusionRules) != 1 || st.FusionRules[0].ID != r.ID {
			t.Error("只改一项的入口没换到", st.OutcomeRetention, st.FusionFolders, st.FusionRules)
		}
	})
}
