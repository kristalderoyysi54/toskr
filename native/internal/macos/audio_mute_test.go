//go:build darwin

package macos

import (
	"errors"
	"testing"
)

type fakeOutput struct {
	id     uint32
	uid    string
	muted  map[uint32]bool // 没有这一项 = 没有静音开关
	setErr error
	sets   int
}

func (o *fakeOutput) Default() (uint32, string, error) {
	if o.id == 0 {
		return 0, "", errors.New("没有输出设备")
	}
	return o.id, o.uid, nil
}

func (o *fakeOutput) Muted(id uint32) (bool, error) {
	m, ok := o.muted[id]
	if !ok {
		return false, ErrNoMute
	}
	return m, nil
}

func (o *fakeOutput) SetMuted(id uint32, on bool) error {
	o.sets++
	if o.setErr != nil {
		return o.setErr
	}
	o.muted[id] = on
	return nil
}

func TestMuteRestore(t *testing.T) {
	for _, tc := range []struct {
		name     string
		was      bool
		between  func(*fakeOutput)
		restored bool
		muted    bool // 还原之后默认设备的状态
	}{
		{"原来有声音：静音再还原", false, func(*fakeOutput) {}, true, false},
		{"原来就静音：不动", true, func(*fakeOutput) {}, false, true},
		{"期间用户自己开了声音", false, func(o *fakeOutput) { o.muted[7] = false }, false, false},
		{"期间换了设备，新设备静音着", false, func(o *fakeOutput) { o.id, o.uid, o.muted[8] = 8, "耳机", true }, false, true},
		{"期间换到没有静音开关的设备", false, func(o *fakeOutput) { o.id, o.uid = 9, "HDMI" }, false, false},
		{"同一台设备换了设备号", false, func(o *fakeOutput) { o.id, o.muted[17] = 17, true }, true, false},
		{"设备号给了别的设备", false, func(o *fakeOutput) { o.uid = "别的" }, false, true},
		{"输出设备都没了", false, func(o *fakeOutput) { o.id = 0 }, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := &fakeOutput{id: 7, uid: "扬声器", muted: map[uint32]bool{7: tc.was}}
			m, err := MuteOutput(o, nil)
			if err != nil || !o.muted[7] || m.WasMuted != tc.was || m.ByUs == tc.was {
				t.Fatalf("静音后: %+v 已静音=%v err=%v", m, o.muted[7], err)
			}
			tc.between(o)
			if did, _ := m.Restore(o); did != tc.restored || o.muted[o.id] != tc.muted {
				t.Fatalf("还原: 动了=%v 现在静音=%v", did, o.muted[o.id])
			}
		})
	}
}

// 静音之前就要记下来；没有静音开关、改不动时如实报错，也不留「是我们静的」。
func TestMuteOutputRecord(t *testing.T) {
	o := &fakeOutput{id: 7, uid: "扬声器", muted: map[uint32]bool{7: false}}
	saved := false
	if _, err := MuteOutput(o, func(m MuteRecord) error { saved = m.ByUs && o.sets == 0; return nil }); err != nil || !saved {
		t.Fatalf("应在静音之前记下来: %v err=%v", saved, err)
	}

	hdmi := &fakeOutput{id: 9, uid: "HDMI", muted: map[uint32]bool{}}
	m, err := MuteOutput(hdmi, func(MuteRecord) error { t.Fatal("没有静音开关不该记账"); return nil })
	if !errors.Is(err, ErrNoMute) || m.ByUs || hdmi.sets != 0 {
		t.Fatalf("没有静音开关: %+v err=%v", m, err)
	}
	if did, err := m.Restore(hdmi); did || err != nil || hdmi.sets != 0 {
		t.Fatal("没静成的，还原时不该动设备")
	}

	stuck := &fakeOutput{id: 7, uid: "扬声器", muted: map[uint32]bool{7: false}, setErr: errors.New("忙")}
	if m, err := MuteOutput(stuck, nil); err == nil || m.ByUs {
		t.Fatalf("改不动应报错: %+v err=%v", m, err)
	}

	full := &fakeOutput{id: 7, uid: "扬声器", muted: map[uint32]bool{7: false}}
	if m, err := MuteOutput(full, func(MuteRecord) error { return errors.New("磁盘满了") }); err == nil || m.ByUs || full.sets != 0 || full.muted[7] {
		t.Fatalf("记不下来就不该静音: %+v err=%v 动了 %d 次", m, err, full.sets)
	}
}

// 只读真实设备：核对接口调得通，不改任何状态。
func TestSystemOutputRead(t *testing.T) {
	id, uid, err := SystemOutput.Default()
	if err != nil {
		t.Skip(err)
	}
	if uid == "" {
		t.Fatalf("设备 %d 没读到 UID", id)
	}
	muted, err := SystemOutput.Muted(id)
	if err != nil && !errors.Is(err, ErrNoMute) {
		t.Fatal(err)
	}
	t.Logf("设备 %d 静音=%v 有静音开关=%v", id, muted, err == nil)
}
