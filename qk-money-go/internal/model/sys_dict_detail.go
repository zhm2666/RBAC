package model

/**
 * @Description: 字典详情实体
 *
 * 字典详情实体，对应数据库中的sys_dict_detail表
 * 存储字典的具体选项值
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

// SysDictDetail 字典详情实体
// 存储字典的具体选项
type SysDictDetail struct {
	BaseEntity `gorm:"embedded"` // 嵌入基础实体字段

	// DictId 字典ID
	// 关联的字典主键
	DictId uint `gorm:"type:bigint;not null;index" json:"dictId"`

	// Label 标签
	// 选项的显示名称，如"启用"
	Label string `gorm:"type:varchar(64);not null" json:"label"`

	// Value 值
	// 选项的实际值，如"1"
	Value string `gorm:"type:varchar(64);not null" json:"value"`

	// Sort 排序号
	// 用于选项列表排序
	Sort int `gorm:"type:int;default:0" json:"sort"`

	// Dict 字典(关联关系)
	// 指向所属的字典
	Dict SysDict `gorm:"foreignKey:DictId" json:"-"`
}

// TableName 指定表名
func (SysDictDetail) TableName() string {
	return "sys_dict_detail"
}
