package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

// schemaFields：数据文件里所有会落盘的字段（类型.json 名），递归走遍 snapshot。
func schemaFields() []string {
	seen := map[reflect.Type]bool{}
	var out []string
	var walk func(t reflect.Type)
	walk = func(t reflect.Type) {
		for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice || t.Kind() == reflect.Array || t.Kind() == reflect.Map {
			t = t.Elem()
		}
		if t.Kind() != reflect.Struct || seen[t] || t.PkgPath() != reflect.TypeFor[snapshot]().PkgPath() {
			return
		}
		seen[t] = true
		for i := range t.NumField() {
			f := t.Field(i)
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			if name == "-" || !f.IsExported() {
				continue
			}
			if name == "" {
				name = f.Name
			}
			out = append(out, t.Name()+"."+name)
			walk(f.Type)
		}
	}
	walk(reflect.TypeFor[snapshot]())
	sort.Strings(out)
	return out
}

// 字段指纹：持久化结构体增删字段时这里会失败——把 SchemaVersion +1，再把下面的指纹换成报出来的新值。
// 不改版本号的后果：旧版本应用读到带新字段的数据不会进只读，一保存就把新字段抹掉。
func TestSchemaFingerprint(t *testing.T) {
	const version, want = 39, "d8d78966b24074b0"
	sum := sha256.Sum256([]byte(strings.Join(schemaFields(), "\n")))
	got := hex.EncodeToString(sum[:8])
	if SchemaVersion != version || got != want {
		t.Fatalf("持久化字段变了：SchemaVersion（现为 %d）要 +1，并把本测试的 version / want 改成 %d / %q", SchemaVersion, SchemaVersion, got)
	}
}

// 读到比自己新的数据：能看、不能改、不落盘（文件逐字节不变）；同版本照常可写。
func TestNewerSchemaIsReadOnly(t *testing.T) {
	key := bytes.Repeat([]byte{1}, 32)
	dir := t.TempDir()
	s, _ := OpenDir(dir, key)
	n, _, _ := s.Add(Note{Section: SectionInbox, Text: "原有的"})
	_ = s.Flush()
	if s.Newer() {
		t.Fatal("同版本不该只读")
	}
	path := filepath.Join(dir, DataFile)
	raw, _ := os.ReadFile(path)
	plain, _ := Open(key, PurposeData, raw)
	var doc map[string]any
	_ = json.Unmarshal(plain, &doc)
	doc["version"], doc["fromTheFuture"] = SchemaVersion+1, "新字段"
	plain, _ = json.Marshal(doc)
	sealed, _ := Seal(key, PurposeData, plain)
	_ = os.WriteFile(path, sealed, 0o600)

	var hit error
	s2, err := OpenDir(dir, key)
	if err != nil || !s2.Newer() {
		t.Fatalf("应能打开并标记只读 %v", err)
	}
	s2.OnError = func(e error) { hit = e }
	if _, ok := s2.Note(n.ID); !ok {
		t.Fatal("内容应能照常读")
	}
	if _, _, err := s2.Add(Note{Section: SectionInbox, Text: "写不进"}); !errors.Is(err, ErrNewer) || !errors.Is(hit, ErrNewer) {
		t.Fatalf("新增应被拒 %v", err)
	}
	if err := s2.SetDone(n.ID, true); !errors.Is(err, ErrNewer) {
		t.Fatalf("修改应被拒 %v", err)
	}
	_ = s2.Flush()
	if now, _ := os.ReadFile(path); !bytes.Equal(now, sealed) {
		t.Fatal("只读期间文件不该被改写")
	}
}

// 39 之前没记 AI 密钥是哪家的：升级时记到当前地址名下。恢复旧的恢复点不改归属（密钥在钥匙串里，没跟着回去）。
func TestAIKeyHostUpgrade(t *testing.T) {
	dir, key := t.TempDir(), bytes.Repeat([]byte{2}, 32)
	st := DefaultSettings()
	st.AIEndpoint = "https://API.DeepSeek.com/v1"
	raw, _ := json.Marshal(snapshot{Version: 38, Settings: st})
	sealed, _ := Seal(key, PurposeData, raw)
	_ = os.WriteFile(filepath.Join(dir, DataFile), sealed, 0o600)
	s, err := OpenDir(dir, key)
	if err != nil || s.Settings().AIKeyHost != "api.deepseek.com" {
		t.Fatal(s.Settings().AIKeyHost, err)
	}
	point, err := s.WriteRecoveryPoint("launch", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	st = s.Settings()
	st.AIKeyHost = "api.openai.com"
	_ = s.SetSettings(st)
	if err := s.RestoreRecoveryPoint(point); err != nil || s.Settings().AIKeyHost != "api.openai.com" {
		t.Fatal(s.Settings().AIKeyHost, err)
	}
}

func TestTerminalRuleUpgrade(t *testing.T) {
	dir, key := t.TempDir(), bytes.Repeat([]byte{2}, 32)
	st := DefaultSettings()
	st.FusionRules = []FusionRule{{ID: "old", Bundle: "test", Kind: "area", Pattern: "FAIL", Area: FusionRect{W: 1, H: 1}}}
	raw, err := json.Marshal(snapshot{Version: 21, Settings: st})
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := Seal(key, PurposeData, raw)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, DataFile), sealed, 0600); err != nil {
		t.Fatal(err)
	}
	s, err := OpenDir(dir, key)
	if err != nil {
		t.Fatal(err)
	}
	rule := FusionRule{Kind: "area", Bundle: "test", Pane: "local:t7:123:42:one", TerminalEvent: "quiet", QuietSeconds: 30}
	if _, err = s.SaveFusionRule(rule, nil); err != nil {
		t.Fatal(err)
	}
	if err = s.Flush(); err != nil {
		t.Fatal(err)
	}
	next, err := OpenDir(dir, key)
	if err != nil {
		t.Fatal(err)
	}
	rules := next.Settings().FusionRules
	if len(rules) != 2 || rules[0].Pattern != "FAIL" || rules[0].TerminalEvent != "" || rules[0].Pane != "" || rules[1].Pane != rule.Pane || rules[1].TerminalEvent != "quiet" || rules[1].QuietSeconds != 30 {
		t.Fatal(rules)
	}
}

func TestFusionAfterKeyUpgrade(t *testing.T) {
	dir, key := t.TempDir(), bytes.Repeat([]byte{3}, 32)
	st := DefaultSettings()
	st.FusionRules = []FusionRule{{ID: "old", Kind: "area", Bundle: "io.appmakes.otty", Action: "write", Param: "demo\\n"}}
	raw, err := json.Marshal(snapshot{Version: 22, Settings: st})
	if err != nil || bytes.Contains(raw, []byte("afterKey")) {
		t.Fatal("旧规则不应含新字段", err)
	}
	sealed, err := Seal(key, PurposeData, raw)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, DataFile), sealed, 0600); err != nil {
		t.Fatal(err)
	}
	s, err := OpenDir(dir, key)
	if err != nil {
		t.Fatal(err)
	}
	old := s.Settings().FusionRules[0]
	if old.AfterKey != "" || old.Param != "demo\\n" {
		t.Fatal("旧规则不应被转换成按键")
	}
	old.ID, old.AfterKey, old.Param = "new", "enter", "demo"
	if _, err = s.SaveFusionRule(old, nil); err != nil {
		t.Fatal(err)
	}
	if err = s.Flush(); err != nil {
		t.Fatal(err)
	}
	if err = s.ReloadFromDisk(); err != nil {
		t.Fatal(err)
	}
	rules := s.Settings().FusionRules
	if len(rules) != 2 || rules[0].AfterKey != "" || rules[0].Param != "demo\\n" || rules[1].AfterKey != "enter" || rules[1].Param != "demo" {
		t.Fatal(rules)
	}
}

// 32 版数据升到 33：老数据照读可写，新加的工作台 / 专注 / 封存设置缺省为空，存了能读回。
func TestBossSettingsUpgrade(t *testing.T) {
	dir, key := t.TempDir(), bytes.Repeat([]byte{4}, 32)
	raw, err := json.Marshal(snapshot{Version: 32, Settings: DefaultSettings()})
	if err != nil || bytes.Contains(raw, []byte("privateApps")) || bytes.Contains(raw, []byte("bossKey")) {
		t.Fatal("没设过的不该写进文件", err)
	}
	sealed, err := Seal(key, PurposeData, raw)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, DataFile), sealed, 0600); err != nil {
		t.Fatal(err)
	}
	s, err := OpenDir(dir, key)
	if err != nil || s.Newer() {
		t.Fatal("旧版数据应可写", err)
	}
	st := s.Settings()
	if st.BossKey != "" || st.BossOff || st.PrivateApps != nil || st.FocusHideSocial || st.SocialApps != nil || st.SceneSaveKey != "" {
		t.Fatal("新设置应为空")
	}
	st.BossKey, st.PrivateApps, st.SocialApps, st.FocusHideSocial, st.SceneSaveKey = "Ctrl+Alt+B", []string{"a"}, []string{"b"}, true, "Ctrl+Alt+S"
	if err = s.SetSettings(st); err != nil {
		t.Fatal(err)
	}
	if err = s.Flush(); err != nil {
		t.Fatal(err)
	}
	next, err := OpenDir(dir, key)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(next.Settings(), s.Settings()) || next.Settings().PrivateApps[0] != "a" {
		t.Fatal("新设置应存得住")
	}
}
