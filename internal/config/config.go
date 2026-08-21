// Package config 负责配置的加载与解析，职责单一：仅做配置读取，不含业务逻辑。
package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config 是应用配置的根结构体，按职责划分子配置。
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
}

// ServerConfig HTTP 服务相关配置。
type ServerConfig struct {
	Port         int
	ReadTimeout  int // 秒
	WriteTimeout int // 秒
}

// DatabaseConfig 数据库相关配置。
type DatabaseConfig struct {
	Type string // sqlite | postgres
	DSN  string
}

// JWTConfig JWT 相关配置。
type JWTConfig struct {
	Secret      string
	ExpireHours int
	Issuer      string
}

// Load 从环境变量与默认值加载配置。单一职责：读取并校验，不做其他事。
func Load() (*Config, error) {
	v := viper.New()
	setDefaults(v)
	// 让 SERVER_PORT 这类带下划线的环境变量自动映射到 server.port 点分 key。
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	// 显式绑定，确保文档约定的扁平环境变量名（SERVER_PORT/DB_TYPE/JWT_SECRET 等）生效。
	bindEnvs(v)

	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// 单例配置，Load 时填充。这样在 DI 不方便时（如 zap logger 初始化）可直接读取，
// 但业务代码仍应通过依赖注入获取，避免隐式全局依赖。
var cfg Config

func setDefaults(v *viper.Viper) {
	v.SetDefault("server.port", 8080)
	v.SetDefault("server.readtimeout", 30)
	v.SetDefault("server.writetimeout", 30)
	v.SetDefault("database.type", "sqlite")
	v.SetDefault("database.dsn", "./skill.db")
	v.SetDefault("jwt.expirehours", 24)
	v.SetDefault("jwt.issuer", "skill-tracker")
	// JWT_SECRET 默认为空，生产必须设置；开发环境给一个固定默认值方便本地运行。
	v.SetDefault("jwt.secret", "dev-secret-please-change-in-production")
}

// bindEnvs 把文档约定的扁平环境变量名显式绑定到点分 key。
// 因为 viper 的 AutomaticEnv 在 key 有默认值时不会自动用环境变量覆盖，
// 显式 BindEnv 能确保 SERVER_PORT 等一定优先于默认值。
func bindEnvs(v *viper.Viper) {
	_ = v.BindEnv("server.port", "SERVER_PORT")
	_ = v.BindEnv("server.readtimeout", "SERVER_READTIMEOUT")
	_ = v.BindEnv("server.writetimeout", "SERVER_WRITETIMEOUT")
	_ = v.BindEnv("database.type", "DB_TYPE")
	_ = v.BindEnv("database.dsn", "DB_DSN")
	_ = v.BindEnv("jwt.secret", "JWT_SECRET")
	_ = v.BindEnv("jwt.expirehours", "JWT_EXPIREHOURS")
	_ = v.BindEnv("jwt.issuer", "JWT_ISSUER")
}

func (c *Config) validate() error {
	if c.JWT.Secret == "" {
		return fmt.Errorf("JWT_SECRET 不能为空")
	}
	if c.JWT.ExpireHours <= 0 {
		return fmt.Errorf("JWT 过期时间必须大于 0")
	}
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("服务端口非法: %d", c.Server.Port)
	}
	if c.Database.Type != "sqlite" && c.Database.Type != "postgres" {
		return fmt.Errorf("不支持的数据库类型: %s", c.Database.Type)
	}
	return nil
}

// ServerAddr 返回监听地址，如 ":8080"。
func (c *Config) ServerAddr() string {
	return fmt.Sprintf(":%d", c.Server.Port)
}
