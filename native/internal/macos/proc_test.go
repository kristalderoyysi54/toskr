//go:build darwin

package macos

import (
	"os"
	"testing"
)

// PhysFootprint：读得到本进程的实际占用（几 MB 到几百 MB 之间）。
func TestPhysFootprint(t *testing.T) {
	v := PhysFootprint(int32(os.Getpid()))
	if v < 1<<20 || v > 4<<30 {
		t.Fatalf("实占 %d 字节", v)
	}
}
