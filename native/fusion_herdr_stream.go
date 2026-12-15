package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"time"
)

var errHerdrLegacy = errors.New("Herdr 不支持只读输出流")

// hello 后切换到 Herdr Core generation 1 的二进制帧。0 号通道承载 RPC，
// 终端通道只回传已消费的字节数，绝不写入键盘事件或改变终端尺寸。
func (c *herdrConn) sendFrame(channel uint32, kind byte, data []byte) error {
	head := binary.LittleEndian.AppendUint32(nil, channel)
	head = binary.LittleEndian.AppendUint32(append(head, kind), uint32(len(data)))
	_, err := c.Write(append(head, data...))
	return err
}

func (c *herdrConn) frame(channel uint32) (byte, []byte, error) {
	var head [9]byte
	if _, err := io.ReadFull(c, head[:]); err != nil {
		return 0, nil, errHerdrOffline
	}
	n := binary.LittleEndian.Uint32(head[5:])
	if n > 2<<20 || binary.LittleEndian.Uint32(head[:]) != channel {
		return 0, nil, errHerdrRead
	}
	data := make([]byte, n)
	if _, err := io.ReadFull(c, data); err != nil {
		return 0, nil, errHerdrOffline
	}
	return head[4], data, nil
}

func observeHerdr(ctx context.Context, id string, ready func(), output func([]byte)) error {
	c, addr, err := openHerdrPane(id)
	if err != nil {
		return err
	}
	defer c.Close()
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	var hello struct {
		Generation int
		Features   []string
	}
	if c.call("hello", map[string]any{"generation": 1, "framed": true}, &hello) != nil ||
		hello.Generation != 1 || !slices.Contains(hello.Features, "resize_notifications") {
		return errHerdrLegacy
	}
	c.seq++
	req, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": c.seq, "method": "terminal.attach",
		"params": map[string]any{"terminal": addr, "observe": true, "history": 0, "cols": 80, "rows": 24, "resize_notifications": true}})
	if c.sendFrame(0, 0, req) != nil {
		return errHerdrOffline
	}
	var resp struct {
		ID     int
		Result struct {
			Channel  uint32
			Terminal herdrTerminal
			Resize   bool `json:"resize_notifications"`
		}
	}
	kind, data, err := c.frame(0)
	if err != nil || kind != 0 || json.Unmarshal(data, &resp) != nil || resp.ID != c.seq || resp.Result.Channel == 0 {
		return errHerdrRead
	}
	if resp.Result.Terminal.key(c.core) != id {
		return errHerdrChanged
	}
	if !resp.Result.Resize {
		return errHerdrLegacy
	}
	channel := resp.Result.Channel
	repaint := true
	for {
		kind, data, err = c.frame(channel)
		if err != nil {
			return err
		}
		switch kind {
		case 0:
			if repaint {
				// 初始画面及缩放重绘会分片。历史内容只用于同步，不触发规则。
				if len(data) < 16384 || bytes.HasSuffix(data, []byte("\x1b[?9001l")) || bytes.HasSuffix(data, []byte("\x1b[?9001h")) {
					repaint = false
					c.SetDeadline(time.Time{})
					ready()
				}
			} else {
				output(data)
			}
			if c.sendFrame(channel, 1, binary.LittleEndian.AppendUint32(nil, uint32(len(data)))) != nil {
				return errHerdrOffline
			}
		case 2:
			return errHerdrChanged
		case 3:
			repaint = true
			output(nil)
		default:
			return errHerdrRead
		}
	}
}

// 按字节保留跨帧的 UTF-8、颜色和 OSC 控制串状态，避免标题、链接目标成为触发条件。
type herdrLines struct {
	line []byte
	esc  byte
}

func (p *herdrLines) feed(data []byte, emit func(string)) {
	if data == nil {
		*p = herdrLines{}
		return
	}
	for _, b := range data {
		switch p.esc {
		case 1:
			switch b {
			case '[':
				p.esc = 2
			case ']', 'P', '_', '^':
				p.esc = 3
			default:
				p.esc = 0
			}
		case 2:
			if b >= 0x40 && b <= 0x7e {
				p.esc = 0
			}
		case 3, 4:
			switch {
			case b == 7 || p.esc == 4 && b == '\\':
				p.esc = 0
			case b == 27:
				p.esc = 4
			default:
				p.esc = 3
			}
		default:
			switch {
			case b == 27:
				p.esc = 1
			case b == '\r' || b == '\n':
				if len(p.line) > 0 {
					emit(string(p.line))
					p.line = p.line[:0]
				}
			case b == '\t' || b >= 32 && b != 127:
				if len(p.line) < 64<<10 {
					p.line = append(p.line, b)
				}
			}
		}
	}
}
