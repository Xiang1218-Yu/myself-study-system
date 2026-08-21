package utils

import "golang.org/x/crypto/bcrypt"

// hashPassword 使用 bcrypt 生成密码哈希，cost=10 平衡安全与性能。
func hashPassword(password string) (string, error) {
	if password == "" {
		return "", ErrEmptyPassword
	}
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// checkPassword 比较明文与哈希。bcrypt 比较失败会返回 error，这里统一转成 bool。
func checkPassword(hashed, plain string) bool {
	if hashed == "" || plain == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(plain)) == nil
}
