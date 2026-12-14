package service

import (
	"crypto/rand"
	"math/big"
	"strings"
)

// BuiltinAvatarPaths 列出系统内置头像静态路径白名单（对应 frontend/public/avatars/tx01..tx05.jpg）。
var BuiltinAvatarPaths = []string{
	"/avatars/tx01.jpg",
	"/avatars/tx02.jpg",
	"/avatars/tx03.jpg",
	"/avatars/tx04.jpg",
	"/avatars/tx05.jpg",
}

// IsBuiltinAvatarPath 严格校验路径是否属于系统内置头像白名单。
func IsBuiltinAvatarPath(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	for _, candidate := range BuiltinAvatarPaths {
		if trimmed == candidate {
			return true
		}
	}
	return false
}

// PickRandomBuiltinAvatarPath 随机选择一个系统内置头像路径（用于新用户注册默认头像）。
func PickRandomBuiltinAvatarPath() string {
	n := len(BuiltinAvatarPaths)
	if n == 0 {
		return ""
	}
	idx, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return BuiltinAvatarPaths[0]
	}
	return BuiltinAvatarPaths[idx.Int64()]
}

// BuildBuiltinAvatarInput 构造内置头像持久化输入对象。
func BuildBuiltinAvatarInput(path string) UpsertUserAvatarInput {
	return UpsertUserAvatarInput{
		StorageProvider: "builtin",
		URL:             strings.TrimSpace(path),
		ContentType:     "image/jpeg",
	}
}
