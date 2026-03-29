package repository

/**
 * @Description: 用户仓储层
 *
 * 用户数据的持久化操作层
 * 提供用户相关的数据库CRUD操作
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

import (
	"qk-money-go/internal/model"

	"gorm.io/gorm"
)

// SysUserRepository 用户仓储接口
// 定义用户数据操作的方法
type SysUserRepository interface {
	// Create 创建用户
	Create(user *model.SysUser) error
	// Update 更新用户
	Update(user *model.SysUser) error
	// Delete 删除用户(软删除)
	Delete(id uint) error
	// GetByID 根据ID获取用户
	GetByID(id uint) (*model.SysUser, error)
	// GetByUsername 根据用户名获取用户
	GetByUsername(username string) (*model.SysUser, error)
	// List 分页查询用户
	List(page, pageSize int, query *UserQuery) ([]*model.SysUser, int64, error)
	// GetUserRoles 获取用户的所有角色
	GetUserRoles(userId uint) ([]*model.SysUserRoleRelation, error)
	// GetUserPermissions 获取用户的所有权限
	GetUserPermissions(userId uint) ([]*model.SysPermission, error)
}

// UserQuery 用户查询条件结构
// 用于构建动态查询条件
type UserQuery struct {
	Username  string // 用户名模糊查询
	Nickname  string // 昵称模糊查询
	Phone     string // 手机号模糊查询
	Name      string // 名称(模糊查询用户名或昵称)
	Enabled   *bool  // 可用状态
	TenantId  *uint  // 租户ID
	OrderBy   string // 排序字段
	SortOrder string // 排序方向: asc/desc
}

// sysUserRepository 用户仓储实现
type sysUserRepository struct {
	db *gorm.DB // 数据库连接
}

// NewSysUserRepository 创建用户仓储实例
func NewSysUserRepository(db *gorm.DB) SysUserRepository {
	return &sysUserRepository{db: db}
}

// Create 创建用户
func (r *sysUserRepository) Create(user *model.SysUser) error {
	return r.db.Create(user).Error
}

// Update 更新用户
func (r *sysUserRepository) Update(user *model.SysUser) error {
	return r.db.Save(user).Error
}

// Delete 删除用户(软删除)
func (r *sysUserRepository) Delete(id uint) error {
	return r.db.Delete(&model.SysUser{}, id).Error
}

// GetByID 根据ID获取用户
func (r *sysUserRepository) GetByID(id uint) (*model.SysUser, error) {
	var user model.SysUser
	err := r.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetByUsername 根据用户名获取用户
func (r *sysUserRepository) GetByUsername(username string) (*model.SysUser, error) {
	var user model.SysUser
	err := r.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// List 分页查询用户
func (r *sysUserRepository) List(page, pageSize int, query *UserQuery) ([]*model.SysUser, int64, error) {
	var users []*model.SysUser
	var total int64

	// 构建基础查询
	db := r.db.Model(&model.SysUser{})

	// 应用查询条件
	if query != nil {
		if query.Name != "" {
			// 按名称模糊查询用户名或昵称
			db = db.Where("username LIKE ? OR nickname LIKE ?", "%"+query.Name+"%", "%"+query.Name+"%")
		}
		if query.Phone != "" {
			db = db.Where("phone LIKE ?", "%"+query.Phone+"%")
		}
		if query.Enabled != nil {
			db = db.Where("enabled = ?", *query.Enabled)
		}
		if query.TenantId != nil {
			db = db.Where("tenant_id = ?", *query.TenantId)
		}
	}

	// 统计总数
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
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
		db = db.Order("created_at DESC")
	}

	if err := db.Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// GetUserRoles 获取用户的所有角色
func (r *sysUserRepository) GetUserRoles(userId uint) ([]*model.SysUserRoleRelation, error) {
	var relations []*model.SysUserRoleRelation
	err := r.db.Where("user_id = ?", userId).Find(&relations).Error
	if err != nil {
		return nil, err
	}
	return relations, nil
}

// GetUserPermissions 获取用户的所有权限
// 通过用户-角色-权限的关联链获取
func (r *sysUserRepository) GetUserPermissions(userId uint) ([]*model.SysPermission, error) {
	// 首先获取用户的所有角色ID
	var roleRelations []*model.SysUserRoleRelation
	if err := r.db.Where("user_id = ?", userId).Find(&roleRelations).Error; err != nil {
		return nil, err
	}

	if len(roleRelations) == 0 {
		return []*model.SysPermission{}, nil
	}

	// 提取角色ID列表
	roleIds := make([]uint, len(roleRelations))
	for i, rel := range roleRelations {
		roleIds[i] = rel.RoleId
	}

	// 通过角色获取权限ID列表
	var permRelations []*model.SysRolePermissionRelation
	if err := r.db.Where("role_id IN ?", roleIds).Find(&permRelations).Error; err != nil {
		return nil, err
	}

	if len(permRelations) == 0 {
		return []*model.SysPermission{}, nil
	}

	// 提取权限ID列表
	permIds := make([]uint, len(permRelations))
	for i, rel := range permRelations {
		permIds[i] = rel.PermissionId
	}

	// 获取权限详情
	var permissions []*model.SysPermission
	if err := r.db.Where("id IN ?", permIds).Find(&permissions).Error; err != nil {
		return nil, err
	}

	return permissions, nil
}
