package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

var (
	errHerdrOffline = errors.New("无法连接本机 Herdr，请先打开 Alma 终端")
	errHerdrChanged = errors.New("终端已关闭或变化，请重新选择")
	errHerdrRead    = errors.New("无法读取 Herdr 窗格")
	herdrAddress    = regexp.MustCompile(`^t[0-9a-z]{1,20}$`)
)

// 本机默认套接字上的逐行 JSON-RPC。每次轮询只连一次，在同一连接上核对
// core、窗格身份再取屏幕。不启动服务。流式连接只观察输出，不操作键盘或翻页。
type herdrConn struct {
	net.Conn
	scan  *bufio.Scanner
	core  string
	roots []int32 // 服务进程和各 holder 进程（终端挂在 holder 下）
	seq   int
}

func openHerdr(home string) (*herdrConn, error) {
	path := filepath.Join(home, ".local/state/herdr-core/default/default.sock")
	until := time.Now().Add(time.Second)
	conn, err := net.DialTimeout("unix", path, time.Second)
	if err != nil {
		return nil, errHerdrOffline
	}
	c := &herdrConn{Conn: conn, scan: bufio.NewScanner(conn)}
	c.scan.Buffer(nil, 2<<20)
	var status struct {
		Core    struct{ ID string }
		PID     int32
		Holders []struct{ PID int32 }
	}
	if conn.SetDeadline(until) != nil || c.call("server.status", struct{}{}, &status) != nil || status.Core.ID == "" {
		conn.Close()
		return nil, errHerdrOffline
	}
	c.core = status.Core.ID
	pids := []int32{status.PID}
	for _, h := range status.Holders {
		pids = append(pids, h.PID)
	}
	for _, p := range pids {
		if p > 1 && !slices.Contains(c.roots, p) {
			c.roots = append(c.roots, p)
		}
	}
	return c, nil
}

func (c *herdrConn) call(method string, params, dest any) error {
	c.seq++
	req := map[string]any{"jsonrpc": "2.0", "id": c.seq, "method": method, "params": params}
	var resp struct {
		ID     int
		Result json.RawMessage
		Error  *struct{ Code int }
	}
	if json.NewEncoder(c).Encode(req) != nil || !c.scan.Scan() ||
		json.Unmarshal(c.scan.Bytes(), &resp) != nil || resp.ID != c.seq {
		return errHerdrRead
	}
	if resp.Error != nil && resp.Error.Code == -32000 {
		return errHerdrChanged
	}
	if resp.Error != nil || json.Unmarshal(resp.Result, dest) != nil {
		return errHerdrRead
	}
	return nil
}

type herdrTerminal struct {
	Address, State string
	Foreground     struct {
		PID int
		CWD string
	}
	Status   struct{ State string }
	Finished int64 `json:"finished_ms"`
	Labels   map[string]string
	Created  int64 `json:"created_ms"`
	PID      int
}

func (t herdrTerminal) key(core string) string {
	space := t.Labels["herdr.space"]
	if t.State != "live" || !herdrAddress.MatchString(t.Address) || core == "" || t.Created <= 0 || t.PID <= 0 {
		return ""
	}
	// keep 模式下程序退出可在原地址换成 shell，不能沿用之前的授权。
	return fmt.Sprintf("%s:%s:%d:%d:%s", core, t.Address, t.Created, t.PID, space)
}

// 标识由用户给出。只查询这个本机地址，不枚举聊天或其他窗格。
func herdrAddressOf(raw string) string {
	id, ok := strings.CutPrefix(strings.TrimSpace(strings.ReplaceAll(raw, "：", ":")), "hc:")
	if !ok || !herdrAddress.MatchString(id) {
		return ""
	}
	return id
}

func herdrLookup(addr, expectedCore string) (*herdrConn, herdrTerminal, error) {
	var t herdrTerminal
	if !herdrAddress.MatchString(addr) {
		return nil, t, errHerdrChanged
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, t, errHerdrOffline
	}
	c, err := openHerdr(home)
	if err != nil {
		return nil, t, err
	}
	if expectedCore != "" && c.core != expectedCore {
		c.Close()
		return nil, t, errHerdrChanged
	}
	if err = c.call("terminal.get", map[string]string{"terminal": addr}, &t); err != nil || t.Address != addr {
		c.Close()
		if err == nil {
			err = errHerdrChanged
		}
		return nil, t, err
	}
	return c, t, nil
}

func herdrPreview(raw string) (string, string, error) {
	c, t, err := herdrLookup(herdrAddressOf(raw), "")
	if err != nil {
		return "", "", err
	}
	defer c.Close()
	id := t.key(c.core)
	if id == "" {
		return "", "", errHerdrChanged
	}
	text, err := c.readScreen(t.Address)
	return id, text, err
}

func openHerdrPane(id string) (*herdrConn, string, error) {
	core, rest, _ := strings.Cut(id, ":")
	addr, _, ok := strings.Cut(rest, ":")
	if !ok || core == "" {
		return nil, "", errHerdrChanged
	}
	c, t, err := herdrLookup(addr, core)
	if err != nil {
		return nil, "", err
	}
	if t.key(c.core) != id {
		c.Close()
		return nil, "", errHerdrChanged
	}
	return c, addr, nil
}

func readHerdrPane(id string) (string, error) {
	c, addr, err := openHerdrPane(id)
	if err != nil {
		return "", err
	}
	defer c.Close()
	return c.readScreen(addr)
}

func (c *herdrConn) readScreen(addr string) (string, error) {
	// lines 必须为 0。请求历史时 Herdr 可能实际滚动全屏程序再复原。
	var out struct{ Text, How string }
	if err := c.call("terminal.read", map[string]any{"terminal": addr, "lines": 0}, &out); err != nil {
		return "", err
	}
	if out.How != "screen" {
		return "", errHerdrRead
	}
	return strings.ReplaceAll(out.Text, "\r\n", "\n"), nil
}

// herdrRoots：本机 herdr-core 的服务进程和 holder 进程。Alma 终端里的会话挂在它们下面，
// herdr-core 已脱离 Alma 的进程树（父进程是 launchd），融合按它们把钩子会话归到 Alma。连不上返回空。
func herdrRoots() []int32 {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	c, err := openHerdr(home)
	if err != nil {
		return nil
	}
	defer c.Close()
	return c.roots
}

// herdrRootsNow：测试替换。
var herdrRootsNow = herdrRoots

// herdrRootCache：记下根进程和各自的启动时刻，都还在就不再连套接字（融合后台每两秒归属一次）。后台循环独占。
type herdrRootCache struct {
	pids  []int32
	start []int64
}

func (c *herdrRootCache) get() []int32 {
	fresh := len(c.pids) > 0
	for i, p := range c.pids {
		fresh = fresh && macos.ProcessStartMs(p) == c.start[i]
	}
	if fresh {
		return c.pids
	}
	old := c.pids
	c.pids, c.start = nil, nil
	for _, p := range herdrRootsNow() {
		if ms := macos.ProcessStartMs(p); ms != 0 { // 取不到启动时刻 = 进程已经不在
			c.pids, c.start = append(c.pids, p), append(c.start, ms)
		}
	}
	if len(c.pids) > 0 && !slices.Equal(c.pids, old) {
		diag.Push("融合: Herdr 进程 %v 下的会话归到 Alma", c.pids)
	}
	return c.pids
}
