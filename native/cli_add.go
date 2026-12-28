package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo"
)

// 命令行投递：让终端里的 AI 自己把结果放进收件箱。
//
//	<应用的可执行文件> add --title 标题 --from 名字 < 文件
//
// 命令不启动应用，只在投递文件夹里写一个文件；开着的 Toskr 收进收件箱后立刻删掉（cli_inbox.go），没开着就等下次启动。
// 本机任何程序都能往里放，所以只进收件箱、绝不发送，限制大小和次数；来源名是对方自己报的，卡片上写成「命令行 · 名字」。
// 收走之前是明文，文件夹和文件都只有本人能读。没有读取卡片的命令。

const (
	dropMax     = 1 << 20 // 一条正文最多 1 MB
	dropWaiting = 50      // 最多这么多条等着收
	dropFolder  = "toskr-drop"
)

// 测试替换。投递文件夹固定在默认数据目录，不跟自定义目录走：那里可能是会同步出去的盘，而这里是明文。
var (
	dropHome = dataDir
	dropWait = 2 * time.Second // 写完等 Toskr 来收，最多这么久
)

func dropDir() string { return filepath.Join(dropHome(), dropFolder) }

// drop 是投递的一条。
type drop struct {
	Title string `json:"title,omitempty"`
	From  string `json:"from,omitempty"` // 对方自己报的名字
	Text  string `json:"text"`
}

// dropIssue：放不进去的原因和下一步。
type dropIssue struct{ why, next string }

func (e dropIssue) Error() string { return e.why }

// clean 整理并核对一条（写和收都过一遍）：标题和名字去掉换行、控制字符并截短，正文要是文字、不能太大。
func (d *drop) clean() error {
	oneLine := func(s string, n int) string {
		s = strings.Join(strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
		if r := []rune(s); len(r) > n {
			return string(r[:n])
		}
		return s
	}
	d.Title, d.From, d.Text = oneLine(d.Title, 120), oneLine(d.From, 24), strings.TrimRight(d.Text, "\r\n")
	switch {
	case len(d.Text) > dropMax:
		return dropIssue{tr("内容超过 1 MB"), tr("只放最终结果，或者拆成几条")}
	case !utf8.ValidString(d.Text) || strings.ContainsRune(d.Text, 0):
		return dropIssue{tr("内容不是 UTF-8 文字"), tr("先转成 UTF-8，图片和压缩包放不进来")}
	case strings.TrimSpace(d.Text) == "":
		return dropIssue{tr("没有收到内容"), tr("把文件传进来：") + dropCommand(selfExe()) + " --title " + tr("标题") + " < " + tr("文件")}
	}
	return nil
}

func (d drop) lines() int { return strings.Count(d.Text, "\n") + 1 }

// source：卡片上写的来源。
func (d drop) source() string {
	if d.From == "" {
		return tr("命令行")
	}
	return tr("命令行") + " · " + d.From
}

// dropCommand：能直接粘进终端的命令（带完整路径，不要求装到 PATH 里）。
func dropCommand(exe string) string { return "'" + strings.ReplaceAll(exe, "'", `'\''`) + "' add" }

func selfExe() string { exe, _ := os.Executable(); return exe }

// addMain 是命令入口。从符号链接启动时认不出自己在哪个应用包里，会投到迭代版的文件夹：换成真实路径再启动一次。
func addMain() {
	if real, err := filepath.EvalSymlinks(selfExe()); err == nil && real != selfExe() {
		_ = syscall.Exec(real, append([]string{real}, os.Args[1:]...), os.Environ())
	}
	setLanguage("system", mygo.App.PreferredLanguages())
	os.Exit(runAdd(os.Args[2:], os.Stdin, os.Stdout, os.Stderr))
}

// runAdd 执行一次投递。退出码：0 成功，1 没放进去，2 参数不对。
func runAdd(args []string, in io.Reader, out, bad io.Writer) int {
	var d drop
	dry := false
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&d.Title, "title", "", "")
	fs.StringVar(&d.From, "from", "", "")
	fs.BoolVar(&dry, "dry-run", false, "")
	usage := func() string {
		return tr("用法：") + dropCommand(selfExe()) + " --title " + tr("标题") + " --from " + tr("你的名字") + " < " + tr("文件") + "\n" +
			"  --title    " + tr("卡片标题，可以不写") + "\n" +
			"  --from     " + tr("谁放的，写在卡片来源里") + "\n" +
			"  --dry-run  " + tr("只说会放什么，不写入") + "\n" +
			tr("内容从标准输入来，只收 UTF-8 文字，一条最多 1 MB。只进收件箱，不会发送。")
	}
	err := fs.Parse(args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		fmt.Fprintln(out, usage())
		return 0
	case err != nil:
		fmt.Fprintln(bad, tr("参数不对：")+err.Error()+"\n"+usage())
		return 2
	case fs.NArg() > 0:
		fmt.Fprintln(bad, fmt.Sprintf(tr("不认识「%s」。"), fs.Arg(0))+"\n"+usage())
		return 2
	}
	if f, ok := in.(*os.File); ok { // 没有重定向：不停在那里等人打字
		if fi, err := f.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
			in = strings.NewReader("")
		}
	}
	raw, err := io.ReadAll(io.LimitReader(in, dropMax+4096))
	d.Text = string(raw)
	path := ""
	if err == nil {
		err = d.clean()
	}
	if err == nil {
		path, err = d.put(dry)
	}
	if err != nil {
		is := dropIssue{why: err.Error()}
		errors.As(err, &is)
		fmt.Fprintln(bad, tr("没有放进去：")+is.why)
		if is.next != "" {
			fmt.Fprintln(bad, tr("下一步：")+is.next)
		}
		return 1
	}
	if dry {
		fmt.Fprintln(out, trn("会放进收件箱：标题「%s」，来源「%s」，%d 行，%d 字。没有写入。", cmpOr(d.Title, tr("无")), d.source(), d.lines(), utf8.RuneCountInString(d.Text)))
		return 0
	}
	for end := time.Now().Add(dropWait); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
			fmt.Fprintln(out, trn("已放进收件箱（1 条，%d 行）", d.lines()))
			return 0
		}
	}
	fmt.Fprintln(out, trn("已放好（1 条，%d 行），等 Toskr 来收。没开着的话，下次打开时收进收件箱", d.lines()))
	return 0
}

// put 写进投递文件夹：先写临时文件再改名，收的那边看不到半个文件。dry 时只查能不能写。
func (d drop) put(dry bool) (string, error) {
	dir := dropDir()
	if fi, err := os.Stat(dropHome()); err != nil || !fi.IsDir() { // 不替它建：正式版靠「有没有数据」判断要不要接旧版的数据
		return "", dropIssue{tr("Toskr 还没有用过"), tr("打开一次 Toskr，再运行这条命令")}
	}
	if names, _ := dropNames(); len(names) >= dropWaiting {
		return "", dropIssue{trn("已经有 %d 条等着收", len(names)), tr("打开 Toskr，等它收完再放")}
	}
	if dry {
		return "", nil
	}
	denied := func(err error) error {
		return dropIssue{fmt.Sprintf(tr("写不进投递文件夹：%v"), err), fmt.Sprintf(tr("在沙盒里运行的话，允许它写「%s」，或者到沙盒外运行"), dir)}
	}
	if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return "", denied(err)
	}
	var id [4]byte
	_, _ = rand.Read(id[:])
	name := fmt.Sprintf("%d-%x", time.Now().UnixNano(), id) // 按放的先后排
	var body bytes.Buffer
	enc := json.NewEncoder(&body)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(d); err != nil {
		return "", err
	}
	tmp, path := filepath.Join(dir, "."+name+".tmp"), filepath.Join(dir, name+".json")
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return "", denied(err)
	}
	_, err = f.Write(body.Bytes())
	if err = errors.Join(err, f.Close()); err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		_ = os.Remove(tmp)
		return "", denied(err)
	}
	return path, nil
}

// dropNames：等着收的文件，先放的在前；half 是没写完的临时文件。
func dropNames() (names, half []string) {
	es, _ := os.ReadDir(dropDir()) // 文件夹不在就是没人放过
	for _, e := range es {
		switch n := e.Name(); {
		case e.IsDir():
		case strings.HasPrefix(n, "."):
			half = append(half, n)
		case strings.HasSuffix(n, ".json"):
			names = append(names, n)
		}
	}
	slices.Sort(names)
	return names, half
}

var errNotDrop = errors.New("不是命令写的文件")

// readDrop 读一条。只认本人写的、别人读不到的普通文件：不跟着链接走，遇到管道不会停住。
// 认定不是命令写的返回 errNotDrop，别的错误（一时读不了）不算。
func readDrop(path string) (d drop, err error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if errors.Is(err, syscall.ELOOP) {
		return d, errNotDrop
	}
	if err != nil {
		return d, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return d, err
	}
	const most = dropMax*6 + 4096 // JSON 转义后一个字节最多变成 6 个
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok || !fi.Mode().IsRegular() || fi.Mode().Perm()&0o077 != 0 || int(st.Uid) != os.Getuid() || fi.Size() > most {
		return d, errNotDrop
	}
	raw, err := io.ReadAll(io.LimitReader(f, most))
	if err != nil {
		return d, err
	}
	if !utf8.Valid(raw) || json.Unmarshal(raw, &d) != nil || d.clean() != nil {
		return drop{}, errNotDrop
	}
	return d, nil
}
