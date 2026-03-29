package config

/**
 * @Description: 配置初始化模块
 *
 * 使用Viper库读取YAML格式的配置文件
 * 支持从多个位置读取配置，按优先级从高到低：
 * 1. 命令行参数
 * 2. 环境变量
 * 3. 配置文件
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

import (
	"fmt"
	"log"

	"github.com/spf13/viper"
)

// InitConfig 初始化配置
// 从config.yaml读取配置并解析到Config结构体
func InitConfig() error {
	// 创建Viper实例
	v := viper.New()

	// 设置配置文件名(不含扩展名)
	v.SetConfigName("config")

	// 设置配置文件类型
	v.SetConfigType("yaml")

	// 添加配置文件搜索路径
	// 优先级：当前目录 > ./config > ../config > 根目录
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	v.AddConfigPath("../config")

	// 设置配置默认值
	setDefaultConfig(v)

	// 尝试读取配置文件
	if err := v.ReadInConfig(); err != nil {
		// 如果配置文件不存在，使用默认值
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			log.Println("配置文件未找到，使用默认配置")
		} else {
			return fmt.Errorf("读取配置文件失败: %w", err)
		}
	}

	// 创建配置实例
	AppConfig = &Config{}

	// 解码配置到结构体
	// 使用mapstructure标签进行映射
	if err := v.Unmarshal(AppConfig); err != nil {
		return fmt.Errorf("解析配置失败: %w", err)
	}

	// 打印配置信息(生产环境应隐藏敏感信息)
	log.Printf("应用名称: %s, 运行模式: %s", AppConfig.App.Name, AppConfig.App.Mode)
	log.Printf("数据库连接: %s:%d/%s", AppConfig.Database.Host, AppConfig.Database.Port, AppConfig.Database.Name)

	return nil
}

// setDefaultConfig 设置配置默认值
// 在配置文件不存在时使用这些默认值
func setDefaultConfig(v *viper.Viper) {
	// 应用默认配置
	v.SetDefault("app.name", "RBAC权限管理系统")
	v.SetDefault("app.mode", "debug")

	// 服务器默认配置
	v.SetDefault("server.port", "8080")

	// 数据库默认配置
	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 3306)
	v.SetDefault("database.username", "root")
	v.SetDefault("database.password", "root")
	v.SetDefault("database.name", "rbac_db")
	v.SetDefault("database.charset", "utf8mb4")
	v.SetDefault("database.max_idle", 10)
	v.SetDefault("database.max_open", 100)

	// JWT默认配置
	v.SetDefault("jwt.secret", "rbac-go-secret-key-2026")
	v.SetDefault("jwt.expire_time", 7200)      // 2小时
	v.SetDefault("jwt.refresh_expire", 604800) // 7天
	v.SetDefault("jwt.issuer", "rbac-go")
}
