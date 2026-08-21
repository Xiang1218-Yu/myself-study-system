// Package repository 数据访问层。每个文件对应一个领域，单一职责：对数据库的增删改查，不含业务规则。
package repository

import "errors"

// 数据访问层统一错误，便于 service 层判断。
var (
	// ErrNotFound 资源不存在。
	ErrNotFound = errors.New("资源不存在")
	// ErrDuplicate 唯一约束冲突（如邮箱重复）。
	ErrDuplicate = errors.New("资源已存在")
	// ErrEmptyResult 查询结果为空（区别于 ErrNotFound：存在但无数据）。
	ErrEmptyResult = errors.New("查询结果为空")
)
