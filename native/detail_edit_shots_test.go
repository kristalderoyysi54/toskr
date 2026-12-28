package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// editShot：详情窗当前画面存一张（浅色、深色各一次由调用方切）。
func editShot(t *testing.T, dt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		return
	}
	for range 6 {
		dt.Advance(80 * time.Millisecond)
		dt.Frame()
	}
	save(t, filepath.Join(dir, name+".png"), dt.Image())
}

// 截图目检：勾选框的平常、指着、勾上（TOSKR_SHOT_DIR）。
func TestShotTickTask(t *testing.T) {
	if os.Getenv("TOSKR_SHOT_DIR") == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	for _, dark := range []bool{false, true} {
		a, _ := testApp(t, "## 上线前核对\n\n- [x] 复现超时的那次回调\n- [ ] 补一条重复回调的用例\n- [ ] 核对幂等键，见[接口文档](https://a.b)\n   - [ ] 沙箱\n   - [x] 正式环境\n\n> - [ ] 引用里的也能点")
		dt := detailTester(t, a, a.store.Notes()[0])
		dt.SetScale(2)
		dt.SetDark(dark)
		dt.Frame()
		x, y := boxAt(t, dt, "补一条重复回调的用例")
		dt.Move(x, y)
		editShot(t, dt, fmt.Sprintf("tick-%v", dark))
	}
}

// 截图目检：还原网页格式的菜单和前后（TOSKR_SHOT_DIR）。
func TestShotWebFormat(t *testing.T) {
	if os.Getenv("TOSKR_SHOT_DIR") == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	for _, dark := range []bool{false, true} {
		a, _ := testApp(t)
		dt := detailTester(t, a, addNote(t, a, store.Note{Text: webPlain, HTML: webHTML}))
		dt.SetScale(2)
		dt.SetDark(dark)
		dt.SetSize(560, 720)
		dt.Frame()
		editShot(t, dt, fmt.Sprintf("web-%v-0", dark))
		openOps(t, dt)
		editShot(t, dt, fmt.Sprintf("web-%v-1", dark))
		mustClick(t, dt, "还原网页格式")
		editShot(t, dt, fmt.Sprintf("web-%v-2", dark))
	}
}
