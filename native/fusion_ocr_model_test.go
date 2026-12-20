package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func TestLocalOCRInstall(t *testing.T) {
	body := "verified"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/sub/model" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	f := ppFile{"sub/model", 8, fmt.Sprintf("%x", sha256.Sum256([]byte(body)))}
	dir := t.TempDir()
	for _, s := range []string{"bad", "xxxxxxxx", "verified extra"} {
		body = s
		err := installPP(t.Context(), dir, srv.URL+"/", []ppFile{f}, func(int) {})
		files, _ := os.ReadDir(dir)
		if err == nil || len(files) != 0 {
			t.Fatal("不能安装截断、篡改或超长文件", s, files)
		}
	}
	body = "verified"
	ctx, cancel := context.WithCancel(t.Context())
	if err := installPP(ctx, dir, srv.URL+"/", []ppFile{f}, func(p int) { cancel() }); err == nil {
		t.Fatal("取消后安装仍完成")
	}
	pct := 0
	if err := installPP(t.Context(), dir, srv.URL+"/", []ppFile{f}, func(p int) { pct = p }); err != nil || pct != 100 {
		t.Fatal("下载失败", err, pct)
	}
	pack := filepath.Join(dir, ppFolder)
	if err := checkPPFile(pack, f); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pack, f.name), []byte("replaced"), 0600); err != nil {
		t.Fatal(err)
	}
	if checkPPFile(pack, f) == nil {
		t.Fatal("重启后未复核哈希")
	}
}

func TestLocalOCRSettings(t *testing.T) {
	agentTestHome(t)
	a, _, _, _ := fuseTestApp(t)
	home := t.TempDir()
	orig := defaultDir
	defaultDir = func() string { return home }
	t.Cleanup(func() { defaultDir = orig })
	a.initLocalOCR()
	m := &a.localOCR
	if m.Threshold != 80 || m.Enabled || m.installed || m.config().Reader != nil {
		t.Fatal("新安装应使用系统识别")
	}
	pack := filepath.Join(m.dir, ppFolder)
	if err := os.MkdirAll(pack, 0700); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(pack, "other.txt")
	if err := os.WriteFile(keep, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, dark := range []bool{false, true} {
		a.setJump = "融合"
		m.installed, m.Enabled, m.reader = true, true, &macos.PPReader{}
		set := ui.NewTester(a.settingsView, 1040, 1600) // 「高级」在页底，前面有「秒切工作台」「专注自动锁社交」「台前调度」几节：加高到能点到它
		settled(set, dark)
		saveSet := func(n string) {
			set.Frame()
			set.Advance(time.Second)
			set.Frame()
			if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
				save(t, filepath.Join(dir, "ocr-"+n+"-"+map[bool]string{true: "dark", false: "light"}[dark]+".png"), set.Image())
			}
		}
		if _, ok := set.Find("离线文字识别"); !ok || !set.HasText("图片只在本机处理") {
			t.Fatal(set.Texts())
		}
		for _, gone := range []string{"PP-OCRv6", "Core ML", "Apple Vision", "置信度阈值", "0.95"} { // 不讲实现，阈值行不上界面
			if set.HasText(gone) {
				t.Fatalf("设置页不应出现 %q：%v", gone, set.Texts())
			}
		}
		if !set.HasText("移除模型") {
			toolsClick(t, set, "高级")
		}
		set.Scroll(530, 680, 0, 240) // 展开高级后，滚到融合设置底部的模型管理
		saveSet("enabled")
		if !a.saveLocalOCR(fusionOCRPrefs{Enabled: true, Threshold: 95}) || m.Threshold != 95 || m.config().Threshold != .95 { // 界面不出，存的值照旧生效
			t.Fatal("阈值未生效")
		}
		toolsClick(t, set, "移除模型")
		toolsClick(t, set, "取消")
		if !m.Enabled || m.confirm {
			t.Fatal("取消移除不应改变启用状态")
		}
		toolsClick(t, set, "移除模型")
		toolsClick(t, set, "确认移除")
		if m.reader != nil || m.Enabled || m.installed {
			t.Fatal("移除未恢复系统识别")
		}
		if _, err := os.Stat(keep); err != nil {
			t.Fatal("不应移除其他文件", err)
		}
		set.Frame()
		if _, ok := set.Find("下载 · 11 MB"); !ok || set.HasText("模型文件夹") {
			t.Fatalf("没装模型时只给下载按钮，高级里不留空行：%v", set.Texts())
		}
		m.percent = 45
		m.cancel = func() {}
		saveSet("progress")
		if !set.HasText("45%") || !set.HasText("取消") {
			t.Fatalf("下载中应在行右显示进度和取消：%v", set.Texts())
		}
		m.cancel = nil
		m.Threshold = 80
	}
	if err := os.Remove(keep); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(pack); err != nil {
		t.Fatal(err)
	}
	a.localOCR = fusionOCRModel{}
	a.initLocalOCR()
	if m.Enabled || m.Threshold != 95 || m.installed {
		t.Fatal("重启后偏好不正确", m)
	}
}

func TestLocalOCRSwitch(t *testing.T) {
	a, _, now := fuseToolsFixture(t)
	f := a.fuse
	r := fuseActivate(t, a, store.FusionRule{Kind: fuseArea, Pattern: "FAIL", Area: store.FusionRect{W: 1, H: 1}}, nil)
	old, ocr := fuseReadAI, fuseReadOCR
	t.Cleanup(func() { fuseReadAI, fuseReadOCR = old, ocr })
	fuseReadAI = func(int32, uint32, macos.Rect, bool, []macos.FusionArea) (string, bool) { return "", true }
	expectNew, system := true, false
	msg := "FAIL old"
	fuseReadOCR = func(_ int32, _ uint32, _, _ macos.Rect, _ []macos.Rect, s *macos.FusionOCRState, config macos.FusionOCRConfig) ([]macos.OCRLine, error) {
		if expectNew && s.Digest[0] != 0 {
			t.Fatal("设置改变时不能沿用摘要")
		}
		expectNew = false
		s.Digest[0] = 1
		s.Paddle = !system && config.Reader != nil
		return []macos.OCRLine{{Text: msg}}, nil
	}
	tick := func() {
		*now = now.Add(2 * time.Second)
		a.fuseToolsTick(macos.FrontApp{PID: f.cur.PID, BundleID: f.cur.Bundle})
	}
	tick()
	if r.screen.Paddle || r.pending == nil || !r.pending.noted {
		t.Fatal("首屏已有的命中应提醒一次")
	}
	r.pending = nil
	a.localOCR = fusionOCRModel{dir: t.TempDir(), reader: &macos.PPReader{}, installed: true}
	expectNew = true
	a.saveLocalOCR(fusionOCRPrefs{true, 80})
	msg = "FAIL 换引擎"
	tick()
	if !r.screen.Paddle || r.pending != nil || r.ocrName() != "PP-OCRv6" {
		t.Fatal("开启后误报或引擎错误")
	}
	expectNew = true
	a.saveLocalOCR(fusionOCRPrefs{true, 95})
	msg = "FAIL 阈值改变"
	tick()
	if r.pending != nil {
		t.Fatal("阈值变化后重放")
	}
	system = true
	msg = "FAIL 低置信度"
	tick()
	if r.screen.Paddle || r.pending != nil || r.ocrName() != "Apple Vision" {
		t.Fatal("回退后误报或显示错误")
	}
	msg = "FAIL new"
	tick()
	if r.pending == nil {
		t.Fatal("新内容未触发")
	}
}
