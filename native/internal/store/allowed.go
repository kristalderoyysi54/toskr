package store

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"time"
)

// AllowedValue 是用户在预检里说过「不再提醒」的一个值：只存加盐哈希和遮过的样子，不存原值。
type AllowedValue struct {
	Hash     string    `json:"hash"`
	Salt     string    `json:"salt"`
	Masked   string    `json:"masked"`
	Category string    `json:"category"`
	At       time.Time `json:"at"`
}

type AllowList []AllowedValue

func allowHash(salt, category, value string) string {
	m := hmac.New(sha256.New, []byte(salt))
	m.Write([]byte(category + "\x00" + value))
	return hex.EncodeToString(m.Sum(nil))
}

// Allowed：这个值说过不再提醒（类别和值都要完全一样）。
func (l AllowList) Allowed(category, value string) bool {
	return slices.ContainsFunc(l, func(x AllowedValue) bool {
		return x.Category == category && x.Hash == allowHash(x.Salt, category, value)
	})
}

// Allow 把一个值加进名单，返回这一条。
func (s *Settings) Allow(category, value string, now time.Time) AllowedValue {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	x := AllowedValue{Salt: hex.EncodeToString(b), Category: category, Masked: maskAllowed(value), At: now}
	x.Hash = allowHash(x.Salt, category, value)
	s.FirewallAllowed = append(slices.Clone(s.FirewallAllowed), x)
	return x
}

// maskAllowed：留前 3 个和后 2 个字符，够认出是哪一个；短的只留首尾。
func maskAllowed(v string) string {
	r := []rune(v)
	if len(r) < 9 {
		return string(r[:1]) + "•••" + string(r[len(r)-1:])
	}
	return string(r[:3]) + "•••" + string(r[len(r)-2:])
}
