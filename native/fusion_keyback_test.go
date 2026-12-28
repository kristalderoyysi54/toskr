package main

import (
	"testing"
	"time"
)

// keyback：假的面板键盘。keyed = 面板拿着键盘；works = 取消激活能不能把它还掉；front = Toskr 自己在前台。
type keyback struct {
	keyed, front, stuck bool
	late                bool // 交还时还没记下「不算用户点走」
	handed, blinks      int
	later               []func()
	a                   *app
}

func fakeKeyback(t *testing.T) *keyback {
	t.Helper()
	k := &keyback{}
	oKeyed, oBlink, oHand, oLater := fusePanelKeyed, fusePanelBlink, fuseHandBack, fuseKeyLater
	t.Cleanup(func() { fusePanelKeyed, fusePanelBlink, fuseHandBack, fuseKeyLater = oKeyed, oBlink, oHand, oLater })
	fusePanelKeyed = func(*app) bool { return k.keyed }
	fusePanelBlink = func(*app) { k.blinks++; k.keyed = false }
	fuseHandBack = func() bool {
		if k.front {
			return false
		}
		k.handed++
		k.late = k.late || k.a != nil && !time.Now().Before(k.a.yieldUntil)
		k.keyed = k.stuck
		return true
	}
	fuseKeyLater = func(fn func()) { k.later = append(k.later, fn) }
	return k
}

func (k *keyback) settle() {
	for _, fn := range k.later {
		fn()
	}
	k.later = nil
}

// 从侧脊的卡片里发一条、收起卡片、收回面板：面板一次都不藏，藏了整条侧脊和卡片会闪一下（用户 2026-12-24）。
func TestFuseSendKeepsPanel(t *testing.T) {
	k := fakeKeyback(t)
	a, tt := cardTestApp(t)
	f := a.fuse
	for _, x := range []struct {
		name string
		pin  bool
		open bool
		do   func()
	}{
		{"卡片没钉住", false, false, a.hidePanelNow},
		{"卡片钉住", true, false, a.hidePanelNow},
		{"发送后保留面板", false, false, a.yieldPanelFocus},
		{"展开着的面板", false, true, a.hidePanelNow},
	} {
		if x.open {
			a.fuseSetOpen(true)
		} else if !f.cardOn() {
			mustClick(t, tt, "打开剪贴板")
			settled(tt, false)
		}
		f.card.pin = x.pin
		*k = keyback{keyed: true, a: a}
		a.yieldUntil = time.Time{}
		x.do()
		k.settle()
		if k.handed != 1 || k.blinks != 0 || k.keyed {
			t.Fatalf("%s：取消激活 %d 次、藏 %d 次、键盘还在面板=%v", x.name, k.handed, k.blinks, k.keyed)
		}
		if k.late {
			t.Fatal(x.name, "：交还时当场失焦，要先记下不是用户点走")
		}
		if f.cardOn() != x.pin || f.open {
			t.Fatalf("%s：卡片=%v 展开=%v", x.name, f.cardOn(), f.open)
		}
		f.card.pin = false
		settled(tt, false)
	}
}

// 兜底：Toskr 自己在前台、或取消激活没生效时照旧藏一下；交还之后用户又点了面板的，不能再抢走键盘。
func TestFuseYieldKeyFallback(t *testing.T) {
	k := fakeKeyback(t)
	a, _ := cardTestApp(t)
	k.keyed, k.front = true, true
	if a.fuseYieldKey(); k.blinks != 1 || k.handed != 0 || len(k.later) != 0 {
		t.Fatalf("Toskr 在前台：%+v", *k)
	}
	*k = keyback{keyed: true, stuck: true}
	if a.fuseYieldKey(); k.blinks != 0 {
		t.Fatal("先等 150ms 再看")
	}
	if k.settle(); k.blinks != 1 {
		t.Fatal("键盘仍在面板：应藏一下")
	}
	*k = keyback{keyed: true}
	a.fuseYieldKey()
	k.keyed, a.yieldUntil = true, time.Time{} // 用户又点了面板（OnFocus）
	if k.settle(); k.blinks != 0 || !k.keyed {
		t.Fatal("用户刚点回来，不该再藏")
	}
	*k = keyback{}
	if a.fuseYieldKey(); k.handed+k.blinks != 0 {
		t.Fatal("面板没拿着键盘：什么都不做")
	}
}
