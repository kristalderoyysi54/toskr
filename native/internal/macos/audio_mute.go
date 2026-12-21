//go:build darwin

package macos

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// 系统输出静音（CoreAudio）：只动默认输出设备的静音开关，音量和各应用的播放都不碰。
// HDMI / DisplayPort 这类设备没有静音开关，返回 ErrNoMute，由界面提示。

var ErrNoMute = errors.New("输出设备没有静音开关")

// AudioOutput 是静音要用到的系统接口（测试换成假设备，不碰真实的声音）。
type AudioOutput interface {
	Default() (id uint32, uid string, err error)
	Muted(id uint32) (bool, error) // 没有静音开关、或开关不能改：ErrNoMute
	SetMuted(id uint32, on bool) error
}

// MuteRecord 记下静音之前的样子，还原时照它判断。
type MuteRecord struct {
	Device   uint32 `json:"device"`
	UID      string `json:"uid"` // 设备号重启后会变，认设备按 UID
	WasMuted bool   `json:"wasMuted,omitempty"`
	ByUs     bool   `json:"byUs,omitempty"`
}

// MuteOutput 把默认输出设备静音。本来就静音的不动。save 在真正静音之前调（先落盘，崩溃后才还原得回来），可为 nil；
// 它报错就不静音了：没记下来的静音，崩溃后没有人会去还原。
func MuteOutput(o AudioOutput, save func(MuteRecord) error) (MuteRecord, error) {
	id, uid, err := o.Default()
	if err != nil {
		return MuteRecord{}, err
	}
	was, err := o.Muted(id)
	if err != nil {
		return MuteRecord{}, err
	}
	m := MuteRecord{Device: id, UID: uid, WasMuted: was, ByUs: !was}
	if was {
		return m, nil
	}
	if save != nil {
		if err := save(m); err != nil {
			return MuteRecord{}, err
		}
	}
	if err := o.SetMuted(id, true); err != nil {
		return MuteRecord{}, err
	}
	return m, nil
}

// Restore 取消静音，返回有没有动。只有「原来没静音、是我们静的、默认输出还是那台设备、它现在仍静音」才动：
// 这期间用户自己开了声音或换了输出设备，就不再插手。
func (m MuteRecord) Restore(o AudioOutput) (bool, error) {
	if !m.ByUs || m.WasMuted {
		return false, nil
	}
	id, uid, err := o.Default()
	if err != nil {
		return false, err
	}
	if uid != m.UID || uid == "" && id != m.Device {
		return false, nil
	}
	if muted, err := o.Muted(id); err != nil || !muted {
		return false, err
	}
	if err := o.SetMuted(id, false); err != nil {
		return false, err
	}
	return true, nil
}

// SystemOutput 是真实的默认输出设备。
var SystemOutput AudioOutput = coreAudio{}

type coreAudio struct{}

type audioAddr struct{ selector, scope, element uint32 } // AudioObjectPropertyAddress

const audioSystemObject = 1 // kAudioObjectSystemObject

var (
	audioDefaultOut = audioAddr{0x644f7574, 0x676c6f62, 0} // dOut · glob · 主声道
	audioUID        = audioAddr{0x75696420, 0x676c6f62, 0} // uid
	audioMute       = audioAddr{0x6d757465, 0x6f757470, 0} // mute · outp
)

var (
	audioOnce     sync.Once
	audioHas      func(id uint32, addr *audioAddr) bool
	audioSettable func(id uint32, addr *audioAddr, out *uint8) int32
	audioGet      func(id uint32, addr *audioAddr, qualSize uint32, qual unsafe.Pointer, size *uint32, data unsafe.Pointer) int32
	audioSet      func(id uint32, addr *audioAddr, qualSize uint32, qual unsafe.Pointer, size uint32, data unsafe.Pointer) int32
)

func loadAudio() error {
	audioOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/CoreAudio.framework/CoreAudio", purego.RTLD_NOW)
		if err == nil {
			purego.RegisterLibFunc(&audioHas, lib, "AudioObjectHasProperty")
			purego.RegisterLibFunc(&audioSettable, lib, "AudioObjectIsPropertySettable")
			purego.RegisterLibFunc(&audioGet, lib, "AudioObjectGetPropertyData")
			purego.RegisterLibFunc(&audioSet, lib, "AudioObjectSetPropertyData")
		}
	})
	if audioSet == nil {
		return errors.New("CoreAudio 没有载入")
	}
	return nil
}

func (coreAudio) Default() (uint32, string, error) {
	if err := loadAudio(); err != nil {
		return 0, "", err
	}
	var id uint32
	size := uint32(4)
	if st := audioGet(audioSystemObject, &audioDefaultOut, 0, nil, &size, unsafe.Pointer(&id)); st != 0 || id == 0 {
		return 0, "", fmt.Errorf("没有默认输出设备（%d）", st)
	}
	load() // goString、CFRelease 要用
	var ref uintptr
	size = uint32(unsafe.Sizeof(ref))
	if st := audioGet(id, &audioUID, 0, nil, &size, unsafe.Pointer(&ref)); st != 0 || ref == 0 {
		return id, "", nil
	}
	defer CFRelease(ref)
	return id, goString(ref), nil
}

func (coreAudio) Muted(id uint32) (bool, error) {
	if err := loadAudio(); err != nil {
		return false, err
	}
	var can uint8
	if !audioHas(id, &audioMute) || audioSettable(id, &audioMute, &can) != 0 || can == 0 {
		return false, ErrNoMute
	}
	var v uint32
	size := uint32(4)
	if st := audioGet(id, &audioMute, 0, nil, &size, unsafe.Pointer(&v)); st != 0 {
		return false, fmt.Errorf("读不到静音状态（%d）", st)
	}
	return v != 0, nil
}

func (coreAudio) SetMuted(id uint32, on bool) error {
	if err := loadAudio(); err != nil {
		return err
	}
	var v uint32
	if on {
		v = 1
	}
	if st := audioSet(id, &audioMute, 0, nil, 4, unsafe.Pointer(&v)); st != 0 {
		return fmt.Errorf("改不了静音状态（%d）", st)
	}
	return nil
}
