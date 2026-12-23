package ai

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

// streamIdle：流式请求里两次数据之间最长等多久（整次请求不设总时限，长文可以慢慢出）。
var streamIdle = 60 * time.Second // 测试里调短

// RewriteStream 同 Rewrite，但用 stream: true 请求，每收到一段增量就调 onDelta（在请求 goroutine 上）。
// 服务端不支持流式时自动退回：返回普通 JSON 就按整段处理；带 stream 参数被 400 / 404 / 422 拒绝就改发非流式请求。
// 返回完整结果（已去首尾空白）。中途断了时连同已收到的那部分一起返回错误。
func RewriteStream(ctx context.Context, cfg Config, instruction, text string, onDelta func(string)) (string, error) {
	endpoint, system, user, err := prepare(cfg, instruction, text)
	if err != nil {
		return "", err
	}
	body, _ := json.Marshal(map[string]any{
		"model": cfg.Model,
		"messages": []message{
			{"system", system},
			{"user", user},
		},
		"temperature": 0.3,
		"stream":      true,
	})
	parent := ctx
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	idle := time.AfterFunc(streamIdle, cancel)
	defer idle.Stop()
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	cfg.setAuth(req)
	resp, err := send(req)
	if err != nil {
		return "", netFail(parent, ctx.Err() != nil, ErrConnect, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		switch resp.StatusCode {
		case http.StatusBadRequest, http.StatusNotFound, http.StatusUnprocessableEntity:
			if out, err2 := post(ctx, cfg, endpoint, system, user); err2 == nil { // 可能只是不认 stream 参数（已授权的同一份内容，不再弹确认）
				if onDelta != nil {
					onDelta(out)
				}
				return out, nil
			}
		}
		var e struct {
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal(raw, &e)
		if e.Error != nil {
			return "", statusErr(resp.StatusCode, e.Error.Message)
		}
		return "", statusErr(resp.StatusCode, "")
	}
	if !strings.Contains(resp.Header.Get("Content-Type"), "event-stream") { // 忽略了 stream：整段 JSON
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		var out struct {
			Choices []struct {
				Message message `json:"message"`
			} `json:"choices"`
		}
		_ = json.Unmarshal(raw, &out)
		if len(out.Choices) == 0 || strings.TrimSpace(out.Choices[0].Message.Content) == "" {
			return "", errors.New("AI 没有返回内容")
		}
		res := strings.TrimSpace(out.Choices[0].Message.Content)
		if onDelta != nil {
			onDelta(res)
		}
		return res, nil
	}
	var full strings.Builder
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		idle.Reset(streamIdle)
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal([]byte(data), &chunk) != nil {
			continue
		}
		if chunk.Error != nil && chunk.Error.Message != "" {
			return strings.TrimSpace(full.String()), errors.New("AI：" + chunk.Error.Message)
		}
		if len(chunk.Choices) == 0 || chunk.Choices[0].Delta.Content == "" {
			continue
		}
		d := chunk.Choices[0].Delta.Content
		full.WriteString(d)
		if onDelta != nil {
			onDelta(d)
		}
		if full.Len() > 4<<20 {
			break
		}
	}
	res := strings.TrimSpace(full.String())
	if err := cmp.Or(sc.Err(), ctx.Err()); err != nil {
		return res, netFail(parent, ctx.Err() != nil, ErrCut, err)
	}
	if res == "" {
		return "", errors.New("AI 没有返回内容")
	}
	return res, nil
}
