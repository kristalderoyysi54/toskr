package store

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func open(t *testing.T) (*Store, string) {
	t.Helper()
	dir := t.TempDir()
	s, err := OpenDir(dir, key)
	if err != nil {
		t.Fatal(err)
	}
	return s, dir
}

func TestSectionsDeleteMovesNotesToInbox(t *testing.T) {
	s, _ := open(t)
	id := s.AddSection("提示词")
	secs := s.Sections()
	if len(secs) != 3 || secs[1].ID != id || secs[2].ID != SectionClipboard {
		t.Fatalf("新分组应插在剪贴板之前: %+v", secs)
	}
	n, _, _ := s.Add(Note{Section: id, Text: "a"})
	if _, ok := s.DeleteSection(SectionInbox); ok {
		t.Fatal("系统分组不可删")
	}
	if _, ok := s.DeleteSection(id); !ok {
		t.Fatal("删除失败")
	}
	if got := s.Notes()[0]; got.ID != n.ID || got.Section != SectionInbox {
		t.Fatalf("组内笔记应回收件箱: %+v", got)
	}
}

func TestMergeUnmergeAndMoveToAt(t *testing.T) {
	s, _ := open(t)
	a, _, _ := s.Add(Note{Section: SectionInbox, Text: "a"})
	b, _, _ := s.Add(Note{Section: SectionInbox, Text: "b"})
	c, _, _ := s.Add(Note{Section: SectionInbox, Text: "c"})
	merged, orig, ok := s.Merge([]string{a.ID, c.ID}, "\n", false)
	if !ok || merged.Text != "a\nc" || len(s.Notes()) != 2 {
		t.Fatalf("合并失败 %+v", s.Notes())
	}
	if err := s.Unmerge(merged, orig); err != nil || len(s.Notes()) != 3 {
		t.Fatalf("撤销合并失败 %+v", s.Notes())
	}
	other := s.AddSection("x")
	_ = s.MoveToAt(b.ID, other, 0)
	_ = s.MoveToAt(a.ID, other, 0)
	var order []string
	for _, n := range s.Notes() {
		if n.Section == other {
			order = append(order, n.Text)
		}
	}
	if strings.Join(order, "") != "ab" {
		t.Fatalf("跨组插入位置错误: %v", order)
	}
	_ = s.MoveToAt(c.ID, other, 99)
	last := s.Notes()
	if last[len(last)-1].ID != c.ID {
		t.Fatal("pos 越界应放组尾")
	}
}

func TestDoneClearAndKeepAfterSend(t *testing.T) {
	s, _ := open(t)
	n, _, _ := s.Add(Note{Section: SectionInbox, Text: "x"})
	_ = s.MarkSent([]string{n.ID}, time.Now())
	if !s.Notes()[0].Done {
		t.Fatal("发送后应标记完成")
	}
	removed := s.ClearDone(SectionInbox)
	if len(removed) != 1 || len(s.Notes()) != 0 {
		t.Fatal("清理已完成失败")
	}
	_ = s.RestoreMany(removed)
	if len(s.Notes()) != 1 {
		t.Fatal("撤销清理失败")
	}
	lib := s.AddSection("提示词库")
	sec, _ := s.section(lib)
	sec.KeepAfterSend = true
	_ = s.UpdateSection(sec)
	m, _, _ := s.Add(Note{Section: lib, Text: "模板"})
	_ = s.MarkSent([]string{m.ID}, time.Now())
	for _, x := range s.Notes() {
		if x.ID == m.ID && x.Done {
			t.Fatal("KeepAfterSend 分组发送后不应完成")
		}
	}
}

func TestPruneClipboardKeepsPinned(t *testing.T) {
	s, _ := open(t)
	old, _, _ := s.Add(Note{Section: SectionClipboard, Text: "old"})
	kept, _, _ := s.Add(Note{Section: SectionClipboard, Text: "kept"})
	_ = s.SetKept(kept.ID, true)
	now := func() int64 { return old.CreatedAt.Unix() + 8*86400 }
	if got := s.PruneClipboard(7, nil, now); got != 1 {
		t.Fatalf("应清掉 1 条，实为 %d", got)
	}
	if len(s.Notes()) != 1 || s.Notes()[0].ID != kept.ID {
		t.Fatal("保留项不应被清理")
	}
}

func TestRecurringTaskSpawnsNextWithFreshChecklist(t *testing.T) {
	s, _ := open(t)
	due := time.Date(2026, 1, 31, 9, 0, 0, 0, time.Local)
	task := s.AddTask(Task{Text: "月报", DueAt: due, Recurrence: "monthly", Checklist: []ChecklistItem{{ID: "1", Text: "汇总", Done: true}}})
	next, spawned := s.CompleteTask(task.ID, true, due)
	if !spawned || !next.DueAt.Equal(time.Date(2026, 2, 28, 9, 0, 0, 0, time.Local)) {
		t.Fatalf("月末应钳制到 2/28: %v", next.DueAt)
	}
	if next.Checklist[0].Done {
		t.Fatal("下一期清单应重置")
	}
	for _, x := range s.Tasks() {
		if x.ID == task.ID && (!x.Checklist[0].Done || x.Recurrence != "") {
			t.Fatalf("本期清单不应被改、重复规则应移走: %+v", x)
		}
	}
	if got := s.DueForReminder(due.AddDate(0, 2, 0)); len(got) != 1 || got[0].ID != next.ID {
		t.Fatalf("应只提醒未完成的下一期: %+v", got)
	}
	if got := s.DueForReminder(due.AddDate(0, 2, 0)); len(got) != 0 {
		t.Fatal("同一任务不应重复提醒")
	}
}

// completeChain 连续完成 n 期（每期到期即完成），返回各期到期日。
func completeChain(s *Store, first Task, n int) []time.Time {
	out, cur := []time.Time{first.DueAt}, first
	for range n {
		next, ok := s.CompleteTask(cur.ID, true, cur.DueAt)
		if !ok {
			break
		}
		out, cur = append(out, next.DueAt), next
	}
	return out
}

func TestMonthlyRecurrenceReturnsToOriginalDay(t *testing.T) {
	s, _ := open(t)
	at := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 9, 0, 0, 0, time.Local) }
	task := s.AddTask(Task{Text: "月底对账", DueAt: at(1, 31), Recurrence: "monthly"})
	want := []time.Time{at(1, 31), at(2, 28), at(3, 31), at(4, 30), at(5, 31)}
	if got := completeChain(s, task, 4); !slices.EqualFunc(got, want, time.Time.Equal) {
		t.Fatalf("每月 31 日：小月取月末，下一期应回到 31 日\n得 %v", got)
	}
}

func TestYearlyLeapDayRecurrence(t *testing.T) {
	s, _ := open(t)
	at := func(y, d int) time.Time { return time.Date(y, 2, d, 8, 30, 0, 0, time.Local) }
	plan := s.AddTask(Task{Text: "闰日纪念", DueAt: at(2024, 29), Recurrence: "yearly"})
	want := []time.Time{at(2024, 29), at(2025, 28), at(2026, 28), at(2027, 28), at(2028, 29)}
	if got := completeChain(s, plan, 4); !slices.EqualFunc(got, want, time.Time.Equal) {
		t.Fatalf("按计划：2/29 平年取 2/28，下个闰年应回到 2/29\n得 %v", got)
	}
	// 从完成时算起不动：完成日加一年，2/28 完成之后一直按 2/28
	done := s.AddTask(Task{Text: "体检", DueAt: at(2024, 29), Recurrence: "yearly", RecurBasis: "completion"})
	want = []time.Time{at(2024, 29), at(2025, 28), at(2026, 28), at(2027, 28), at(2028, 28)}
	if got := completeChain(s, done, 4); !slices.EqualFunc(got, want, time.Time.Equal) {
		t.Fatalf("从完成时算起应按实际完成日\n得 %v", got)
	}
	// 次数照常减 1，原定日随下一期带下去；从完成时算起不记原定日
	counted := s.AddTask(Task{Text: "续保", DueAt: at(2024, 29), Recurrence: "yearly", RecurCount: 3})
	if next, _ := s.CompleteTask(counted.ID, true, counted.DueAt); !next.DueAt.Equal(at(2025, 28)) || next.RecurCount != 2 || next.RecurDay != 29 {
		t.Fatalf("次数与原定日 %+v", next)
	}
	if next, _ := s.CompleteTask(done.ID, true, done.DueAt); next.RecurDay != 0 {
		t.Fatalf("从完成时算起不应记原定日 %+v", next)
	}
	// 2100 年不是闰年仍取 2/28，2104 年回到 2/29
	for _, c := range [][2]time.Time{{at(2099, 28), at(2100, 28)}, {at(2103, 28), at(2104, 29)}} {
		if got, _, _ := nextDue(Task{Recurrence: "yearly", DueAt: c[0], RecurDay: 29}, c[0]); !got.Equal(c[1]) {
			t.Errorf("%v 之后应为 %v，得 %v", c[0], c[1], got)
		}
	}
}

func TestRecurDayFollowsManualReschedule(t *testing.T) {
	at := func(m time.Month, d, h int) time.Time { return time.Date(2026, m, d, h, 0, 0, 0, time.Local) }
	cases := []struct {
		name     string
		due, nxt time.Time
	}{
		{"只改时刻仍回到 31 日", at(2, 28, 10), at(3, 31, 10)},
		{"改到别的日子就按新日子", at(2, 27, 9), at(3, 27, 9)},
		{"改到另一个小月月末仍回到 31 日", at(4, 30, 9), at(5, 31, 9)},
	}
	for _, c := range cases {
		if got, _, _ := nextDue(Task{Recurrence: "monthly", DueAt: c.due, RecurDay: 31}, c.due); !got.Equal(c.nxt) {
			t.Errorf("%s：应为 %v，得 %v", c.name, c.nxt, got)
		}
	}
}

func TestNextOccurrenceWeekdaysSkipsWeekend(t *testing.T) {
	fri := time.Date(2026, 11, 6, 9, 0, 0, 0, time.Local)
	if got := NextOccurrence(fri, "weekdays"); got.Weekday() != time.Monday {
		t.Fatalf("周五的下一个工作日应是周一: %v", got.Weekday())
	}
}

func TestBillsRollForwardAndRemind(t *testing.T) {
	s, _ := open(t)
	now := time.Date(2026, 11, 5, 12, 0, 0, 0, time.Local)
	sub := s.AddBill(Bill{Kind: "subscription", Name: "云盘", Amount: 10, Cycle: "monthly", NextDueAt: time.Date(2026, 9, 1, 0, 0, 0, 0, time.Local)})
	card := s.AddBill(Bill{Kind: "creditCard", Name: "招行", Amount: 500, NextDueAt: time.Date(2026, 11, 8, 0, 0, 0, 0, time.Local)})
	if got := s.RollForward(now); got != 3 {
		t.Fatalf("9/1→10/1→11/1→12/1 应滚 3 期，实为 %d", got)
	}
	if SpentInMonth(s.Bills(), 2026, 10) != 10 {
		t.Fatal("10 月应记一笔自动扣费")
	}
	r := s.BillsToRemind(now)
	if len(r) != 1 || r[0].Bill.ID != card.ID || r[0].Days != 3 {
		t.Fatalf("信用卡应在提前 3 天提醒: %+v", r)
	}
	if len(s.BillsToRemind(now)) != 0 {
		t.Fatal("同一档位不应重复提醒")
	}
	_ = s.MarkPaid(card.ID, 500, now)
	for _, b := range s.Bills() {
		if b.ID == card.ID && (b.NextDueAt.Month() != 12 || len(b.Reminded) != 0) {
			t.Fatalf("还款后应推进到下期并清提醒档位: %+v", b)
		}
	}
	if MonthlyCost(s.Bills()) != 10 || sub.ID == "" {
		t.Fatal("月均只算活跃订阅")
	}
}

func TestMediaDedupEncryptedAndGC(t *testing.T) {
	s, dir := open(t)
	png := []byte("\x89PNG fake image bytes")
	a, err := s.SaveImage(png)
	b, _ := s.SaveImage(png)
	if err != nil || a != b {
		t.Fatal("同一图片应同名去重")
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "media", a))
	if !Sealed(raw) {
		t.Fatal("媒体文件必须加密")
	}
	if got, _ := s.LoadImage(a); string(got) != string(png) {
		t.Fatal("读回不一致")
	}
	if _, err := s.LoadImage("../store.json"); err == nil {
		t.Fatal("必须拒绝路径穿越")
	}
	if s.GCMedia() != 0 {
		t.Fatal("刚存进来的无引用图片（输入区草稿、下载中、待撤销）要过宽限期才回收")
	}
	old := time.Now().Add(-mediaGCGrace - time.Minute)
	_ = os.Chtimes(filepath.Join(dir, "media", a), old, old)
	if _, err := s.SaveImage(png); err != nil { // 同一张图又存了一次：重新计时
		t.Fatal(err)
	}
	if s.GCMedia() != 0 {
		t.Fatal("重新存过的图片应重新计宽限期")
	}
	_ = os.Chtimes(filepath.Join(dir, "media", a), old, old)
	if s.GCMedia() != 1 {
		t.Fatal("过了宽限期的无引用媒体应被回收")
	}
}

func TestBackupRoundTripMergesAndWritesRecoveryPoint(t *testing.T) {
	s, dir := open(t)
	img, _ := s.SaveImage([]byte("img"))
	n, _, _ := s.Add(Note{Section: SectionInbox, Text: "备份前", ImageFile: img})
	s.AddTask(Task{Text: "任务"})
	path := filepath.Join(dir, "x.toskr-backup")
	man, err := s.ExportBackup(path)
	if err != nil || man.Counts["notes"] != 1 || len(man.Media) != 1 {
		t.Fatalf("%+v %v", man, err)
	}
	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), "备份前") {
		t.Fatal("备份内不得有明文")
	}
	s.Delete(n.ID)
	_, _, _ = s.Add(Note{Section: SectionInbox, Text: "本机新增"})
	_ = s.Flush()
	p, err := s.InspectBackup(path)
	if err != nil || p.New != 1 || p.Overlap != 0 || p.MissingMedia != 0 {
		t.Fatalf("预检 %+v %v", p, err)
	}
	added, err := s.ImportBackup(p)
	if err != nil || added != 1 || len(s.Notes()) != 2 {
		t.Fatalf("合并导入 added=%d err=%v notes=%d", added, err, len(s.Notes()))
	}
	if len(s.RecoveryPoints()) != 1 {
		t.Fatal("导入前应写恢复点")
	}
	raw[len(raw)/2] ^= 0xff
	bad := filepath.Join(dir, "bad.toskr-backup")
	_ = os.WriteFile(bad, raw, 0o600)
	if _, err := s.InspectBackup(bad); err == nil {
		t.Fatal("损坏的备份必须拒绝")
	}
}

func TestRecoveryPointsDedupRotateAndRestore(t *testing.T) {
	s, _ := open(t)
	base := time.Unix(1_800_000_000, 0)
	for i := range RecoveryKeep + 3 {
		_, _, _ = s.Add(Note{Section: SectionInbox, Text: strings.Repeat("x", i+1)})
		_ = s.Flush()
		if _, err := s.WriteRecoveryPoint("launch", base.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if p, _ := s.WriteRecoveryPoint("launch", base.Add(time.Hour)); p != "" {
		t.Fatal("内容未变不应再写恢复点")
	}
	pts := s.RecoveryPoints()
	if len(pts) != RecoveryKeep {
		t.Fatalf("应只保留 %d 份，实为 %d", RecoveryKeep, len(pts))
	}
	if err := s.RestoreRecoveryPoint(pts[0]); err != nil {
		t.Fatal(err)
	}
	if got := len(s.Notes()); got != 4 {
		t.Fatalf("最早保留的恢复点应含 4 条，实为 %d", got)
	}
	if h := s.CheckHealth(); h.Notes != 4 || h.OrphanSectionRefs != 0 {
		t.Fatalf("%+v", h)
	}
}

// 恢复点连发送记录、结果事件一起换回，并且马上落盘：紧接着退出也不会回到恢复前。
func TestRestoreRecoveryPointCoversDeliveries(t *testing.T) {
	s, dir := open(t)
	_, _, _ = s.Add(Note{Section: SectionInbox, Text: "当时的卡"})
	s.AddDelivery(Delivery{ID: "dlv-old", Status: "sent"})
	s.RecordOutcome(OutcomeEvent{DeliveryID: "dlv-old", Type: OutSent})
	_ = s.Flush()
	p, err := s.WriteRecoveryPoint("launch", time.Unix(1_800_000_000, 0))
	if err != nil || p == "" {
		t.Fatal(p, err)
	}
	_, _, _ = s.Add(Note{Section: SectionInbox, Text: "之后的卡"})
	s.AddDelivery(Delivery{ID: "dlv-new", Status: "sent"})
	s.RecordOutcome(OutcomeEvent{DeliveryID: "dlv-new", Type: OutSent})
	if err := s.RestoreRecoveryPoint(p); err != nil {
		t.Fatal(err)
	}
	re, err := OpenDir(dir, key) // 不等防抖落盘，直接从磁盘重开
	if err != nil {
		t.Fatal(err)
	}
	for name, x := range map[string]*Store{"恢复后": s, "重开后": re} {
		if n := x.Notes(); len(n) != 1 || n[0].Text != "当时的卡" {
			t.Errorf("%s：笔记应只剩恢复点里那条：%+v", name, n)
		}
		if d := x.Deliveries(); len(d) != 1 || d[0].ID != "dlv-old" {
			t.Errorf("%s：发送记录应回到恢复点那时：%+v", name, d)
		}
		if o := x.Outcomes(); len(o) != 1 || o[0].DeliveryID != "dlv-old" {
			t.Errorf("%s：结果事件应回到恢复点那时：%+v", name, o)
		}
	}
}

// 恢复点先压缩再加密：文件明显小于明文；此前未压缩的旧恢复点照旧能恢复。
func TestRecoveryPointsCompressedAndLegacyReadable(t *testing.T) {
	s, _ := open(t)
	for i := range 200 {
		_, _, _ = s.Add(Note{Section: SectionClipboard, Text: fmt.Sprintf("第 %d 条剪贴：发布前在正式身份包上再走一遍更新链路。", i)})
	}
	_ = s.Flush()
	p, err := s.WriteRecoveryPoint("launch", time.Unix(1_800_000_000, 0))
	if err != nil || p == "" {
		t.Fatal(err)
	}
	s.mu.Lock()
	plain, _ := json.Marshal(s.snapshotLocked())
	s.mu.Unlock()
	if fi, _ := os.Stat(p); fi.Size()*4 > int64(len(plain)) {
		t.Fatalf("压缩后 %d 字节，明文 %d", fi.Size(), len(plain))
	}
	// 旧格式：明文直接加密
	old, _ := Seal(s.key, PurposeRecovery, plain)
	legacy := filepath.Join(filepath.Dir(p), recoveryPrefix+"1700000000000-launch.bak")
	if err := os.WriteFile(legacy, old, 0o600); err != nil {
		t.Fatal(err)
	}
	// 启动时把旧格式就地压缩，内容不变
	cp := filepath.Join(filepath.Dir(p), recoveryPrefix+"1600000000000-launch.bak")
	_ = os.WriteFile(cp, old, 0o600)
	if saved := s.CompactRecoveryPoints(); saved <= 0 {
		t.Fatal("旧恢复点应压缩")
	}
	if s.CompactRecoveryPoints() != 0 {
		t.Fatal("已压缩的不再动")
	}
	if raw, _ := os.ReadFile(cp); len(raw) >= len(old) {
		t.Fatal("压缩后应变小")
	}
	_, _, _ = s.Add(Note{Section: SectionInbox, Text: "恢复后应消失"})
	if err := s.RestoreRecoveryPoint(legacy); err != nil {
		t.Fatal(err)
	}
	if len(s.Notes()) != 200 {
		t.Fatalf("旧恢复点恢复：%d", len(s.Notes()))
	}
	if err := s.RestoreRecoveryPoint(p); err != nil || len(s.Notes()) != 200 {
		t.Fatalf("压缩恢复点恢复：%v %d", err, len(s.Notes()))
	}
	if err := s.RestoreRecoveryPoint(cp); err != nil || len(s.Notes()) != 200 {
		t.Fatalf("就地压缩后的恢复点恢复：%v %d", err, len(s.Notes()))
	}
}

// 备份导入：解压后远大于文件本身的（解压炸弹）在认证前就拒，不整读进内存；格式之外的条目不读。
func TestInspectBackupRejectsZipBomb(t *testing.T) {
	s, dir := open(t)
	path := filepath.Join(dir, "bomb.toskr-backup")
	f, _ := os.Create(path)
	zw := zip.NewWriter(f)
	w, _ := zw.Create("manifest.json")
	w.Write([]byte(`{"format":"toskr-native-backup/1"}`))
	w, _ = zw.Create("media/aa.sealed")
	zero := make([]byte, 1<<20)
	for range 48 { // 48MB 全零，压缩后约 50KB
		w.Write(zero)
	}
	zw.Close()
	f.Close()
	if _, err := s.InspectBackup(path); err == nil || !strings.Contains(err.Error(), "大小异常") {
		t.Fatalf("解压炸弹应在读入前拒绝：%v", err)
	}
}
