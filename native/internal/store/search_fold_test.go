package store

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
	"time"
)

// 改写前的逐条判断，用来对照。
func searchPlain(notes []Note, q string, now time.Time) []Note {
	if strings.TrimSpace(q) == "" {
		return notes
	}
	sq := ParseSearch(q)
	wd := (int(now.Weekday()) + 6) % 7
	y, m, d := now.Date()
	week := time.Date(y, m, d-wd, 0, 0, 0, 0, now.Location())
	var out []Note
	for _, n := range notes {
		hit := true
		for _, w := range sq.Words {
			in := false
			for _, v := range append([]string{n.Text, n.SourceApp, n.Title, n.LinkTitle, n.OCRText()}, n.Tags...) {
				in = in || strings.Contains(strings.ToLower(v), w)
			}
			hit = hit && in
		}
		if !hit || sq.App != "" && !strings.Contains(strings.ToLower(n.SourceApp), sq.App) ||
			sq.Sent == 1 && n.SendCount == 0 || sq.Sent == -1 && n.SendCount > 0 ||
			sq.Week && n.CreatedAt.Before(week) || sq.Image && len(n.MediaFiles()) == 0 || !hasTags(n.Tags, sq.Tags) {
			continue
		}
		out = append(out, n)
	}
	return out
}

func TestSearchMatchesPlain(t *testing.T) {
	r, now := rand.New(rand.NewPCG(1, 2)), time.Unix(1_800_000_000, 0)
	words := []string{"评审", "Code", "ÉCOLE", "İstanbul", "会议 ROOM", "https://Example.com", "x"}
	word := func() string { return words[r.IntN(len(words))] }
	var ns []Note
	for i := range 400 {
		n := Note{ID: fmt.Sprint(i % 390), Section: []string{SectionClipboard, SectionInbox}[r.IntN(2)], Text: word() + " " + word(), SourceApp: word(),
			SendCount: r.IntN(2), CreatedAt: now.Add(-time.Duration(r.IntN(400)) * time.Hour)} // 末尾几条 ID 重复
		if r.IntN(3) == 0 {
			n.Title, n.LinkTitle, n.Tags = word(), word(), []string{"Tag"}
		}
		if r.IntN(4) == 0 {
			n.ImageFile = "a.png"
			n.OCR = &ImageText{File: "a.png", Lines: []TextLine{{Text: word()}, {Text: word()}}}
		}
		ns = append(ns, n)
	}
	check := func(when string) {
		t.Helper()
		for _, q := range append([]string{"", "  ", "没有这个词", "code", "école", "i̇stanbul", "评审 room", "评审 #tag", "#tag"}, words...) {
			if got, want := SearchAt(ns, q, now), searchPlain(ns, q, now); !reflect.DeepEqual(got, want) {
				t.Fatalf("%s，搜「%s」：%d 条，应 %d 条", when, q, len(got), len(want))
			}
		}
	}
	check("第一遍")
	check("记住之后")
	for i := range ns { // 改正文、标题、来源、图里的字，都不能搜到旧的
		switch r.IntN(6) {
		case 0:
			ns[i].Text = word()
		case 1:
			ns[i].Title = word()
		case 2:
			ns[i].SourceApp = word()
		case 3:
			ns[i].OCR = &ImageText{File: "a.png", Lines: []TextLine{{Text: word()}}}
		case 4:
			ns[i].ImageFile = "b.png"
		case 5:
			ns[i].Tags = []string{word()}
		}
	}
	check("改过之后")
}

func TestInSection(t *testing.T) {
	ns := []Note{{ID: "1", Section: "a"}, {ID: "2", Section: "b"}, {ID: "3", Section: "a"}}
	got := InSection(ns, "a")
	if len(got) != 2 || got[0].ID != "1" || got[1].ID != "3" || InSection(ns, "c") != nil {
		t.Fatalf("%v", got)
	}
	if got[0].Text = "改"; ns[0].Text != "" {
		t.Fatal("应是另一份，改它不影响原来的")
	}
}

// 打开搜索框时先转好的，打字时直接用。
func TestFoldAll(t *testing.T) {
	ns := []Note{{ID: "fold-1", Text: "ABC"}, {ID: "fold-2", Text: "Def", Title: "标题"}}
	FoldAll(ns)
	for i := range ns {
		folds.Lock()
		f := folds.m[ns[i].ID]
		folds.Unlock()
		if f == nil || folded(&ns[i]) != f {
			t.Fatalf("%s 应已转好并直接用", ns[i].ID)
		}
	}
}
