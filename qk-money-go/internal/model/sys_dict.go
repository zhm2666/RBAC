package model

/**
 * @Description: 字典实体
 *
 * 字典实体，对应数据库中的sys_dict表
 * 用于存储系统中的枚举值或配置选项
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

// SysDict 字典实体
// 用于存储系统配置或枚举值
type SysDict struct {
	BaseEntity `gorm:"embedded"` // 嵌入基础实体字段

	// Name 字典名称
	// 字典的显示名称，如"用户状态"、"订单状态"
	Name string `gorm:"type:varchar(64);not null" json:"name"`

	// Description 字典描述
	// 对字典的说明信息
	Description string `gorm:"type:varchar(255)" json:"description"`

	// Sort 排序号
	// 用于字典列表排序
	Sort int `gorm:"type:int;default:0" json:"sort"`

	// Details 字典详情列表(非数据库字段)
	// 存储字典的选项列表
	Details []SysDictDetail `gorm:"-" json:"details,omitempty"`
}

// TableName 指定表名
func (SysDict) TableName() string {
	return "sys_dict"
}
