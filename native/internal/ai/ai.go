// Package ai 是 OpenAI 兼容的 Chat Completions 客户端（对应 Tauri 版 ai.rs 的文本改写部分）。
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

type Config struct {
	Endpoint string // Base URL，如 https://api.deepseek.com（带不带 /v1 都行）
	Key      string
	OtherKey bool // 存着密钥，但属于别的服务：Key 留空，不发给这个地址
	Model    string
	Off      bool   // 设置里关了「AI 智能」：所有 AI 入口都不发请求（连接测试除外）
	Purpose  string // 用途（授权确认框里显示，如「润色」「图内翻译」）
	Subject  string // 处理的是哪条内容（卡片标题 / 首行，已打码）：并发多个请求时分清确认的是哪张
}

// Request 是即将发出的一次对话请求：截断后、真正上线的内容。
type Request struct {
	Purpose, Subject, Endpoint, System, User string
}

// Authorize 在每次对话请求发出前调用（同 Tauri authorize_payload）：返回错误即不发送。
// 应用启动时注入隐私检查与一次性确认；nil 只出现在本包测试里。
var Authorize func(Request) error

var (
	ErrNoKey       = errors.New("还没填 AI 密钥（设置 › AI 智能）")
	ErrOtherKey    = error(&netErr{errors.New("还没填这个服务的密钥（设置 › AI 智能）"), ErrNoKey})
	ErrNoModel     = errors.New("还没选 AI 模型（设置 › AI 智能）")
	ErrBadEndpoint = errors.New("AI 地址必须是 https（本机 http://localhost 除外）")
	ErrDisabled    = errors.New("AI 还没打开（设置 › AI 智能）")
	ErrRedirect    = errors.New("AI 服务要求跳转到别的地址，已停止发送")
	ErrIdle        = errors.New("60 秒没有收到内容")
	ErrConnect     = errors.New("连不上 AI 服务，检查地址或网络")
	ErrCut         = errors.New("和 AI 服务的连接断了")
)

// netErr：给人看的是 msg 那句中文，系统的英文原因留给诊断日志。
type netErr struct{ msg, cause error }

func (e *netErr) Error() string   { return e.msg.Error() }
func (e *netErr) Unwrap() []error { return []error{e.msg, e.cause} }

// Cause：网络错误的系统原因（写诊断日志用），不是网络错误返回空。
func Cause(err error) string {
	if e := (*netErr)(nil); errors.As(err, &e) {
		return e.cause.Error()
	}
	return ""
}

// netFail：请求没走完的原因。parent 是调用方的 ctx（用户取消时原样返回），waiting 是我们自己的等待时限到了没有。
func netFail(parent context.Context, waited bool, during, err error) error {
	switch {
	case parent.Err() != nil:
		return parent.Err()
	case errors.Is(err, ErrRedirect):
		return err
	case waited:
		return &netErr{ErrIdle, err}
	}
	return &netErr{during, err}
}

func statusErr(code int, msg string) error {
	switch {
	case code == http.StatusUnauthorized && msg != "":
		return fmt.Errorf("AI 密钥无效：%s", msg)
	case code == http.StatusUnauthorized:
		return errors.New("AI 密钥无效")
	case msg != "":
		return fmt.Errorf("AI 返回 %d：%s", code, msg)
	}
	return fmt.Errorf("AI 返回 %d", code)
}

// client 只跟随同一协议、主机和端口内的跳转：用户确认的是把内容发给所填的地址，而 307 / 308 会把正文原样转发，
// 同主机由 https 跳到 http 时标准库还会带上密钥。时限由各请求的 ctx 管（流式请求不限总时长，不能在这里设）。
var client = &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
	if from := via[0].URL; req.URL.Scheme != from.Scheme || !strings.EqualFold(req.URL.Host, from.Host) {
		return fmt.Errorf("%w：%s://%s", ErrRedirect, req.URL.Scheme, req.URL.Host)
	}
	if len(via) >= 10 {
		return errors.New("AI 服务跳转次数过多")
	}
	return nil
}}

// send 发请求；因跳转停下时只留原因，去掉标准库加在前面的整段地址。
func send(req *http.Request) (*http.Response, error) {
	resp, err := client.Do(req)
	if ue := (*url.Error)(nil); errors.As(err, &ue) && errors.Is(ue.Err, ErrRedirect) {
		return nil, ue.Err
	}
	return resp, err
}

// MaxInput 是单次请求的正文上限（字符）；超出截断，避免误把整段日志发出去。
const MaxInput = 12000

// Split 把超过上限的正文切成「发出去的前段」和「原样留着的后段」，head + tail 恒等于 text：先找段落边界，再找换行，都没有就按上限切。
// 前段末尾的空白归后段，改写结果去掉首尾空白后直接接上即可。
func Split(text string) (head, tail string) {
	r := []rune(text)
	if len(r) <= MaxInput {
		return text, ""
	}
	head = string(r[:MaxInput])
	for _, sep := range []string{"\n\n", "\n"} {
		if i := strings.LastIndex(head, sep); i >= len(head)/2 {
			head = head[:i]
			break
		}
	}
	head = strings.TrimRight(head, " \t\r\n")
	return head, text[len(head):]
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (c Config) validate() (string, error) {
	if c.Off {
		return "", ErrDisabled
	}
	if err := c.keyErr(); err != nil {
		return "", err
	}
	u, err := c.url("chat/completions")
	if err == nil && strings.TrimSpace(c.Model) == "" {
		err = ErrNoModel
	}
	return u, err
}

// Local：Base URL 指向本机（localhost / 127.0.0.1 / ::1）。
func (c Config) Local() bool {
	u, err := url.Parse(strings.TrimSpace(c.Endpoint))
	return err == nil && loopback(u.Hostname())
}

func loopback(host string) bool { return host == "localhost" || host == "127.0.0.1" || host == "::1" }

// keyErr：远程服务必须配密钥；本机网关多数不验密钥，没配也照发（用户 2026-12-12：配了本机网关仍被要求先存密钥）。
func (c Config) keyErr() error {
	switch {
	case strings.TrimSpace(c.Key) != "" || c.Local():
		return nil
	case c.OtherKey:
		return ErrOtherKey
	}
	return ErrNoKey
}

// setAuth：有密钥才带 Authorization 头——空的「Bearer 」会被一些网关当成错误密钥拒掉。
func (c Config) setAuth(req *http.Request) {
	if strings.TrimSpace(c.Key) != "" {
		req.Header.Set("Authorization", "Bearer "+c.Key)
	}
}

// url 拼接口地址：与 Tauri 一致，Base URL 不带 /v1 时补上（https://api.deepseek.com → …/v1/chat/completions）；
// 原生版早期默认值带 /v1（https://api.openai.com/v1），两种写法都认。
func (c Config) url(suffix string) (string, error) {
	u, err := url.Parse(strings.TrimRight(strings.TrimSpace(c.Endpoint), "/"))
	if err != nil || u.Host == "" || u.User != nil {
		return "", ErrBadEndpoint
	}
	local := loopback(u.Hostname())
	if u.Scheme != "https" && !(u.Scheme == "http" && local) {
		return "", ErrBadEndpoint
	}
	u.RawQuery, u.Fragment = "", ""
	if !strings.HasSuffix(u.Path, "/v1") {
		u.Path += "/v1"
	}
	return u.String() + "/" + suffix, nil
}

// ListModels 取服务端模型列表（GET /v1/models，同 Tauri ai_list_models），去重排序。
func ListModels(ctx context.Context, cfg Config) ([]string, error) {
	if err := cfg.keyErr(); err != nil {
		return nil, err
	}
	endpoint, err := cfg.url("models")
	if err != nil {
		return nil, err
	}
	parent := ctx
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	cfg.setAuth(req)
	resp, err := send(req)
	if err != nil {
		return nil, netFail(parent, false, ErrConnect, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, statusErr(resp.StatusCode, "")
	}
	var out struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if json.Unmarshal(raw, &out) != nil {
		return nil, errors.New("模型列表响应非 JSON")
	}
	var ids []string
	for _, d := range out.Data {
		if d.ID != "" && !slices.Contains(ids, d.ID) {
			ids = append(ids, d.ID)
		}
	}
	if len(ids) == 0 {
		return nil, errors.New("模型列表响应格式异常")
	}
	slices.Sort(ids)
	return ids, nil
}

// Test 发一次最小请求（同 Tauri testAiConnection）。
func Test(ctx context.Context, cfg Config) error {
	cfg.Off = false
	_, err := Rewrite(ctx, cfg, "你是连通性测试助手。", "收到请只回复：OK")
	return err
}

// prepare：校验配置、截断正文、拼系统提示词，并过授权钩子。返回接口地址与实际要发的两段内容。
func prepare(cfg Config, instruction, text string) (endpoint, system, user string, err error) {
	if endpoint, err = cfg.validate(); err != nil {
		return "", "", "", err
	}
	if r := []rune(text); len(r) > MaxInput {
		text = string(r[:MaxInput])
	}
	system = instruction + "\n只输出结果本身，不要解释、不要加引号。"
	if Authorize != nil {
		if err = Authorize(Request{Purpose: cfg.Purpose, Subject: cfg.Subject, Endpoint: endpoint, System: system, User: text}); err != nil {
			return "", "", "", err
		}
	}
	return endpoint, system, text, nil
}

// Rewrite 按 instruction 改写 text，返回模型输出。
func Rewrite(ctx context.Context, cfg Config, instruction, text string) (string, error) {
	endpoint, system, user, err := prepare(cfg, instruction, text)
	if err != nil {
		return "", err
	}
	return post(ctx, cfg, endpoint, system, user)
}

// post 发一次非流式请求（内容已过授权）。
func post(ctx context.Context, cfg Config, endpoint, system, user string) (string, error) {
	body, _ := json.Marshal(map[string]any{
		"model": cfg.Model,
		"messages": []message{
			{"system", system},
			{"user", user},
		},
		"temperature": 0.3,
	})
	parent := ctx
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	cfg.setAuth(req)
	resp, err := send(req)
	if err != nil {
		return "", netFail(parent, ctx.Err() != nil, ErrConnect, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", netFail(parent, ctx.Err() != nil, ErrCut, err)
	}
	var out struct {
		Choices []struct {
			Message message `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(raw, &out)
	if resp.StatusCode != http.StatusOK {
		if out.Error != nil {
			return "", statusErr(resp.StatusCode, out.Error.Message)
		}
		return "", statusErr(resp.StatusCode, "")
	}
	if len(out.Choices) == 0 || strings.TrimSpace(out.Choices[0].Message.Content) == "" {
		return "", errors.New("AI 没有返回内容")
	}
	return strings.TrimSpace(out.Choices[0].Message.Content), nil
}
