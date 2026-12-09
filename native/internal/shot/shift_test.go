package shot

import "testing"

// ShiftShapes：各类图形（画笔点、文字 / 序号锚点、线框、图内翻译行）整体平移，原图形不动。
func TestShiftShapes(t *testing.T) {
	pen := &Shape{Kind: Pen, Points: []Point{{10, 20}, {30, 40}}}
	txt := &Shape{Kind: Text, X: 50, Y: 60, Text: "a"}
	num := &Shape{Kind: Number, X: 5, Y: 6, N: 1}
	box := &Shape{Kind: RectK, X1: 1, Y1: 2, X2: 3, Y2: 4}
	tr := &Shape{Kind: Translate, Items: []TranslatedLine{{X: 100, Y: 200, W: 10, H: 5, Text: "x"}}}
	out := ShiftShapes([]*Shape{pen, txt, num, box, tr}, -10, -20)
	if p := out[0].Points; p[0] != (Point{0, 0}) || p[1] != (Point{20, 20}) {
		t.Fatalf("画笔 %+v", p)
	}
	if out[1].X != 40 || out[1].Y != 40 || out[2].X != -5 || out[2].Y != -14 {
		t.Fatalf("文字 / 序号 %+v %+v", out[1], out[2])
	}
	if b := out[3]; b.X1 != -9 || b.Y1 != -18 || b.X2 != -7 || b.Y2 != -16 {
		t.Fatalf("线框 %+v", b)
	}
	if it := out[4].Items[0]; it.X != 90 || it.Y != 180 || it.W != 10 || it.Text != "x" {
		t.Fatalf("翻译行 %+v", it)
	}
	if pen.Points[0] != (Point{10, 20}) || txt.X != 50 || box.X1 != 1 || tr.Items[0].X != 100 {
		t.Fatal("原图形不应被改动")
	}
	for i := range out {
		if out[i] == []*Shape{pen, txt, num, box, tr}[i] {
			t.Fatalf("第 %d 个应是新指针", i)
		}
	}
}
