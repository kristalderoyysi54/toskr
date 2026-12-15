package macos

import "testing"

func TestFusionTextArea(t *testing.T) {
	if r := fusionWordRange("  🖥 设备？", []int{5, 11}); r.Loc != 5 || r.Len != 2 {
		t.Fatal(r)
	}
	a := FusionArea{Limit: Rect{.25, .25, .5, .5}}
	if a.contains(Rect{.24, .3, .3, .1}) || a.contains(Rect{.3, .3, .5, .1}) || !a.contains(Rect{.25, .25, .5, .5}) {
		t.Fatal("框外或跨界节点不能参与")
	}
	a.Exclude = []Rect{{.5, .5, .1, .1}}
	if a.contains(Rect{.45, .45, .2, .2}) || a.contains(Rect{.51, .51, .03, .03}) || !a.contains(Rect{.25, .25, .25, .25}) {
		t.Fatal("跨排除区的正文必须整条跳过，贴边文字保留")
	}
	a.include(Rect{.5, .5, .25, .125})
	a.include(Rect{.25, .25, .125, .125})
	if a.Content != (Rect{.25, .25, .5, .375}) {
		t.Fatal(a.Content)
	}
}
