package dto

/**
 * @Description: 角色相关DTO
 *
 * 包含角色管理的增删改查参数结构
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

// SysRoleDTO 角色数据传输对象
type SysRoleDTO struct {
	ID          uint   `json:"id"`          // 角色ID，更新时必填
	RoleCode    string `json:"roleCode"`    // 角色编码，创建时必填
	RoleName    string `json:"roleName"`    // 角色名称，创建时必填
	Level       int    `json:"level"`       // 角色级别，创建时必填
	Description string `json:"description"` // 角色描述
	Enabled     *bool  `json:"enabled"`    // 可用状态
	Permissions []uint `json:"permissions"`  // 权限ID列表
}

// SysRoleQueryDTO 角色查询参数
type SysRoleQueryDTO struct {
	RoleCode string `form:"roleCode"` // 角色编码
	Name     string `form:"name"`     // 查询条件(角色名或描述)
	Enabled  *bool  `form:"enabled"`  // 可用状态
	Page     int    `form:"page"`     // 页码
	Size     int    `form:"size"`     // 每页大小
	Sort     string `form:"sort"`     // 排序字段
	Order    string `form:"order"`    // 排序方向
}

// SysRoleVO 角色视图对象
type SysRoleVO struct {
	ID          uint             `json:"id"`          // 角色ID
	RoleCode    string           `json:"roleCode"`    // 角色编码
	RoleName    string           `json:"roleName"`    // 角色名称
	Level       int              `json:"level"`       // 角色级别
	Description string           `json:"description"` // 角色描述
	Count       int64            `json:"count"`       // 角色人数
	Enabled     *bool            `json:"enabled"`     // 可用状态
	CreateTime  string           `json:"createTime"`  // 创建时间
	Permissions []PermissionVO   `json:"permissions"` // 权限列表
}

// PermissionVO 权限视图对象
type PermissionVO struct {
	ID             uint   `json:"id"`              // 权限ID
	PermissionName string `json:"permissionName"` // 权限名称
	PermissionType string `json:"permissionType"` // 权限类型
	ParentId       uint   `json:"parentId"`       // 父权限ID
	Icon           string `json:"icon"`           // 图标
	Permission     string `json:"permission"`     // 权限标识
	RouterPath     string `json:"routerPath"`     // 路由地址
	Iframe         *bool  `json:"iframe"`         // 是否外链
	Hidden         *bool  `json:"hidden"`         // 是否隐藏
	ComponentName  string `json:"componentName"`  // 组件名称
	ComponentPath  string `json:"componentPath"`  // 组件路径
	SubCount       int    `json:"subCount"`       // 子节点数量
	Sort           int    `json:"sort"`           // 排序
	CreateTime     string `json:"createTime"`     // 创建时间
	Children       []PermissionVO `json:"children"` // 子权限列表
}

// SysPermissionDTO 权限数据传输对象
type SysPermissionDTO struct {
	ID             uint   `json:"id"`              // 权限ID，更新时必填
	Icon           string `json:"icon"`            // 图标
	PermissionName string `json:"permissionName"`  // 权限名称，创建时必填
	PermissionType string `json:"permissionType"`  // 权限类型，创建时必填
	ParentId       uint   `json:"parentId"`       // 父权限ID，创建时必填
	Permission     string `json:"permission"`      // 权限标识
	RouterPath     string `json:"routerPath"`      // 路由地址
	Iframe         *bool  `json:"iframe"`          // 是否外链，创建时必填
	Hidden         *bool  `json:"hidden"`          // 是否隐藏，创建时必填
	ComponentName  string `json:"componentName"`   // 组件名称
	ComponentPath  string `json:"componentPath"`   // 组件路径
	Sort           int    `json:"sort"`            // 排序，创建时必填
}

// SysPermissionQueryDTO 权限查询参数
type SysPermissionQueryDTO struct {
	ParentId       *uint  `form:"parentId"`       // 父权限ID
	PermissionType string `form:"permissionType"` // 权限类型
	Condition      string `form:"condition"`      // 综合查询条件
	Page           int    `form:"page"`          // 页码
	Size           int    `form:"size"`          // 每页大小
}
