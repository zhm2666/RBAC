package database

/**
 * @Description: 数据库连接和初始化模块
 *
 * 使用GORM框架连接MySQL数据库，提供：
 * - 数据库连接初始化
 * - 自动迁移表结构
 * - 数据库连接池配置
 * - 获取数据库实例
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"qk-money-go/internal/config"
	"qk-money-go/internal/model"
)

// db 全局数据库连接实例
var db *gorm.DB

// InitDB 初始化数据库连接
// 建立与MySQL的连接并进行自动迁移
func InitDB() error {
	// 构建数据库连接DSN (Data Source Name)
	// 格式: username:password@host:port/dbname?charset=utf8mb4&parseTime=True&loc=Local
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		config.AppConfig.Database.Username,
		config.AppConfig.Database.Password,
		config.AppConfig.Database.Host,
		config.AppConfig.Database.Port,
		config.AppConfig.Database.Name,
		config.AppConfig.Database.Charset,
	)

	// 创建GORM配置
	gormConfig := &gorm.Config{
		// 设置默认Logger
		// 开发环境显示SQL语句，方便调试
		Logger: logger.Default.LogMode(logger.Info),
		// 禁用默认事务
		// 在需要事务的地方手动调用tx.Transaction()
		SkipDefaultTransaction: true,
	}

	// 连接数据库
	var err error
	db, err = gorm.Open(mysql.Open(dsn), gormConfig)
	if err != nil {
		return fmt.Errorf("数据库连接失败: %w", err)
	}

	// 获取底层sql.DB实例，用于配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("获取数据库连接失败: %w", err)
	}

	// 配置连接池 - 设置最大空闲连接数
	sqlDB.SetMaxIdleConns(config.AppConfig.Database.MaxIdle)

	// 配置连接池 - 设置最大打开连接数
	sqlDB.SetMaxOpenConns(config.AppConfig.Database.MaxOpen)

	// 配置连接池 - 设置连接的最大生命周期
	// 防止连接长时间不用而失效
	sqlDB.SetConnMaxLifetime(time.Hour)

	// 执行自动迁移
	// 自动创建或更新表结构
	if err := autoMigrate(); err != nil {
		return fmt.Errorf("数据库迁移失败: %w", err)
	}

	log.Println("数据库连接池配置完成")
	return nil
}

// autoMigrate 自动迁移数据库表结构
// 根据Model定义自动创建或更新表
func autoMigrate() error {
	log.Println("开始数据库表迁移...")

	// 定义需要迁移的模型列表
	models := []interface{}{
		// 基础实体
		&model.SysUser{},          // 用户表
		&model.SysRole{},          // 角色表
		&model.SysPermission{},     // 权限表
		&model.SysTenant{},        // 租户表
		&model.SysDict{},          // 字典表
		&model.SysDictDetail{},    // 字典详情表

		// 关联表
		&model.SysUserRoleRelation{},         // 用户角色关联表
		&model.SysRolePermissionRelation{},    // 角色权限关联表
	}

	// 执行迁移
	// GORM会自动跳过未改变的表，只更新新增或修改的字段
	if err := db.AutoMigrate(models...); err != nil {
		return err
	}

	log.Println("数据库表迁移完成")
	return nil
}

// GetDB 获取数据库实例
// 返回全局数据库连接，供其他模块使用
func GetDB() (*gorm.DB, error) {
	if db == nil {
		return nil, fmt.Errorf("数据库未初始化")
	}
	return db, nil
}

// CloseDB 关闭数据库连接
// 在应用关闭时调用，释放资源
func CloseDB() error {
	if db != nil {
		sqlDB, err := db.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}
