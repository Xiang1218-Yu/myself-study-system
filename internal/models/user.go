package models

// User 用户表，对应文档 5.1。
type User struct {
	Base
	Email        string `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	PasswordHash string `gorm:"type:varchar(255);not null" json:"-"`
	Name         string `gorm:"type:varchar(100)" json:"name"`
}

func (User) TableName() string { return "users" }
