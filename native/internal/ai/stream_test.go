package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func streamServer(t *testing.T, h http.HandlerFunc) Config {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return Config{Endpoint: srv.URL, Key: "k", Model: "m"}
}

func TestRewriteStream(t *testing.T) {
	cfg := streamServer(t, func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &req)
		if req["stream"] != true || r.URL.Path != "/v1/chat/completions" {
			t.Errorf("请求 %s %v", r.URL.Path, req["stream"])
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, d := range []string{"你", "好，", "世界"} {
			b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]any{"content": d}}}})
			fmt.Fprintf(w, "data: %s\n\n", b)
			w.(http.Flusher).Flush()
		}
		fmt.Fprint(w, ": keep-alive\n\ndata: {\"choices\":[{\"delta\":{}}]}\n\ndata: [DONE]\n\n")
	})
	var got []string
	out, err := RewriteStream(context.Background(), cfg, "润色", "原文", func(d string) { got = append(got, d) })
	if err != nil || out != "你好，世界" || strings.Join(got, "|") != "你|好，|世界" {
		t.Fatalf("%q %v %v", out, err, got)
	}
}

// 服务端忽略 stream 返回整段 JSON；或带 stream 就 400：都退回非流式，结果一次性给 onDelta。
func TestRewriteStreamFallbacks(t *testing.T) {
	plain := streamServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":" 整段结果 "}}]}`)
	})
	var got string
	if out, err := RewriteStream(context.Background(), plain, "i", "t", func(d string) { got += d }); err != nil || out != "整段结果" || got != "整段结果" {
		t.Fatalf("%q %q %v", out, got, err)
	}
	calls := 0
	reject := streamServer(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		raw, _ := io.ReadAll(r.Body)
		if strings.Contains(string(raw), `"stream":true`) {
			http.Error(w, `{"error":{"message":"stream not supported"}}`, http.StatusBadRequest)
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"非流式结果"}}]}`)
	})
	got = ""
	if out, err := RewriteStream(context.Background(), reject, "i", "t", func(d string) { got += d }); err != nil || out != "非流式结果" || got != out || calls != 2 {
		t.Fatalf("%q %q %v calls=%d", out, got, err, calls)
	}
	bad := streamServer(t, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":{"message":"invalid key"}}`, http.StatusUnauthorized)
	})
	if _, err := RewriteStream(context.Background(), bad, "i", "t", nil); err == nil || !strings.Contains(err.Error(), "invalid key") {
		t.Fatalf("%v", err)
	}
	if _, err := RewriteStream(context.Background(), Config{Endpoint: "https://api.example.com", Model: "m"}, "i", "t", nil); err != ErrNoKey { // 远程没密钥；本机网关不要求（TestLocalGatewayWithoutKey）
		t.Fatalf("%v", err)
	}
}

// 取消：流到一半取消，返回 context 错误。
func TestRewriteStreamCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cfg := streamServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"半\"}}]}\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	_, err := RewriteStream(ctx, cfg, "i", "t", func(string) { cancel() })
	if err == nil {
		t.Fatal("取消应返回错误")
	}
}

// 断流、超时、连不上：中文原因；断在半路时已收到的那部分一起返回。
func TestRewriteStreamBroken(t *testing.T) {
	part := func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"写到一半\"}}]}\n\n")
		w.(http.Flusher).Flush()
	}
	cut := streamServer(t, func(w http.ResponseWriter, _ *http.Request) {
		part(w)
		c, _, _ := w.(http.Hijacker).Hijack()
		_ = c.Close()
	})
	if out, err := RewriteStream(context.Background(), cut, "i", "t", nil); out != "写到一半" || !errors.Is(err, ErrCut) || Cause(err) == "" {
		t.Fatalf("断流 %q %v", out, err)
	}
	old := streamIdle
	streamIdle = 60 * time.Millisecond
	defer func() { streamIdle = old }()
	slow := streamServer(t, func(w http.ResponseWriter, r *http.Request) {
		part(w)
		<-r.Context().Done()
	})
	if out, err := RewriteStream(context.Background(), slow, "i", "t", nil); out != "写到一半" || !errors.Is(err, ErrIdle) {
		t.Fatalf("超时 %q %v", out, err)
	}
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	gone := Config{Endpoint: srv.URL, Key: "k", Model: "m"}
	if out, err := RewriteStream(context.Background(), gone, "i", "t", nil); out != "" || !errors.Is(err, ErrConnect) {
		t.Fatalf("连不上 %q %v", out, err)
	}
	if _, err := Rewrite(context.Background(), gone, "i", "t"); !errors.Is(err, ErrConnect) {
		t.Fatalf("%v", err)
	}
}
