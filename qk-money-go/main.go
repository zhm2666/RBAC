package main

/**
 * @Description: Go语言RBAC权限管理系统主入口
 *
 * 本项目是一个基于Go语言和Gin框架的RBAC(Role-Based Access Control)权限管理系统
 * 主要功能包括：
 * - 用户管理：用户注册、登录、密码修改、个人信息更新
 * - 角色管理：角色的CRUD、角色权限配置
 * - 权限管理：菜单权限、按钮权限管理
 * - 租户管理：支持多租户系统
 * - 认证授权：基于JWT的Token认证
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	"qk-money-go/internal/config"
	"qk-money-go/internal/database"
	"qk-money-go/router"
)

// @title RBAC权限管理系统 API
// @version 1.0
// @description 基于Go语言和Gin框架的RBAC权限管理系统后端API
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@rbac-go.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// 1. 初始化配置
	// 从config.yaml读取配置信息，包括数据库连接、JWT设置等
	if err := config.InitConfig(); err != nil {
		log.Fatalf("配置初始化失败: %v", err)
	}
	log.Println("配置初始化完成")

	// 2. 初始化数据库连接
	// 使用GORM连接MySQL数据库，并自动迁移表结构
	if err := database.InitDB(); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	log.Println("数据库初始化完成")

	// 3. 设置Gin运行模式
	// 根据配置决定是否启用Debug模式
	if config.AppConfig.Mode == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// 4. 初始化Gin引擎
	// 创建路由引擎并注册所有路由
	engine := router.SetupRouter()

	// 5. 启动服务器
	// 在独立的goroutine中启动HTTP服务器
	go func() {
		addr := ":" + config.AppConfig.Server.Port
		log.Printf("服务器启动中，监听地址: %s", addr)
		if err := engine.Run(addr); err != nil {
			log.Fatalf("服务器启动失败: %v", err)
		}
	}()

	// 6. 优雅关闭
	// 监听系统信号，实现优雅关闭以确保资源正确释放
	quit := make(chan os.Signal, 1)
	// 监听SIGINT( Ctrl+C )和SIGTERM( 终止信号 )
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("正在关闭服务器...")
	// 关闭数据库连接
	if db, err := database.GetDB(); err == nil {
		sqlDB, _ := db.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
	}
	log.Println("服务器已关闭")
}
