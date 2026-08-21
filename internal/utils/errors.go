package utils

import "errors"

// 包级错误定义，集中管理工具层的错误。
var (
	// ErrEmptyPassword 密码为空。
	ErrEmptyPassword = errors.New("密码不能为空")
)
