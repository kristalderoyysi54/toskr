package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"io"
	"strings"
)

// 系统截图文件里的像素是显示器色域下的数值，配置写在 PNG 的 iCCP 块里；Go 的解码不看它，
// 广色域屏上取到的色值和存下来的图都会偏，所以带了别的配置就先换算到 sRGB（captureRect）。

// pngProfile：PNG 开头带的色彩配置说明（如「Display P3」），没带为空。
func pngProfile(head []byte) string {
	for p := 8; p+8 <= len(head); {
		n, kind := int(binary.BigEndian.Uint32(head[p:])), string(head[p+4:p+8])
		p += 8
		if kind == "IDAT" || n < 0 || p+n > len(head) {
			return ""
		}
		if _, z, ok := bytes.Cut(head[p:p+n], []byte{0}); ok && kind == "iCCP" && len(z) > 1 {
			r, err := zlib.NewReader(bytes.NewReader(z[1:]))
			if err != nil {
				return ""
			}
			icc, _ := io.ReadAll(io.LimitReader(r, 1<<20))
			return iccName(icc)
		}
		p += n + 4
	}
	return ""
}

// iccName：配置自带的说明文字；读不出时给个占位，照样当成要换算。
func iccName(icc []byte) string {
	if len(icc) > 132 {
		for i, n := 132, int(binary.BigEndian.Uint32(icc[128:])); n > 0 && i+12 <= len(icc); i, n = i+12, n-1 {
			at, size := int(binary.BigEndian.Uint32(icc[i+4:])), int(binary.BigEndian.Uint32(icc[i+8:]))
			if string(icc[i:i+4]) != "desc" || at < 0 || size < 12 || at+size > len(icc) {
				continue
			}
			s := strings.Map(func(r rune) rune {
				if r < ' ' || r > '~' {
					return -1
				}
				return r
			}, string(icc[at+4:at+size]))
			return s[:min(len(s), 60)]
		}
	}
	return "?"
}

// needsSRGB：带的配置不是 sRGB。
func needsSRGB(profile string) bool { return profile != "" && !strings.Contains(profile, "sRGB IEC") }
