package store

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/toskr/native/internal/proptest"
)

// 2026-12-05 修过的 bug 的属性测试（store 部分）。重放见 internal/proptest。

// 性质：媒体回收之后，被引用的图片一律还在；没被引用的只有过了宽限期才删，宽限期内的留着。
// （修前：没被引用的立刻删——输入区还没提交的粘贴图片、下载中 / 待撤销的图片会被每小时的回收删掉）
func TestPropGCMediaKeepsReferencedAndYoung(t *testing.T) {
	proptest.Check(t, 30, func(t *testing.T, r *rand.Rand) {
		s, dir := open(t)
		type file struct {
			name string
			ref  bool
			age  time.Duration
		}
		var fs []file
		for i := range 1 + r.IntN(10) {
			name, err := s.SaveImage([]byte(fmt.Sprintf("\x89PNG %d %d", i, r.Uint64())))
			if err != nil {
				t.Fatal(err)
			}
			f := file{name: name, ref: r.IntN(2) == 0, age: time.Duration(r.Int64N(int64(2 * mediaGCGrace)))}
			if f.ref {
				if _, _, err := s.Add(Note{Section: SectionInbox, Text: "带图 " + name, ImageFile: name}); err != nil {
					t.Fatal(err)
				}
			}
			ts := time.Now().Add(-f.age)
			if err := os.Chtimes(filepath.Join(dir, "media", name), ts, ts); err != nil {
				t.Fatal(err)
			}
			fs = append(fs, f)
		}
		s.GCMedia()
		for _, f := range fs {
			if d := f.age - mediaGCGrace; d > -time.Minute && d < time.Minute {
				continue // 正好卡在宽限期边上：两种结果都对
			}
			_, err := os.Stat(filepath.Join(dir, "media", f.name))
			if want := f.ref || f.age < mediaGCGrace; (err == nil) != want {
				t.Fatalf("引用=%v 存放 %v：留下=%v，应为 %v", f.ref, f.age.Round(time.Minute), err == nil, want)
			}
		}
		if _, _, missing := s.MediaStats(); missing != 0 {
			t.Fatalf("回收后有 %d 个引用缺文件", missing)
		}
	})
}

// rezip：照抄备份里的条目，再追加 extra（名字 → 全零字节数）。
func rezip(t *testing.T, src, dst string, extra []struct {
	name string
	size int
}) {
	t.Helper()
	zr, err := zip.OpenReader(src)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	out, _ := os.Create(dst)
	zw := zip.NewWriter(out)
	for _, f := range zr.File {
		rc, _ := f.Open()
		w, _ := zw.Create(f.Name)
		io.Copy(w, rc)
		rc.Close()
	}
	zero := make([]byte, 1<<20)
	for _, e := range extra {
		w, _ := zw.Create(e.name)
		for left := e.size; left > 0; left -= len(zero) {
			w.Write(zero[:min(left, len(zero))])
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	out.Close()
}

func allocDuring(f func()) uint64 {
	var m0, m1 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m0)
	f()
	runtime.ReadMemStats(&m1)
	return m1.TotalAlloc - m0.TotalAlloc
}

// 性质：备份导入时，格式之外的条目（再大）都不读、不影响预览结果；格式内条目解压总量超过「2 × 文件大小 + 16MB」一律拒，且拒之前没把它们读进内存。
// （修前：所有条目都在认证前整读进内存、总量不限，塞满全零条目的小文件能把内存打满）
func TestPropBackupImportIgnoresExtrasAndRejectsBombs(t *testing.T) {
	s, dir := open(t)
	img, _ := s.SaveImage([]byte("\x89PNG 备份里的图"))
	s.Add(Note{Section: SectionInbox, Text: "备份里的笔记", ImageFile: img})
	s.Add(Note{Section: SectionInbox, Text: "另一条"})
	clean := filepath.Join(dir, "clean.toskr-backup")
	if _, err := s.ExportBackup(clean); err != nil {
		t.Fatal(err)
	}
	base, err := s.InspectBackup(clean)
	if err != nil {
		t.Fatal(err)
	}
	junk := []string{"notes.txt", "media/x.png", "__MACOSX/._data.sealed", "data.sealed.bak", "../../evil", "media/sub/"}
	proptest.Check(t, 8, func(t *testing.T, r *rand.Rand) {
		path := filepath.Join(t.TempDir(), "x.toskr-backup")
		var extra []struct {
			name string
			size int
		}
		total := 0
		if bomb := r.IntN(2) == 0; bomb {
			for i := range 1 + r.IntN(3) { // 每条都不超过单条上限，合起来超总量
				sz := (20 + r.IntN(30)) << 20
				extra = append(extra, struct {
					name string
					size int
				}{fmt.Sprintf("media/bomb%d.sealed", i), sz})
				total += sz
			}
			rezip(t, clean, path, extra)
			fi, _ := os.Stat(path)
			budget := 2*int(fi.Size()) + 16<<20
			if total <= budget {
				t.Skipf("这轮总量 %dMB 没超过额度 %dMB", total>>20, budget>>20)
			}
			var err error
			got := allocDuring(func() { _, err = s.InspectBackup(path) })
			if err == nil || !strings.Contains(err.Error(), "大小异常") {
				t.Fatalf("格式内条目合计 %dMB 应拒：%v", total>>20, err)
			}
			if got > uint64(budget)+32<<20 {
				t.Fatalf("拒之前读进了 %dMB（额度 %dMB）", got>>20, budget>>20)
			}
			return
		}
		for range 1 + r.IntN(3) {
			sz := r.IntN(64 << 20)
			extra = append(extra, struct {
				name string
				size int
			}{junk[r.IntN(len(junk))] + proptest.Str(r, 3, proptest.Lower), sz})
			total += sz
		}
		rezip(t, clean, path, extra)
		var p *Preview
		var err error
		got := allocDuring(func() { p, err = s.InspectBackup(path) })
		if err != nil {
			t.Fatalf("格式之外的条目（合计 %dMB）不该让导入失败：%v", total>>20, err)
		}
		if p.New != base.New || p.Overlap != base.Overlap || p.MissingMedia != base.MissingMedia || len(p.media) != len(base.media) {
			t.Fatalf("预览应与干净备份一致：%+v vs %+v", p, base)
		}
		if total > 32<<20 && got > uint64(total)/2 {
			t.Fatalf("格式之外的 %dMB 不该读进内存，实际分配 %dMB", total>>20, got>>20)
		}
	})
}

// 性质：任意数据（笔记的主图 / 附件 / 图文块里的图、账单图标随机组合）导出完整备份、在全新目录恢复后，
// 每个引用的媒体文件都在且内容不变；导出前健康检查不把在用的图报成孤立。
// （修前：备份与健康检查只认笔记主图，附件、图文块里的图、账单图标不进备份，恢复后缺图且不报）
func TestPropBackupCarriesEveryReferencedMedia(t *testing.T) {
	proptest.Check(t, 25, func(t *testing.T, r *rand.Rand) {
		s, dir := open(t)
		pics := map[string][]byte{}
		pic := func() string {
			b := []byte(fmt.Sprintf("\x89PNG %d", r.Uint64()))
			name, err := s.SaveImage(b)
			if err != nil {
				t.Fatal(err)
			}
			pics[name] = b
			return name
		}
		for i := range 1 + r.IntN(6) {
			n := Note{Section: SectionInbox, Text: fmt.Sprintf("卡 %d %d", i, r.Uint64())}
			if r.IntN(2) == 0 {
				n.ImageFile = pic()
			}
			for range r.IntN(3) {
				n.Attachments = append(n.Attachments, pic())
			}
			if r.IntN(2) == 0 {
				n.Blocks = []ContentBlock{{Type: "text", Text: n.Text}, {Type: "image", File: pic()}}
			}
			if _, _, err := s.Add(n); err != nil {
				t.Fatal(err)
			}
		}
		if r.IntN(2) == 0 {
			s.AddBill(Bill{Name: "订阅", IconFile: pic()})
		}
		if h := s.CheckHealth(); h.OrphanMedia != 0 || h.MissingMedia != 0 {
			t.Fatalf("在用的图不该报孤立 / 缺失：%+v", h)
		}
		path := filepath.Join(dir, "full.toskr-backup")
		man, err := s.ExportBackup(path)
		if err != nil {
			t.Fatal(err)
		}
		if len(man.Media) != len(pics) {
			t.Fatalf("备份应带上全部 %d 个引用的媒体，只带了 %d 个", len(pics), len(man.Media))
		}
		fresh, err := OpenDir(t.TempDir(), key)
		if err != nil {
			t.Fatal(err)
		}
		p, err := fresh.InspectBackup(path)
		if err != nil || p.MissingMedia != 0 {
			t.Fatalf("预检：%v 缺 %d", err, p.MissingMedia)
		}
		if _, err := fresh.ImportBackup(p); err != nil {
			t.Fatal(err)
		}
		for name, want := range pics {
			if got, err := fresh.LoadImage(name); err != nil || !bytes.Equal(got, want) {
				t.Fatalf("恢复后 %s 缺失或内容变了：%v", name, err)
			}
		}
		if h := fresh.CheckHealth(); h.MissingMedia != 0 {
			t.Fatalf("恢复后有引用缺文件：%+v", h)
		}
	})
}

// 性质：只读保持（SetHold，如自定义数据目录没接上）期间，任意修改序列都不改动磁盘上的数据文件与媒体目录，
// 每个修改都返回只读原因；解除后修改照常落盘。
// （修前：自定义目录没接上时静默改用默认目录并可写，外置盘接回后两份数据各自分叉）
func TestPropHoldNeverTouchesDisk(t *testing.T) {
	proptest.Check(t, 30, func(t *testing.T, r *rand.Rand) {
		s, dir := open(t)
		img, _ := s.SaveImage([]byte(fmt.Sprintf("\x89PNG 孤儿 %d", r.Uint64())))
		old := time.Now().Add(-2 * mediaGCGrace)
		os.Chtimes(filepath.Join(dir, "media", img), old, old)
		n, _, _ := s.Add(Note{Section: SectionInbox, Text: "原有 " + proptest.Str(r, 6, proptest.Lower)})
		if err := s.Flush(); err != nil {
			t.Fatal(err)
		}
		before, _ := os.ReadFile(filepath.Join(dir, DataFile))
		s.SetHold(ErrDirMissing)
		ops := []func() error{
			func() error {
				_, _, err := s.Add(Note{Section: SectionInbox, Text: proptest.Str(r, 8, proptest.Lower)})
				return err
			},
			func() error { return s.SetKept(n.ID, r.IntN(2) == 0) },
			func() error {
				st := s.Settings()
				st.DraftText = proptest.Str(r, 5, proptest.Lower)
				return s.SetSettings(st)
			},
			func() error {
				if _, _, ok := s.Delete(n.ID); ok {
					return errors.New("只读期间删掉了")
				}
				return ErrDirMissing
			},
		}
		for range 1 + r.IntN(8) {
			if err := ops[r.IntN(len(ops))](); !errors.Is(err, ErrDirMissing) {
				t.Fatalf("只读期间修改应返回 ErrDirMissing：%v", err)
			}
		}
		if s.GCMedia() != 0 {
			t.Fatal("只读期间不回收媒体")
		}
		s.Flush()
		if after, _ := os.ReadFile(filepath.Join(dir, DataFile)); !bytes.Equal(before, after) {
			t.Fatal("只读期间数据文件被改")
		}
		if _, err := os.Stat(filepath.Join(dir, "media", img)); err != nil {
			t.Fatal("只读期间媒体文件被删")
		}
		s.SetHold(nil)
		if _, _, err := s.Add(Note{Section: SectionInbox, Text: "解除后"}); err != nil {
			t.Fatal(err)
		}
		s.Flush()
		if after, _ := os.ReadFile(filepath.Join(dir, DataFile)); bytes.Equal(before, after) {
			t.Fatal("解除后修改应落盘")
		}
	})
}
