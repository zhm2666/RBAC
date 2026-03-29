package repository

/**
 * @Description: 角色仓储层
 *
 * 角色数据的持久化操作层
 * 提供角色相关的数据库CRUD操作
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

import (
	"qk-money-go/internal/model"

	"gorm.io/gorm"
)

// SysRoleRepository 角色仓储接口
type SysRoleRepository interface {
	// Create 创建角色
	Create(role *model.SysRole) error
	// Update 更新角色
	Update(role *model.SysRole) error
	// Delete 删除角色
	Delete(id uint) error
	// GetByID 根据ID获取角色
	GetByID(id uint) (*model.SysRole, error)
	// GetByCode 根据编码获取角色
	GetByCode(code string) (*model.SysRole, error)
	// List 分页查询角色
	List(page, pageSize int, query *RoleQuery) ([]*model.SysRole, int64, error)
	// GetAll 获取所有角色
	GetAll(enabled *bool) ([]*model.SysRole, error)
	// GetByUser 获取用户的所有角色
	GetByUser(userId uint) ([]*model.SysRole, error)
	// GetHighestLevel 获取用户最高权限等级
	GetHighestLevel(userId uint) (int, error)
	// CreateUserRoleRelations 创建用户角色关联
	CreateUserRoleRelations(relations []*model.SysUserRoleRelation) error
	// DeleteUserRoleRelations 删除用户角色关联
	DeleteUserRoleRelations(userId uint) error
	// CreateRolePermissionRelations 创建角色权限关联
	CreateRolePermissionRelations(relations []*model.SysRolePermissionRelation) error
	// DeleteRolePermissionRelations 删除角色权限关联
	DeleteRolePermissionRelations(roleId uint) error
}

// RoleQuery 角色查询条件
type RoleQuery struct {
	RoleCode    string // 角色编码模糊查询
	Name        string // 名称模糊查询(角色名或描述)
	Enabled     *bool  // 可用状态
	TenantId    *uint  // 租户ID
	Level       *int   // 角色级别
	OrderBy     string // 排序字段
	SortOrder   string // 排序方向
}

// sysRoleRepository 角色仓储实现
type sysRoleRepository struct {
	db *gorm.DB
}

// NewSysRoleRepository 创建角色仓储实例
func NewSysRoleRepository(db *gorm.DB) SysRoleRepository {
	return &sysRoleRepository{db: db}
}

// Create 创建角色
func (r *sysRoleRepository) Create(role *model.SysRole) error {
	return r.db.Create(role).Error
}

// Update 更新角色
func (r *sysRoleRepository) Update(role *model.SysRole) error {
	return r.db.Save(role).Error
}

// Delete 删除角色
func (r *sysRoleRepository) Delete(id uint) error {
	return r.db.Delete(&model.SysRole{}, id).Error
}

// GetByID 根据ID获取角色
func (r *sysRoleRepository) GetByID(id uint) (*model.SysRole, error) {
	var role model.SysRole
	err := r.db.First(&role, id).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// GetByCode 根据编码获取角色
func (r *sysRoleRepository) GetByCode(code string) (*model.SysRole, error) {
	var role model.SysRole
	err := r.db.Where("role_code = ?", code).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// List 分页查询角色
func (r *sysRoleRepository) List(page, pageSize int, query *RoleQuery) ([]*model.SysRole, int64, error) {
	var roles []*model.SysRole
	var total int64

	db := r.db.Model(&model.SysRole{})

	// 应用查询条件
	if query != nil {
		if query.RoleCode != "" {
			db = db.Where("role_code LIKE ?", "%"+query.RoleCode+"%")
		}
		if query.Name != "" {
			db = db.Where("role_name LIKE ? OR description LIKE ?", "%"+query.Name+"%", "%"+query.Name+"%")
		}
		if query.Enabled != nil {
			db = db.Where("enabled = ?", *query.Enabled)
		}
		if query.Level != nil {
			db = db.Where("level = ?", *query.Level)
		}
		if query.TenantId != nil {
			db = db.Where("tenant_id = ?", *query.TenantId)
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
		db = db.Order("level ASC, created_at DESC")
	}

	if err := db.Find(&roles).Error; err != nil {
		return nil, 0, err
	}

	return roles, total, nil
}

// GetAll 获取所有启用角色
func (r *sysRoleRepository) GetAll(enabled *bool) ([]*model.SysRole, error) {
	var roles []*model.SysRole
	db := r.db.Model(&model.SysRole{})

	if enabled != nil {
		db = db.Where("enabled = ?", *enabled)
	}

	err := db.Order("level ASC").Find(&roles).Error
	if err != nil {
		return nil, err
	}

	return roles, nil
}

// GetByUser 获取用户的所有角色
func (r *sysRoleRepository) GetByUser(userId uint) ([]*model.SysRole, error) {
	// 先获取用户的角色关联
	var relations []*model.SysUserRoleRelation
	if err := r.db.Where("user_id = ?", userId).Find(&relations).Error; err != nil {
		return nil, err
	}

	if len(relations) == 0 {
		return []*model.SysRole{}, nil
	}

	// 获取角色ID列表
	roleIds := make([]uint, len(relations))
	for i, rel := range relations {
		roleIds[i] = rel.RoleId
	}

	// 查询角色详情
	var roles []*model.SysRole
	err := r.db.Where("id IN ?", roleIds).Order("level ASC").Find(&roles).Error
	if err != nil {
		return nil, err
	}

	return roles, nil
}

// GetHighestLevel 获取用户最高权限等级
// 权限等级数字越小，权限越高
func (r *sysRoleRepository) GetHighestLevel(userId uint) (int, error) {
	roles, err := r.GetByUser(userId)
	if err != nil {
		return 0, err
	}

	if len(roles) == 0 {
		// 如果用户没有角色，返回最大整数表示无权限
		return 999999, nil
	}

	// 返回最小的level值（最高权限）
	minLevel := roles[0].Level
	for _, role := range roles {
		if role.Level < minLevel {
			minLevel = role.Level
		}
	}

	return minLevel, nil
}

// CreateUserRoleRelations 创建用户角色关联
func (r *sysRoleRepository) CreateUserRoleRelations(relations []*model.SysUserRoleRelation) error {
	return r.db.Create(relations).Error
}

// DeleteUserRoleRelations 删除用户角色关联
func (r *sysRoleRepository) DeleteUserRoleRelations(userId uint) error {
	return r.db.Where("user_id = ?", userId).Delete(&model.SysUserRoleRelation{}).Error
}

// CreateRolePermissionRelations 创建角色权限关联
func (r *sysRoleRepository) CreateRolePermissionRelations(relations []*model.SysRolePermissionRelation) error {
	return r.db.Create(relations).Error
}

// DeleteRolePermissionRelations 删除角色权限关联
func (r *sysRoleRepository) DeleteRolePermissionRelations(roleId uint) error {
	return r.db.Where("role_id = ?", roleId).Delete(&model.SysRolePermissionRelation{}).Error
}
