package model

/**
 * @Description: 角色权限关联实体
 *
 * 角色与权限之间的多对多关联表
 * 一个角色可以拥有多个权限，一个权限可以分配给多个角色
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

// SysRolePermissionRelation 角色权限关联实体
// 存储角色和权限的关联关系
type SysRolePermissionRelation struct {
	// RoleId 角色ID
	// 关联的角色主键
	RoleId uint `gorm:"type:bigint;primaryKey" json:"roleId"`

	// PermissionId 权限ID
	// 关联的权限主键
	PermissionId uint `gorm:"type:bigint;primaryKey" json:"permissionId"`
}

// TableName 指定表名
func (SysRolePermissionRelation) TableName() string {
	return "sys_role_permission_relation"
}
