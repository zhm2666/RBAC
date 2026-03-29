package model

/**
 * @Description: 系统角色实体
 *
 * 角色实体，对应数据库中的sys_role表
 * 用于权限管理中的角色分组，一个角色可以关联多个权限
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

// SysRole 系统角色实体
// 角色是权限管理的核心概念，用于对权限进行分组
type SysRole struct {
	BaseEntity `gorm:"embedded"` // 嵌入基础实体字段

	// RoleCode 角色编码
	// 角色的唯一标识符，通常使用大写字母和下划线
	// 例如: SUPER_ADMIN, NORMAL_USER
	RoleCode string `gorm:"type:varchar(64);uniqueIndex;not null" json:"roleCode"`

	// RoleName 角色名称
	// 角色的中文名称，用于界面展示
	RoleName string `gorm:"type:varchar(64);not null" json:"roleName"`

	// Level 角色级别
	// 用于权限等级控制，数字越小级别越高
	// 例如: 1=超级管理员, 2=管理员, 3=普通用户
	Level int `gorm:"type:int;not null" json:"level"`

	// Description 角色描述
	// 对角色的功能说明
	Description string `gorm:"type:varchar(255)" json:"description"`

	// Count 角色人数
	// 统计当前角色关联的用户数量
	Count int64 `gorm:"type:bigint;default:0" json:"count"`

	// Enabled 可用状态
	// true: 角色可用，可分配给用户
	// false: 角色被禁用，不能分配
	Enabled *bool `gorm:"type:tinyint(1);default:1" json:"enabled"`

	// Sort 排序号
	// 用于列表展示时的排序
	Sort int `gorm:"type:int;default:0" json:"sort"`

	// TenantId 租户ID
	// 标识角色所属的租户，支持多租户系统
	TenantId *uint `gorm:"type:bigint;index" json:"tenantId"`

	// Relations 用户关系(非数据库字段，仅用于关联查询)
	// 使用gorm:"-"标记，在数据库操作时忽略此字段
	Users []SysUser `gorm:"many2many:sys_user_role_relation" json:"users,omitempty"`
}

// TableName 指定表名
func (SysRole) TableName() string {
	return "sys_role"
}
