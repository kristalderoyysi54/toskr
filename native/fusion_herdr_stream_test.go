package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/toskr/native/internal/store"
)

const testHello = `{"generation":1,"features":["framed","attach","resize_notifications"]}`

func TestHerdrLiveFrames(t *testing.T) {
	a, tt, _ := fuseToolsFixture(t)
	f := a.fuse
	f.cur.Bundle, f.cur.App = fuseAlma, "Alma"
	rule := store.FusionRule{Kind: fuseTerm, Pane: herdrTestID, Pattern: "失败"}
	r := fuseActivate(t, a, rule, nil)
	rule.Kind, rule.Pattern = fuseArea, "FAIL"
	other := fuseActivate(t, a, rule, nil)
	done := herdrTestCoreServer(t, func(c *herdrConn) {
		kind, raw, err := c.frame(0)
		var req struct {
			Method string
			Params struct {
				Observe  bool
				Terminal string
				History  int
			}
		}
		if err != nil || kind != 0 || json.Unmarshal(raw, &req) != nil || req.Method != "terminal.attach" || !req.Params.Observe || req.Params.Terminal != "t7" || req.Params.History != 0 {
			t.Error("未使用只读订阅")
			return
		}
		c.sendFrame(0, 0, []byte(`{"id":4,"result":{"channel":9,"resize_notifications":true,"terminal":`+herdrTestTerm+"}}"))
		send := func(data string) {
			c.sendFrame(9, 0, []byte(data))
			k, b, e := c.frame(9)
			if e != nil || k != 1 || len(b) != 4 || int(binary.LittleEndian.Uint32(b)) != len(data) {
				t.Error("应只返还流量额度", e)
			}
		}
		send(strings.Repeat("FAIL", 4096))
		send("FAIL old\r\n")
		send("FAIL partial")
		c.sendFrame(9, 3, make([]byte, 4))
		send("FAIL replay\r\n")
		send("\x1b]0;FAIL\x07\x1b[3")
		send("1m失" + "败"[:1])
		send("败"[1:] + "\x1b[0m\r\n" + strings.Repeat("FAIL new\n", 1000) + "FAIL end\r\n")
		if _, _, err := c.frame(9); err == nil {
			t.Error("暂停后仍在发送数据")
		}
	}, herdrTestCore, herdrTestTerm, testHello)
	defer f.tools.stopWatches()
	waitFor(t, func() bool { a.fuseWatchTick(); return other.pending != nil && other.pending.hits >= 1001 })
	if len(f.tools.watches) != 1 || other.pending.hits != 1001 || other.pending.excerpt != "FAIL end" || r.pending == nil || r.pending.hits != 1 || r.pending.excerpt != "失败" {
		t.Fatalf("聚合或重绘错误 %v %v", r.pending, other.pending)
	}
	toolsClick(t, tt, "暂停")
	if len(<-done) != 3 || len(f.tools.watches) != 0 {
		t.Fatal("暂停未释放连接")
	}
}

func TestHerdrLegacy(t *testing.T) {
	done := herdrTestServer(t, herdrTestCore, herdrTestTerm, `{"generation":1,"features":["framed"]}`)
	err := observeHerdr(context.Background(), herdrTestID, func() { t.Fatal("不应标为实时") }, func([]byte) { t.Fatal("不应取输出") })
	if err != errHerdrLegacy || len(<-done) != 3 {
		t.Fatal(err)
	}
}

func TestHerdrStreamWrongInstance(t *testing.T) {
	done := herdrTestCoreServer(t, func(c *herdrConn) {
		c.frame(0)
		c.sendFrame(0, 0, []byte(`{"id":4,"result":{"channel":7,"resize_notifications":true,"terminal":`+strings.Replace(herdrTestTerm, "42", "55", 1)+"}}"))
	}, herdrTestCore, herdrTestTerm, testHello)
	if err := observeHerdr(context.Background(), herdrTestID, func() { t.Fatal("错绑") }, func([]byte) { t.Fatal("不该读输出") }); err != errHerdrChanged {
		t.Fatal(err)
	}
	<-done
}

// 显式提供本机程序位置才运行。临时 HOME 和独立 Core，不连接用户的服务。
func TestHerdrIsolatedCore(t *testing.T) {
	bin := os.Getenv("TOSKR_TEST_HERDR_CORE")
	if bin == "" {
		t.Skip("需要本地 Herdr Core")
	}
	home, err := os.MkdirTemp("/tmp", "ts-hc-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(home)
	t.Setenv("HOME", home)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	command := func(args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.Dir = home
		cmd.Env = []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "HOME=" + home, "HC_SESSION=default"}
		return cmd
	}
	srv := command("serve")
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cancel(); srv.Wait() }()
	waitFor(t, func() bool {
		_, err := os.Stat(filepath.Join(home, ".local/state/herdr-core/default/default.sock"))
		return err == nil
	})
	out, err := command("run", "--json", "--bg", "--no-parent", "--no-notify", "--label", "herdr.space=test", "/bin/sh", "-c", "echo hc:$HC_TERMINAL_ID; echo FAIL-old; while [ ! -f ready ]; do sleep 0.05; done; i=0; while [ $i -lt 2500 ]; do echo FAIL-$i; i=$((i+1)); done; sleep 1").CombinedOutput()
	var started struct{ Address string }
	if err != nil || json.Unmarshal(out, &started) != nil || !herdrAddress.MatchString(started.Address) {
		t.Fatalf("%v %s", err, out)
	}
	// run --bg 返回时子进程可能尚未输出。先确认旧行已显示，再验证订阅不会重放首屏。
	var id string
	waitFor(t, func() bool {
		raw := "hc:" + started.Address
		var screen string
		id, screen, err = herdrPreview(raw)
		return err == nil && strings.Contains(screen, raw) && strings.Contains(screen, "FAIL-old")
	})
	// 前台进程与工作目录由 Core 稍后单独上报。
	waitFor(t, func() bool {
		live, err := readHerdrSnapshot(id, false)
		return err == nil && !live.exited && live.cwd != ([32]byte{}) && live.text == ""
	})
	var p herdrLines
	var n int
	err = observeHerdr(ctx, id, func() {
		if err := os.WriteFile(filepath.Join(home, "ready"), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}, func(data []byte) {
		p.feed(data, func(s string) {
			if strings.HasPrefix(s, "FAIL-") {
				if s != "FAIL-"+itoa(n) {
					t.Fatalf("首屏回放或遗漏行 %q %d", s, n)
				}
				n++
			}
		})
	})
	if n != 2500 || err != errHerdrChanged {
		t.Fatalf("累计 %d 条，%v", n, err)
	}
	waitFor(t, func() bool { end, err := readHerdrSnapshot(id, false); return err == nil && end.exited })
	t.Logf("隔离 Core 收到 %d 条连续新输出，未重放首屏，核对标识、工作目录和退出状态", n)
}
