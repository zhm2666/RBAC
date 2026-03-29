package model

/**
 * @Description: 系统权限实体
 *
 * 权限实体，对应数据库中的sys_permission表
 * 权限定义了系统中的操作能力，包括菜单权限和按钮权限
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

// PermissionType 权限类型枚举
// 定义权限的三种类型：目录、菜单、按钮
type PermissionType string

const (
	// PermissionTypeDir 目录类型
	// 通常指一级菜单或页面分组
	PermissionTypeDir PermissionType = "DIR"

	// PermissionTypeMenu 菜单类型
	// 具体的功能页面或路由
	PermissionTypeMenu PermissionType = "MENU"

	// PermissionTypeButton 按钮类型
	// 页面内的操作按钮，如新增、编辑、删除
	PermissionTypeButton PermissionType = "BUTTON"
)

// SysPermission 系统权限实体
// 权限定义了系统中的操作能力
type SysPermission struct {
	BaseEntity `gorm:"embedded"` // 嵌入基础实体字段

	// PermissionName 权限名称
	// 权限的显示名称，如"用户管理"、"添加用户"
	PermissionName string `gorm:"type:varchar(64);not null" json:"permissionName"`

	// PermissionType 权限类型
	// 区分目录、菜单、按钮三种类型
	PermissionType PermissionType `gorm:"type:varchar(20);not null" json:"permissionType"`

	// ParentId 父权限ID
	// 用于构建权限树形结构，0表示顶级
	ParentId uint `gorm:"type:bigint;default:0;index" json:"parentId"`

	// Icon 图标
	// 用于前端菜单展示的图标名称或URL
	Icon string `gorm:"type:varchar(128)" json:"icon"`

	// Permission 权限标识
	// 权限的唯一标识，用于程序中判断权限
	// 格式: module:action，如 user:add, user:edit
	Permission string `gorm:"type:varchar(128);index" json:"permission"`

	// RouterPath 路由地址
	// 前端路由路径，如 /user/list
	RouterPath string `gorm:"type:varchar(255)" json:"routerPath"`

	// Iframe 是否外链菜单
	// true: 在iframe中打开
	// false: 正常页面打开
	Iframe *bool `gorm:"type:tinyint(1);default:false" json:"iframe"`

	// Hidden 是否隐藏
	// true: 在菜单中隐藏
	// false: 在菜单中显示
	Hidden *bool `gorm:"type:tinyint(1);default:false" json:"hidden"`

	// ComponentName 组件名称
	// 前端Vue组件名称
	ComponentName string `gorm:"type:varchar(128)" json:"componentName"`

	// ComponentPath 组件路径
	// 前端Vue组件的路径，如 /views/user/index.vue
	ComponentPath string `gorm:"type:varchar(255)" json:"componentPath"`

	// SubCount 子节点数量
	// 统计当前权限下的子权限数量
	SubCount int `gorm:"type:int;default:0" json:"subCount"`

	// Sort 排序号
	// 用于菜单排序
	Sort int `gorm:"type:int;default:0" json:"sort"`

	// TenantId 租户ID
	// 标识权限所属的租户
	TenantId *uint `gorm:"type:bigint;index" json:"tenantId"`

	// Children 子权限列表(非数据库字段)
	// 用于递归构建权限树
	Children []*SysPermission `gorm:"-" json:"children,omitempty"`
}

// TableName 指定表名
func (SysPermission) TableName() string {
	return "sys_permission"
}
