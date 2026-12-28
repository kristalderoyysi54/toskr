package store

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// 备份密码：设了以后，每份备份用一把随机的备份密钥加密，这把密钥再用「密码」和「本机数据密钥」各锁一份——
// 本机打开、自动备份都不用问密码，换了电脑或钥匙串重置后凭密码打开。
// 密码本身不存；存的是由它推导出来的密钥，用本机数据密钥加密后放在数据目录的 toskr-backup-key.sealed。
// 忘了密码又没有原来的数据密钥，备份就打不开。

const (
	backupKeyFile        = "toskr-backup-key.sealed"
	backupFormat         = "toskr-native-backup/1" // 只用本机数据密钥
	backupFormatPassword = "toskr-native-backup/2" // 带 Keys
	backupKDFIter        = 600_000
)

var (
	ErrBackupPassword      = errors.New("需要输入备份密码")
	ErrBackupWrongPassword = errors.New("备份密码不对")
	ErrBackupOtherMac      = errors.New("这份备份没设密码，只能在导出它的电脑上打开")
	errBackupKeyLost       = errors.New("备份密码读不出来了，请在设置里重新设置")
)

// passKey 是由密码推导出的密钥和推导它的参数。
type passKey struct {
	Salt []byte `json:"salt"`
	Iter int    `json:"iter"`
	Key  []byte `json:"key,omitempty"` // 只在本机那份加密文件里有
}

// backupKeys 写在备份清单里：同一把备份密钥的两份密文。
type backupKeys struct {
	passKey
	ByPassword []byte `json:"byPassword"`
	ByMac      []byte `json:"byMac"`
}

func deriveBackupKey(password string, salt []byte, iter int) ([]byte, error) {
	if iter < 1 || iter > 10_000_000 || len(salt) < 8 { // 清单没有认证过：离谱的次数会把界面卡死
		return nil, ErrCorrupt
	}
	return pbkdf2.Key(sha256.New, password, salt, iter, 32)
}

func (s *Store) HasBackupPassword() bool {
	_, err := os.Stat(filepath.Join(s.dir, backupKeyFile))
	return err == nil
}

// SetBackupPassword 设置或更改备份密码，空 = 以后不用密码。已经导出的备份不受影响。
func (s *Store) SetBackupPassword(password string) error {
	if err := s.Held(); err != nil {
		return err
	}
	path := filepath.Join(s.dir, backupKeyFile)
	if password == "" {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	pk := passKey{Salt: make([]byte, 16), Iter: backupKDFIter}
	if _, err := rand.Read(pk.Salt); err != nil {
		return err
	}
	var err error
	if pk.Key, err = deriveBackupKey(password, pk.Salt, pk.Iter); err != nil {
		return err
	}
	return savePassKey(path, s.key, pk)
}

func savePassKey(path string, key []byte, pk passKey) error {
	plain, err := json.Marshal(pk)
	if err != nil {
		return err
	}
	sealed, err := Seal(key, PurposeBackupKey, plain)
	if err != nil {
		return err
	}
	return atomicWrite(path, sealed)
}

// passKey：没设过密码返回 nil。读不出来要报错，不能悄悄改成没密码的备份。
func (s *Store) passKey() (*passKey, error) {
	raw, err := os.ReadFile(filepath.Join(s.dir, backupKeyFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var pk passKey
	plain, err := Open(s.key, PurposeBackupKey, raw)
	if err != nil || json.Unmarshal(plain, &pk) != nil || len(pk.Key) != 32 {
		return nil, errBackupKeyLost
	}
	return &pk, nil
}

// newBackupKeys：这份备份用哪把密钥加密。没设密码时就是本机数据密钥，keys 为 nil。
func (s *Store) newBackupKeys() (key []byte, keys *backupKeys, err error) {
	pk, err := s.passKey()
	if err != nil || pk == nil {
		return s.key, nil, err
	}
	key = make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, nil, err
	}
	keys = &backupKeys{passKey: passKey{Salt: pk.Salt, Iter: pk.Iter}}
	if keys.ByPassword, err = Seal(pk.Key, PurposeBackupKey, key); err != nil {
		return nil, nil, err
	}
	keys.ByMac, err = Seal(s.key, PurposeBackupKey, key)
	return key, keys, err
}

// backupKey：解开这份备份要用的密钥。本机能开就不用密码。
func (s *Store) backupKey(man Manifest, password string) ([]byte, error) {
	if man.Keys == nil {
		return s.key, nil
	}
	if key, err := Open(s.key, PurposeBackupKey, man.Keys.ByMac); err == nil {
		return key, nil
	}
	if password == "" {
		return nil, ErrBackupPassword
	}
	pass, err := deriveBackupKey(password, man.Keys.Salt, man.Keys.Iter)
	if err != nil {
		return nil, err
	}
	key, err := Open(pass, PurposeBackupKey, man.Keys.ByPassword)
	if err != nil {
		return nil, ErrBackupWrongPassword
	}
	return key, nil
}

// —— 自建内容：模板、化名、共享密钥、AI 动作、归类规则和消息规则都存在设置里 ——

func ownContent(st Settings) int {
	return len(st.PromptGroups) + len(st.PromptSnippets) + len(st.AliasEntities) + len(st.AliasCategories) +
		len(st.SecretKeys) + len(st.AIActions) + len(st.FileRules) + len(st.MessageRules)
}

func (s *Store) HasOwnContent() bool   { return ownContent(s.Settings()) > 0 }
func (p *Preview) HasOwnContent() bool { return ownContent(p.snap.Settings) > 0 }

// mergeOwnContent：把 in 的自建内容补进 st，已有的保留；主题、快捷键等其余设置不动。
func mergeOwnContent(st *Settings, in Settings) {
	var n int
	mergeByID(&st.PromptGroups, in.PromptGroups, func(x PromptGroup) string { return x.ID }, &n)
	snips := slices.Clone(in.PromptSnippets)
	for i := range snips {
		snips[i].Hotkey = ""
	}
	mergeByID(&st.PromptSnippets, snips, func(x PromptSnippet) string { return x.ID }, &n)
	mergeByID(&st.AliasCategories, in.AliasCategories, func(x AliasCategory) string { return x.Code }, &n)
	mergeByID(&st.AIActions, in.AIActions, func(x AIAction) string { return x.ID }, &n)
	mergeByID(&st.FileRules, in.FileRules, func(x FileRule) string { return x.Bundle + "\x00" + x.Kind }, &n)
	mergeByID(&st.MessageRules, in.MessageRules, func(x MessageRule) string { return x.ID }, &n)
	mergeByID((*[]AllowedValue)(&st.FirewallAllowed), in.FirewallAllowed, func(x AllowedValue) string { return x.Hash }, &n)
	mergeByID(&st.SecretKeys, in.SecretKeys, func(x SecretKey) string { return x.ID }, &n)
	if st.SecretDefaultKeyID == "" {
		st.SecretDefaultKeyID = in.SecretDefaultKeyID
	}
	for _, e := range in.AliasEntities { // 同一个占位符或同一段原文只能有一条，以本机的为准
		if !slices.ContainsFunc(st.AliasEntities, func(x AliasEntity) bool {
			return x.ID == e.ID || x.Placeholder == e.Placeholder || slices.ContainsFunc(e.Names(), x.Has)
		}) {
			st.AliasEntities = append(st.AliasEntities, e)
		}
	}
	next := map[string]int{}
	for _, m := range []map[string]int{st.AliasNext, in.AliasNext} {
		for c, v := range m {
			next[c] = max(next[c], v)
		}
	}
	if len(next) > 0 {
		st.AliasNext = next
	}
}

// rekeyBackupPassword：整库换一把数据密钥时，备份密码跟着过去。
func (s *Store) rekeyBackupPassword(dst string, key []byte) error {
	pk, err := s.passKey()
	if err != nil || pk == nil {
		return nil // 没设过，或本来就读不出来
	}
	if err := savePassKey(filepath.Join(dst, backupKeyFile), key, *pk); err != nil {
		return fmt.Errorf("备份密码没能带过去：%w", err)
	}
	return nil
}
