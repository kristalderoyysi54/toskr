package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

func init() { thumbAsync = func(f func()) { f() } } // 无头没有界面线程可回：默认当场解

// aheadSeed：n 条剪贴记录，every > 0 时每隔几条一张图（每张内容不同）。
func aheadSeed(t *testing.T, a *app, n, every, w, h int) {
	t.Helper()
	now := time.Now()
	for i := range n {
		x := store.Note{Section: store.SectionClipboard, Text: fmt.Sprintf("第 %d 条：下午的评审改到 4 点。", i), SourceApp: "Safari", CreatedAt: now.Add(-time.Duration(i) * time.Minute)}
		if every > 0 && i%every == 0 {
			m := image.NewRGBA(image.Rect(0, 0, w, h))
			draw.Draw(m, m.Bounds(), image.NewUniform(color.RGBA{uint8(i), uint8(i >> 8), 90, 255}), image.Point{}, draw.Src)
			var b bytes.Buffer
			_ = png.Encode(&b, m)
			f, err := a.store.SaveImage(b.Bytes())
			if err != nil {
				t.Fatal(err)
			}
			x.Kind, x.ImageFile, x.ImageW, x.ImageH = "image", f, w, h
		}
		a.store.Add(x)
	}
	a.switchPage(pageClip)
	a.reload()
}

// 停下来后，视口外上下各一屏的行都已排过；一帧最多多排两行；备好就不再出帧。
func TestClipAheadOneScreen(t *testing.T) {
	a, _ := testApp(t)
	aheadSeed(t, a, 300, 0, 0, 0)
	frames, extra := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		before := len(a.ahead.drawn)
		frames++
		a.panelView(c)
		if frames > 3 {
			extra = max(extra, len(a.ahead.drawn)-before)
		}
	}, 380, 900)
	settle := func() {
		for range 60 {
			tt.Advance(time.Second / 60)
		}
	}
	check := func(when string) {
		t.Helper()
		h := a.ahead
		if h.more {
			t.Fatalf("%s：一秒后应已备好", when)
		}
		step := a.clipCardH(a.clipLayout()) + 2
		want := int((h.far.bottom - max(h.far.top, 0)) / step)
		if n := len(h.drawn); n < want-4 {
			t.Fatalf("%s：应备好约 %d 行（上下各多一屏），实为 %d", when, want, n)
		}
	}
	tt.Frame()
	settle()
	check("刚打开")
	if extra > clipAheadRows {
		t.Fatalf("停着时一帧最多多排 %d 行，实为 %d", clipAheadRows, extra)
	}
	a.clipScroll.Y += 800 // 一下滚过将近一屏：要画的都备过，新增的仍只有往前多备的那几行
	tt.Frame()
	settle()
	check("滚一屏后")
	if extra > clipAheadRows {
		t.Fatalf("滚一屏后有一帧新排了 %d 行，应不超过 %d", extra, clipAheadRows)
	}
	n := frames
	tt.Advance(3 * time.Second)
	if frames-n > 5 {
		t.Fatalf("备好以后不应一直出帧：3 秒 %d 帧", frames-n)
	}
	n = a.ahead.frame
	a.query = "评审"
	a.reload()
	tt.Frame()
	settle()
	for id, m := range a.ahead.drawn {
		if m.frame <= n {
			t.Fatalf("搜索词变了，高亮跟着变，%s 应重新备", id)
		}
	}
	check("搜索后")
}

// 缩略图不在画的那一帧里解：先占位，一次解一张，看得见的先；速览窗先用小图。
func TestClipThumbsInBackground(t *testing.T) {
	a, _ := testApp(t)
	aheadSeed(t, a, 40, 4, 900, 560)
	var jobs []func()
	old := thumbAsync
	thumbAsync = func(f func()) { jobs = append(jobs, f) }
	t.Cleanup(func() { thumbAsync = old })
	tt := ui.NewTester(a.panelView, 380, 500)
	tt.Frame()
	if a.thumbs.len() != 0 || len(jobs) != 1 {
		t.Fatalf("画的时候不应解图：缓存 %d 张，后台 %d 件", a.thumbs.len(), len(jobs))
	}
	first := a.clipList[0].ImageFile
	row := thumbJob{name: first, row: true}.key()
	for i := 0; len(jobs) > 0; i++ {
		if i > 60 {
			t.Fatal("一直在解")
		}
		if _, ok := a.thumbs.get(row); !ok && i > 4 { // 一屏约 6 行、2 张图；余量和提前备的更多
			t.Fatal("看得见的图应先解")
		}
		f := jobs[0]
		jobs = jobs[1:]
		f()
		tt.Frame()
	}
	img, _ := a.thumbs.get(row)
	if img == nil {
		t.Fatal("应已解好")
	}
	if w, _ := ui.ImageSize(img); w != rowThumbPx {
		t.Fatalf("小图宽 %v", w)
	}
	if _, ok := a.thumbs.get(first); ok {
		t.Fatal("列表不应再存 600 宽的那份")
	}
	if got := a.peekThumb(first); got != img || len(jobs) != 1 {
		t.Fatal("速览窗应先用小图，大图后台解")
	}
	jobs[0]()
	if w, _ := ui.ImageSize(a.peekThumb(first)); w != thumbPx {
		t.Fatalf("解好后应换成大图：%v", w)
	}
}

// 图片视图一屏几十张大图：停着不动时不应互相挤掉、每帧重解（此前每帧约 0.7 秒）。
func TestClipGridThumbsStay(t *testing.T) {
	a, _ := testApp(t)
	a.clipView = "image"
	aheadSeed(t, a, 90, 1, 900, 560)
	tt := ui.NewTester(a.panelView, 380, 1100)
	tt.Frame()
	tt.Advance(time.Second)
	snap := func() map[string]ui.ImageSource {
		m := map[string]ui.ImageSource{}
		for k, e := range a.thumbs.m {
			m[k] = e.img
		}
		return m
	}
	was := snap()
	tt.Frame()
	now := snap()
	for k, img := range now {
		if was[k] != img {
			t.Fatal("停着不动时又重新解了图")
		}
	}
	if len(now) < 40 {
		t.Fatalf("应有几十张：%d", len(now))
	}
	if a.thumbs.total > thumbBudget {
		t.Fatalf("缩略图占 %d MB", a.thumbs.total>>20)
	}
}

func TestRowThumbSize(t *testing.T) {
	for _, c := range [][4]int{
		{1600, 1000, 300, 188}, {1179, 2556, 138, 300}, // 横的、手机截屏
		{200, 150, 200, 150}, {600, 20000, 36, 1200}, {200, 1200, 130, 780}, // 本来就小、长截屏
	} {
		if w, h := rowThumbOf(image.NewRGBA(image.Rect(0, 0, c[0], c[1]))).Size(); w != c[2] || h != c[3] {
			t.Errorf("%d×%d → %d×%d，应 %d×%d", c[0], c[1], w, h, c[2], c[3])
		}
	}
}
