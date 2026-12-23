package main

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/toskr/native/internal/store"
)

// 改写前的排法，用来对照。
func arrangePlain(notes []store.Note, view string) []store.Note {
	if view == "image" {
		notes = slices.DeleteFunc(notes, func(n store.Note) bool { return n.Kind != "image" })
	}
	slices.SortStableFunc(notes, func(x, y store.Note) int { return y.CreatedAt.Compare(x.CreatedAt) })
	first := map[string]int{}
	for i, n := range notes {
		if _, ok := first[n.SourceApp]; !ok {
			first[n.SourceApp] = i
		}
	}
	slices.SortStableFunc(notes, func(x, y store.Note) int {
		if x.Kept != y.Kept {
			if x.Kept {
				return -1
			}
			return 1
		}
		if view == "source" && !x.Kept {
			return first[x.SourceApp] - first[y.SourceApp]
		}
		return 0
	})
	return notes
}

func TestArrangeClipsMatchesPlain(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for round := range 40 {
		var ns []store.Note
		for i := range r.IntN(60) {
			at := time.Unix(1_800_000_000-int64(i)*60, 0)
			if round%2 == 0 { // 一半是乱序、有同一时刻的
				at = time.Unix(1_800_000_000+int64(r.IntN(20)), 0)
			}
			ns = append(ns, store.Note{ID: fmt.Sprint(i), CreatedAt: at, Kept: round%4 != 1 && r.IntN(6) == 0,
				SourceApp: []string{"", "Safari", "微信"}[r.IntN(3)], Kind: []string{"text", "image"}[r.IntN(2)]})
		}
		for _, view := range []string{"time", "source", "image"} {
			got, want := arrangeClips(slices.Clone(ns), view), arrangePlain(slices.Clone(ns), view)
			if len(got)+len(want) > 0 && !reflect.DeepEqual(got, want) {
				t.Fatalf("第 %d 轮 %s 视图顺序不一样", round, view)
			}
		}
	}
}

// 重建列表反复用同一块内存：先前拿到的列表、删掉的笔记都不能受影响。
func TestReloadBufferNotShared(t *testing.T) {
	a, _ := testApp(t)
	for i := range 30 {
		a.store.Add(store.Note{Section: store.SectionClipboard, Text: fmt.Sprintf("剪贴 %d", i)})
		a.store.Add(store.Note{Section: store.SectionInbox, Text: fmt.Sprintf("笔记 %d", i)})
	}
	a.switchPage(pageClip)
	a.reload()
	clips, groups := a.clipList, a.groups()
	keep := slices.Clone(clips)
	for _, n := range keep[:20] {
		a.store.Delete(n.ID)
	}
	a.reload()
	if !reflect.DeepEqual(clips, keep) {
		t.Fatal("先前的剪贴列表被改了")
	}
	if len(a.clipList) != 10 || len(a.notes) != 10 {
		t.Fatalf("应剩 10 条：%d %d", len(a.clipList), len(a.notes))
	}
	for _, n := range a.reloadBuf[len(a.reloadBuf):cap(a.reloadBuf)] {
		if n.ID != "" {
			t.Fatal("删掉的笔记还留在那块内存里")
		}
	}
	a.query = `"笔记 1"` // 带引号才是整句，不然按空格分词会多搜到「笔记 21」
	a.switchPage(pageNotes)
	a.reload()
	if len(a.notes) != 11 || len(groups) == 0 {
		t.Fatalf("应搜到 11 条：%d", len(a.notes))
	}
}
