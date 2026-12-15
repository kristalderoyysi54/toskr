package macos

import (
	"regexp"
	"testing"
)

func TestFusionLastWord(t *testing.T) {
	pattern := regexp.MustCompile("^构建成功")
	s, b := fusionLastWord(pattern, "构建成功 #1\r\n🧪\n  构建成功 #2\n等待部署")
	if s != "构建成功 #2" || b.Loc != 14 || b.Len != 4 {
		t.Fatalf("跨行、缩进和 UTF-16 偏移不符 %q %+v", s, b)
	}
	if s, _ := fusionLastWord(regexp.MustCompile("^"), "没有可标注的字符"); s != "" {
		t.Fatal("零长匹配不应产生高亮")
	}
}
