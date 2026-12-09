package linkmeta

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/netip"
	"testing"

	"github.com/toskr/native/internal/proptest"
)

// 2026-12-05 修过的 bug 的属性测试（linkmeta 部分）。重放见 internal/proptest。

var specialNets = []string{"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16", "172.16.0.0/12", "192.0.0.0/24",
	"192.168.0.0/16", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "224.0.0.0/4", "240.0.0.0/4", "::1/128", "fc00::/7", "fe80::/10"}

// randIn：网段里随机一个地址。
func randIn(r *rand.Rand, p netip.Prefix) netip.Addr {
	b := p.Addr().AsSlice()
	for i := p.Bits(); i < len(b)*8; i++ {
		if r.IntN(2) == 1 {
			b[i/8] |= 0x80 >> (i % 8)
		}
	}
	a, _ := netip.AddrFromSlice(b)
	return a
}

// 性质：回环 / 内网 / 链路本地 / CGNAT（Tailscale）/ 代理 fake-ip / 文档网段 / 组播里的任意地址（含 IPv4 映射成 IPv6 的写法）
// 都不算公网，FetchBytes（剪贴富文本取图走它）在拨号前就以 ErrPrivate 拒。
// （修前：富文本取图自带的判定放过了 100.64/10 与 198.18/15 等）
func TestPropFetchBytesRejectsSpecialAddresses(t *testing.T) {
	proptest.Check(t, 300, func(t *testing.T, r *rand.Rand) {
		ip := randIn(r, netip.MustParsePrefix(specialNets[r.IntN(len(specialNets))]))
		if ip.Is4() && r.IntN(3) == 0 {
			ip = netip.AddrFrom16(ip.As16()) // ::ffff:a.b.c.d
		}
		if Public(ip) {
			t.Fatalf("%s 不该算公网", ip)
		}
		host := ip.String()
		if ip.Is6() {
			host = "[" + host + "]"
		}
		u := fmt.Sprintf("http://%s:%d/%s.png", host, 1+r.IntN(65535), proptest.Str(r, 5, proptest.Lower))
		if _, err := FetchBytes(context.Background(), u, 1<<20, nil); !errors.Is(err, ErrPrivate) {
			t.Fatalf("%s 应在拨号前以 ErrPrivate 拒：%v", u, err)
		}
	})
}

// 反面性质：常见公网段照常算公网（防止守卫收得过紧把正常图片全拒）。
func TestPropPublicAddressesAllowed(t *testing.T) {
	nets := []string{"1.0.0.0/8", "8.0.0.0/8", "104.16.0.0/12", "151.101.0.0/16", "2606:4700::/32", "2a00:1450::/32"}
	proptest.Check(t, 300, func(t *testing.T, r *rand.Rand) {
		if ip := randIn(r, netip.MustParsePrefix(nets[r.IntN(len(nets))])); !Public(ip) {
			t.Fatalf("%s 是公网地址", ip)
		}
	})
}
