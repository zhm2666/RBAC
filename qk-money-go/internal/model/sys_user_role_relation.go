package model

/**
 * @Description: 用户角色关联实体
 *
 * 用户与角色之间的多对多关联表
 * 一个用户可以拥有多个角色，一个角色可以分配给多个用户
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

// SysUserRoleRelation 用户角色关联实体
// 存储用户和角色的关联关系
type SysUserRoleRelation struct {
	// UserId 用户ID
	// 关联的用户主键
	UserId uint `gorm:"type:bigint;primaryKey" json:"userId"`

	// RoleId 角色ID
	// 关联的角色主键
	RoleId uint `gorm:"type:bigint;primaryKey" json:"roleId"`
}

// TableName 指定表名
func (SysUserRoleRelation) TableName() string {
	return "sys_user_role_relation"
}
