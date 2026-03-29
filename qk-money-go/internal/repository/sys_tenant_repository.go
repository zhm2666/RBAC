package repository

/**
 * @Description: 租户仓储层
 *
 * 租户数据的持久化操作层
 * 提供租户相关的数据库CRUD操作
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

import (
	"qk-money-go/internal/model"

	"gorm.io/gorm"
)

// SysTenantRepository 租户仓储接口
type SysTenantRepository interface {
	// Create 创建租户
	Create(tenant *model.SysTenant) error
	// Update 更新租户
	Update(tenant *model.SysTenant) error
	// Delete 删除租户
	Delete(id uint) error
	// GetByID 根据ID获取租户
	GetByID(id uint) (*model.SysTenant, error)
	// GetByCode 根据编码获取租户
	GetByCode(code string) (*model.SysTenant, error)
	// List 分页查询租户
	List(page, pageSize int, query *TenantQuery) ([]*model.SysTenant, int64, error)
}

// TenantQuery 租户查询条件
type TenantQuery struct {
	TenantCode string // 租户编码模糊查询
	TenantName string // 租户名称模糊查询
	OrderBy    string // 排序字段
	SortOrder   string // 排序方向
}

// sysTenantRepository 租户仓储实现
type sysTenantRepository struct {
	db *gorm.DB
}

// NewSysTenantRepository 创建租户仓储实例
func NewSysTenantRepository(db *gorm.DB) SysTenantRepository {
	return &sysTenantRepository{db: db}
}

// Create 创建租户
func (r *sysTenantRepository) Create(tenant *model.SysTenant) error {
	return r.db.Create(tenant).Error
}

// Update 更新租户
func (r *sysTenantRepository) Update(tenant *model.SysTenant) error {
	return r.db.Save(tenant).Error
}

// Delete 删除租户
func (r *sysTenantRepository) Delete(id uint) error {
	return r.db.Delete(&model.SysTenant{}, id).Error
}

// GetByID 根据ID获取租户
func (r *sysTenantRepository) GetByID(id uint) (*model.SysTenant, error) {
	var tenant model.SysTenant
	err := r.db.First(&tenant, id).Error
	if err != nil {
		return nil, err
	}
	return &tenant, nil
}

// GetByCode 根据编码获取租户
func (r *sysTenantRepository) GetByCode(code string) (*model.SysTenant, error) {
	var tenant model.SysTenant
	err := r.db.Where("tenant_code = ?", code).First(&tenant).Error
	if err != nil {
		return nil, err
	}
	return &tenant, nil
}

// List 分页查询租户
func (r *sysTenantRepository) List(page, pageSize int, query *TenantQuery) ([]*model.SysTenant, int64, error) {
	var tenants []*model.SysTenant
	var total int64

	db := r.db.Model(&model.SysTenant{})

	// 应用查询条件
	if query != nil {
		if query.TenantCode != "" {
			db = db.Where("tenant_code LIKE ?", "%"+query.TenantCode+"%")
		}
		if query.TenantName != "" {
			db = db.Where("tenant_name LIKE ?", "%"+query.TenantName+"%")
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

	if err := db.Find(&tenants).Error; err != nil {
		return nil, 0, err
	}

	return tenants, total, nil
}
