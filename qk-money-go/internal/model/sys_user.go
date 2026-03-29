package model

/**
 * @Description: 系统用户实体
 *
 * 用户实体，对应数据库中的sys_user表
 * 包含用户的所有基本信息，如用户名、密码、昵称、联系方式等
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

import (
	"time"
)

// SysUser 系统用户实体
// 存储系统用户的基本信息和认证凭据
type SysUser struct {
	BaseEntity `gorm:"embedded"` // 嵌入基础实体字段

	// Username 用户名
	// 用户登录时使用的唯一标识符
	Username string `gorm:"type:varchar(64);uniqueIndex;not null" json:"username"`

	// Password 密码
	// 使用bcrypt加密存储，永不明文暴露
	Password string `gorm:"type:varchar(255);not null" json:"-"` // json:"-" 避免密码泄露

	// Nickname 昵称
	// 用户显示名称，可自由修改
	Nickname string `gorm:"type:varchar(64)" json:"nickname"`

	// Avatar 头像
	// 存储头像图片的URL地址
	Avatar string `gorm:"type:varchar(255)" json:"avatar"`

	// Phone 手机号码
	// 用于联系方式或手机号登录
	Phone string `gorm:"type:varchar(20)" json:"phone"`

	// Email 邮箱
	// 用于邮箱验证或邮箱登录
	Email string `gorm:"type:varchar(128)" json:"email"`

	// Remark 备注
	// 对用户的附加说明或描述信息
	Remark string `gorm:"type:varchar(255)" json:"remark"`

	// Enabled 可用状态
	// true: 用户可用，可正常登录
	// false: 用户被禁用，无法登录
	Enabled *bool `gorm:"type:tinyint(1);default:1" json:"enabled"`

	// InitLogin 初次登录标记
	// true: 用户初次登录(可能需要强制修改密码)
	// false: 用户已正常登录过
	InitLogin *bool `gorm:"type:tinyint(1);default:1" json:"initLogin"`

	// LastTime 最后登录时间
	// 记录用户最近一次登录的时间戳
	LastTime *time.Time `json:"lastTime"`

	// TenantId 租户ID
	// 标识用户所属的租户，支持多租户系统
	TenantId *uint `gorm:"type:bigint;index" json:"tenantId"`

	// Sort 排序号
	// 用于列表展示时的排序
	Sort int `gorm:"type:int;default:0" json:"sort"`
}

// TableName 指定表名
// GORM默认使用结构体名的复数形式作为表名，此处显式指定
func (SysUser) TableName() string {
	return "sys_user"
}
