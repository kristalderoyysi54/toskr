package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// ---- A4 含密钥的剪贴：短暂保留 ----
//
// 设置「含密钥的条目」三档（Settings.ClipSecretTTL）：
//   - ""（默认）10 分钟后删；
//   - "once" 用一次就删：经 Toskr 发送 / 复制一次后立即删，没用过的同样 10 分钟后删；
//   - "normal" 按普通保留时长。
//
// 规则只管生效时刻（Settings.ClipSecretFrom：首次运行、或从「按保留时长」切回时记下）之后复制的条目，
// 之前的历史照普通保留期——升级或改设置不会一次删光（同调短保留时长要先确认的约定）。
// 置顶的、已收下的不删。到点删除随 clipTick 扫描（启动时一次，之后每 30 秒，主线程），关机期间到点的启动即补删。
// 删除可撤销：撤销 = 放回原位并置顶（置顶的不再自动删）。到点删除时系统剪贴板里还是同一段内容就一并清空；
// 用一次就删那次不清（用户正要粘贴）。

const secretTTL = 10 * time.Minute

// secretDeadline：这条按密钥短保留规则的删除时刻；不适用时 ok = false。
func (a *app) secretDeadline(n store.Note) (time.Time, bool) {
	return a.secretDeadlineIn(a.store.Settings(), n)
}

func (a *app) secretDeadlineIn(st store.Settings, n store.Note) (time.Time, bool) {
	if st.ClipSecretTTL == "normal" || n.Section != store.SectionClipboard || n.Kept || n.CreatedAt.Before(st.ClipSecretFrom) ||
		!a.secretHeld(n) || a.store.SavedSection(n) != "" { // 便宜的先查；检出结果按条缓存
		return time.Time{}, false
	}
	return n.CreatedAt.Add(secretTTL), true
}

const secretHeldMax = 1 << 20 // 超过 1MB 的剪贴不扫（只扫一次、按内容缓存，再大也不常见）

// heldSecret：按短保留规则看这条剪贴是否含密钥。与行上打码（secretFinds）分开判：打码跳过模糊的、链接、超长文本，
// 删除不能跟着跳过（模糊本是为了隐私，链接里常带 ?api_key=，长日志里常夹着 key）；「隐私检查」总开关关掉也照扫——
// 「含密钥的条目」是单独的设置，只沿用用户停用的类别与自定义字段。不读 app 状态，剪贴协程里也能用。
func heldSecret(n store.Note, r core.Rules) bool {
	if n.Kind == "image" || n.Text == "" || len(n.Text) > secretHeldMax { // 图片：识别文字里有密钥时不留识别结果
		return false
	}
	r.Off = false
	for _, f := range core.Scan(n.Text, r) {
		if secretCats[f.Category] {
			return true
		}
	}
	return false
}

// secretHeld：heldSecret 按条、按内容缓存（主线程；剪贴页每帧都可能问）。
func (a *app) secretHeld(n store.Note) bool {
	h := fnv.New64a()
	h.Write([]byte(n.Kind))
	h.Write([]byte(n.Text))
	key := h.Sum64()
	if c, ok := a.heldCache[n.ID]; ok && c.key == key {
		return c.held
	}
	held := heldSecret(n, a.scanRules())
	if a.heldCache == nil {
		a.heldCache = map[string]heldHit{}
	}
	a.heldCache[n.ID] = heldHit{key, held}
	return held
}

type heldHit struct {
	key  uint64
	held bool
}

// setSecretTTL：设置里改档。从「按保留时长」切到会删的两档时重记生效时刻——这之前复制的不受影响。
func (a *app) setSecretTTL(mode string) {
	now := a.now()
	a.patchSettings(func(x *store.Settings) {
		if x.ClipSecretTTL == "normal" && mode != "normal" {
			x.ClipSecretFrom = now
		}
		x.ClipSecretTTL = mode
	})
}

// secretSweep：删掉到点的含密钥剪贴，返回是否还有在倒计时的（剪贴页据此每 30 秒重绘）。
func (a *app) secretSweep(now time.Time) (pending bool) {
	st := a.store.Settings()
	if st.ClipSecretTTL == "normal" {
		return false
	}
	var due []store.Note
	for _, n := range a.store.Section(store.SectionClipboard) {
		if d, ok := a.secretDeadlineIn(st, n); ok {
			if now.Before(d) {
				pending = true
			} else {
				due = append(due, n)
			}
		}
	}
	if len(due) == 0 {
		return pending
	}
	cnt, undo := a.dropSecrets(due, true)
	diag.Push("剪贴: 含密钥到期删除 %d 条", cnt)
	msg := tr("已删除含密钥的剪贴（满 10 分钟）")
	if cnt > 1 {
		msg = trn("已删除 %d 条含密钥的剪贴（满 10 分钟）", cnt)
	}
	a.showHUDUndo("ok", msg, undo)
	return pending
}

// dropSecrets：删掉这些剪贴，返回删掉的条数与撤销函数（放回原位并置顶）。
// clearBoard：系统剪贴板里还是其中某条的原文时一并清空（自己写入，监听不会再收回来）。
func (a *app) dropSecrets(ns []store.Note, clearBoard bool) (int, func()) {
	type gone struct {
		n   store.Note
		pos int
	}
	var board string
	if clearBoard {
		board, _ = a.sys.ReadString()
	}
	var del []gone
	clear := false
	for _, n := range ns {
		if x, pos, ok := a.store.Delete(n.ID); ok {
			del = append(del, gone{x, pos})
			clear = clear || board != "" && board == x.Text
		}
	}
	if clear {
		core.WriteOwn(a.sys, nil)
	}
	return len(del), func() {
		for i := len(del) - 1; i >= 0; i-- { // 倒序放回，位置才对得上
			_ = a.store.Restore(del[i].n, del[i].pos)
			_ = a.store.SetKept(del[i].n.ID, true)
		}
	}
}

// secretOnce：「用一次就删」且这条在规则内。
func (a *app) secretOnce(n store.Note) bool {
	if a.store.Settings().ClipSecretTTL != "once" {
		return false
	}
	_, ok := a.secretDeadline(n)
	return ok
}

// dropUsedSecrets：「用一次就删」时，刚发送 / 复制成功的几条里含密钥的立即删掉，
// 并把删除并进这次的结果气泡（可撤销）；删了返回 true（调用方不再另弹气泡）。多目标发送进行中不删（后面的目标还要发）。
func (a *app) dropUsedSecrets(ids []string, kind, msg string) bool {
	if a.store.Settings().ClipSecretTTL != "once" || a.fanout != nil {
		return false
	}
	var used []store.Note
	for _, id := range ids {
		if n, ok := a.store.Note(id); ok && a.secretOnce(n) {
			used = append(used, n)
		}
	}
	if len(used) == 0 {
		return false
	}
	cnt, undo := a.dropSecrets(used, false)
	diag.Push("剪贴: 含密钥用过即删 %d 条", cnt)
	a.showHUDUndo(kind, msg+" · "+tr("含密钥的剪贴已删除"), undo)
	return true
}

// copySecretOnce：剪贴行「复制」遇到用一次就删的条目——自己写剪贴板（监听不收回来，否则删掉后又多出一条），随后删掉。
func (a *app) copySecretOnce(n store.Note) bool {
	if !a.secretOnce(n) {
		return false
	}
	core.WriteOwn(a.sys, []macos.Item{{macos.TypeString: []byte(n.Text)}})
	return a.dropUsedSecrets([]string{n.ID}, "ok", tr("已复制"))
}

// secretMeta：行与速览里密钥那一项的文字——在倒计时的写「含密钥 · N 分后删除」（模糊的不写是什么，只写剩余时间），其余「含密钥 · 按住查看」。
func (a *app) secretMeta(n store.Note) (string, float32, bool) {
	d, ok := a.secretDeadline(n)
	if !ok {
		return tr("含密钥 · 按住查看"), 0, false
	}
	left := d.Sub(a.now())
	msg := "含密钥 · %d 分后删除"
	if n.Blur {
		msg = "%d 分后删除"
	}
	return fmt.Sprintf(tr(msg), minutesLeft(left)), float32(min(max(left.Seconds()/secretTTL.Seconds(), 0), 1)), true
}

func minutesLeft(d time.Duration) int { return max(int(math.Ceil(d.Minutes())), 1) }

// secretRing：剩余时间的小圆环（满圈 = 10 分钟），状态色只落在这一圈细线上。
func secretRing(c *ui.Context, k tokens, frac float32) {
	ui.Box(c).Size(11, 11).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
		strokeRing(p, r, 1.5, frac, k.muted.Alpha(0.28), k.amberText)
	})
}

// strokeRing：贴着 r 内侧画一圈，从正上方顺时针把 frac 那么多画成 arc 的颜色。
func strokeRing(p *ui.Painter, r ui.Rect, width, frac float32, base, arc ui.Color) {
	cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-max(1, width/2)
	var track ui.Path
	ellipsePath(&track, cx, cy, rad, rad)
	p.StrokePath(&track, width, base)
	var path ui.Path
	steps := max(int(frac*36), 1)
	for i := 0; i <= steps; i++ {
		t := -math.Pi/2 + 2*math.Pi*float64(frac)*float64(i)/float64(steps)
		x, y := cx+rad*float32(math.Cos(t)), cy+rad*float32(math.Sin(t))
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	p.StrokePath(&path, width, arc)
}

// secretTTLModes：设置里三档的取值（与 segmented 的下标对应）。
var secretTTLModes = []string{"once", "", "normal"}

func secretTTLHint(mode string) string {
	switch mode {
	case "once":
		return tr("用过一次或满 10 分钟就删，置顶的不删")
	case "normal":
		return tr("与其他剪贴一样按保留时长清理")
	}
	return tr("10 分钟后删除，置顶的不删")
}

func init() {
	for k, v := range map[string]string{
		"已删除含密钥的剪贴（满 10 分钟）":      "Deleted a clip with a secret (10 min passed)",
		"已删除 %d 条含密钥的剪贴（满 10 分钟）": "Deleted %d {clip|clips} with secrets (10 min passed)",
		"含密钥的剪贴已删除":               "clip with secret deleted",
		"含密钥 · %d 分后删除":           "Secret · deleted in %d min",
		"%d 分后删除":                 "Deleted in %d min",
		"含密钥的条目":                  "Clips with secrets",
		"用一次就删":                   "Delete after use",
		"10 分钟后删":                 "After 10 min",
		"按保留时长":                   "Normal retention",
		"用过一次或满 10 分钟就删，置顶的不删":    "Deleted after one use or 10 min; pinned ones stay",
		"与其他剪贴一样按保留时长清理":          "Cleaned up like other clips",
		"10 分钟后删除，置顶的不删":          "Deleted after 10 min; pinned ones stay",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
