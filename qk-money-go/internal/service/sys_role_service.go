package service

/**
 * @Description: 角色服务层
 *
 * 处理角色管理的业务逻辑，包括角色的增删改查、权限配置等
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

import (
	"errors"
	"strings"

	"qk-money-go/internal/dto"
	"qk-money-go/internal/model"
	"qk-money-go/internal/repository"
)

// 角色服务错误定义
var (
	ErrRoleNotFound = errors.New("角色不存在")
	ErrRoleExists   = errors.New("角色已存在")
)

// SysRoleService 角色服务接口
type SysRoleService interface {
	// List 分页查询角色
	List(query *dto.SysRoleQueryDTO) (*RoleListResult, error)
	// GetAll 获取所有角色
	GetAll() ([]*model.SysRole, error)
	// GetByID 根据ID获取角色
	GetByID(id uint) (*dto.SysRoleVO, error)
	// Create 创建角色
	Create(dto *dto.SysRoleDTO) error
	// Update 更新角色
	Update(dto *dto.SysRoleDTO) error
	// Delete 删除角色
	Delete(ids []uint) error
	// ConfigurePermissions 配置角色权限
	ConfigurePermissions(roleId uint, permissionIds []uint) error
}

// RoleListResult 角色分页结果
type RoleListResult struct {
	Total   int64           `json:"total"`
	Records []*dto.SysRoleVO `json:"records"`
}

// sysRoleService 角色服务实现
type sysRoleService struct {
	roleRepo       repository.SysRoleRepository
	permissionRepo repository.SysPermissionRepository
	userRepo       repository.SysUserRepository
}

// NewSysRoleService 创建角色服务
func NewSysRoleService(
	roleRepo repository.SysRoleRepository,
	permissionRepo repository.SysPermissionRepository,
	userRepo repository.SysUserRepository,
) SysRoleService {
	return &sysRoleService{
		roleRepo:       roleRepo,
		permissionRepo: permissionRepo,
		userRepo:       userRepo,
	}
}

// List 分页查询角色
func (s *sysRoleService) List(query *dto.SysRoleQueryDTO) (*RoleListResult, error) {
	page := query.Page
	if page < 1 {
		page = 1
	}
	size := query.Size
	if size < 1 {
		size = 10
	}

	repoQuery := &repository.RoleQuery{
		RoleCode:  query.RoleCode,
		Name:      query.Name,
		Enabled:   query.Enabled,
		OrderBy:   query.Sort,
		SortOrder: query.Order,
	}

	roles, total, err := s.roleRepo.List(page, size, repoQuery)
	if err != nil {
		return nil, err
	}

	records := make([]*dto.SysRoleVO, len(roles))
	for i, role := range roles {
		records[i] = s.convertToVO(role)
	}

	return &RoleListResult{
		Total:   total,
		Records: records,
	}, nil
}

// GetAll 获取所有角色
func (s *sysRoleService) GetAll() ([]*model.SysRole, error) {
	enabled := true
	return s.roleRepo.GetAll(&enabled)
}

// GetByID 根据ID获取角色
func (s *sysRoleService) GetByID(id uint) (*dto.SysRoleVO, error) {
	role, err := s.roleRepo.GetByID(id)
	if err != nil {
		return nil, ErrRoleNotFound
	}
	return s.convertToVO(role), nil
}

// Create 创建角色
func (s *sysRoleService) Create(dto *dto.SysRoleDTO) error {
	// 1. 检查角色编码是否已存在
	existingRole, _ := s.roleRepo.GetByCode(strings.ToUpper(dto.RoleCode))
	if existingRole != nil {
		return ErrRoleExists
	}

	// 2. 创建角色
	role := &model.SysRole{
		RoleCode:    strings.ToUpper(dto.RoleCode),
		RoleName:    dto.RoleName,
		Level:       dto.Level,
		Description: dto.Description,
		Enabled:     dto.Enabled,
	}

	return s.roleRepo.Create(role)
}

// Update 更新角色
func (s *sysRoleService) Update(dto *dto.SysRoleDTO) error {
	// 1. 获取角色
	role, err := s.roleRepo.GetByID(dto.ID)
	if err != nil {
		return ErrRoleNotFound
	}

	// 2. 更新字段
	role.RoleName = dto.RoleName
	role.Level = dto.Level
	role.Description = dto.Description
	role.Enabled = dto.Enabled

	return s.roleRepo.Update(role)
}

// Delete 删除角色
func (s *sysRoleService) Delete(ids []uint) error {
	for _, roleId := range ids {
		// 1. 删除角色权限关联
		s.roleRepo.DeleteRolePermissionRelations(roleId)

		// 2. 删除角色用户关联（需要通过关系表查询）
		// 简化处理：获取所有用户，检查并删除关联

		// 3. 删除角色
		s.roleRepo.Delete(roleId)
	}

	return nil
}

// ConfigurePermissions 配置角色权限
func (s *sysRoleService) ConfigurePermissions(roleId uint, permissionIds []uint) error {
	// 1. 删除旧的权限关联
	if err := s.roleRepo.DeleteRolePermissionRelations(roleId); err != nil {
		return err
	}

	// 2. 创建新的权限关联
	if len(permissionIds) > 0 {
		relations := make([]*model.SysRolePermissionRelation, len(permissionIds))
		for i, permId := range permissionIds {
			relations[i] = &model.SysRolePermissionRelation{
				RoleId:       roleId,
				PermissionId: permId,
			}
		}
		return s.roleRepo.CreateRolePermissionRelations(relations)
	}

	return nil
}

// convertToVO 转换为VO
func (s *sysRoleService) convertToVO(role *model.SysRole) *dto.SysRoleVO {
	vo := &dto.SysRoleVO{
		ID:          role.ID,
		RoleCode:    role.RoleCode,
		RoleName:    role.RoleName,
		Level:       role.Level,
		Description: role.Description,
		Count:       role.Count,
		Enabled:     role.Enabled,
		Permissions: []dto.PermissionVO{},
	}

	if !role.CreatedAt.IsZero() {
		vo.CreateTime = role.CreatedAt.Format("2006-01-02 15:04:05")
	}

	// 获取角色权限
	permissions, _ := s.permissionRepo.GetByRole(role.ID)
	for _, perm := range permissions {
		vo.Permissions = append(vo.Permissions, dto.PermissionVO{
			ID:             perm.ID,
			PermissionName: perm.PermissionName,
			PermissionType: string(perm.PermissionType),
			ParentId:       perm.ParentId,
			Icon:           perm.Icon,
			Permission:     perm.Permission,
			RouterPath:     perm.RouterPath,
			Iframe:         perm.Iframe,
			Hidden:         perm.Hidden,
			ComponentName:  perm.ComponentName,
			ComponentPath:  perm.ComponentPath,
			SubCount:       perm.SubCount,
			Sort:           perm.Sort,
		})
	}

	return vo
}
