package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/proptest"
	"github.com/toskr/native/internal/store"
)

// 2026-12-05 修过的 bug 各配一条属性测试（其余在 internal/store、core、linkmeta 的 prop_test.go）：
// 随机生成大量输入，断言修复后应恒成立的性质。重放见 internal/proptest。

var propWords = []string{"会议室换成 3F", "下午的评审", "记得演示新列表", "hello", "world", "发布前再走一遍", "第二行", "OK", "明早九点站会", "图片说明", "(1)", "—"}

// propNoise：不含密钥的随机文字，至少 minLen 字节。
func propNoise(r *rand.Rand, minLen int) string {
	var b strings.Builder
	for b.Len() < minLen || b.Len() == 0 {
		if b.Len() > 0 {
			b.WriteString([]string{" ", "\n", "，"}[r.IntN(3)])
		}
		b.WriteString(propWords[r.IntN(len(propWords))])
	}
	return b.String()
}

// propLen：多数短文本，一成超过行上打码的扫描上限（secretScanMax），最长 300KB。
func propLen(r *rand.Rand) int {
	if r.IntN(10) == 0 {
		return secretScanMax + 1 + r.IntN(300_000)
	}
	return r.IntN(2000)
}

// propSecret：随机一种凭据（运行时拼接，仓库文本里不留连续可扫描的模式）。urlSafe 只给能嵌进链接的。
func propSecret(r *rand.Rand, urlSafe bool) string {
	gens := []func() string{
		func() string { return "sk-" + "ant-" + proptest.Str(r, 24+r.IntN(20), proptest.Alnum) },
		func() string { return "AK" + "IA" + proptest.Str(r, 16, proptest.UpperDigits) },
		func() string { return "LT" + "AI" + proptest.Str(r, 20, proptest.Alnum) },
		func() string { return "sk-" + "proj-" + proptest.Str(r, 30, proptest.Alnum) },
	}
	if !urlSafe {
		gens = append(gens,
			func() string { return "Authorization: Bearer " + proptest.Str(r, 20+r.IntN(20), proptest.Alnum) },
			func() string {
				return "postgres" + "://admin:" + proptest.Str(r, 12, proptest.Alnum) + "@db.example.org:5432/app"
			},
			func() string { return "DB_PASSWORD=" + proptest.Str(r, 16, proptest.Alnum) },
		)
	}
	s := gens[r.IntN(len(gens))]()
	return s
}

// 性质：含密钥的剪贴一律按短保留倒计时——不管模糊与否、是不是链接、多长、隐私检查总开关开没开；不含密钥的一律不倒计时。
// （修前：复用行上打码的跳过条件，模糊 / 链接 / 超过 20000 字节 / 总开关关闭时都不删）
func TestPropSecretTTLWhateverMasking(t *testing.T) {
	a, _ := testApp(t)
	now := time.Now().Add(time.Minute)
	a.clock = func() time.Time { return now }
	proptest.Check(t, 120, func(t *testing.T, r *rand.Rand) {
		off := r.IntN(2) == 0
		a.patchSettings(func(x *store.Settings) { x.FirewallOff = off })
		link := r.IntN(3) == 0
		sec := propSecret(r, link)
		if !heldSecret(store.Note{Text: sec}, core.Rules{}) {
			t.Fatalf("生成器产出的不算密钥：%q", sec)
		}
		var n store.Note
		if link {
			u := "https://api.example.org/" + proptest.Str(r, 6, proptest.Lower) + "?key=" + sec
			n = store.Note{Kind: "link", Text: u, URL: u}
		} else {
			n = store.Note{Text: propNoise(r, propLen(r)) + "\n" + sec + "\n" + propNoise(r, r.IntN(200))}
		}
		n.Blur = r.IntN(2) == 0
		n.Section, n.CreatedAt = store.SectionClipboard, now
		got, _, err := a.store.Add(n)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := a.secretDeadline(got); !ok {
			t.Fatalf("含密钥应倒计时：模糊=%v 链接=%v 总开关关=%v 长度=%d", n.Blur, link, off, len(n.Text))
		}
		plain, _, _ := a.store.Add(store.Note{Section: store.SectionClipboard, Text: propNoise(r, propLen(r)), Blur: n.Blur, CreatedAt: now})
		if _, ok := a.secretDeadline(plain); ok {
			t.Fatalf("不含密钥的不该倒计时：%.80q", plain.Text)
		}
	})
}

// 性质：任意复制序列之后，含密钥的条目都没被自动置顶；普通内容「10 秒内连续复制两次」才置顶（按模型逐条核对）。
// （修前：含密钥的连续复制两次也自动置顶，置顶的不按短保留删，密钥永久留下）
func TestPropDoubleCopyNeverPinsSecrets(t *testing.T) {
	proptest.Check(t, 30, func(t *testing.T, r *rand.Rand) {
		a, _ := testApp(t)
		now := time.Now().Add(time.Minute)
		a.clock = func() time.Time { return now }
		pool := []string{"会议 " + proptest.Str(r, 6, proptest.Lower), "评审 " + proptest.Str(r, 6, proptest.Lower), "export " + propSecret(r, true), "token 在这：" + propSecret(r, true)}
		secret := map[string]bool{pool[2]: true, pool[3]: true}
		want := map[string]bool{}
		prev, prevAt := "", time.Time{}
		for range 14 {
			txt := pool[r.IntN(len(pool))]
			now = now.Add(time.Duration(r.IntN(15_000)) * time.Millisecond)
			if _, err := a.addClip(core.ClipEvent{Text: txt, Source: macos.FrontApp{Name: "终端"}}); err != nil {
				t.Fatal(err)
			}
			if txt == prev && now.Sub(prevAt) <= 10*time.Second && !secret[txt] {
				want[txt] = true
			}
			prev, prevAt = txt, now
		}
		for _, txt := range pool {
			if n := noteByText(a, txt); n.ID != "" && n.Kept != want[txt] {
				t.Fatalf("%.30q 置顶=%v，应为 %v（含密钥=%v）", txt, n.Kept, want[txt], secret[txt])
			}
		}
	})
}

// 性质：剪贴协程写「上一次复制」、主线程画行时读，二者并发不构成数据竞争。只在 go test -race 下有判别力。
// （修前：lastClipID / lastClipAt 两边都不加锁）
func TestPropLastClipConcurrent(t *testing.T) {
	a, _ := testApp(t)
	proptest.Check(t, 4, func(t *testing.T, r *rand.Rand) {
		texts := make([]string, 10)
		for i := range texts {
			texts[i] = fmt.Sprintf("并发复制 %d %s", i, proptest.Str(r, 8, proptest.Lower))
		}
		done := make(chan struct{})
		go func() {
			defer close(done)
			for _, s := range texts {
				a.addClip(core.ClipEvent{Text: s, Source: macos.FrontApp{Name: "终端"}})
			}
		}()
		for {
			select {
			case <-done:
				return
			default:
				a.justCaptured(store.Note{ID: "x"})
			}
		}
	})
}

// 性质：采集中任意复制序列之后，「含密钥的条目」不是「按保留时长」档时，置顶的采集卡里不含任何一段密钥，
// 每段密钥都单独成一条、不置顶、在倒计时；普通段全部进采集卡。
// （修前：密钥并进建出即置顶的采集卡，永久保留）
func TestPropCollectNeverPinsSecrets(t *testing.T) {
	proptest.Check(t, 30, func(t *testing.T, r *rand.Rand) {
		a, _ := testApp(t)
		mode := []string{"", "once"}[r.IntN(2)]
		a.patchSettings(func(x *store.Settings) { x.ClipSecretTTL = mode })
		a.startCollect()
		var secrets []string
		plain := 0
		for i := range 2 + r.IntN(8) {
			if r.IntN(3) == 0 {
				s := fmt.Sprintf("第 %d 段 %s", i, propSecret(r, false))
				secrets = append(secrets, s)
				a.addClip(core.ClipEvent{Text: s, Source: macos.FrontApp{Name: "终端"}})
			} else {
				plain++
				a.addClip(core.ClipEvent{Text: fmt.Sprintf("第 %d 段 %s", i, propNoise(r, 10)), Source: macos.FrontApp{Name: "Safari"}})
			}
		}
		_, id, cnt := a.collect.snapshot()
		if cnt != plain {
			t.Fatalf("采集卡应收 %d 段普通内容，收了 %d 段（模式 %q）", plain, cnt, mode)
		}
		card, _ := a.store.Note(id)
		for _, s := range secrets {
			if card.ID != "" && strings.Contains(card.Text, s) {
				t.Fatalf("置顶的采集卡里有密钥段（模式 %q）", mode)
			}
			n := noteByText(a, s)
			if _, ok := a.secretDeadline(n); n.ID == "" || n.Kept || !ok {
				t.Fatalf("密钥段应单独成条、不置顶、倒计时：%+v（模式 %q）", n, mode)
			}
		}
		a.stopCollect()
	})
}

// 性质：发出去的卡（主图 / 附件 / 图文块随机组合）只要有一张图读不出，就一段都不粘贴、不标已发送、给 warn 气泡；全读得出就照常发。
// （修前：读不出的图静默跳过，只发文字，卡片照样标成已发送）
func TestPropSendNeverDropsImagesSilently(t *testing.T) {
	proptest.Check(t, 15, func(t *testing.T, r *rand.Rand) {
		a, _ := testApp(t)
		sys := &stepSys{}
		a.sys = sys
		fs := addColorImages(t, a, 1+r.IntN(3))
		n := store.Note{Section: store.SectionInbox, Text: "带图的卡 " + proptest.Str(r, 6, proptest.Lower), ImageFile: fs[0], Attachments: fs[1:]}
		if r.IntN(2) == 0 {
			n.ImageFile, n.Attachments = "", nil
			for _, f := range fs {
				n.Blocks = append(n.Blocks, store.ContentBlock{Type: "text", Text: "说明"}, store.ContentBlock{Type: "image", File: f})
			}
			n.Text = store.TextFromBlocks(n.Blocks)
		}
		added, _, err := a.store.Add(n)
		if err != nil {
			t.Fatal(err)
		}
		lost := 0
		for _, f := range fs {
			if r.IntN(3) == 0 {
				os.Remove(filepath.Join(a.store.Dir(), "media", f))
				lost++
			}
		}
		a.target = macos.FrontApp{PID: 42, Name: "Cursor"}
		a.patchSettings(func(x *store.Settings) { x.FirewallOff = true })
		a.deliver([]store.Note{added}, false, "")
		if lost == 0 {
			waitFor(t, func() bool { return slices.Contains(sys.got(), "IMG") })
			return
		}
		core.WaitIdle()
		if got := sys.got(); len(got) != 0 {
			t.Fatalf("%d 张图读不出却粘贴了 %v", lost, got)
		}
		if m := mustNote(t, a, added.ID); !m.SentAt.IsZero() {
			t.Fatal("没发出去不能标已发送")
		}
		if a.hudKind != "warn" || !strings.Contains(a.hudText, "读不出") {
			t.Fatalf("应给 warn 气泡：%s %q", a.hudKind, a.hudText)
		}
	})
}

// flakySys：目标先在前台 okReads 次（Frontmost 读数），之后前台换成别的应用——0 次即切不过去，几次即粘到一半焦点漂走。
type flakySys struct {
	recSys
	okReads, reads int
}

func (f *flakySys) Frontmost() (macos.FrontApp, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reads++
	if f.reads <= f.okReads {
		return macos.FrontApp{PID: 42}, true
	}
	return macos.FrontApp{PID: 7}, true
}
func (f *flakySys) Activate(int32) bool { return true }

// sinceMarker：诊断环里 marker 之后（更新）的消息。
func sinceMarker(marker string) []string {
	var out []string
	for _, e := range diag.Recent(200) {
		if e.Msg == marker {
			return out
		}
		out = append(out, e.Msg)
	}
	return out
}

// 性质：发送前藏了面板、最后没发出去（切不到目标 / 粘到一半焦点漂走）时面板唤回，目标不变；
// 发出去了，或面板本就留着（钉住 / 发后保留 / 演练）时不唤回。
// （修前：失败只出 warn 气泡，面板一直藏着，用户得重新双击呼出、重新选卡）
func TestPropFailedSendRevealsPanel(t *testing.T) {
	proptest.Check(t, 40, func(t *testing.T, r *rand.Rand) {
		a, _ := testApp(t)
		ok := []int{0, 1, 2, 3, 1000}[r.IntN(5)]
		a.sys = &flakySys{okReads: ok}
		a.target = macos.FrontApp{PID: 42, Name: "Cursor", BundleID: "com.example.cursor"}
		a.patchSettings(func(x *store.Settings) { x.FirewallOff = true })
		a.pinned = r.IntN(4) == 0
		keep := r.IntN(4) == 0
		if keep {
			a.sendKeep = &keep
		}
		a.pfRehearsal = r.IntN(4) == 0
		hid := !a.pinned && !keep && !a.pfRehearsal
		n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "失败唤回 " + proptest.Str(r, 8, proptest.Lower)})
		marker := "prop-marker " + proptest.Str(r, 12, proptest.Alnum)
		diag.Push("%s", marker)
		a.deliver([]store.Note{n}, false, "")
		deliverSettled(t, a)
		failed := mustNote(t, a, n.ID).SentAt.IsZero()
		revealed := slices.Contains(sinceMarker(marker), "发送: 失败，面板已唤回")
		if revealed != (failed && hid) {
			t.Fatalf("唤回=%v，应为 %v（失败=%v 藏了面板=%v 前台读数=%d）", revealed, failed && hid, failed, hid, ok)
		}
		if failed && a.hudKind != "warn" {
			t.Fatalf("失败应留 warn 气泡：%s %q", a.hudKind, a.hudText)
		}
		if a.target.PID != 42 {
			t.Fatalf("唤回不能改目标：%+v", a.target)
		}
	})
}

// 性质：预检开着时源卡片的正文被改 / 卡被删，确认后一段都不粘贴、哪张都不标已发送、给 warn 气泡、预检关掉；
// 只改了不发出去的字段（标题、标签、置顶）或没改，照常发送。
// （修前：确认时发打开预检那刻的旧快照，并给已改过的卡标已发送）
func TestPropPreflightStaleSourceNotSent(t *testing.T) {
	proptest.Check(t, 40, func(t *testing.T, r *rand.Rand) {
		a, _ := testApp(t)
		sys := &stepSys{}
		a.sys = sys
		a.target = macos.FrontApp{PID: 42, Name: "Cursor"}
		var notes []store.Note
		for range 1 + r.IntN(3) {
			n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "预检源卡 " + proptest.Str(r, 8, proptest.Lower)})
			notes = append(notes, n)
		}
		a.forceCheck = true
		a.sendT(notes, "")
		if len(a.pending) == 0 {
			t.Fatal("应停在预检")
		}
		victim := notes[r.IntN(len(notes))].ID
		stale := false
		switch r.IntN(5) {
		case 0:
			a.store.Update(victim, "改过的正文 "+proptest.Str(r, 6, proptest.Lower))
			stale = true
		case 1:
			a.store.Delete(victim)
			stale = true
		case 2:
			a.store.SetTitle(victim, "新标题")
		case 3:
			a.store.SetTags(victim, []string{"标签"})
		case 4:
			a.store.SetKept(victim, true)
		}
		a.pfSubmit()
		if !stale {
			waitFor(t, func() bool { return len(sys.got()) == 1 })
			deliverSettled(t, a)
			return
		}
		core.WaitIdle()
		deliverSettled(t, a)
		if got := sys.got(); len(got) != 0 {
			t.Fatalf("源卡已改却粘贴了 %v", got)
		}
		for _, n := range notes {
			if m, ok := a.store.Note(n.ID); ok && !m.SentAt.IsZero() {
				t.Fatalf("没发出去不能标已发送：%s", n.ID)
			}
		}
		if len(a.pending) != 0 || a.hudKind != "warn" || !strings.Contains(a.hudText, "被改过") {
			t.Fatalf("应关预检并给 warn 气泡：pending=%d %s %q", len(a.pending), a.hudKind, a.hudText)
		}
	})
}

// copySys：userCopied 时，粘贴后到还原前用户又复制了一次（剪贴板变更计数比最后一次自写多 1）。
type copySys struct {
	stepSys
	userCopied          bool
	copiedDuringRestore bool
}

// Sleep：还原前那 1.5s 真等一小会儿，保持正式版的先后（先收尾出「已发送」，再还原）；其余间隔照旧不等。
func (c *copySys) Sleep(d time.Duration) {
	if d >= time.Second {
		time.Sleep(20 * time.Millisecond)
		c.mu.Lock()
		c.copiedDuringRestore = true
		c.mu.Unlock()
	}
}

func (c *copySys) ChangeCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.userCopied && c.copiedDuringRestore {
		return len(c.writes) + 1
	}
	return len(c.writes)
}

// 性质：发送期间用户复制了新内容 ⇔ 剪贴板不还原并给 info 气泡说明；没复制就还原、气泡留「已发送」。
// （修前：不还原只记进使用概览，用户不知道原剪贴板丢了）
func TestPropClipRestoreSkipTold(t *testing.T) {
	proptest.Check(t, 30, func(t *testing.T, r *rand.Rand) {
		a, _ := testApp(t)
		sys := &copySys{userCopied: r.IntN(2) == 0}
		a.sys = sys
		a.target = macos.FrontApp{PID: 42, Name: "Cursor"}
		a.patchSettings(func(x *store.Settings) { x.FirewallOff = true })
		n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "还原提示 " + proptest.Str(r, 8, proptest.Lower)})
		sys.front = 42
		a.deliver([]store.Note{n}, false, "")
		deliverSettled(t, a)
		core.WaitIdle()
		a.drainUpdates()
		told := a.hudKind == "info" && strings.Contains(a.hudText, "没有还原")
		if told != sys.userCopied {
			t.Fatalf("用户复制了=%v，气泡 %s %q", sys.userCopied, a.hudKind, a.hudText)
		}
		if !sys.userCopied && a.hudKind != "sent" {
			t.Fatalf("没复制时应留「已发送」：%s %q", a.hudKind, a.hudText)
		}
	})
}

// 性质：一次投递收尾前，再触发任意多次发送（Pin 时连点、快捷键连按）都只投递一次；收尾之后再发照常投递。
// （修前：deliver 不查在途，第二次在剪贴板锁上排队，约 1.5 秒后又粘一遍）
func TestPropDeliverOnceWhileInFlight(t *testing.T) {
	proptest.Check(t, 15, func(t *testing.T, r *rand.Rand) {
		a, _ := testApp(t)
		sys := &stepSys{}
		a.sys = sys
		a.target = macos.FrontApp{PID: 42, Name: "Cursor"}
		a.patchSettings(func(x *store.Settings) { x.FirewallOff = true })
		n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "连点发送 " + proptest.Str(r, 8, proptest.Lower)})
		k := 2 + r.IntN(5)
		for range k {
			a.deliver([]store.Note{n}, false, "")
		}
		waitFor(t, func() bool { return len(sys.got()) >= 1 })
		core.WaitIdle()
		if got := sys.got(); len(got) != 1 {
			t.Fatalf("连续触发 %d 次应只投递一次：%v", k, got)
		}
		deliverSettled(t, a) // 收尾（正式版由主线程执行）
		a.deliver([]store.Note{n}, false, "")
		waitFor(t, func() bool { return len(sys.got()) >= 2 })
	})
}
