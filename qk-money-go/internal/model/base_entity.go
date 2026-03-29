package model

/**
 * @Description: 基础实体模型
 *
 * 所有业务实体的基类，包含通用字段：
 * - ID: 主键
 * - CreatedAt: 创建时间
 * - UpdatedAt: 更新时间
 * - DeletedAt: 软删除时间(GORM框架自动管理)
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

import (
	"time"

	"gorm.io/gorm"
)

// BaseEntity 基础实体
// 所有业务实体的父类，提供通用字段
type BaseEntity struct {
	// ID 主键，使用自增bigint类型
	ID uint `gorm:"primarykey" json:"id"`

	// CreatedAt 创建时间
	// GORM框架会自动维护，在创建记录时自动写入
	CreatedAt time.Time `json:"createdAt"`

	// UpdatedAt 更新时间
	// GORM框架会自动维护，在更新记录时自动写入
	UpdatedAt time.Time `json:"updatedAt"`

	// DeletedAt 软删除时间
	// 设置为指针类型以便区分未删除(nil)和已删除的情况
	// GORM框架会根据此字段自动实现软删除
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
