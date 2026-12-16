//go:build darwin

package macos

import (
	"bytes"
	"image/png"
	"os"
	"testing"
)

func TestAppIconPNG(t *testing.T) {
	pid := int32(os.Getpid())
	peak, before := PeakFootprint(pid), int64(PhysFootprint(pid))
	b := AppIconPNG("com.apple.finder")
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil || img.Bounds().Dx() < 32 {
		t.Fatalf("Finder 图标应可解码 %v", err)
	}
	// 只编一张图：原先取整套尺寸的 TIFF 再编最大那张，转一个图标进程峰值要涨 80–150MB
	// 峰值是进程启动以来的，之前的测试已推高时会看不出来，所以也看转完后的实占（默认 malloc 下旧实现留下约 85MB）
	if grew := (PeakFootprint(pid) - peak) >> 20; peak > 0 && grew > 60 {
		t.Fatalf("转一个图标峰值涨了 %dMB", grew)
	}
	if kept := (int64(PhysFootprint(pid)) - before) >> 20; before > 0 && kept > 40 {
		t.Fatalf("转一个图标实占多留了 %dMB", kept)
	}
	if AppIconPNG("com.example.not-installed") != nil || AppIconPNG("") != nil {
		t.Fatal("未安装 / 空 bundle 应返回 nil")
	}
}

func TestHeldModifiers(t *testing.T) {
	if HeldModifiers()&FlagCommand != 0 {
		t.Log("测试时恰好按着 ⌘")
	}
}
