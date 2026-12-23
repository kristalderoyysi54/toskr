package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

var barkIdleSeconds = macos.InputIdleSeconds

const barkKeychainItem = "Bark push"

var barkVault interface {
	Get(string) ([]byte, error)
	Set(string, []byte) error
	Delete(string) error
} = mygo.Secrets

var barkClient = &http.Client{
	Timeout:       8 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type barkTarget struct{ host, key string }

var barkKeyPattern = regexp.MustCompile("^[A-Za-z0-9_-]{1,256}$")

// 接受设备密钥，或 Bark 应用复制的示例网址。示例正文、查询参数和片段不入库。
func parseBarkTarget(raw string) (barkTarget, bool) {
	raw = strings.TrimSpace(raw)
	if barkKeyPattern.MatchString(raw) && raw != "push" {
		return barkTarget{"api.day.app", raw}, true
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || len(u.Host) > 255 || strings.HasSuffix(u.Host, ":") || strings.Contains(u.Host, "%") {
		return barkTarget{}, false
	}
	if port := u.Port(); port != "" {
		if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
			return barkTarget{}, false
		}
	}
	key, _, _ := strings.Cut(strings.TrimPrefix(u.EscapedPath(), "/"), "/")
	if !barkKeyPattern.MatchString(key) || key == "push" {
		return barkTarget{}, false
	}
	return barkTarget{u.Host, key}, true
}

func (b barkTarget) address() string { return "https://" + b.host + "/" + b.key }
func (b barkTarget) id() [32]byte    { return sha256.Sum256([]byte(b.address())) }

func readBarkTarget() (barkTarget, error) {
	raw, err := barkVault.Get(barkKeychainItem)
	if err != nil {
		return barkTarget{}, err
	}
	target, ok := parseBarkTarget(string(raw))
	if !ok {
		return barkTarget{}, errors.New("invalid Bark device")
	}
	return target, nil
}

type fuseBarkStatus struct {
	text   string
	failed bool
}

func barkFailed(text string) fuseBarkStatus { return fuseBarkStatus{text: text, failed: true} }

// 密钥只在请求体中。服务端错误正文、请求网址和底层网络错误不进入界面或历史。
func sendBark(ctx context.Context, id [32]byte, title, body string) fuseBarkStatus {
	if ctx.Err() != nil {
		return fuseBarkStatus{}
	}
	target, err := readBarkTarget()
	if err != nil || target.id() != id {
		return barkFailed(trAs("Bark 设备已更改或不可用，请重新配置", "Bark device changed or unavailable"))
	}
	data, _ := json.Marshal(map[string]string{"device_key": target.key, "title": title, "body": body, "group": "Toskr"})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://"+target.host+"/push", bytes.NewReader(data))
	if err != nil {
		return barkFailed(trAs("Bark 地址无效", "Invalid Bark address"))
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	res, err := barkClient.Do(req)
	if err != nil {
		return barkFailed(trAs("Bark 连接失败，请检查网络与服务", "Bark connection failed"))
	}
	defer res.Body.Close()
	var result struct {
		Code int `json:"code"`
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 8192)).Decode(&result) != nil || result.Code != 200 {
		return barkFailed(trAs("Bark 未接受推送，请检查设备密钥", "Bark rejected the push. Check the key."))
	}
	return fuseBarkStatus{text: trAs("Bark 已接收", "Accepted by Bark")}
}

type fuseBarkDevice struct {
	host, input                            string
	id                                     [32]byte
	busy, loaded, changing, removing, jump bool
	status                                 fuseBarkStatus
	pushFailed                             bool // 规则触发的推送上一次没发出；发成一次、测试成功或换了设备就清掉
}

func (d *fuseBarkDevice) resetForm() {
	d.input, d.changing, d.removing = "", false, false
	d.status = fuseBarkStatus{}
}

// 规则编辑状态只跟随当前草稿，打开或关闭设备设置不会重置它。
type fuseBarkEditorState struct {
	interval               string
	open, expanded, reveal bool
}

func (d *fuseBarkEditorState) resetForm() {
	*d = fuseBarkEditorState{}
}

func (d *fuseBarkDevice) check(r *store.FusionRule) error {
	switch {
	case !d.loaded || d.busy && d.host == "":
		return errors.New(trAs("请等待 Bark 设备就绪", "Wait for the Bark device"))
	case d.host == "":
		return errors.New(trAs("请先在融合设置中配置 Bark 设备", "Set up Bark in Fusion settings first"))
	}
	o := &r.BarkOptions
	switch o.Frequency {
	case "first", "every":
		o.Seconds = 0
	case "", "digest":
		if !validFuseWait(o.Seconds) {
			return errors.New(fuseWaitIssue())
		}
	default:
		return errors.New(trAs("请重新选择推送频率", "Choose the frequency again"))
	}
	if !slices.Contains([]int{0, 30, 60, 300, 600}, o.IdleSeconds) {
		return errors.New(trAs("请重新选择键鼠空闲时间", "Choose the idle time again"))
	}
	if o.Results {
		r.BarkText = ""
	} else {
		o.Success, o.Failure, o.Timeout = "", "", ""
	}
	for _, field := range []*string{&r.BarkText, &o.Success, &o.Failure, &o.Timeout} {
		*field = strings.TrimSpace(*field)
		if utf8.RuneCountInString(*field) > 80 || strings.ContainsAny(*field, "\r\n") {
			return errors.New(trAs("Bark 提醒语限单行，最多 80 字", "Use one line of up to 80 characters"))
		}
	}
	if o.Results && o.Success == "" && o.Failure == "" && o.Timeout == "" {
		return errors.New(trAs("请至少填写一种结果的提醒语", "Enter at least one result message"))
	}
	return nil
}

// 生命周期跟随这次监听。汇总只计数，不保留匹配内容。
type fuseBarkDelivery struct {
	ctx    context.Context
	cancel context.CancelFunc
	until  time.Time
	digest map[string]int
	event  *fuseEvent
}

func (r *fuseRunState) stopBark() {
	if r.bark.cancel != nil {
		r.bark.cancel()
	}
	if r.bark.event != nil {
		r.bark.event.bark.text = trAs("Bark 汇总已取消", "Bark summary cancelled")
	}
	r.bark = fuseBarkDelivery{}
}

func barkInterval(o store.FusionBarkOptions) int {
	if o.Seconds == 0 {
		return 60
	}
	return o.Seconds
}

func barkDuration(seconds int) string {
	if seconds%60 == 0 {
		return itoa(seconds/60) + trAs(" 分钟", "m")
	}
	return itoa(seconds) + trAs(" 秒", "s")
}

func (t *fuseTools) stopBark() {
	for _, r := range t.runs {
		r.stopBark()
	}
}

// 首条规则报告整条流程的最终结果。其余步骤可单独报告自己的执行结果。
// 手动暂停、换窗或编辑规则都不属于执行失败。
func (a *app) fuseBarkResult(r *fuseRunState, timeout bool) {
	notify := func(owner *fuseRunState) {
		o := owner.rule.BarkOptions
		if !owner.rule.Bark || !o.Results || r.pending != nil && r.pending.yielded {
			return
		}
		msg := o.Success
		if timeout {
			msg = o.Timeout
		} else if r.event.failed {
			msg = o.Failure
		}
		if msg != "" {
			a.fusePushBark(owner, msg, 1)
		}
	}
	if q := r.flow; q != nil {
		if timeout || r.event.failed || q.index+1 == len(q.steps) {
			notify(q.steps[0])
		}
		if q.index == 0 {
			return
		}
	}
	notify(r)
}

// 发生事件与实际发汇总时都检查，回到电脑后不补发。
func (a *app) fuseCanPushBark(r *fuseRunState, e *fuseEvent) bool {
	f := a.fuse
	if f == nil || e == nil || f.tools.runs[r.rule.ID] != r || f.parked || f.shot || r.source.away || r.source.Bundle != r.rule.Bundle || slices.Contains(a.store.Settings().ExcludedApps, r.source.Bundle) {
		if e != nil {
			e.bark.text = trAs("Bark · 监听已中断", "Bark · Monitor interrupted")
		}
		return false
	}
	if seconds := r.rule.BarkOptions.IdleSeconds; seconds > 0 && barkIdleSeconds() < float64(seconds) {
		e.bark.text = trAs("Bark · 电脑使用中，已跳过", "Bark · Mac in use, skipped")
		return false
	}
	if a.bark.host == "" {
		e.bark = barkFailed(trAs("Bark 未配置", "Bark is not configured"))
		return false
	}
	return true
}

// 只接收固定提醒语、应用名与计数。同批命中仍然只执行一次动作。
func (a *app) fusePushBark(r *fuseRunState, body string, count int) {
	e, b, o := r.event, &r.bark, r.rule.BarkOptions
	if !a.fuseCanPushBark(r, e) {
		return
	}
	if body == "" {
		body = trAs("终端规则已命中", "Terminal rule matched")
		if r.rule.Kind == fuseArea {
			body = trAs("区域规则已命中", "Area rule matched")
			if n := a.fuseAreaNumber(r.rule); n != "" {
				body += " #" + n
			}
		}
	}
	now := fuseNow()
	seconds := barkInterval(o)
	switch o.Frequency {
	case "first":
		if b.ctx != nil {
			e.bark.text = trAs("Bark · 仅推送首次", "Bark · First only")
			return
		}
	case "":
		if now.Before(b.until) {
			e.bark.text = trAs("Bark · "+barkDuration(seconds)+"内不重复推送", "Bark · Repeat skipped within "+barkDuration(seconds))
			return
		}
		b.until = now.Add(time.Duration(seconds) * time.Second)
	case "digest":
		if b.digest != nil && !now.Before(b.until) {
			a.fuseSendDigest(r)
		}
		if b.digest == nil {
			b.digest = map[string]int{}
			b.until = now.Add(time.Duration(seconds) * time.Second)
		}
		b.digest[body] += count
		b.event = e
		e.bark.text = trAs("Bark · 已计入汇总", "Bark · Added to summary")
		return
	}
	a.fuseSendBark(r, e, body)
}

func (a *app) fuseFlushBark() {
	now := fuseNow()
	for _, r := range a.fuse.tools.runs {
		if r.bark.digest != nil && !now.Before(r.bark.until) {
			a.fuseSendDigest(r)
		}
	}
}

func (a *app) fuseSendDigest(r *fuseRunState) {
	b := &r.bark
	e, digest := b.event, b.digest
	b.event, b.digest = nil, nil
	if !a.fuseCanPushBark(r, e) {
		return
	}
	var parts []string
	for msg, n := range digest {
		parts = append(parts, msg+" × "+itoa(n))
	}
	slices.Sort(parts)
	a.fuseSendBark(r, e, strings.Join(parts, "\n"))
}

// barkPushed：记下规则触发的推送发没发出。连着失败只弹第一次。
func (a *app) barkPushed(failed bool) {
	d := &a.bark
	if first := failed && !d.pushFailed; first {
		diag.Push("Bark: 规则推送没发出")
		a.showHUD("warn", trAs("手机推送没发出 · 请检查网络与服务", "Phone push failed · Check the network and server"))
		a.hudOfferAction(trAs("设备设置", "Device settings"), "settings-2", a.openBarkSettings)
	}
	if d.pushFailed != failed {
		d.pushFailed = failed
		a.barkRepaint()
	}
}

func (a *app) openBarkSettings() {
	a.bark.jump = true
	a.setJump = "融合"
	a.openSettings()
}

func (a *app) fuseSendBark(r *fuseRunState, e *fuseEvent, body string) {
	f, b := a.fuse, &r.bark
	if b.ctx == nil {
		b.ctx, b.cancel = context.WithCancel(context.Background())
	}
	ctx, id, title := b.ctx, a.bark.id, "Toskr · "+r.source.App
	fuseAsync(func() {
		status := sendBark(ctx, id, title, body)
		a.onMain(func() {
			if ctx.Err() != nil {
				e.bark.text = trAs("Bark 推送已取消", "Bark push cancelled")
			} else {
				e.bark = status
				a.barkPushed(status.failed)
			}
			if a.fuse == f {
				a.fuseToolsRepaint()
			}
		})
	})
}
