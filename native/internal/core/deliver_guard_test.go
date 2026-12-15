package core

import (
	"testing"
	"time"

	"github.com/toskr/native/internal/macos"
)

type pasteRace struct {
	fake
	switches func(*pasteRace)
	gaps     int
}

func (s *pasteRace) Sleep(d time.Duration) {
	if d == pasteGap {
		s.gaps++
		s.switches(s)
	}
}

func TestDeliverRechecksBetweenWriteAndKey(t *testing.T) {
	for _, name := range []string{"切走", "复制", "两段间复制", "两段间复制并切走"} {
		t.Run(name, func(t *testing.T) {
			s := &pasteRace{fake: fake{items: original(), activateOK: true}}
			s.switches = func(s *pasteRace) {
				if s.gaps != 2 {
					return
				}
				switch name {
				case "切走":
					s.front.PID = 7
				case "复制":
					s.Write([]macos.Item{{macos.TypeString: []byte("新复制")}}, false)
				}
			}
			sys := &duringPaste{pasteRace: s, scenario: name}
			_, err := DeliverWith(sys, macos.FrontApp{PID: 42}, Payload{Steps: []Step{{PNG: []byte("A")}, {PNG: []byte("B")}}}, Options{})
			WaitIdle()
			if err == nil || len(s.pasted) != 1 {
				t.Errorf("应在第二次按键前停下，实际按键 %d 次，err=%v", len(s.pasted), err)
			}
			if now, _ := s.ReadString(); name != "切走" && now != "新复制" {
				t.Errorf("不应覆盖新复制内容，实际=%q", now)
			}
		})
	}
}

type duringPaste struct {
	*pasteRace
	scenario string
}

func (s *duringPaste) PostKey(k uint16, flags uint64) {
	s.fake.PostKey(k, flags)
	if len(s.pasted) == 1 && (s.scenario == "两段间复制" || s.scenario == "两段间复制并切走") {
		s.Write([]macos.Item{{macos.TypeString: []byte("新复制")}}, false)
		if s.scenario == "两段间复制并切走" {
			s.front.PID = 7
		}
	}
}

// Claude 的键只发给已核对的窗口，模拟等待编辑器就绪、同进程换控件和系统写入失败。
type guidedSys struct {
	fake
	field       guidedField
	failWrite   bool
	changeField bool
	global      int
}
type guidedField struct {
	attempts, readyAfter int
	valid, closed        bool
	value                string
	keys                 []uint16
}

func (f *guidedField) Ready() bool                  { f.attempts++; return f.attempts >= f.readyAfter }
func (f *guidedField) Valid() bool                  { return f.valid }
func (f *guidedField) FocusedValue() (string, bool) { return f.value, true }
func (f *guidedField) PostKey(k uint16, flags uint64) {
	f.keys = append(f.keys, k)
	if k == macos.KeyV {
		f.value = "hello"
	}
}
func (f *guidedField) Close() { f.closed = true }
func (s *guidedSys) pasteTarget(app macos.FrontApp, w uint32) pasteTarget {
	if w != 17 || app.PID != 42 {
		panic("目标窗口没有锁定")
	}
	return &s.field
}
func (s *guidedSys) PostKey(uint16, uint64) { s.global++ }
func (s *guidedSys) Sleep(d time.Duration) {
	if d == pasteGap && s.changeField {
		s.field.valid = false
	}
}
func (s *guidedSys) Write(items []macos.Item, transient bool) int {
	if s.failWrite {
		return -1
	}
	return s.fake.Write(items, transient)
}
func TestDeliverClaudeField(t *testing.T) {
	for _, tc := range []struct {
		name string
		want error
	}{
		{"延迟就绪", nil}, {"无编辑区", ErrClaudeInput}, {"同窗换焦点", ErrTargetFocus}, {"写入失败", ErrPasteWrite}, {"切换融合窗口", ErrTargetFocus},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &guidedSys{fake: fake{activateOK: true, items: original()}, field: guidedField{valid: true, readyAfter: 4}, failWrite: tc.name == "写入失败", changeField: tc.name == "同窗换焦点"}
			if tc.name == "无编辑区" {
				s.field.readyAfter = 1000
			}
			n := 0
			opt := Options{WindowID: 17, Current: func() bool { return tc.name != "切换融合窗口" || s.count == 0 }, OnStep: func() { n++ }}
			check, err := DeliverWith(s, macos.FrontApp{PID: 42, BundleID: macos.ClaudeDesktop}, Payload{Text: "hello"}, opt)
			WaitIdle()
			if err != tc.want || s.global != 0 || !s.field.closed {
				t.Fatalf("err=%v global=%d closed=%v", err, s.global, s.field.closed)
			}
			if tc.want == nil {
				if check != CheckVerified || n != 1 || len(s.field.keys) != 1 || s.field.keys[0] != macos.KeyV {
					t.Fatalf("核验或定向按键不符，check=%v keys=%v n=%d", check, s.field.keys, n)
				}
			} else if n != 0 || len(s.field.keys) != 0 {
				t.Fatal("异常不应粘贴")
			}
			if tc.name == "无编辑区" && s.count != 0 {
				t.Fatal("没有输入框不应改动剪贴板")
			}
		})
	}
}

// 按系统剪贴板的时序模拟 clear 已完成、写入图片失败。此时只能恢复我们自己留下的空板。
type clearFailSys struct {
	fake
	copyDuringFailure bool
}

func (s *clearFailSys) fail() (int, bool) {
	n := s.fake.Write(nil, true)
	if s.copyDuringFailure {
		s.fake.Write([]macos.Item{{macos.TypeString: []byte("用户新复制")}}, false)
	}
	return n, false
}
func (s *clearFailSys) WritePaste([]macos.Item) (int, bool) { return s.fail() }
func (s *clearFailSys) Write(items []macos.Item, transient bool) int {
	if len(items) > 0 && len(items[0][macos.TypePNG]) > 0 {
		s.fail()
		return -1
	}
	return s.fake.Write(items, transient)
}
func TestPasteWriteFailAfterClear(t *testing.T) {
	for _, changed := range []bool{false, true} {
		s := &clearFailSys{fake: fake{activateOK: true, items: original()}, copyDuringFailure: changed}
		_, err := DeliverWith(s, macos.FrontApp{PID: 42}, Payload{PNG: []byte("A")}, Options{})
		WaitIdle()
		want := "用户原剪贴板"
		if changed {
			want = "用户新复制"
		}
		if got, _ := s.ReadString(); got != want || err != ErrPasteWrite || len(s.pasted) > 0 {
			t.Errorf("写失败后的内容 %q, want %q, err=%v", got, want, err)
		}
	}
}

type imageEnterSys struct {
	fake
	afterPaste bool
	wait       time.Duration
	enter      bool
}

func (s *imageEnterSys) Sleep(d time.Duration) {
	if s.afterPaste && !s.enter {
		s.wait += d
	}
}
func (s *imageEnterSys) PostKey(k uint16, flags uint64) {
	if k == macos.KeyV {
		s.afterPaste = true
		s.wait = 0
	}
	if k == KeyReturn {
		s.enter = true
	}
}
func TestPasteEnterWaitsForLastImage(t *testing.T) {
	for _, image := range []bool{true, false} {
		s := &imageEnterSys{fake: fake{activateOK: true}}
		payload := Payload{Text: "A"}
		want := enterGap
		if image {
			payload = Payload{Steps: []Step{{PNG: []byte("A")}, {PNG: []byte("B")}}}
			want = time.Second
		}
		_, err := DeliverWith(s, macos.FrontApp{PID: 42}, payload, Options{Enter: true, StepGap: time.Second})
		WaitIdle()
		if err != nil || !s.enter || s.wait != want {
			t.Errorf("末段图片=%v 等待=%v want=%v err=%v", image, s.wait, want, err)
		}
	}
}
