package diag

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// 「复制诊断信息」要公开贴出去：这里只管把日志里可能认出人和内容的部分换成「…」。宁可多换，不能漏。

var (
	shareQuote = regexp.MustCompile(`「[^」]*(」|$)`) // 分组名、组合名、色彩配置名
	shareStr   = regexp.MustCompile(`"[^"]*("|$)`) // Go 报错里的引号串、崩溃原因里的界面元素名
	shareURL   = regexp.MustCompile(`[A-Za-z][A-Za-z0-9+.-]*://[^\s：，）」"]+`)
	shareMail  = regexp.MustCompile(`[\w.+-]+@[\w.-]+`)
	shareHost  = regexp.MustCompile(`(lookup|connect to) [^\s:]+`)
	shareIP    = regexp.MustCompile(`\b\d{1,3}(\.\d{1,3}){3}\b|\[[0-9a-fA-F:]*:[0-9a-fA-F:]*\]`)
	shareName  = regexp.MustCompile(`[\p{L}\p{N}_-]+(\.[\p{L}\p{N}_-]+)+`)
	shareHome  = regexp.MustCompile(`/Users/[^/\s:]+`)
	sharePath  = regexp.MustCompile(`(~|/Volumes)/.*?(: |$)`)
	shareLost  = regexp.MustCompile(`(分组失联|不一致) \S.*$`)

	shareExts = []string{"go", "log", "json", "bin", "prev", "txt", "key", "delta", "dmg", "gz", "app", "db", "so"}
	shareRoot = []string{"com", "org", "net", "md"} // 应用标识（com.apple.finder）以它们开头，留着：判断问题要用
)

const ownDir = "~/Library/Application Support/com.toskr." // 自己的数据目录照写

// Share 去掉一行日志里的用户目录、引号里的名字、网址和主机名；names 是另外要换掉的名字（分组、标签、组合）。
func Share(s string, names []string) string {
	s = strings.Join(strings.Fields(s), " ") // 报错可能带换行
	if home, err := os.UserHomeDir(); err == nil && len(home) > 1 {
		s = strings.ReplaceAll(s, home, "~")
	}
	s = shareHome.ReplaceAllString(s, "~")
	s = strings.ReplaceAll(s, ownDir, "\x00")
	s = sharePath.ReplaceAllStringFunc(s, func(p string) string {
		root, tail := "~/…", ""
		if strings.HasPrefix(p, "/Volumes") {
			root = "/Volumes/…"
		}
		if strings.HasSuffix(p, ": ") {
			tail = ": "
		}
		return root + tail
	})
	s = strings.ReplaceAll(s, "\x00", ownDir)
	s = shareQuote.ReplaceAllString(s, "「…」")
	s = shareStr.ReplaceAllString(s, `"…"`)
	s = shareURL.ReplaceAllString(s, "…")
	s = shareMail.ReplaceAllString(s, "…")
	s = shareHost.ReplaceAllString(s, "$1 …")
	s = shareIP.ReplaceAllString(s, "…")
	s = shareLost.ReplaceAllString(s, "$1 …")
	s = shareName.ReplaceAllStringFunc(s, func(w string) string {
		seg := strings.Split(w, ".")
		last := seg[len(seg)-1]
		if slices.Contains(shareRoot, seg[0]) || slices.Contains(shareExts, last) || !siteTail(last) {
			return w
		}
		return "…"
	})
	names = slices.Clone(names)
	slices.SortFunc(names, func(a, b string) int { return len(b) - len(a) }) // 长的先换：「客户甲 合同」不能只换掉「客户甲」
	for _, n := range names {
		if utf8.RuneCountInString(n) > 1 { // 单字的名字只会出现在「」里，上面已经换掉
			s = strings.ReplaceAll(s, n, "…")
		}
	}
	return s
}

// siteTail：像网站名的最后一段（com、cn、中国）；版本号、main.app 这类 Go 类型名的大写结尾不算。
func siteTail(s string) bool {
	return utf8.RuneCountInString(s) > 1 && (s == strings.ToLower(s) || s == strings.ToUpper(s)) && !strings.ContainsAny(s, "0123456789_")
}

// LastCrash：最近一次崩溃的时间和原因摘要；没崩过时 ok = false。
func LastCrash() (at time.Time, why string, ok bool) {
	p := filepath.Join(filepath.Dir(Path()), crashName+".prev")
	raw, err := os.ReadFile(p)
	if err != nil || len(raw) == 0 {
		return at, "", false
	}
	if st, err := os.Stat(p); err == nil {
		at = st.ModTime()
	}
	return at, crashSummary(string(raw)), true
}

// failed：这一行记的是没成的事（「失败 0」是统计里没有失败）。
func failed(msg string) bool {
	return strings.Contains(msg, "失败") && !strings.Contains(msg, "失败 0") || strings.HasPrefix(msg, "上次异常退出")
}

// FailedToday：now 那天记了几次失败。
func FailedToday(now time.Time) int {
	mu.Lock()
	defer mu.Unlock()
	if failDay != now.Format(time.DateOnly) {
		return 0
	}
	return failN
}

func countFail(e Entry) {
	if !failed(e.Msg) {
		return
	}
	if d := e.At.Format(time.DateOnly); d != failDay {
		failDay, failN = d, 0
	}
	failN++
}
