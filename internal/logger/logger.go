// Package logger 封装 zap 日志，职责单一：提供全局 logger 实例与初始化方法。
package logger

import (
	"sync"

	"go.uber.org/zap"
)

// L 是全局 logger，由 Init 初始化。业务代码通过 L() 获取，
// 避免到处传参；但写代码时仍应在 service 层打印有意义的结构化日志。
var (
	l   *zap.Logger
	once sync.Once
)

// Init 初始化 zap logger，根据 debug 决定开发/生产配置。只能调用一次。
func Init(debug bool) {
	once.Do(func() {
		var z *zap.Logger
		var err error
		if debug {
			z, err = zap.NewDevelopment()
		} else {
			z, err = zap.NewProduction()
		}
		if err != nil {
			// 初始化失败是致命错误，panic 让问题尽早暴露。
			panic("初始化日志失败: " + err.Error())
		}
		l = z
	})
}

// L 返回初始化后的 logger。若未初始化则返回 nop logger，避免空指针。
func L() *zap.Logger {
	if l == nil {
		return zap.NewNop()
	}
	return l
}

// Sync 在程序退出前调用，刷新缓冲。
func Sync() {
	if l != nil {
		_ = l.Sync()
	}
}
