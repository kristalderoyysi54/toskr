package store

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/toskr/native/internal/secretcodec"
)

func encImg(t *testing.T, jpg bool, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 6))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, 255
	}
	var buf bytes.Buffer
	if jpg {
		_ = jpeg.Encode(&buf, img, nil)
	} else {
		_ = png.Encode(&buf, img)
	}
	return buf.Bytes()
}

// 用合成的 Tauri 数据目录（自造密钥加密）验证：分组 / 笔记 / 图片 / 秘文 / 任务 / 账单 / 设置映射，合成数据清理，恢复点。
func TestImportTauri(t *testing.T) {
	tkey := bytes.Repeat([]byte{7}, 32)
	tdir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(tdir, "media"), 0o700)
	seal := func(p Purpose, b []byte) []byte {
		out, err := Seal(tkey, p, b)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	_ = os.WriteFile(filepath.Join(tdir, "media", "img-a.png"), seal(PurposeMedia, encImg(t, false, color.RGBA{255, 0, 0, 255})), 0o600)
	_ = os.WriteFile(filepath.Join(tdir, "media", "img-b.jpg"), seal(PurposeMedia, encImg(t, true, color.RGBA{0, 0, 255, 255})), 0o600)
	state := map[string]any{
		"sections": []any{
			map[string]any{"id": "inbox", "name": "收件箱"},
			map[string]any{"id": "s1", "name": "提示词库", "color": "#3b82f6", "keepAfterSend": true},
			map[string]any{"id": "clipboard", "name": "剪贴板"},
			map[string]any{"id": "secret", "name": "秘文"},
		},
		"notes": []any{
			map[string]any{"id": "n1", "text": "写周报的提示词", "sectionId": "s1", "done": false, "createdAt": 1790000000000, "title": "周报", "blur": true, "tags": []string{"工作"}, "sourceApp": "Safari"},
			map[string]any{"id": "n2", "kind": "image", "text": "图片", "imageFile": "img-a.png", "attachments": []string{"img-b.jpg", "img-gone.png"}, "imageW": 8, "imageH": 6, "sectionId": "inbox", "createdAt": 1790000001000},
			map[string]any{"id": "n3", "kind": "secret", "text": "密文……", "sectionId": "secret", "createdAt": 1790000002000, "secretMeta": map[string]any{"keyId": "k1", "keyLabel": "小明", "direction": "out"}},
			map[string]any{"id": "n4", "text": "剪贴的", "sectionId": "clipboard", "keep": true, "createdAt": 1790000003000},
		},
		"tasks": []any{
			map[string]any{"id": "t1", "text": "交房租", "status": "doing", "priority": "high", "dueAt": 1790100000000, "createdAt": 1790000000000, "remindedAt": nil, "recurrence": map[string]any{"freq": "monthly"}, "checklist": []any{map[string]any{"id": "c1", "text": "转账", "done": true}}},
			map[string]any{"id": "t2", "text": "灵感", "status": "todo", "priority": "none", "dueAt": nil, "createdAt": 1790000000000, "remindedAt": nil, "kind": "spark"},
			map[string]any{"id": "t3", "text": "闰日纪念", "status": "todo", "priority": "none", "dueAt": time.Date(2027, 2, 28, 9, 0, 0, 0, time.Local).UnixMilli(), "createdAt": 1790000000000,
				"recurrence": map[string]any{"freq": "yearly", "yearlyAnchor": map[string]any{"month": 1, "day": 29}}},
		},
		"taskSections": []any{map[string]any{"id": "task-inbox", "name": "收集箱"}, map[string]any{"id": "ts1", "name": "家务"}},
		"bills": []any{map[string]any{"id": "b1", "kind": "subscription", "name": "视频会员", "amount": 25, "cycle": "monthly", "nextDueAt": 1790200000000, "status": "active",
			"reminderOffsets": []int{1}, "remindedFor": map[string]any{"dueAt": 1790200000000, "offsets": []int{1}}, "fallbackColor": "#ef4444", "createdAt": 1789000000000,
			"history": []any{map[string]any{"id": "h", "periodDueAt": 1787600000000, "amount": 25, "paidAt": 1787600000000, "method": "auto"}}}},
		"settings": map[string]any{"colorScheme": "paper", "hotkeyModifier": "control", "hotkeyGapMs": 400, "currencySymbol": "¥", "secretEnabled": true, "subscriptionsEnabled": true,
			"secretKeys":   []any{map[string]any{"id": "k1", "label": "小明", "passphrase": "暗号", "createdAtMs": 1789000000000, "updatedAtMs": 1789000000000}},
			"promptGroups": []any{map[string]any{"id": "general", "name": "通用", "order": 0}, map[string]any{"id": "g2", "name": "写作", "order": 1}},
			"targetProfiles": []any{map[string]any{"id": "default-safe", "name": "稳妥发送", "bundleIds": []string{}, "promptGroupId": "general", "defaultFormat": "plain", "defaultMarkdownMode": "preserve", "enterPolicy": "never", "privacyPolicy": "requireRedaction", "keepPanel": false},
				map[string]any{"id": "p-ai", "name": "AI 对话", "bundleIds": []string{"com.openai.chat"}, "promptGroupId": "g2", "defaultFormat": "plain", "defaultMarkdownMode": "strip", "enterPolicy": "confirm", "privacyPolicy": "confirmRaw", "keepPanel": true}},
			"defaultTargetProfileId": "p-ai",
			"promptSnippets":         []any{map[string]any{"id": "s1", "label": "翻译", "text": "翻译：{内容}", "groupId": "g2", "isCommon": true}}},
	}
	// 与真实文件同形：持久化「袋子」，zustand 的 {state, version} 以 JSON 字符串存在 toskr 键下
	inner, _ := json.Marshal(map[string]any{"state": state, "version": 27})
	raw, _ := json.Marshal(map[string]string{"toskr": string(inner)})
	_ = os.WriteFile(filepath.Join(tdir, "toskr-data.json"), seal(PurposeData, raw), 0o600)
	// 最近发送：明文 JSONL 事件流；d1 发出并有回复，d2 失败，d3 只开过预检（不导入），坏行跳过
	activity := strings.Join([]string{
		`{"deliveryId":"d1","eventType":"draftCreated","timestampMs":1789000000000,"sourceItemIds":["n1"],"targetBundleId":"com.openai.chat","targetAppName":"ChatGPT","profileId":"p-ai"}`,
		`{"deliveryId":"d1","eventType":"sendSent","timestampMs":1789000001000,"sourceItemIds":["n1"],"targetBundleId":"com.openai.chat","targetAppName":"ChatGPT","profileId":"p-ai","textCharCount":12,"imageCount":0,"redactionCount":2}`,
		`{"deliveryId":"d1","eventType":"resultCaptured","timestampMs":1789000060000,"resultNoteId":"n2","profileId":"p-ai"}`,
		`{"deliveryId":"d2","eventType":"sendFailed","timestampMs":1789000100000,"targetAppName":"Cursor","profileId":"default-safe","reasonCode":"target_exited"}`,
		`{"deliveryId":"d3","eventType":"preflightOpened","timestampMs":1789000200000}`,
		`坏行`,
	}, "\n")
	_ = os.WriteFile(filepath.Join(tdir, "toskr-delivery-activity.jsonl"), []byte(activity), 0o600)

	s, err := OpenDir(t.TempDir(), bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	_, _, _ = s.Add(Note{Section: SectionInbox, Text: "合成", SourceApp: "Seed"})
	_, _, _ = s.Add(Note{Section: SectionInbox, Text: "本机自己的"})
	_ = s.Flush()

	if _, err := s.ImportTauri(tdir, bytes.Repeat([]byte{9}, 32)); err == nil {
		t.Fatal("错误密钥应报错")
	}
	rep, err := s.ImportTauri(tdir, tkey)
	if err != nil {
		t.Fatal(err)
	}
	if ds := s.Deliveries(); rep.Deliveries != 2 || len(ds) != 2 || ds[0].ID != "d2" || ds[0].Status != "failed" || ds[0].Err != "target_exited" ||
		ds[1].Status != "sent" || ds[1].ResultNoteID != "n2" || ds[1].Redactions != 2 || ds[1].TextChars != 12 || ds[1].Profile != "AI 对话" || ds[1].TargetName != "ChatGPT" {
		t.Fatalf("发送记录 %d %+v", rep.Deliveries, s.Deliveries())
	}
	if rep.Notes != 3 || rep.Secrets != 1 || rep.Tasks != 3 || rep.Bills != 1 || rep.SeedRemoved != 1 || rep.Media != 2 || rep.MediaMissing != 1 || rep.Recovery == "" {
		t.Fatalf("报告 %+v", rep)
	}
	secs := s.Sections()
	if len(secs) != 3 || secs[1].ID != "s1" || secs[1].Color != "#3b82f6" || !secs[1].KeepAfterSend || secs[2].ID != SectionClipboard {
		t.Fatalf("分组 %+v", secs)
	}
	n1, _ := s.Note("n1")
	if n1.Section != "s1" || n1.Title != "周报" || !n1.Blur || n1.Tags[0] != "工作" || n1.CreatedAt.UnixMilli() != 1790000000000 {
		t.Fatalf("n1 %+v", n1)
	}
	n2, _ := s.Note("n2")
	if n2.ImageFile == "" || len(n2.Attachments) != 1 {
		t.Fatalf("n2 %+v", n2)
	}
	for _, f := range n2.MediaFiles() {
		b, err := s.LoadImage(f)
		if err != nil || !bytes.HasPrefix(b, []byte("\x89PNG")) {
			t.Fatalf("媒体 %s %v", f, err)
		}
	}
	if n4, _ := s.Note("n4"); !n4.Kept || n4.Section != SectionClipboard {
		t.Fatalf("n4 %+v", n4)
	}
	if sec := s.Secrets(); len(sec) != 1 || sec[0].KeyID != "k1" || sec[0].Direction != "out" {
		t.Fatalf("秘文 %+v", sec)
	}
	var t1 Task
	for _, x := range s.Tasks() {
		if x.ID == "t1" {
			t1 = x
		}
	}
	if t1.Status != "doing" || t1.Recurrence != "monthly" || t1.DueAt.UnixMilli() != 1790100000000 || len(t1.Checklist) != 1 {
		t.Fatalf("任务 %+v", t1)
	}
	if next, _ := s.CompleteTask("t3", true, time.Date(2027, 2, 28, 9, 0, 0, 0, time.Local)); !next.DueAt.Equal(time.Date(2028, 2, 29, 9, 0, 0, 0, time.Local)) {
		t.Fatalf("旧版每年 2/29 的原定日应带过来，下个闰年回到 2/29：%v", next.DueAt)
	}
	if b := s.Bills(); len(b) != 1 || b[0].Amount != 25 || len(b[0].Reminded) != 1 || len(b[0].History) != 1 || b[0].FallbackColor != "#ef4444" {
		t.Fatalf("账单 %+v", b)
	}
	st := s.Settings()
	if st.ColorScheme != "paper" || st.TriggerModifier != "control" || st.TriggerGapMs != 400 || !st.SecretEnabled || len(st.SecretKeys) != 1 {
		t.Fatalf("设置 %+v", st)
	}
	if g, ps, def := st.ProfileConfig(); len(g) != 2 || len(ps) != 2 || def != "p-ai" || ps[1].OutputMode() != "strip-markdown" || !ps[1].KeepPanel {
		t.Fatalf("发送方案应整组导入 %+v %+v %q", g, ps, def)
	}
	if len(st.PromptSnippets) != 1 || st.PromptSnippets[0].Label != "翻译" || !st.PromptSnippets[0].IsCommon {
		t.Fatalf("模板应导入 %+v", st.PromptSnippets)
	}
	if _, ok := s.Note(func() string {
		for _, n := range s.Notes() {
			if n.Text == "本机自己的" {
				return n.ID
			}
		}
		return ""
	}()); !ok {
		t.Fatal("本机自有数据应保留")
	}
	if s.GCMedia() != 0 {
		t.Fatal("附件媒体不应被 GC")
	}
	// 再导一次：同 ID 覆盖，不重复
	if _, err := s.ImportTauri(tdir, tkey); err != nil || len(s.Notes()) != 4 {
		t.Fatalf("重复导入 %d %v", len(s.Notes()), err)
	}
}

// 格式：袋子 toskr 优先、旧名 copper 兜底、直接 {state} 兼容；认不出 / 全空时报错，且导入不动本机数据（合成数据不清）。
func TestParseTauriDocAndEmptyGuard(t *testing.T) {
	inner := `{"state":{"notes":[{"id":"n1","text":"甲","sectionId":"inbox"}]},"version":27}`
	for name, doc := range map[string]string{
		"toskr":  `{"toskr":` + strconvQuote(inner) + `}`,
		"copper": `{"copper":` + strconvQuote(inner) + `}`,
		"direct": inner,
	} {
		st, err := parseTauriDoc([]byte(doc))
		if err != nil || len(st.Notes) != 1 || st.Notes[0].Text != "甲" {
			t.Errorf("%s：%v %+v", name, err, st)
		}
	}
	if _, err := parseTauriDoc([]byte(`{"other":"x"}`)); err != ErrTauriEmpty {
		t.Fatalf("认不出应报空 %v", err)
	}
	if _, err := parseTauriDoc([]byte(`{"toskr":{"state":{}}}`)); err == nil {
		t.Fatal("toskr 值不是字符串应报错")
	}

	tdir := t.TempDir()
	_ = os.WriteFile(filepath.Join(tdir, "toskr-data.json"), []byte(`{"unknown":"{}"}`), 0o600)
	s, err := OpenDir(t.TempDir(), bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	_, _, _ = s.Add(Note{Section: SectionInbox, Text: "合成", SourceApp: "Seed"})
	if _, err := s.ImportTauri(tdir, nil); err != ErrTauriEmpty {
		t.Fatalf("应拒绝空导入 %v", err)
	}
	if len(s.Notes()) != 1 {
		t.Fatal("空导入不得清掉本机数据")
	}
}

func strconvQuote(s string) string { b, _ := json.Marshal(s); return string(b) }

// 正文为空、内容只在内容块里的笔记也要导入；导入后的大量剪贴历史不会被下一次复制截断。
func TestImportTauriBlocksOnlyAndClipVolume(t *testing.T) {
	notes := []any{map[string]any{"id": "b1", "text": "", "sectionId": "inbox", "createdAt": 1790000000000,
		"contentBlocks": []any{map[string]any{"type": "text", "text": "块里的字"}}}}
	for i := 0; i < 260; i++ {
		notes = append(notes, map[string]any{"id": "c" + strconvQuote(string(rune('a' + i%26)))[1:2] + string(rune('0'+i/26)), "text": "剪", "sectionId": "clipboard", "createdAt": 1790000000000 + i})
	}
	inner, _ := json.Marshal(map[string]any{"state": map[string]any{"notes": notes}, "version": 27})
	raw, _ := json.Marshal(map[string]string{"toskr": string(inner)})
	tdir := t.TempDir()
	_ = os.WriteFile(filepath.Join(tdir, "toskr-data.json"), raw, 0o600)
	s, err := OpenDir(t.TempDir(), bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ImportTauri(tdir, nil); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Note("b1"); !ok {
		t.Fatal("只有内容块的笔记应导入")
	}
	_, _, _ = s.Add(Note{Section: SectionClipboard, Text: "新复制"})
	if got := len(s.Section(SectionClipboard)); got != 261 {
		t.Fatalf("剪贴历史应全部保留，实为 %d", got)
	}
}

func TestTauriScreenshotSettings(t *testing.T) {
	f, tr := false, true
	got := applyTauriSettings(Settings{}, tauriSettings{ScreenshotEnabled: &f, ScreenshotHideSelf: &tr})
	if !got.ScreenshotOff || !got.ShotHideSelf {
		t.Fatalf("%+v", got)
	}
}

// 导入后核对：逐条回读无不一致；空卡计入「空卡未导」，原生版自己的笔记计入「仅本机」，按分组名统计条数。
func TestImportTauriCheck(t *testing.T) {
	notes := []any{
		map[string]any{"id": "n1", "text": "甲", "sectionId": "s1", "keep": true, "tags": []string{"a"}, "title": "T", "createdAt": 1790000000000},
		map[string]any{"id": "n2", "text": "乙", "sectionId": "clipboard", "done": true, "blur": true, "createdAt": 1790000000000},
		map[string]any{"id": "n3", "text": "  ", "sectionId": "inbox", "createdAt": 1790000000000},
	}
	inner, _ := json.Marshal(map[string]any{"state": map[string]any{"notes": notes,
		"sections": []any{map[string]any{"id": "s1", "name": "Bug"}}}, "version": 27})
	raw, _ := json.Marshal(map[string]string{"toskr": string(inner)})
	tdir := t.TempDir()
	_ = os.WriteFile(filepath.Join(tdir, "toskr-data.json"), raw, 0o600)
	s, _ := OpenDir(t.TempDir(), bytes.Repeat([]byte{1}, 32))
	_, _, _ = s.Add(Note{Section: SectionInbox, Text: "原生自己捕获的"})
	rep, err := s.ImportTauri(tdir, nil)
	if err != nil {
		t.Fatal(err)
	}
	c := rep.Check
	if len(c.Mismatch) != 0 || c.Skipped != 1 || c.NativeOnly != 1 || c.PerSection["Bug"] != 1 || len(c.PerSection) != 2 {
		t.Fatalf("%+v", c)
	}
	if got := c.Summary(); !strings.Contains(got, "不一致 0") || !strings.Contains(got, "Bug 1") {
		t.Fatal(got)
	}
}

// 早期秘文（无 kind、落在 secret 分组）：是信封按秘文导入，不是信封放进收件箱，导入后没有失联笔记。
func TestImportTauriLegacySecretSection(t *testing.T) {
	env, err := secretcodec.Seal("机密", "pass-phrase-1", secretcodec.NormalizeStyle(""))
	if err != nil {
		t.Fatal(err)
	}
	notes := []any{
		map[string]any{"id": "old-secret", "text": env, "sectionId": "secret", "createdAt": 1790000000000},
		map[string]any{"id": "old-plain", "text": "不是信封", "sectionId": "secret", "createdAt": 1790000000000},
	}
	inner, _ := json.Marshal(map[string]any{"state": map[string]any{"notes": notes}, "version": 27})
	raw, _ := json.Marshal(map[string]string{"toskr": string(inner)})
	tdir := t.TempDir()
	_ = os.WriteFile(filepath.Join(tdir, "toskr-data.json"), raw, 0o600)
	s, _ := OpenDir(t.TempDir(), bytes.Repeat([]byte{1}, 32))
	rep, err := s.ImportTauri(tdir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Secrets != 1 || len(rep.Check.Lost) != 0 {
		t.Fatalf("secrets=%d lost=%v", rep.Secrets, rep.Check.Lost)
	}
	if n, ok := s.Note("old-plain"); !ok || n.Section != SectionInbox {
		t.Fatalf("非信封应进收件箱 %+v", n)
	}
	if _, ok := s.Note("old-secret"); ok {
		t.Fatal("信封不应留作普通笔记")
	}
}

// 到期快捷档：Tauri 导入带上（含全删的空数组）；非法档位整组拒收保留默认。Due 语义同 presetCfgDue。
func TestDuePresets(t *testing.T) {
	var st Settings
	if len(st.Presets()) != 7 || st.Presets()[0].Minutes != 30 {
		t.Fatal("默认七档")
	}
	var ts tauriSettings
	_ = json.Unmarshal([]byte(`{"duePresets":[{"id":"a","kind":"relative","minutes":45},{"id":"b","kind":"weekday","weekday":5,"hour":18,"minute":30}]}`), &ts)
	got := applyTauriSettings(st, ts).Presets()
	if len(got) != 2 || got[0].Minutes != 45 || got[1].Weekday != 5 || got[1].Minute != 30 {
		t.Fatalf("%+v", got)
	}
	_ = json.Unmarshal([]byte(`{"duePresets":[]}`), &ts)
	if ps := applyTauriSettings(st, ts); ps.DuePresets == nil || len(ps.Presets()) != 0 {
		t.Fatal("全删了的空数组要保留")
	}
	_ = json.Unmarshal([]byte(`{"duePresets":[{"id":"x","kind":"today","hour":25,"minute":0}]}`), &ts)
	if ps := applyTauriSettings(st, ts); ps.DuePresets != nil {
		t.Fatal("非法档位不导入")
	}
	now := time.Date(2026, 11, 6, 21, 10, 30, 0, time.Local) // 周五
	for _, c := range []struct {
		p    DuePreset
		want time.Time
	}{
		{DuePreset{Kind: "relative", Minutes: 90}, time.Date(2026, 11, 6, 22, 40, 0, 0, time.Local)},
		{DuePreset{Kind: "today", Hour: 20}, time.Date(2026, 11, 6, 20, 0, 0, 0, time.Local)}, // 已过也不跳明天
		{DuePreset{Kind: "tomorrow", Hour: 9}, time.Date(2026, 11, 7, 9, 0, 0, 0, time.Local)},
		{DuePreset{Kind: "weekday", Weekday: 5, Hour: 9}, time.Date(2026, 11, 13, 9, 0, 0, 0, time.Local)}, // 「下个」排除当天
		{DuePreset{Kind: "weekday", Weekday: 1, Hour: 9}, time.Date(2026, 11, 9, 9, 0, 0, 0, time.Local)},
	} {
		if got := c.p.Due(now); !got.Equal(c.want) {
			t.Fatalf("%+v → %v，应为 %v", c.p, got, c.want)
		}
	}
}

func TestTauriOnboardingImport(t *testing.T) {
	var ts tauriSettings
	if err := json.Unmarshal([]byte(`{"welcomeTourSeen":true,"onboarding":{"captured":true,"sent":true,"done":true}}`), &ts); err != nil {
		t.Fatal(err)
	}
	got := applyTauriSettings(Settings{}, ts)
	if !got.WelcomeTourSeen || got.Onboarding.RehearsalStatus != RehearsalCompleted || !got.Onboarding.Sent {
		t.Fatalf("%+v", got.Onboarding)
	}
	// 本机已看过导览 / 已有演练进度：Tauri 的 false 与旧进度不覆盖
	mine := Settings{WelcomeTourSeen: true, Onboarding: OnboardingAfter(DefaultOnboarding(), OnboardingEvent{Type: "start"}, 1)}
	if got := applyTauriSettings(mine, tauriSettings{Onboarding: ts.Onboarding}); !got.WelcomeTourSeen || got.Onboarding.RehearsalStatus != RehearsalActive {
		t.Fatalf("%+v", got.Onboarding)
	}
}

// 两版同时开着时同一次复制各收一条：导入后去掉本机那条（以 Tauri 为准），其余本机剪贴与分组笔记不动。
func TestImportTauriDropsClipDuplicates(t *testing.T) {
	notes := []any{map[string]any{"id": "t1", "text": "同一次复制", "sectionId": "clipboard", "createdAt": 1790000000000}}
	inner, _ := json.Marshal(map[string]any{"state": map[string]any{"notes": notes}, "version": 27})
	raw, _ := json.Marshal(map[string]string{"toskr": string(inner)})
	tdir := t.TempDir()
	_ = os.WriteFile(filepath.Join(tdir, "toskr-data.json"), raw, 0o600)
	s, err := OpenDir(t.TempDir(), bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	dup, _, _ := s.Add(Note{Section: SectionClipboard, Text: "同一次复制"})
	own, _, _ := s.Add(Note{Section: SectionClipboard, Text: "本机独有"})
	inbox, _, _ := s.Add(Note{Section: SectionInbox, Text: "同一次复制"})
	rep, err := s.ImportTauri(tdir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rep.ClipDupRemoved != 1 {
		t.Fatalf("应去掉 1 条重复，得 %d", rep.ClipDupRemoved)
	}
	if _, ok := s.Note(dup.ID); ok {
		t.Fatal("本机重复的剪贴应去掉")
	}
	for _, id := range []string{"t1", own.ID, inbox.ID} {
		if _, ok := s.Note(id); !ok {
			t.Fatalf("%s 不应被删", id)
		}
	}
}

// 实机发现：本机那条剪贴置顶了、Tauri 那条没有，去重把置顶的删了。带用户操作的本机条目优先保留，核对不报缺失。
func TestImportTauriClipDupKeepsTouchedLocal(t *testing.T) {
	notes := []any{map[string]any{"id": "t1", "text": "置顶过的复制", "sectionId": "clipboard", "createdAt": 1790000000000}}
	inner, _ := json.Marshal(map[string]any{"state": map[string]any{"notes": notes}, "version": 27})
	raw, _ := json.Marshal(map[string]string{"toskr": string(inner)})
	tdir := t.TempDir()
	_ = os.WriteFile(filepath.Join(tdir, "toskr-data.json"), raw, 0o600)
	s, err := OpenDir(t.TempDir(), bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	local, _, _ := s.Add(Note{Section: SectionClipboard, Text: "置顶过的复制", Kept: true})
	for range 2 { // 重复导入结果不变
		rep, err := s.ImportTauri(tdir, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := s.Note(local.ID); !ok || !got.Kept {
			t.Fatal("置顶的本机剪贴应保留")
		}
		if _, ok := s.Note("t1"); ok {
			t.Fatal("同内容的导入条应让位")
		}
		if len(rep.Check.Mismatch) != 0 {
			t.Fatalf("让位的导入条不应报不一致：%v", rep.Check.Mismatch)
		}
	}
}
