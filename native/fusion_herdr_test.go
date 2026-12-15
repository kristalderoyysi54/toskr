package main

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// 只连临时目录的假 core。短路径避免 macOS 的 Unix socket 路径长度上限。
func herdrTestServer(t *testing.T, replies ...string) <-chan []string {
	t.Helper()
	return herdrTestCoreServer(t, nil, replies...)
}

func herdrTestCoreServer(t *testing.T, framed func(*herdrConn), replies ...string) <-chan []string {
	t.Helper()
	home, err := os.MkdirTemp("/tmp", "toskr-hc-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(home) })
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".local/state/herdr-core/default")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	server, err := net.Listen("unix", filepath.Join(dir, "default.sock"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.Close() })
	done := make(chan []string, 1)
	go func() {
		var calls []string
		defer func() { done <- calls }()
		conn, err := server.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(2 * time.Second))
		dec := json.NewDecoder(conn)
		for {
			if framed != nil && len(calls) == len(replies) {
				framed(&herdrConn{Conn: conn})
				return
			}
			var req struct {
				Method string
				ID     int
				Params json.RawMessage
			}
			if dec.Decode(&req) != nil {
				return
			}
			calls = append(calls, req.Method+":"+string(req.Params))
			if len(calls) > len(replies) {
				return
			}
			result := json.RawMessage(replies[len(calls)-1])
			if json.NewEncoder(conn).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result}) != nil {
				return
			}
		}
	}()
	return done
}

const (
	herdrTestCore = `{"core":{"id":"local"}}`
	herdrTestTerm = `{"address":"t7","state":"live","created_ms":123,"pid":42,"labels":{"herdr.space":"one"}}`
	herdrTestID   = "local:t7:123:42:one"
)

func TestHerdrExplicitAddress(t *testing.T) {
	for _, bad := range []string{"", "hc:remote/t1", "t7", "hc:t7 hc:t8", "hc:t7\nfoo", "hc:t7 on remote", "hc:.."} {
		if herdrAddressOf(bad) != "" {
			t.Fatal("必须明确指定单一本机地址", bad)
		}
	}
	done := herdrTestServer(t, herdrTestCore, herdrTestTerm, `{"text":"selected","how":"screen"}`)
	id, screen, err := herdrPreview("hc：t7")
	if err != nil || id != herdrTestID || screen != "selected" {
		t.Fatal(id, screen, err)
	}
	if calls := strings.Join(<-done, " "); calls != `server.status:{} terminal.get:{"terminal":"t7"} terminal.read:{"lines":0,"terminal":"t7"}` {
		t.Fatal(calls)
	}
}

func TestReadHerdrPane(t *testing.T) {
	done := herdrTestServer(t, herdrTestCore, herdrTestTerm, `{"how":"screen","complete":true,"text":"测试\r\nFAIL: TestFoo"}`)
	got, err := readHerdrPane(herdrTestID)
	if got != "测试\nFAIL: TestFoo" || err != nil {
		t.Fatalf("读屏 %q，错误 %v", got, err)
	}
	if calls := strings.Join(<-done, " "); calls != `server.status:{} terminal.get:{"terminal":"t7"} terminal.read:{"lines":0,"terminal":"t7"}` {
		t.Fatal(calls)
	}
}

func TestHerdrPaneStopsBeforeReading(t *testing.T) {
	for name, term := range map[string]string{
		"退出":   strings.Replace(herdrTestTerm, "live", "finished", 1),
		"换程序":  strings.Replace(herdrTestTerm, "42", "52", 1),
		"重建":   strings.Replace(herdrTestTerm, "123", "234", 1),
		"换工作区": strings.Replace(herdrTestTerm, "one", "two", 1),
		"地址变化": strings.Replace(herdrTestTerm, "t7", "t8", 1),
	} {
		t.Run(name, func(t *testing.T) {
			done := herdrTestServer(t, herdrTestCore, term)
			if txt, err := readHerdrPane(herdrTestID); txt != "" || err != errHerdrChanged {
				t.Fatalf("应暂停，得到 %q %v", txt, err)
			}
			if calls := <-done; len(calls) != 2 {
				t.Fatal(calls)
			}
		})
	}
	t.Run("新实例", func(t *testing.T) {
		done := herdrTestServer(t, `{"core":{"id":"replaced"}}`)
		if _, err := readHerdrPane(herdrTestID); err != errHerdrChanged {
			t.Fatal(err)
		}
		if calls := <-done; len(calls) != 1 {
			t.Fatal(calls)
		}
	})
	t.Run("无效地址", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		for _, addr := range []string{"", "t1", "local:machine/t7:123:42:one", "local:alias:123:42:one"} {
			if _, err := readHerdrPane(addr); err != errHerdrChanged {
				t.Fatal(addr, err)
			}
		}
	})
}

// 融合归属用：server.status 给出服务进程和各 holder 进程，去重、去掉无效值；连不上返回空。
func TestHerdrRoots(t *testing.T) {
	done := herdrTestServer(t, `{"core":{"id":"local"},"pid":8391,"holders":[{"pid":8421},{"pid":8391},{"pid":0}]}`)
	if got := herdrRoots(); !slices.Equal(got, []int32{8391, 8421}) {
		t.Fatalf("根进程 %v", got)
	}
	if calls := strings.Join(<-done, " "); calls != "server.status:{}" {
		t.Fatalf("只该问一次状态：%s", calls)
	}
	t.Setenv("HOME", t.TempDir())
	if got := herdrRoots(); got != nil {
		t.Fatalf("连不上应返回空：%v", got)
	}
}

// 根进程都还在（启动时刻没变）就不再连套接字；有一个没了、或上次没取到，下次重查。
func TestHerdrRootCache(t *testing.T) {
	old := herdrRootsNow
	t.Cleanup(func() { herdrRootsNow = old })
	asked := 0
	next := []int32{int32(os.Getpid())}
	herdrRootsNow = func() []int32 { asked++; return next }
	var c herdrRootCache
	for range 3 {
		if got := c.get(); !slices.Equal(got, next) {
			t.Fatalf("根进程 %v", got)
		}
	}
	if asked != 1 {
		t.Fatalf("进程没变应只查一次，查了 %d 次", asked)
	}
	next = []int32{1 << 30} // 不存在的进程：不记
	c.pids[0] = 1 << 30     // 记着的进程没了
	if got := c.get(); len(got) != 0 || asked != 2 {
		t.Fatalf("进程没了应重查：%v，查了 %d 次", got, asked)
	}
	c.get()
	if asked != 3 {
		t.Fatalf("上次没取到应再查，查了 %d 次", asked)
	}
}
