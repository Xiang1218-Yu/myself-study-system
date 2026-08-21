// Package utils 提供跨业务的通用工具函数，每个文件单一职责。
package utils

// HashPassword 对明文密码进行 bcrypt 哈希。单一职责：哈希。
func HashPassword(password string) (string, error) {
	return hashPassword(password)
}

// CheckPassword 校验明文密码与哈希是否匹配。单一职责：校验。
func CheckPassword(hashed, plain string) bool {
	return checkPassword(hashed, plain)
}
