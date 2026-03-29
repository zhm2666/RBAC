package service

/**
 * @Description: 权限服务层
 *
 * 处理权限管理的业务逻辑，包括权限的增删改查、树形结构构建等
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

import (
	"errors"
	"qk-money-go/internal/dto"
	"qk-money-go/internal/model"
	"qk-money-go/internal/repository"
)

// 权限服务错误定义
var (
	ErrPermissionNotFound = errors.New("权限不存在")
	ErrPermissionExists   = errors.New("权限标识已存在")
	ErrPermissionInvalid  = errors.New("权限参数无效")
)

// SysPermissionService 权限服务接口
type SysPermissionService interface {
	// LazyLoad 懒加载权限树
	LazyLoad(parentId uint) ([]*model.SysPermission, error)
	// GetAllSubIds 获取所有子节点ID
	GetAllSubIds(id uint) ([]uint, error)
	// List 查询权限列表
	List(query *dto.SysPermissionQueryDTO) ([]*dto.SysPermissionVO, error)
	// GetByID 根据ID获取权限
	GetByID(id uint) (*dto.SysPermissionVO, error)
	// Create 创建权限
	Create(dto *dto.SysPermissionDTO) error
	// Update 更新权限
	Update(dto *dto.SysPermissionDTO) error
	// Delete 删除权限
	Delete(ids []uint) error
}

// sysPermissionService 权限服务实现
type sysPermissionService struct {
	permissionRepo repository.SysPermissionRepository
	roleRepo      repository.SysRoleRepository
}

// NewSysPermissionService 创建权限服务
func NewSysPermissionService(
	permissionRepo repository.SysPermissionRepository,
	roleRepo repository.SysRoleRepository,
) SysPermissionService {
	return &sysPermissionService{
		permissionRepo: permissionRepo,
		roleRepo:      roleRepo,
	}
}

// LazyLoad 懒加载权限树
func (s *sysPermissionService) LazyLoad(parentId uint) ([]*model.SysPermission, error) {
	return s.permissionRepo.ListByParentID(parentId)
}

// GetAllSubIds 获取所有子节点ID
func (s *sysPermissionService) GetAllSubIds(id uint) ([]uint, error) {
	return s.permissionRepo.GetAllSubIds(id)
}

// List 查询权限列表
func (s *sysPermissionService) List(query *dto.SysPermissionQueryDTO) ([]*dto.SysPermissionVO, error) {
	repoQuery := &repository.PermissionQuery{
		ParentId:       query.ParentId,
		PermissionType: query.PermissionType,
		Condition:      query.Condition,
	}

	permissions, err := s.permissionRepo.List(repoQuery)
	if err != nil {
		return nil, err
	}

	// 判断是否需要构建树形结构
	// 如果没有查询条件，则构建树
	needTree := query.ParentId == nil && query.PermissionType == "" && query.Condition == ""

	if needTree {
		return s.buildPermissionTree(0, permissions), nil
	}

	// 不需要树形结构，直接转换
	return s.convertToVOList(permissions), nil
}

// GetByID 根据ID获取权限
func (s *sysPermissionService) GetByID(id uint) (*dto.SysPermissionVO, error) {
	permission, err := s.permissionRepo.GetByID(id)
	if err != nil {
		return nil, ErrPermissionNotFound
	}
	return s.convertToVO(permission), nil
}

// Create 创建权限
func (s *sysPermissionService) Create(dto *dto.SysPermissionDTO) error {
	// 1. 验证参数
	if err := s.validatePermissionDTO(dto, true); err != nil {
		return err
	}

	// 2. 检查权限标识是否已存在
	if dto.Permission != "" {
		permissions, _ := s.permissionRepo.List(&repository.PermissionQuery{Permission: dto.Permission})
		if len(permissions) > 0 {
			return ErrPermissionExists
		}
	}

	// 3. 创建权限
	permission := &model.SysPermission{
		PermissionName: dto.PermissionName,
		PermissionType: model.PermissionType(dto.PermissionType),
		ParentId:       dto.ParentId,
		Icon:           dto.Icon,
		Permission:     dto.Permission,
		RouterPath:     dto.RouterPath,
		Iframe:         dto.Iframe,
		Hidden:         dto.Hidden,
		ComponentName:  dto.ComponentName,
		ComponentPath:  dto.ComponentPath,
		Sort:           dto.Sort,
	}

	if err := s.permissionRepo.Create(permission); err != nil {
		return err
	}

	// 4. 更新父节点子数量
	if dto.ParentId > 0 {
		s.permissionRepo.UpdateSubCount(dto.ParentId, 1)
	}

	return nil
}

// Update 更新权限
func (s *sysPermissionService) Update(dto *dto.SysPermissionDTO) error {
	// 1. 验证参数
	if err := s.validatePermissionDTO(dto, false); err != nil {
		return err
	}

	// 2. 获取权限
	permission, err := s.permissionRepo.GetByID(dto.ID)
	if err != nil {
		return ErrPermissionNotFound
	}

	// 3. 检查权限标识是否已存在（排除自己）
	if dto.Permission != "" {
		permissions, _ := s.permissionRepo.List(&repository.PermissionQuery{Permission: dto.Permission})
		for _, p := range permissions {
			if p.ID != dto.ID {
				return ErrPermissionExists
			}
		}
	}

	// 4. 更新权限
	oldParentId := permission.ParentId
	permission.PermissionName = dto.PermissionName
	permission.PermissionType = model.PermissionType(dto.PermissionType)
	permission.ParentId = dto.ParentId
	permission.Icon = dto.Icon
	permission.Permission = dto.Permission
	permission.RouterPath = dto.RouterPath
	permission.Iframe = dto.Iframe
	permission.Hidden = dto.Hidden
	permission.ComponentName = dto.ComponentName
	permission.ComponentPath = dto.ComponentPath
	permission.Sort = dto.Sort

	if err := s.permissionRepo.Update(permission); err != nil {
		return err
	}

	// 5. 更新子节点数量
	if oldParentId != dto.ParentId {
		if oldParentId > 0 {
			s.permissionRepo.UpdateSubCount(oldParentId, -1)
		}
		if dto.ParentId > 0 {
			s.permissionRepo.UpdateSubCount(dto.ParentId, 1)
		}
	}

	return nil
}

// Delete 删除权限
func (s *sysPermissionService) Delete(ids []uint) error {
	for _, id := range ids {
		// 1. 获取权限
		permission, err := s.permissionRepo.GetByID(id)
		if err != nil {
			continue
		}

		// 2. 更新父节点子数量
		if permission.ParentId > 0 {
			s.permissionRepo.UpdateSubCount(permission.ParentId, -1)
		}

		// 3. 获取所有子节点ID（包括自己）
		allIds, _ := s.permissionRepo.GetAllSubIds(id)

		// 4. 删除角色权限关联
		for _, permId := range allIds {
			s.roleRepo.DeleteRolePermissionRelations(permId)
		}

		// 5. 删除权限
		s.permissionRepo.Delete(id)
	}

	return nil
}

// validatePermissionDTO 验证权限参数
func (s *sysPermissionService) validatePermissionDTO(dto *dto.SysPermissionDTO, isCreate bool) error {
	permType := model.PermissionType(dto.PermissionType)

	switch permType {
	case model.PermissionTypeDir:
		if dto.RouterPath == "" {
			return errors.New("路由地址不允许为空")
		}
	case model.PermissionTypeMenu:
		if dto.Permission == "" {
			return errors.New("权限标识不允许为空")
		}
		if dto.Iframe != nil && !*dto.Iframe {
			if dto.ComponentName == "" {
				return errors.New("组件名称不允许为空")
			}
			if dto.ComponentPath == "" {
				return errors.New("组件路径不允许为空")
			}
		}
	case model.PermissionTypeButton:
		if dto.Permission == "" {
			return errors.New("权限标识不允许为空")
		}
	default:
		return errors.New("无效的权限类型")
	}

	return nil
}

// buildPermissionTree 构建权限树
func (s *sysPermissionService) buildPermissionTree(parentId uint, permissions []*model.SysPermission) []*dto.SysPermissionVO {
	var result []*dto.SysPermissionVO

	for _, perm := range permissions {
		if perm.ParentId == parentId {
			vo := s.convertToVO(perm)
			vo.Children = s.buildPermissionTree(perm.ID, permissions)
			result = append(result, vo)
		}
	}

	return result
}

// convertToVO 转换为VO
func (s *sysPermissionService) convertToVO(perm *model.SysPermission) *dto.SysPermissionVO {
	vo := &dto.SysPermissionVO{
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
		Children:       []dto.PermissionVO{},
	}

	if !perm.CreatedAt.IsZero() {
		vo.CreateTime = perm.CreatedAt.Format("2006-01-02 15:04:05")
	}

	return vo
}

// convertToVOList 批量转换VO
func (s *sysPermissionService) convertToVOList(permissions []*model.SysPermission) []*dto.SysPermissionVO {
	result := make([]*dto.SysPermissionVO, len(permissions))
	for i, perm := range permissions {
		result[i] = s.convertToVO(perm)
	}
	return result
}
