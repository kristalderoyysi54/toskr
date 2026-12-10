package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// 系统权限弹窗里的说明按系统语言取 <语言>.lproj/InfoPlist.strings：mygo.json 里每条说明都要有三份。
// zh-Hant 不能省：没有它时繁体系统会落到英文。
func TestPermissionTextsLocalized(t *testing.T) {
	b, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Macos struct{ InfoPlist map[string]any }
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	line := regexp.MustCompile(`(?m)^"(\w+)" = "([^"\n]+)";$`)
	got := map[string]map[string]string{}
	for _, lang := range []string{"en", "zh-Hans", "zh-Hant"} {
		b, err := os.ReadFile("resources/darwin/" + lang + ".lproj/InfoPlist.strings")
		if err != nil {
			t.Fatal(err)
		}
		got[lang] = map[string]string{}
		for _, m := range line.FindAllStringSubmatch(string(b), -1) {
			got[lang][m[1]] = m[2]
		}
	}
	n := 0
	for key, v := range cfg.Macos.InfoPlist {
		if !strings.HasSuffix(key, "UsageDescription") {
			continue
		}
		n++
		base := v.(string)
		if got["zh-Hans"][key] != base || got["zh-Hant"][key] != base {
			t.Errorf("%s 的中文说明与 mygo.json 不一致：%q / %q / %q", key, base, got["zh-Hans"][key], got["zh-Hant"][key])
		}
		if en := got["en"][key]; en == "" || hasHan(en) {
			t.Errorf("%s 的英文说明 %q", key, en)
		}
		if strings.Contains(base+got["en"][key], "Toskr Native") {
			t.Errorf("%s 写了迭代期名字：这些文件正式版也用，不会被改名", key)
		}
	}
	if n == 0 {
		t.Fatal("mygo.json 里没读到权限说明")
	}
	for lang, m := range got {
		if len(m) != n {
			t.Errorf("%s 有 %d 条，mygo.json 有 %d 条", lang, len(m), n)
		}
	}
}
