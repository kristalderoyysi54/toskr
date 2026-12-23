package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/secretcodec"
	"github.com/toskr/native/internal/store"
)

func secretApp(t *testing.T) (*app, *ui.Tester) {
	t.Helper()
	a, tt := testApp(t)
	enableSecret(a)
	a.patchSettings(func(x *store.Settings) { x.SecretKeys, x.SecretDefaultKeyID = nil, "" })
	return a, tt
}

// 信7：没有密钥时页顶直接添加；解不开的卡片里添加，加完自动解。
func TestSecretKeyForm(t *testing.T) {
	a, tt := secretApp(t)
	tt.Frame()
	flowShot(t, tt, "sec-first")
	if !tt.HasText("和对方约一个暗号") || tt.HasText("加密复制") {
		t.Fatalf("%v", tt.Texts())
	}
	if err := tt.Click("添加"); err != nil || a.hudKind != "warn" || a.hudText != "密钥不能为空" {
		t.Fatal(err, a.hudKind, a.hudText)
	}
	env, _ := secretcodec.Seal("密码改了", "月亮湾", secretcodec.StyleClassic)
	a.captureSecret(env, "微信")
	tt.Frame()
	if a.hudActLabel != "添加密钥" {
		t.Fatal(a.hudActLabel)
	}
	a.hudActNow()
	a.newKeyLabel, a.newKeyPass = "小王", "不对的"
	tt.Frame()
	tt.Click("添加")
	waitFor(t, func() bool { tt.Frame(); return a.secretUI.cardFor == a.secrets[0].ID && len(a.secretOpening) == 0 })
	tt.Frame()
	flowShot(t, tt, "sec-card")
	if !tt.HasText("加密复制") || !tt.HasText("取消") {
		t.Fatalf("加了一把但解不开：页顶换成输入框，卡片里接着添加 %v", tt.Texts())
	}
	a.newKeyLabel, a.newKeyPass = "小李", "月亮湾"
	tt.Frame()
	tt.Click("添加")
	waitFor(t, func() bool { tt.Advance(20 * time.Millisecond); tt.Frame(); return tt.HasText("密码改了") })
	if a.secretUI.cardFor != "" || a.secrets[0].KeyLabel != "小李" {
		t.Fatalf("%q %+v", a.secretUI.cardFor, a.secrets[0])
	}
}

// 信3：菜单里查看、复制、改名、设默认；按住才露出明文；改名后卡片跟着变。
func TestSecretKeyMenu(t *testing.T) {
	a, _ := secretApp(t)
	a.patchSettings(func(x *store.Settings) {
		x.SecretKeys = []store.SecretKey{{ID: "k1", Label: "小王", Passphrase: "月亮湾", CreatedAt: time.Now()}, {ID: "k2", Label: "小李", Passphrase: "海边", CreatedAt: time.Now()}}
		x.SecretDefaultKeyID = "k1"
	})
	set := ui.NewTester(a.settingsView, 1040, 800)
	a.setJump = "秘文"
	set.Frame()
	set.Frame()
	menu := func(name, item string) {
		t.Helper()
		if err := set.Click(name + "：更多"); err != nil {
			t.Fatalf("%v %v", err, set.Texts())
		}
		if err := set.ChooseMenuItem(item); err != nil {
			t.Fatalf("%v %v", err, set.Menu())
		}
		set.Frame()
		set.Advance(400 * time.Millisecond)
		set.Frame()
	}
	menu("小王", "显示密钥")
	flowShot(t, set, "sec-keys")
	if set.HasText("月亮湾") {
		t.Fatal("默认遮住")
	}
	r, _ := set.Find("按住查看")
	set.Move(r.X+r.W/2, r.Y+r.H/2)
	set.Press(r.X+r.W/2, r.Y+r.H/2)
	set.Frame()
	if !set.HasText("月亮湾") {
		t.Fatalf("按住应显示 %v", set.Texts())
	}
	set.Release(r.X+r.W/2, r.Y+r.H/2)
	set.Frame()
	if set.HasText("月亮湾") {
		t.Fatal("松开应遮回")
	}
	menu("小王", "改名称和备注")
	a.secretUI.label, a.secretUI.note = "小王（新）", "三楼"
	set.Frame()
	flowShot(t, set, "sec-edit")
	set.Click("保存")
	set.Frame()
	if key := a.store.Settings().SecretKeys[0]; key.Label != "小王（新）" || key.Note != "三楼" || key.Passphrase != "月亮湾" {
		t.Fatalf("%+v", key)
	}
	menu("小李", "设为默认")
	if a.store.Settings().SecretDefaultKeyID != "k2" {
		t.Fatal("设默认")
	}
}

// 设10：换触发键后，提示里不再写 ⇧ Shift；搜不到不写「还没有」；恢复点不露内部标签。
func TestTriggerKeyWording(t *testing.T) {
	a, tt := secretApp(t)
	a.patchSettings(func(x *store.Settings) { x.TriggerModifier = "option" })
	if k := a.settingsShortcuts()[0].key; k != "⌥⌥ Option" {
		t.Fatal(k)
	}
	tt.Frame()
	if !tt.HasText("选中对方发来的密文，连按两次 ⌥ Option") || strings.Contains(strings.Join(tt.Texts(), ""), "⇧ Shift") {
		t.Fatalf("%v", tt.Texts())
	}
	a.query = "找不到"
	if title, _ := a.secretsEmpty(); title != "没有匹配的秘文" {
		t.Fatal(title)
	}
	for tag, want := range map[string]string{"pre-merge": "并入前", "pre-tauri-import": "从旧版导入前", "launch": "启动时"} {
		if s := recoveryLabel("/x/pre-launch-1700000000000-" + tag + ".bak", time.Now()); !strings.HasSuffix(s, " · "+want) {
			t.Fatal(s)
		}
	}
}
