package config

/**
 * @Description: 应用配置结构体定义
 *
 * 本模块定义了应用程序的所有配置项，包括：
 * - 应用配置：运行模式、名称等
 * - 服务器配置：端口号等
 * - 数据库配置：MySQL连接参数
 * - JWT配置：Token密钥和过期时间
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

// AppConfig 全局应用配置实例
// 整个应用程序共享的配置对象
var AppConfig *Config

// Config 应用程序配置结构体
// 包含所有配置子项
type Config struct {
	App     AppConfigStruct     `mapstructure:"app"`     // 应用配置
	Server  ServerConfigStruct  `mapstructure:"server"`  // 服务器配置
	Database DatabaseConfigStruct `mapstructure:"database"` // 数据库配置
	JWT     JWTConfigStruct     `mapstructure:"jwt"`     // JWT配置
}

// AppConfigStruct 应用配置
type AppConfigStruct struct {
	Name string `mapstructure:"name"` // 应用名称
	Mode string `mapstructure:"mode"` // 运行模式：debug/release
}

// ServerConfigStruct 服务器配置
type ServerConfigStruct struct {
	Port string `mapstructure:"port"` // HTTP服务监听端口
}

// DatabaseConfigStruct 数据库配置
type DatabaseConfigStruct struct {
	Host     string `mapstructure:"host"`     // 数据库主机地址
	Port     int    `mapstructure:"port"`     // 数据库端口
	Username string `mapstructure:"username"` // 数据库用户名
	Password string `mapstructure:"password"` // 数据库密码
	Name     string `mapstructure:"name"`     // 数据库名称
	Charset  string `mapstructure:"charset"` // 字符编码
	MaxIdle  int    `mapstructure:"max_idle"` // 最大空闲连接数
	MaxOpen  int    `mapstructure:"max_open"` // 最大打开连接数
}

// JWTConfigStruct JWT认证配置
type JWTConfigStruct struct {
	Secret       string `mapstructure:"secret"`        // JWT签名密钥
	ExpireTime   int    `mapstructure:"expire_time"`   // Token过期时间(秒)
	RefreshExpire int   `mapstructure:"refresh_expire"` // RefreshToken过期时间(秒)
	Issuer       string `mapstructure:"issuer"`        // Token发行者
}
