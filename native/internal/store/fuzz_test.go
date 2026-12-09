package store

import (
	"bytes"
	"testing"
)

// 磁盘上的加密文件可能被截断 / 改坏：解开与恢复点解压不能 panic；能解开的恢复点必须原样还原。
func FuzzOpenSealed(f *testing.F) {
	key := bytes.Repeat([]byte{7}, 32)
	good, _ := Seal(key, PurposeData, []byte(`{"notes":[]}`))
	rec, _ := sealRecovery(key, []byte(`{"notes":[{"id":"a"}]}`))
	f.Add(good)
	f.Add(rec)
	f.Add([]byte("TSK1"))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, b []byte) {
		Open(key, PurposeData, b)
		openRecovery(key, b)
		if len(b) > 0 && len(b) < 1<<16 {
			s, err := sealRecovery(key, b)
			if err != nil {
				t.Fatal(err)
			}
			got, err := openRecovery(key, s)
			if err != nil || !bytes.Equal(got, b) {
				t.Fatalf("恢复点往返不一致：%v", err)
			}
		}
	})
}
