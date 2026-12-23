package main

import (
	"fmt"
	"hash/fnv"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/store"
)

// 剪贴页的内容识别与顺手处理（选项页 tasks/clip-mockups/list-options.html，用户 2026-11-30 选定 F2 A3 C2 C5 D1 D2）：
//   - F2 行里的时间不重复分段头：「刚刚」段不写，其余段写时刻；
//   - A3 色值、路径、带跟踪参数的链接按内容显示；
//   - C2 多选按点选顺序发送；
//   - C5 搜索命中在正文深处时显示命中处前后的文字；
//   - D1 高风险凭据在行和速览里打码，按住才显示；
//   - D2 一键处理：去跟踪参数、HEX↔RGB、多行合并成一行。

// ---- F2 ----

// objTime：物件行元数据里的时间。置顶段与「按来源」视图没有时间分段，仍写相对时间；其余按所在时间段：
// 「刚刚」不写（分段头已写），一小时内 / 今天 / 昨天写时刻，7 天内写星期 + 时刻，更早写日期。
func (a *app) objTime(n store.Note) string {
	now := a.now()
	if n.Kept || a.clipView == "source" {
		return ago(n.CreatedAt, now)
	}
	return clipTimeInBand(n.CreatedAt, now)
}

func clipTimeInBand(t, now time.Time) string {
	d := now.Sub(t)
	switch {
	case d < 15*time.Minute:
		return ""
	case d < time.Hour || sameDay(t, now) || sameDay(t, now.AddDate(0, 0, -1)):
		return clockText(t, "15:04")
	case d < 7*24*time.Hour:
		return weekdayLabel(int(t.Weekday())) + " " + clockText(t, "15:04")
	case t.Year() != now.Year():
		return t.Format("2006/1/2")
	case langEN.Load():
		return t.Format("Jan 2")
	}
	return t.Format("1月2日")
}

// ---- A3 / D2：色值、路径、链接 ----

var (
	hexColorRe = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)
	rgbColorRe = regexp.MustCompile(`^rgba?\(\s*(\d{1,3})\s*,\s*(\d{1,3})\s*,\s*(\d{1,3})\s*(?:,\s*(0|1|0?\.\d+|1\.0+)\s*)?\)$`)
)

// clipColor：整条内容是一个色值（#RGB / #RRGGBB / #RRGGBBAA / rgb() / rgba()）。a 为 1 表示不透明；hex 表示原文是十六进制写法。
type clipColor struct {
	r, g, b uint8
	a       float64
	hex     bool
}

func parseClipColor(s string) (clipColor, bool) {
	if len(s) > 64 {
		return clipColor{}, false
	}
	s = strings.TrimSpace(s)
	if m := hexColorRe.FindStringSubmatch(s); m != nil {
		h := m[1]
		if len(h) == 3 {
			h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
		}
		v, _ := strconv.ParseUint(h, 16, 32)
		col := clipColor{a: 1, hex: true}
		if len(h) == 8 {
			col.a = float64(v&0xff) / 255
			v >>= 8
		}
		col.r, col.g, col.b = uint8(v>>16), uint8(v>>8), uint8(v)
		return col, true
	}
	if m := rgbColorRe.FindStringSubmatch(strings.ToLower(s)); m != nil {
		var ch [3]uint8
		for i := range 3 {
			v, _ := strconv.Atoi(m[i+1])
			if v > 255 {
				return clipColor{}, false
			}
			ch[i] = uint8(v)
		}
		col := clipColor{r: ch[0], g: ch[1], b: ch[2], a: 1}
		if m[4] != "" {
			col.a, _ = strconv.ParseFloat(m[4], 64)
		}
		return col, true
	}
	return clipColor{}, false
}

func (c clipColor) hexString() string {
	s := fmt.Sprintf("#%02X%02X%02X", c.r, c.g, c.b)
	if c.a < 1 {
		s += fmt.Sprintf("%02X", int(c.a*255+0.5))
	}
	return s
}

func (c clipColor) rgbString() string {
	if c.a < 1 {
		return fmt.Sprintf("rgba(%d, %d, %d, %s)", c.r, c.g, c.b, strconv.FormatFloat(roundTo(c.a, 2), 'f', -1, 64))
	}
	return fmt.Sprintf("rgb(%d, %d, %d)", c.r, c.g, c.b)
}

// runesPrefix：s 的前 n 个字。
func runesPrefix(s string, n int) string {
	for i := range s {
		if n == 0 {
			return s[:i]
		}
		n--
	}
	return s
}

func roundTo(v float64, d int) float64 {
	p := 1.0
	for range d {
		p *= 10
	}
	return float64(int(v*p+0.5)) / p
}

// clipPath：整条内容是一个本机文件路径（/ ~/ ./ ../ 开头、单行、不含空白与协议）：拆成目录与文件名。
func clipPath(s string) (dir, base string, ok bool) {
	s = strings.TrimSpace(s)
	if len(s) < 3 || len(s) > 1024 || strings.Contains(s, "://") || strings.IndexFunc(s, unicode.IsSpace) >= 0 {
		return "", "", false
	}
	if !(strings.HasPrefix(s, "/") || strings.HasPrefix(s, "~/") || strings.HasPrefix(s, "./") || strings.HasPrefix(s, "../")) {
		return "", "", false
	}
	t := strings.TrimSuffix(s, "/")
	i := strings.LastIndex(t, "/")
	if i < 0 || i == len(t)-1 || t == "~" {
		return "", "", false
	}
	dir, base = s[:i+1], s[i+1:]
	if strings.Count(t, "/") < 2 && !strings.ContainsRune(base, '.') { // 「/开头的一个词」更像正文：至少两级目录或带扩展名
		return "", "", false
	}
	return dir, base, true
}

// pathExt：文件名的扩展名（小写、最多 4 个字符），目录（以 / 结尾）或没有扩展名为空。
func pathExt(base string) string {
	if strings.HasSuffix(base, "/") {
		return ""
	}
	i := strings.LastIndex(base, ".")
	if i <= 0 || i == len(base)-1 || len(base)-i-1 > 4 {
		return ""
	}
	return strings.ToLower(base[i+1:])
}

// smartText：可以按内容显示的纯文字剪贴（没有标题、图片、模糊）。
func smartText(n store.Note) bool {
	return !n.Blur && (n.Kind == "" || n.Kind == "code") && strings.TrimSpace(n.Title) == "" && len(n.MediaFiles()) == 0
}

func noteColor(n store.Note) (clipColor, bool) {
	if !smartText(n) {
		return clipColor{}, false
	}
	return parseClipColor(n.Text)
}

func notePath(n store.Note) (dir, base string, ok bool) {
	if !smartText(n) {
		return "", "", false
	}
	return clipPath(n.Text)
}

// trackingParam：常见的跟踪参数（只认这些，宁可漏不可错删）。
func trackingParam(k string) bool {
	k = strings.ToLower(k)
	if strings.HasPrefix(k, "utm_") {
		return true
	}
	switch k {
	case "fbclid", "gclid", "dclid", "msclkid", "yclid", "igshid", "mc_cid", "mc_eid", "_hsenc", "_hsmi", "spm", "vd_source", "share_source", "share_medium":
		return true
	}
	return false
}

// stripTracking 去掉链接里的跟踪参数，其余参数原样保留顺序与编码。没有跟踪参数时 ok 为 false。
func stripTracking(raw string) (out string, ok bool) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.RawQuery == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return raw, false
	}
	var keep []string
	for _, kv := range strings.Split(u.RawQuery, "&") {
		k, _, _ := strings.Cut(kv, "=")
		if kk, err := url.QueryUnescape(k); err == nil && trackingParam(kk) {
			ok = true
			continue
		}
		if kv != "" {
			keep = append(keep, kv)
		}
	}
	if !ok {
		return raw, false
	}
	u.RawQuery = strings.Join(keep, "&")
	return u.String(), true
}

// linkQuery：链接带跟踪参数时返回原样的查询串（行上淡色显示，提示可以一键去掉）。
func linkQuery(n store.Note) string {
	if n.Kind != "link" {
		return ""
	}
	raw := cmpOr(n.URL, n.Text)
	if _, ok := stripTracking(raw); !ok {
		return ""
	}
	u, _ := url.Parse(strings.TrimSpace(raw))
	return u.RawQuery
}

// clipFix 是一条剪贴适用的一键处理（D2）：每条最多一个。
type clipFix struct {
	label string // 钮上的字（两三个字）
	done  string // 处理后的提示
	out   string // 处理后的正文
}

func clipFixOf(n store.Note) (clipFix, bool) {
	if n.Blur {
		return clipFix{}, false
	}
	if n.Kind == "link" {
		if out, ok := stripTracking(cmpOr(n.URL, n.Text)); ok {
			return clipFix{tr("去参数"), tr("已去掉跟踪参数"), out}, true
		}
		return clipFix{}, false
	}
	if col, ok := noteColor(n); ok {
		if col.hex {
			return clipFix{tr("转 RGB"), tr("已转成 RGB"), col.rgbString()}, true
		}
		return clipFix{tr("转 HEX"), tr("已转成 HEX"), col.hexString()}, true
	}
	if out, ok := joinLines(n); ok {
		return clipFix{tr("合并行"), tr("已合并成一行"), out}, true
	}
	return clipFix{}, false
}

// joinLines：2–12 行、每行不超过 120 字的普通文字合并成一行；中文之间直接相连，西文之间补一个空格。代码、带图、图文不合并。
func joinLines(n store.Note) (string, bool) {
	if n.Kind != "" || len(n.Text) > 4000 || isCode(n) || len(n.MediaFiles()) > 0 || store.HasMixedContent(n.Blocks) {
		return "", false
	}
	var lines []string
	for _, l := range strings.Split(n.Text, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			if runesUpTo(l, 121) > 120 {
				return "", false
			}
			lines = append(lines, l)
		}
	}
	if len(lines) < 2 || len(lines) > 12 {
		return "", false
	}
	var b strings.Builder
	for i, l := range lines {
		if i > 0 {
			prev, _ := utf8.DecodeLastRuneInString(lines[i-1])
			next, _ := utf8.DecodeRuneInString(l)
			if !wideRune(prev) && !wideRune(next) {
				b.WriteByte(' ')
			}
		}
		b.WriteString(l)
	}
	return b.String(), true
}

func wideRune(r rune) bool {
	return unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r) ||
		r >= 0x3000 && r <= 0x303f || r >= 0xff00 && r <= 0xffef // 中日文标点、全角符号
}

// applyClipFix 执行一键处理，气泡带撤销。链接改写后网页标题与图标沿用（地址只少了跟踪参数，页面没变）。
func (a *app) applyClipFix(n store.Note, f clipFix) {
	prev, title, icon := n.Text, n.LinkTitle, n.LinkIcon
	keepMeta := func() {
		if x, ok := a.store.Note(n.ID); ok && x.Kind == "link" && (title != "" || icon != "") {
			a.store.SetLinkMeta(n.ID, x.URL, title, icon)
		}
	}
	if err := a.store.Update(n.ID, f.out); err != nil {
		a.showHUD("warn", tr("处理失败：")+errText(err))
		return
	}
	keepMeta()
	a.reload()
	a.showHUDUndo("ok", f.done, func() {
		_ = a.store.Update(n.ID, prev)
		keepMeta()
		a.reload()
	})
}

// ---- C5 ----

// searchSnippet：q 在 s 里第一次命中处前后的一段（换行换成空格），命中前留 before 个字，总长约 total 个字；
// 前面截掉了补「…」。没命中返回空串。大小写不敏感（转换改变字节长度的极少数文字按原样匹配）。
func searchSnippet(s, q string, before, total int) string {
	q = strings.TrimSpace(q)
	if q == "" {
		return ""
	}
	ls, lq := strings.ToLower(s), strings.ToLower(q)
	if len(ls) != len(s) {
		ls, lq = s, q
	}
	i := strings.Index(ls, lq)
	if i < 0 {
		return ""
	}
	start := i
	for n := 0; start > 0 && n < before; n++ {
		_, sz := utf8.DecodeLastRuneInString(s[:start])
		start -= sz
	}
	end := start
	for n := 0; end < len(s) && n < total; n++ {
		_, sz := utf8.DecodeRuneInString(s[end:])
		end += sz
	}
	end = max(end, i+len(q))
	out := strings.Join(strings.Fields(s[start:end]), " ")
	if start > 0 {
		out = "…" + out
	}
	return out
}

// hasHit：s 里有 q（大小写不敏感）。
func hasHit(s, q string) bool {
	q = strings.TrimSpace(q)
	return q != "" && strings.Contains(strings.ToLower(s), strings.ToLower(q))
}

// ---- D1 ----

// secretCats：行上打码的类别——只认高风险凭据与用户自定义的敏感字段；邮箱、手机号这类提示级不打码。
var secretCats = map[string]bool{"privateKey": true, "authorization": true, "apiKey": true, "databaseUrl": true, "cookie": true, "session": true, "custom": true}

const secretScanMax = 20000 // 超过这个长度的剪贴不扫（每帧都可能要用，结果按内容缓存）

type secretHit struct {
	key string
	fs  []core.Finding
}

// secretFinds：这条剪贴里要打码的片段（按内容缓存；模糊、图片、超长的不扫；隐私检查关掉时不打码）。
func (a *app) secretFinds(n store.Note) []core.Finding {
	if n.Blur || n.Kind == "image" || n.Kind == "link" || n.Text == "" || len(n.Text) > secretScanMax {
		return nil
	}
	h := fnv.New64a()
	h.Write([]byte(n.Text))
	key := strconv.FormatUint(h.Sum64(), 36)
	if c, ok := a.secretCache[n.ID]; ok && c.key == key {
		return c.fs
	}
	var fs []core.Finding
	for _, f := range core.Scan(n.Text, a.scanRules()) {
		if secretCats[f.Category] {
			fs = append(fs, f)
		}
	}
	slices.SortFunc(fs, func(x, y core.Finding) int { return x.Start - y.Start })
	if a.secretCache == nil {
		a.secretCache = map[string]secretHit{}
	}
	a.secretCache[n.ID] = secretHit{key, fs}
	return fs
}

// maskSecrets 把命中的片段换成一串圆点（前缀如「DB_PASSWORD=」保留，看得出是哪一项）。
func maskSecrets(s string, fs []core.Finding) string {
	var b strings.Builder
	at := 0
	for _, f := range fs {
		if f.Start < at || f.End > len(s) || f.Start >= f.End {
			continue
		}
		b.WriteString(s[at:f.Start])
		b.WriteString("••••••••")
		at = f.End
	}
	b.WriteString(s[at:])
	return b.String()
}

// shownNote：行 / 速览里画的那一份——有凭据且没按住时正文打码。动作（发送、复制等）仍用原文。
func (a *app) shownNote(n store.Note, reveal bool) (store.Note, bool) {
	fs := a.secretFinds(n)
	if len(fs) == 0 {
		return n, false
	}
	if !reveal {
		n.Text = maskSecrets(n.Text, fs)
		n.Blocks, n.HTML = nil, ""
	}
	return n, true
}

// ---- C2 ----

// syncChosenOrder：剪贴页多选记下点选的先后。已取消的去掉；新勾上的按列表顺序接在后面（一次框选 / 全选进来的多条）。
func (a *app) syncChosenOrder() {
	seen := make(map[string]bool, len(a.chosenOrder))
	out := a.chosenOrder[:0]
	for _, id := range a.chosenOrder {
		if a.chosen.Has(id) && !seen[id] {
			out = append(out, id)
			seen[id] = true
		}
	}
	if len(out) < a.chosen.Len() {
		for _, n := range a.notes {
			if a.chosen.Has(n.ID) && !seen[n.ID] {
				out = append(out, n.ID)
				seen[n.ID] = true
			}
		}
	}
	if len(out) < a.chosen.Len() { // 勾上之后还没轮到记顺序就被搜索 / 视图滤掉的
		for _, n := range a.store.Section(store.SectionClipboard) {
			if a.chosen.Has(n.ID) && !seen[n.ID] {
				out = append(out, n.ID)
				seen[n.ID] = true
			}
		}
	}
	a.chosenOrder = out
}

// chosenStack：批量条左端按点选顺序叠放所选的物件（最多 5 个，缩小、斜放、依次错开），一眼看出要发哪几条、按什么顺序（C2）。
func (a *app) chosenStack(c *ui.Context, k tokens) {
	ids := a.chosenOrder
	if len(ids) > 5 {
		ids = ids[:5]
	}
	a.noRank = true
	defer func() { a.noRank = false }()
	ui.Row(c).Height(24).Padding(0, 6, 0, 2).AlignItems(ui.Center).IgnoreInput(true).Key("chosen-stack").Children(func() {
		for _, id := range ids {
			n, ok := a.store.Note(id)
			if !ok || !hasObject(n) { // 文字类的行没有物件，这里也不画（顺序号在行上）
				continue
			}
			ui.Box(c).Size(13, 24).Key("cs-" + id).Children(func() { // 缩小的物件上不再画顺序号：叠放的先后已经是顺序
				ui.Box(c).Absolute().Left(-14).Top(-13).Size(42, 50).Center().Scale(0.42, 0.42).Children(func() { a.objectFace(c, k, n, false) })
			})
		}
	})
}

// chosenRank：这一条在多选里是第几个点的（从 1 起；没选 0）。
func (a *app) chosenRank(id string) int {
	return slices.Index(a.chosenOrder, id) + 1
}

func init() {
	for k, v := range map[string]string{
		"去参数": "Clean", "已去掉跟踪参数": "Tracking removed", "转 RGB": "To RGB", "已转成 RGB": "Converted to RGB",
		"转 HEX": "To HEX", "已转成 HEX": "Converted to HEX", "合并行": "Join", "已合并成一行": "Joined into one line",
		"处理失败：": "Couldn’t apply: ", "折叠「%s」": "Collapse “%s”", "合并 %d 条": "Merged %d", "含密钥 · 按住查看": "Secret · hold to view", "含密钥": "Contains a secret",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
