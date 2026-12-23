package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
)

const keyName = "data-key-v1"

// errKeyMissing：数据文件在，密钥却没了（钥匙串重置过，或换了电脑）。
var errKeyMissing = errors.New("钥匙串里没有数据密钥，但数据文件已存在：拒绝新建密钥覆盖")

// keyRefused：密钥可能还在，只是这次没读到（取消了授权、钥匙串锁着），再试一次可能就好。
type keyRefused struct{ error }

// dataKey 从钥匙串取 32 字节数据密钥；首次运行生成。钥匙串不可用时显式失败，
// 绝不退回明文或临时密钥（否则下次启动解不开、表现为数据丢失）。
//
// 打包后的应用经内置辅助程序访问（见 keychain_helper.go，授权一次后重编译不再弹窗）；辅助程序存在但校验失败时
// 直接报错，不回退到主进程直读。只有开发态（go run / mygo dev，包里没有辅助程序）才由主进程直接读写。
func dataKey(fresh bool) ([]byte, error) {
	gen := func() ([]byte, error) {
		k := make([]byte, 32)
		_, err := rand.Read(k)
		return k, err
	}
	if !mygo.IsDev() && !devBinary() { // mygo dev 的包不带 hardened runtime，辅助程序会拒绝；开发态用独立数据目录直读
		path, err := helperPath()
		if err != nil {
			return nil, fmt.Errorf(brand("内置密钥辅助程序缺失：请重新安装完整的 Toskr Native（%v）"), err)
		}
		return helperDataKey(path, fresh, gen)
	}
	key, err := mygo.Secrets.Get(keyName)
	if err == nil && len(key) == 32 {
		return key, nil
	}
	if err != nil && !errors.Is(err, mygo.ErrSecretNotFound) {
		return nil, keyRefused{err}
	}
	if !fresh {
		return nil, errKeyMissing
	}
	if key, err = gen(); err != nil {
		return nil, err
	}
	return key, mygo.Secrets.Set(keyName, key)
}

// devBinary：不在 .app 包里运行（go run / go build 出的裸二进制），只有开发者自己会这样跑。
func devBinary() bool {
	exe, err := os.Executable()
	return err == nil && filepath.Base(filepath.Dir(exe)) != "MacOS"
}

// dataDir 是默认数据目录。迭代期用独立的 com.toskr.native（不碰旧版的 com.toskr.app）；
// 正式版用 com.toskr.app/v1：与旧版同一个应用目录，但自成一个子目录——两版都有 media/、recovery/ 和诊断日志，
// 混放会互相回收对方的图片；旧版的文件原样留在上一层，装回旧版仍能打开。
func dataDir() string {
	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	if released() {
		return releaseDataDir()
	}
	id := nativeBundle
	if mygo.IsDev() {
		id += ".dev"
	}
	return filepath.Join(base, id)
}
