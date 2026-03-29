package model

/**
 * @Description: 系统租户实体
 *
 * 租户实体，对应数据库中的sys_tenant表
 * 支持多租户系统，每个租户拥有独立的用户、角色、权限等数据
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

// SysTenant 系统租户实体
// 多租户系统的核心实体
type SysTenant struct {
	BaseEntity `gorm:"embedded"` // 嵌入基础实体字段

	// TenantCode 租户编码
	// 租户的唯一标识符，通常使用英文缩写
	TenantCode string `gorm:"type:varchar(64);uniqueIndex;not null" json:"tenantCode"`

	// Logo 租户Logo
	// 存储租户Logo图片的URL
	Logo string `gorm:"type:varchar(255)" json:"logo"`

	// Ico 租户图标
	// 存储租户小图标的URL
	Ico string `gorm:"type:varchar(255)" json:"ico"`

	// Domain 域名
	// 租户的访问域名，支持域名隔离
	Domain string `gorm:"type:varchar(255)" json:"domain"`

	// TenantName 租户名称
	// 租户的显示名称
	TenantName string `gorm:"type:varchar(128);not null" json:"tenantName"`

	// TenantDesc 租户描述
	// 对租户的说明信息
	TenantDesc string `gorm:"type:varchar(255)" json:"tenantDesc"`

	// Deleted 逻辑删除标记
	// 用于实现软删除功能
	Deleted *bool `gorm:"type:tinyint(1);default:0" json:"deleted"`

	// Sort 排序号
	// 用于租户列表排序
	Sort int `gorm:"type:int;default:0" json:"sort"`
}

// TableName 指定表名
func (SysTenant) TableName() string {
	return "sys_tenant"
}
