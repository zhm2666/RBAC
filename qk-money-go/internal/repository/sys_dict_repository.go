package repository

/**
 * @Description: 字典仓储层
 *
 * 字典数据的持久化操作层
 * 提供字典相关的数据库CRUD操作
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

import (
	"qk-money-go/internal/model"

	"gorm.io/gorm"
)

// SysDictRepository 字典仓储接口
type SysDictRepository interface {
	// Create 创建字典
	Create(dict *model.SysDict) error
	// Update 更新字典
	Update(dict *model.SysDict) error
	// Delete 删除字典
	Delete(id uint) error
	// GetByID 根据ID获取字典
	GetByID(id uint) (*model.SysDict, error)
	// List 分页查询字典
	List(page, pageSize int, query *DictQuery) ([]*model.SysDict, int64, error)
	// CreateDetail 创建字典详情
	CreateDetail(detail *model.SysDictDetail) error
	// UpdateDetail 更新字典详情
	UpdateDetail(detail *model.SysDictDetail) error
	// DeleteDetail 删除字典详情
	DeleteDetail(id uint) error
	// ListDetailByDictId 根据字典ID查询详情
	ListDetailByDictId(dictId uint) ([]*model.SysDictDetail, error)
	// ListDetailByDictName 根据字典名查询详情
	ListDetailByDictName(dictName string) ([]*model.SysDictDetail, error)
}

// DictQuery 字典查询条件
type DictQuery struct {
	Name      string // 字典名称模糊查询
	OrderBy   string // 排序字段
	SortOrder string // 排序方向
}

// sysDictRepository 字典仓储实现
type sysDictRepository struct {
	db *gorm.DB
}

// NewSysDictRepository 创建字典仓储实例
func NewSysDictRepository(db *gorm.DB) SysDictRepository {
	return &sysDictRepository{db: db}
}

// Create 创建字典
func (r *sysDictRepository) Create(dict *model.SysDict) error {
	return r.db.Create(dict).Error
}

// Update 更新字典
func (r *sysDictRepository) Update(dict *model.SysDict) error {
	return r.db.Save(dict).Error
}

// Delete 删除字典
func (r *sysDictRepository) Delete(id uint) error {
	// 删除字典下的所有详情
	r.db.Where("dict_id = ?", id).Delete(&model.SysDictDetail{})
	return r.db.Delete(&model.SysDict{}, id).Error
}

// GetByID 根据ID获取字典
func (r *sysDictRepository) GetByID(id uint) (*model.SysDict, error) {
	var dict model.SysDict
	err := r.db.First(&dict, id).Error
	if err != nil {
		return nil, err
	}
	return &dict, nil
}

// List 分页查询字典
func (r *sysDictRepository) List(page, pageSize int, query *DictQuery) ([]*model.SysDict, int64, error) {
	var dicts []*model.SysDict
	var total int64

	db := r.db.Model(&model.SysDict{})

	// 应用查询条件
	if query != nil {
		if query.Name != "" {
			db = db.Where("name LIKE ? OR description LIKE ?", "%"+query.Name+"%", "%"+query.Name+"%")
		}
	}

	// 统计总数
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页
	offset := (page - 1) * pageSize
	db = db.Offset(offset).Limit(pageSize)

	// 排序
	if query != nil && query.OrderBy != "" {
		order := query.OrderBy
		if query.SortOrder != "" {
			order += " " + query.SortOrder
		}
		db = db.Order(order)
	} else {
		db = db.Order("sort ASC, created_at DESC")
	}

	if err := db.Find(&dicts).Error; err != nil {
		return nil, 0, err
	}

	return dicts, total, nil
}

// CreateDetail 创建字典详情
func (r *sysDictRepository) CreateDetail(detail *model.SysDictDetail) error {
	return r.db.Create(detail).Error
}

// UpdateDetail 更新字典详情
func (r *sysDictRepository) UpdateDetail(detail *model.SysDictDetail) error {
	return r.db.Save(detail).Error
}

// DeleteDetail 删除字典详情
func (r *sysDictRepository) DeleteDetail(id uint) error {
	return r.db.Delete(&model.SysDictDetail{}, id).Error
}

// ListDetailByDictId 根据字典ID查询详情
func (r *sysDictRepository) ListDetailByDictId(dictId uint) ([]*model.SysDictDetail, error) {
	var details []*model.SysDictDetail
	err := r.db.Where("dict_id = ?", dictId).Order("sort ASC").Find(&details).Error
	if err != nil {
		return nil, err
	}
	return details, nil
}

// ListDetailByDictName 根据字典名查询详情
func (r *sysDictRepository) ListDetailByDictName(dictName string) ([]*model.SysDictDetail, error) {
	// 先根据字典名获取字典
	var dict model.SysDict
	err := r.db.Where("name = ?", dictName).First(&dict).Error
	if err != nil {
		return nil, err
	}
	return r.ListDetailByDictId(dict.ID)
}
