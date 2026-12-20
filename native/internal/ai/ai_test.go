package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestRewriteSendsBearerAndParsesReply(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer k" {
			w.WriteHeader(401)
			_, _ = w.Write([]byte(`{"error":{"message":"bad auth"}}`))
			return
		}
		var body struct {
			Model    string `json:"model"`
			Messages []message
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Model != "m" || body.Messages[1].Content != "原文" {
			w.WriteHeader(400)
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"  改写后 \n"}}]}`))
	}))
	defer srv.Close()
	ep := strings.Replace(srv.URL, "127.0.0.1", "localhost", 1) + "/v1"
	got, err := Rewrite(context.Background(), Config{Endpoint: ep, Key: "k", Model: "m"}, "润色", "原文")
	if err != nil || got != "改写后" {
		t.Fatalf("%q %v", got, err)
	}
	_, err = Rewrite(context.Background(), Config{Endpoint: ep, Key: "wrong", Model: "m"}, "润色", "原文")
	if err == nil || !strings.Contains(err.Error(), "bad auth") {
		t.Fatalf("应带上服务端错误信息：%v", err)
	}
}

func TestRewriteRejectsMissingKeyAndPlainHTTP(t *testing.T) {
	if _, err := Rewrite(context.Background(), Config{Endpoint: "https://x", Model: "m"}, "", "x"); err != ErrNoKey {
		t.Fatal(err)
	}
	if _, err := Rewrite(context.Background(), Config{Endpoint: "http://api.example.com/v1", Key: "k"}, "", "x"); err != ErrBadEndpoint {
		t.Fatal("非本机 http 必须拒绝（密钥会明文传输）")
	}
}

func TestEndpointWithOrWithoutV1(t *testing.T) {
	for in, want := range map[string]string{
		"https://api.deepseek.com":                       "https://api.deepseek.com/v1/chat/completions",
		"https://api.openai.com/v1/":                     "https://api.openai.com/v1/chat/completions",
		"https://dashscope.aliyuncs.com/compatible-mode": "https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions",
		"http://127.0.0.1:3425":                          "http://127.0.0.1:3425/v1/chat/completions",
	} {
		if got, err := (Config{Endpoint: in}).url("chat/completions"); err != nil || got != want {
			t.Fatalf("%s → %s %v", in, got, err)
		}
	}
	if _, err := (Config{Endpoint: "https://u:p@api.example.com"}).url("models"); err != ErrBadEndpoint {
		t.Fatal("带用户名密码的地址应拒绝")
	}
}

func TestListModels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" || r.Header.Get("Authorization") != "Bearer k" {
			http.Error(w, "bad", 400)
			return
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"b"},{"id":"a"},{"id":"b"}]}`))
	}))
	defer srv.Close()
	ids, err := ListModels(context.Background(), Config{Endpoint: srv.URL, Key: "k"})
	if err != nil || strings.Join(ids, ",") != "a,b" {
		t.Fatal(ids, err)
	}
	if _, err := ListModels(context.Background(), Config{Endpoint: "https://api.example.com"}); err != ErrNoKey {
		t.Fatal("远程服务没配密钥：不发请求", err)
	}
}

// 本机网关没配密钥也照发，且不带 Authorization 头（空的 Bearer 会被一些网关当成错误密钥）；远程照旧要密钥（用户 2026-12-12）。
func TestLocalGatewayWithoutKey(t *testing.T) {
	var auths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auths = append(auths, r.Header.Get("Authorization"))
		if r.URL.Path == "/v1/models" {
			_, _ = w.Write([]byte(`{"data":[{"id":"m"}]}`))
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["stream"] == true {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"OK\"}}]}\n\ndata: [DONE]\n\n"))
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"OK"}}]}`))
	}))
	defer srv.Close()
	for _, ep := range []string{srv.URL, strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)} {
		cfg := Config{Endpoint: ep, Model: "m"}
		if !cfg.Local() {
			t.Fatalf("%s 应算本机", ep)
		}
		if ids, err := ListModels(context.Background(), cfg); err != nil || len(ids) != 1 {
			t.Fatal(ids, err)
		}
		if err := Test(context.Background(), cfg); err != nil {
			t.Fatal(err)
		}
		if _, err := RewriteStream(context.Background(), cfg, "润色", "x", nil); err != nil {
			t.Fatal(err)
		}
	}
	for _, h := range auths {
		if h != "" {
			t.Fatalf("没配密钥不带 Authorization 头：%q", auths)
		}
	}
	if len(auths) != 6 {
		t.Fatalf("应发出 6 个请求：%d", len(auths))
	}
	for _, ep := range []string{"https://api.deepseek.com", "https://127.0.0.1.example.com"} {
		if (Config{Endpoint: ep}).Local() {
			t.Fatalf("%s 不是本机", ep)
		}
		if err := Test(context.Background(), Config{Endpoint: ep, Model: "m"}); err != ErrNoKey {
			t.Fatalf("%s 没配密钥：%v", ep, err)
		}
	}
}

// 授权钩子：拒绝时一个请求都不发；看到的是截断后的真实内容；流式被拒退回非流式时不重复询问。
func TestAuthorizeGatesEveryRequest(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["stream"] == true {
			w.WriteHeader(400)
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`))
	}))
	defer srv.Close()
	t.Cleanup(func() { Authorize = nil })
	cfg := Config{Endpoint: strings.Replace(srv.URL, "127.0.0.1", "localhost", 1), Key: "k", Model: "m", Purpose: "润色"}
	var seen []Request
	deny := errors.New("denied")
	Authorize = func(r Request) error { seen = append(seen, r); return deny }
	if _, err := Rewrite(context.Background(), cfg, "润色", strings.Repeat("字", MaxInput+5)); !errors.Is(err, deny) {
		t.Fatalf("拒绝应原样返回 %v", err)
	}
	if _, err := RewriteStream(context.Background(), cfg, "润色", "x", nil); !errors.Is(err, deny) {
		t.Fatalf("流式同样受控 %v", err)
	}
	if hits != 0 {
		t.Fatalf("拒绝后不应发请求 hits=%d", hits)
	}
	if r := seen[0]; r.Purpose != "润色" || !strings.HasSuffix(r.Endpoint, "/v1/chat/completions") || len([]rune(r.User)) != MaxInput || !strings.HasPrefix(r.System, "润色") {
		t.Fatalf("钩子应看到截断后的实发内容 %+v", r)
	}
	seen = nil
	Authorize = func(r Request) error { seen = append(seen, r); return nil }
	if out, err := RewriteStream(context.Background(), cfg, "润色", "x", nil); err != nil || out != "ok" {
		t.Fatalf("%q %v", out, err)
	}
	if len(seen) != 1 || hits != 2 {
		t.Fatalf("退回非流式不应再次授权 seen=%d hits=%d", len(seen), hits)
	}
}

// 用户确认的是「发给所填的地址」：服务端要求跳到别的主机、端口或协议时停下，正文和密钥都不过去；同一地址内的跳转照常。
func TestRedirectStaysOnConfirmedOrigin(t *testing.T) {
	var leaked atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		leaked.Add(1)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"不该到这里"}}],"data":[{"id":"m"}]}`))
	}))
	defer other.Close()
	away := httptest.NewServer(http.RedirectHandler(other.URL+"/v1/chat/completions", http.StatusTemporaryRedirect))
	defer away.Close()
	cfg := Config{Endpoint: away.URL, Key: "sk-x", Model: "m"}
	ctx := context.Background()
	_, err1 := Rewrite(ctx, cfg, "改写", "机密正文")
	_, err2 := RewriteStream(ctx, cfg, "改写", "机密正文", nil)
	_, err3 := ListModels(ctx, cfg)
	for i, err := range []error{err1, err2, err3} {
		if !errors.Is(err, ErrRedirect) || !strings.HasSuffix(err.Error(), other.URL) {
			t.Errorf("第 %d 种请求应因跳转停下，并说明要跳去哪里：%v", i+1, err)
		}
	}
	if leaked.Load() != 0 {
		t.Fatalf("请求跟到了别的地址 %d 次", leaked.Load())
	}

	same := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/real" {
			http.Redirect(w, r, "/real", http.StatusTemporaryRedirect)
			return
		}
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), "正文") || r.Header.Get("Authorization") != "Bearer sk-x" {
			t.Errorf("同一地址内跳转应带着正文和密钥 %q", body)
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"好"}}]}`))
	}))
	defer same.Close()
	if out, err := Rewrite(ctx, Config{Endpoint: same.URL, Key: "sk-x", Model: "m"}, "改写", "正文"); err != nil || out != "好" {
		t.Fatalf("%q %v", out, err)
	}
}
