package macos

import "testing"

func TestNumberRow(t *testing.T) {
	for i, code := range []int64{18, 19, 20, 21, 23, 22, 26, 28, 25} {
		if numberIndex(code, FlagCommand) != i {
			t.Errorf("⌘%d 的物理键位不符", i+1)
		}
	}
	for _, f := range []uint64{0, FlagShift, FlagControl, FlagOption, FlagCommand | FlagControl, FlagCommand | FlagShift, FlagCommand | FlagOption, FlagCommand | 0x800000} {
		if numberIndex(18, f) >= 0 || numberIndex(29, f) >= 0 {
			t.Errorf("不应占用其他修饰键 %x", f)
		}
	}
	if numberIndex(29, FlagCommand) != NumberZero {
		t.Fatal("⌘0 必须独立于 ⌘1–9")
	}
	if numberIndex(82, FlagCommand) >= 0 || numberIndex(83, FlagCommand) >= 0 {
		t.Fatal("小键盘不能被截获")
	}
}
