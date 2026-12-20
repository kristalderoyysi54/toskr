package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/toskr/native/internal/diag"
)

// 更新说明：mygo 的更新清单只带 CHANGELOG.md 里的一段（本仓库没有，清单里说明为空），
// 发版说明实际写在 docs/releases/v*.md、随 GitHub Release 发布。发现新版本时读一次 Releases 列表，
// 取「当前 → 最新」之间各版的说明，外加最新版之前的那一版（多数时候就是本机装着的版本）。

// relNote：一个版本的发版说明（已去掉标题与「下载」段的 Markdown）；BodyEN 为空 = 这一版没写英文。
type relNote struct {
	Version      string
	Date         time.Time
	Body, BodyEN string
}

// text：按界面语言取说明，没有英文的旧版本照常给中文。
func (n relNote) text() string {
	if langEN.Load() && n.BodyEN != "" {
		return n.BodyEN
	}
	return n.Body
}

type ghRelease struct {
	Tag        string    `json:"tag_name"`
	Body       string    `json:"body"`
	Draft      bool      `json:"draft"`
	Prerelease bool      `json:"prerelease"`
	Published  time.Time `json:"published_at"`
	Assets     []ghAsset `json:"assets"`
}

type ghAsset struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

const maxNoteVersions = 5 // 时间线最多列几个带说明的版本

// fetchReleases 测试替换。TOSKR_UPDATE_DIR 测试源下读同目录 releases.json（没有就不读）。
var fetchReleases = func(ctx context.Context) ([]ghRelease, error) {
	if dir := os.Getenv("TOSKR_UPDATE_DIR"); dir != "" {
		b, err := os.ReadFile(filepath.Join(dir, "releases.json"))
		if err != nil {
			return nil, err
		}
		var out []ghRelease
		return out, json.Unmarshal(b, &out)
	}
	repo := strings.TrimPrefix(repoURL, "https://github.com/")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/"+repo+"/releases?per_page=30", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Toskr")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var out []ghRelease
	return out, json.NewDecoder(resp.Body).Decode(&out)
}

// loadNotes：为 up 读一次说明（同一版本只读一次），读完重绘面板与设置窗。
func (a *app) loadNotes(version string) {
	if a.upd.notesFor == version {
		return
	}
	a.upd.notesFor, a.upd.notes, a.upd.notesLoading = version, nil, true
	cur, fetch := currentVersion(), fetchReleases
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		rels, err := fetch(ctx)
		notes := pickNotes(rels, cur, version)
		delta, full := updateDownload(rels, cur, version, runtime.GOARCH)
		if err != nil {
			diag.Push("更新: 读发版说明失败 %v", err)
		} else if len(notes) == 0 {
			diag.Push("更新: 没有 v%s 的发版说明，用清单说明", version)
		}
		a.onMain(func() {
			if a.upd.notesFor != version {
				return
			}
			a.upd.notes, a.upd.notesLoading = notes, false
			a.upd.dlDelta, a.upd.dlFull = delta, full
			if err != nil {
				a.upd.notesFor = "" // 读取失败（如断网）：下次打开弹窗再试
			}
			a.invalidateAll()
		})
	}()
}

// pickNotes：(cur, latest] 的正式版（v 前缀、非草稿 / 预发布）从新到旧，再补一个不新于 cur 的（上一版本）。
// 找不到 latest 本身返回 nil（迭代期 native-v 发版、读取失败都走清单说明）。
func pickNotes(rels []ghRelease, cur, latest string) []relNote {
	lv := parseVer(latest)
	var all []relNote
	for _, r := range rels {
		v, ok := strings.CutPrefix(r.Tag, "v")
		if !ok || r.Draft || r.Prerelease || parseVer(v) == nil || cmpVer(v, latest) > 0 {
			continue
		}
		zh, english := splitNotes(r.Body)
		all = append(all, relNote{Version: v, Date: r.Published, Body: cleanNotes(zh), BodyEN: cleanNotes(english)})
	}
	slices.SortFunc(all, func(x, y relNote) int { return cmpVer(y.Version, x.Version) })
	if lv == nil || len(all) == 0 || cmpVer(all[0].Version, latest) != 0 {
		return nil
	}
	out := []relNote{all[0]}
	for _, n := range all[1:] {
		if len(out) == maxNoteVersions {
			break
		}
		out = append(out, n)
		if cmpVer(n.Version, cur) <= 0 { // 上一版本补到了
			break
		}
	}
	return out
}

// updateDownload：从 cur 装到 latest 要下载多少。mygo 更新器有从 cur 出发的增量包就只下它（打补丁失败才下整包），
// 所以看 v<latest> 的附件：toskr-<cur>-to-<latest>-darwin-<架构>.delta 的大小、完整包 toskr-<latest>-darwin-<架构>.tar.gz 的大小。
// 没有对应附件的记 0（迭代期 native-v 发版、读取失败都是 0，界面不显示大小）。
func updateDownload(rels []ghRelease, cur, latest, arch string) (delta, full int64) {
	for _, r := range rels {
		if r.Tag != "v"+latest || r.Draft {
			continue
		}
		for _, as := range r.Assets {
			switch as.Name {
			case "toskr-" + cur + "-to-" + latest + "-darwin-" + arch + ".delta":
				delta = as.Size
			case "toskr-" + latest + "-darwin-" + arch + ".tar.gz":
				full = as.Size
			}
		}
	}
	return delta, full
}

// updSizeText：设置页用短的「增量下载 1.7 MB」，更新对话框带上完整包大小作对照；不知道大小时为空。
func (a *app) updSizeText(withFull bool) string {
	mb := func(n int64) string { return fmt.Sprintf("%.1f MB", float64(n)/1e6) } // 与 Finder 同口径（1 MB = 10⁶ 字节）
	switch d, f := a.upd.dlDelta, a.upd.dlFull; {
	case d > 0 && f > 0 && withFull:
		return fmt.Sprintf(tr("增量下载 %s（完整包 %s）"), mb(d), mb(f))
	case d > 0:
		return fmt.Sprintf(tr("增量下载 %s"), mb(d))
	case f > 0:
		return fmt.Sprintf(tr("下载 %s"), mb(f))
	}
	return ""
}

// updBytesText：下载进度「1.2 / 1.7 MB」；还没收到进度时为空（界面退回百分比）。
func (a *app) updBytesText() string {
	if a.upd.dlTotal <= 0 {
		return ""
	}
	return fmt.Sprintf("%.1f / %.1f MB", float64(a.upd.dlDone)/1e6, float64(a.upd.dlTotal)/1e6)
}

// splitNotes：发版说明里「## English」一行之后是英文。它排在中文的「### 下载」段后面，
// 1.0.9 及更早的应用读到「下载」就停，不会把英文也显示出来。
func splitNotes(s string) (zh, english string) {
	lines := strings.SplitAfter(s, "\n")
	for i, ln := range lines {
		if strings.TrimSpace(ln) == "## English" {
			return strings.Join(lines[:i], ""), strings.Join(lines[i+1:], "")
		}
	}
	return s, ""
}

var notesCut = regexp.MustCompile(`^#{2,3}\s*(下载|Download)`)

// cleanNotes：去掉开头的「## Toskr x.y.z」标题，从「### 下载」起整段不要（机型表 + 安装说明）。
func cleanNotes(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	var out []string
	for i, ln := range lines {
		t := strings.TrimSpace(ln)
		if notesCut.MatchString(t) {
			break
		}
		if len(out) == 0 && (t == "" || strings.HasPrefix(t, "# ") || strings.HasPrefix(t, "## ")) && i < 3 {
			continue
		}
		out = append(out, ln)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// notesSummary：设置页一行摘要——第一条要点的纯文本。
func notesSummary(md string) string {
	for _, ln := range strings.Split(md, "\n") {
		t := strings.TrimSpace(ln)
		if t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, "|") {
			continue
		}
		t = strings.TrimLeft(t, "-*+ ")
		return strings.NewReplacer("**", "", "`", "").Replace(t)
	}
	return ""
}

func parseVer(v string) []int {
	v, _, _ = strings.Cut(strings.TrimPrefix(v, "v"), "-")
	var out []int
	for _, p := range strings.Split(v, ".") {
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil
		}
		out = append(out, n)
	}
	return out
}

func cmpVer(a, b string) int {
	x, y := parseVer(a), parseVer(b)
	for i := range max(len(x), len(y)) {
		var p, q int
		if i < len(x) {
			p = x[i]
		}
		if i < len(y) {
			q = y[i]
		}
		if c := cmp.Compare(p, q); c != 0 {
			return c
		}
	}
	return 0
}

// noteDate：「12月1日」/「Dec 1」。
func noteDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	t = t.Local()
	if langEN.Load() {
		return t.Format("Jan 2")
	}
	return fmt.Sprintf("%d月%d日", t.Month(), t.Day())
}

// ── 新版本内容：更新后第一次启动，气泡「已更新到 vX · 点击查看新内容」→ 同一个时间线浮层 ──
// 版本记录在数据目录小文件里。没有记录（新装、或刚引入这项功能）只记下当前版本、不提醒；
// 关掉自动检查更新时不连网，同样只记版本。

var seenFile = func() string { return filepath.Join(dataDir(), "toskr-seen-version.txt") } // 测试替换

// checkWhatsNew 在后台 goroutine 里调用；给出了气泡返回 true。
func (a *app) checkWhatsNew() bool {
	cur := currentVersion()
	b, err := os.ReadFile(seenFile())
	prev := strings.TrimSpace(string(b))
	if cur == "" || parseVer(cur) == nil || prev == cur {
		return false
	}
	if werr := os.WriteFile(seenFile(), []byte(cur+"\n"), 0o600); werr != nil {
		diag.Push("更新: 写版本记录失败 %v", werr)
		return false // 记不下来就不提醒，免得每次启动都弹
	}
	if err != nil || parseVer(prev) == nil || cmpVer(prev, cur) >= 0 || !a.store.Settings().AutoCheckOn() {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	rels, ferr := fetchReleases(ctx)
	notes := pickNotes(rels, prev, cur)
	if len(notes) == 0 {
		diag.Push("更新: 已从 v%s 更新到 v%s，没读到说明 %v", prev, cur, ferr)
		return false
	}
	diag.Push("更新: 已从 v%s 更新到 v%s，提示新内容", prev, cur)
	a.onMain(func() {
		a.upd.news, a.upd.newsFrom = notes, prev
		a.upd.pendingOpen, a.upd.newsPending = false, true
		a.showHUD("info", fmt.Sprintf(tr("已更新到 v%s · 点击查看新内容"), cur))
	})
	return true
}

// openWhatsNew：点「已更新到 vX」气泡。
func (a *app) openWhatsNew() {
	a.upd.newsPending = false
	if len(a.upd.news) == 0 {
		return
	}
	a.upd.newsOpen = true
	if a.panel != nil && !a.panel.IsVisible() {
		a.showPanel()
	}
}

// newsNodes：本机版本在最上（实心点），往下是跨过的各版，更新前的版本标「更新前」。
func newsNodes(notes []relNote, from string) (nodes []tlNode, more bool) {
	for i, n := range notes {
		t := tlNode{version: n.Version, body: n.text(), date: n.Date, latest: i == 0}
		switch {
		case i == 0:
			t.label = tr("当前版本")
		case cmpVer(n.Version, from) == 0:
			t.label = tr("更新前")
		}
		nodes = append(nodes, t)
	}
	more = len(notes) == maxNoteVersions && cmpVer(notes[len(notes)-1].Version, from) > 0
	return nodes, more
}

// ── 跳过此版本：记在数据目录的小文件里（只是一条提醒偏好，不进加密数据、不动数据结构版本）──

var skipFile = func() string { return filepath.Join(dataDir(), "toskr-skipped-update.txt") } // 测试替换

func (a *app) skippedVersion() string {
	if !a.upd.skipLoaded {
		b, err := os.ReadFile(skipFile())
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			diag.Push("更新: 读跳过记录失败 %v", err)
		}
		a.upd.skipped, a.upd.skipLoaded = strings.TrimSpace(string(b)), true
	}
	return a.upd.skipped
}

// skipUpdate：这一版不再自动提醒（手动检查照常能看到，更新的版本照常提醒）。
func (a *app) skipUpdate(version string) {
	if err := os.WriteFile(skipFile(), []byte(version+"\n"), 0o600); err != nil {
		diag.Push("更新: 写跳过记录失败 %v", err)
		a.showHUD("warn", tr("跳过失败：")+errText(err))
		return
	}
	diag.Push("更新: 跳过 v%s", version)
	a.upd.skipped, a.upd.skipLoaded = version, true
	a.upd.avail, a.upd.dialogOpen, a.upd.pendingOpen = nil, false, false
	a.updateMsg = ""
	a.showHUD("info", fmt.Sprintf(tr("已跳过 v%s，有更新的版本时再提醒"), version))
	a.redrawSettings()
}

func init() {
	for k, v := range map[string]string{
		"软件更新": "Software update", "将从 v%s 更新到 v%s": "Updating from v%s to v%s", "将从 v%s 更新到 v%s，包含 %d 个版本": "Updating from v%s to v%s, %d {version|versions}",
		"最新": "Latest", "上一版本": "Previous", "当前版本": "Current", "已安装": "Installed",
		"正在读取更新说明…": "Loading release notes…", "常规改进与问题修复。": "General improvements and fixes.",
		"下载并安装 v%s": "Download and install v%s", "稍后": "Later", "跳过此版本": "Skip this version", "在 GitHub 查看": "View on GitHub",
		"增量下载 %s": "Delta update %s", "增量下载 %s（完整包 %s）": "Delta update %s (full %s)", "下载 %s": "Download %s", " · 完成后自动重启": " · restarts when done", "下载中，完成后自动重启": "Downloading. Restarts when done.", "增量包不可用，改下完整包": "Delta failed, getting full update",
		"已跳过 v%s，有更新的版本时再提醒": "Skipped v%s. You'll be told about newer versions.", "跳过失败：": "Couldn't skip: ",
		"本次更新内容": "What's new", "已更新到 v%s": "Updated to v%s", "从 v%s 更新而来，以下是新内容": "Updated from v%s. Here's what's new.",
		"已更新到 v%s · 点击查看新内容": "Updated to v%s · Click to see what's new", "好的": "OK", "更新前": "Before update", "查看": "View", "更早的版本见 GitHub": "Earlier versions on GitHub",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
