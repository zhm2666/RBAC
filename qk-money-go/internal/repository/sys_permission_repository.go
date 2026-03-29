package repository

/**
 * @Description: 权限仓储层
 *
 * 权限数据的持久化操作层
 * 提供权限相关的数据库CRUD操作
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

import (
	"qk-money-go/internal/model"

	"gorm.io/gorm"
)

// SysPermissionRepository 权限仓储接口
type SysPermissionRepository interface {
	// Create 创建权限
	Create(permission *model.SysPermission) error
	// Update 更新权限
	Update(permission *model.SysPermission) error
	// Delete 删除权限
	Delete(id uint) error
	// GetByID 根据ID获取权限
	GetByID(id uint) (*model.SysPermission, error)
	// List 查询权限列表
	List(query *PermissionQuery) ([]*model.SysPermission, error)
	// ListByParentID 根据父ID查询子权限
	ListByParentID(parentId uint) ([]*model.SysPermission, error)
	// GetByRoles 根据角色ID列表获取权限
	GetByRoles(roleIds []uint) ([]*model.SysPermission, error)
	// GetAll 获取所有权限
	GetAll() ([]*model.SysPermission, error)
	// GetAllSubIds 获取所有子节点ID（包括自身）
	GetAllSubIds(id uint) ([]uint, error)
	// UpdateSubCount 更新子节点数量
	UpdateSubCount(parentId uint, delta int) error
	// GetByRole 获取单个角色的权限
	GetByRole(roleId uint) ([]*model.SysPermission, error)
}

// PermissionQuery 权限查询条件
type PermissionQuery struct {
	ParentId       *uint   // 父ID
	PermissionType string  // 权限类型
	Permission     string  // 权限标识(模糊)
	PermissionName string  // 权限名称(模糊)
	Condition      string  // 综合查询条件
	TenantId       *uint   // 租户ID
}

// sysPermissionRepository 权限仓储实现
type sysPermissionRepository struct {
	db *gorm.DB
}

// NewSysPermissionRepository 创建权限仓储实例
func NewSysPermissionRepository(db *gorm.DB) SysPermissionRepository {
	return &sysPermissionRepository{db: db}
}

// Create 创建权限
func (r *sysPermissionRepository) Create(permission *model.SysPermission) error {
	return r.db.Create(permission).Error
}

// Update 更新权限
func (r *sysPermissionRepository) Update(permission *model.SysPermission) error {
	return r.db.Save(permission).Error
}

// Delete 删除权限
func (r *sysPermissionRepository) Delete(id uint) error {
	return r.db.Delete(&model.SysPermission{}, id).Error
}

// GetByID 根据ID获取权限
func (r *sysPermissionRepository) GetByID(id uint) (*model.SysPermission, error) {
	var permission model.SysPermission
	err := r.db.First(&permission, id).Error
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

// List 查询权限列表
func (r *sysPermissionRepository) List(query *PermissionQuery) ([]*model.SysPermission, error) {
	var permissions []*model.SysPermission

	db := r.db.Model(&model.SysPermission{})

	// 应用查询条件
	if query != nil {
		if query.ParentId != nil {
			db = db.Where("parent_id = ?", *query.ParentId)
		}
		if query.PermissionType != "" {
			db = db.Where("permission_type = ?", query.PermissionType)
		}
		if query.Permission != "" {
			db = db.Where("permission LIKE ?", "%"+query.Permission+"%")
		}
		if query.PermissionName != "" {
			db = db.Where("permission_name LIKE ?", "%"+query.PermissionName+"%")
		}
		if query.Condition != "" {
			db = db.Where("permission_name LIKE ? OR permission LIKE ?",
				"%"+query.Condition+"%", "%"+query.Condition+"%")
		}
		if query.TenantId != nil {
			db = db.Where("tenant_id = ?", *query.TenantId)
		}
	}

	err := db.Order("sort ASC, created_at ASC").Find(&permissions).Error
	if err != nil {
		return nil, err
	}

	return permissions, nil
}

// ListByParentID 根据父ID查询子权限
func (r *sysPermissionRepository) ListByParentID(parentId uint) ([]*model.SysPermission, error) {
	var permissions []*model.SysPermission
	err := r.db.Where("parent_id = ?", parentId).Order("sort ASC").Find(&permissions).Error
	if err != nil {
		return nil, err
	}
	return permissions, nil
}

// GetByRoles 根据角色ID列表获取权限
func (r *sysPermissionRepository) GetByRoles(roleIds []uint) ([]*model.SysPermission, error) {
	if len(roleIds) == 0 {
		return []*model.SysPermission{}, nil
	}

	// 先获取权限ID列表
	var relations []*model.SysRolePermissionRelation
	err := r.db.Where("role_id IN ?", roleIds).Find(&relations).Error
	if err != nil {
		return nil, err
	}

	if len(relations) == 0 {
		return []*model.SysPermission{}, nil
	}

	// 去重权限ID
	permIdSet := make(map[uint]bool)
	for _, rel := range relations {
		permIdSet[rel.PermissionId] = true
	}

	permIds := make([]uint, 0, len(permIdSet))
	for id := range permIdSet {
		permIds = append(permIds, id)
	}

	// 获取权限详情
	var permissions []*model.SysPermission
	err = r.db.Where("id IN ?", permIds).Find(&permissions).Error
	if err != nil {
		return nil, err
	}

	return permissions, nil
}

// GetAll 获取所有权限
func (r *sysPermissionRepository) GetAll() ([]*model.SysPermission, error) {
	var permissions []*model.SysPermission
	err := r.db.Order("sort ASC").Find(&permissions).Error
	if err != nil {
		return nil, err
	}
	return permissions, nil
}

// GetAllSubIds 获取所有子节点ID（包括自身）
func (r *sysPermissionRepository) GetAllSubIds(id uint) ([]uint, error) {
	result := []uint{id}

	// 递归获取子节点
	err := r.collectSubIds(id, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// collectSubIds 递归收集子节点ID
func (r *sysPermissionRepository) collectSubIds(parentId uint, result *[]uint) error {
	var permissions []*model.SysPermission
	err := r.db.Select("id").Where("parent_id = ?", parentId).Find(&permissions).Error
	if err != nil {
		return err
	}

	for _, p := range permissions {
		*result = append(*result, p.ID)
		// 递归获取子节点
		if err := r.collectSubIds(p.ID, result); err != nil {
			return err
		}
	}

	return nil
}

// UpdateSubCount 更新子节点数量
func (r *sysPermissionRepository) UpdateSubCount(parentId uint, delta int) error {
	if parentId == 0 {
		return nil // 根节点不更新
	}
	return r.db.Model(&model.SysPermission{}).
		Where("id = ?", parentId).
		Update("sub_count", gorm.Expr("sub_count + ?", delta)).Error
}

// GetByRole 获取单个角色的权限
func (r *sysPermissionRepository) GetByRole(roleId uint) ([]*model.SysPermission, error) {
	return r.GetByRoles([]uint{roleId})
}
