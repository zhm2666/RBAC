package service

/**
 * @Description: 用户服务层
 *
 * 处理用户管理的业务逻辑，包括用户的增删改查、个人信息更新等
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

import (
	"errors"
	"time"

	"qk-money-go/internal/dto"
	"qk-money-go/internal/model"
	"qk-money-go/internal/repository"
	"qk-money-go/pkg/password"
)

// 用户服务错误定义
var (
	ErrUserNotFound2      = errors.New("用户不存在")
	ErrUserAlreadyExists  = errors.New("用户已存在")
)

// SysUserService 用户服务接口
type SysUserService interface {
	// UploadAvatar 上传头像
	UploadAvatar(username, avatar string) error
	// UpdateProfile 更新个人资料
	UpdateProfile(username string, dto *dto.UpdateProfileDTO) error
	// List 分页查询用户
	List(query *dto.SysUserQueryDTO) (*ListResult, error)
	// GetByID 根据ID获取用户
	GetByID(id uint) (*dto.SysUserVO, error)
	// Create 创建用户
	Create(dto *dto.SysUserDTO) error
	// Update 更新用户
	Update(dto *dto.SysUserDTO) error
	// Delete 删除用户
	Delete(ids []uint) error
}

// ListResult 分页查询结果
type ListResult struct {
	Total   int64            `json:"total"`   // 总记录数
	Records []*dto.SysUserVO `json:"records"` // 数据列表
}

// sysUserService 用户服务实现
type sysUserService struct {
	userRepo    repository.SysUserRepository
	roleRepo    repository.SysRoleRepository
	passwordMgr *password.PasswordManager
}

// NewSysUserService 创建用户服务
func NewSysUserService(
	userRepo repository.SysUserRepository,
	roleRepo repository.SysRoleRepository,
) SysUserService {
	return &sysUserService{
		userRepo:    userRepo,
		roleRepo:    roleRepo,
		passwordMgr: password.NewPasswordManager(),
	}
}

// UploadAvatar 上传头像
func (s *sysUserService) UploadAvatar(username, avatar string) error {
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return ErrUserNotFound2
	}

	user.Avatar = avatar
	return s.userRepo.Update(user)
}

// UpdateProfile 更新个人资料
func (s *sysUserService) UpdateProfile(username string, dto *dto.UpdateProfileDTO) error {
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return ErrUserNotFound2
	}

	// 更新字段
	if dto.Nickname != "" {
		user.Nickname = dto.Nickname
	}
	if dto.Phone != "" {
		user.Phone = dto.Phone
	}
	if dto.Email != "" {
		user.Email = dto.Email
	}
	if dto.Avatar != "" {
		user.Avatar = dto.Avatar
	}

	return s.userRepo.Update(user)
}

// List 分页查询用户
func (s *sysUserService) List(query *dto.SysUserQueryDTO) (*ListResult, error) {
	// 设置默认值
	page := query.Page
	if page < 1 {
		page = 1
	}
	size := query.Size
	if size < 1 {
		size = 10
	}

	// 构建查询条件
	repoQuery := &repository.UserQuery{
		Name:    query.Name,
		Phone:   query.Phone,
		Enabled: query.Enabled,
		OrderBy: query.Sort,
		SortOrder: query.Order,
	}

	// 查询
	users, total, err := s.userRepo.List(page, size, repoQuery)
	if err != nil {
		return nil, err
	}

	// 转换为VO
	records := make([]*dto.SysUserVO, len(users))
	for i, user := range users {
		records[i] = s.convertToVO(user)
	}

	return &ListResult{
		Total:   total,
		Records: records,
	}, nil
}

// GetByID 根据ID获取用户
func (s *sysUserService) GetByID(id uint) (*dto.SysUserVO, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, ErrUserNotFound2
	}
	return s.convertToVO(user), nil
}

// Create 创建用户
func (s *sysUserService) Create(dto *dto.SysUserDTO) error {
	// 1. 检查用户名是否已存在
	existingUser, _ := s.userRepo.GetByUsername(dto.Username)
	if existingUser != nil {
		return ErrUserAlreadyExists
	}

	// 2. 创建用户
	user := &model.SysUser{
		Username:  dto.Username,
		Nickname:  dto.Nickname,
		Phone:     dto.Phone,
		Email:     dto.Email,
		Enabled:   dto.Enabled,
		Remark:    dto.Remark,
		InitLogin: boolPtr(true),
	}

	// 3. 设置默认密码
	defaultPassword, _ := s.passwordMgr.Encrypt(password.GetDefaultPassword())
	user.Password = defaultPassword

	// 4. 保存用户
	if err := s.userRepo.Create(user); err != nil {
		return err
	}

	// 5. 关联角色
	if len(dto.Roles) > 0 {
		relations := make([]*model.SysUserRoleRelation, len(dto.Roles))
		for i, roleId := range dto.Roles {
			relations[i] = &model.SysUserRoleRelation{
				UserId: user.ID,
				RoleId: roleId,
			}
		}
		if err := s.roleRepo.CreateUserRoleRelations(relations); err != nil {
			return err
		}

		// 6. 更新角色人数
		s.updateRoleCount(dto.Roles, 1)
	}

	return nil
}

// Update 更新用户
func (s *sysUserService) Update(dto *dto.SysUserDTO) error {
	// 1. 获取用户
	user, err := s.userRepo.GetByID(dto.ID)
	if err != nil {
		return ErrUserNotFound2
	}

	// 2. 更新基本信息
	user.Nickname = dto.Nickname
	user.Phone = dto.Phone
	user.Email = dto.Email
	user.Enabled = dto.Enabled
	user.Remark = dto.Remark

	if err := s.userRepo.Update(user); err != nil {
		return err
	}

	// 3. 更新角色关联
	if dto.Roles != nil {
		// 删除旧的关联
		s.roleRepo.DeleteUserRoleRelations(dto.ID)

		// 创建新的关联
		if len(dto.Roles) > 0 {
			relations := make([]*model.SysUserRoleRelation, len(dto.Roles))
			for i, roleId := range dto.Roles {
				relations[i] = &model.SysUserRoleRelation{
					UserId: dto.ID,
					RoleId: roleId,
				}
			}
			s.roleRepo.CreateUserRoleRelations(relations)
		}
	}

	return nil
}

// Delete 删除用户
func (s *sysUserService) Delete(ids []uint) error {
	// 1. 获取每个用户的角色
	for _, userId := range ids {
		relations, _ := s.userRepo.GetUserRoles(userId)
		var roleIds []uint
		for _, rel := range relations {
			roleIds = append(roleIds, rel.RoleId)
		}

		// 2. 删除用户角色关联
		s.roleRepo.DeleteUserRoleRelations(userId)

		// 3. 更新角色人数
		s.updateRoleCount(roleIds, -1)

		// 4. 删除用户
		s.userRepo.Delete(userId)
	}

	return nil
}

// updateRoleCount 更新角色人数
func (s *sysUserService) updateRoleCount(roleIds []uint, delta int64) {
	for _, roleId := range roleIds {
		role, err := s.roleRepo.GetByID(roleId)
		if err != nil {
			continue
		}
		role.Count += delta
		if role.Count < 0 {
			role.Count = 0
		}
		s.roleRepo.Update(role)
	}
}

// convertToVO 转换为VO
func (s *sysUserService) convertToVO(user *model.SysUser) *dto.SysUserVO {
	vo := &dto.SysUserVO{
		ID:        user.ID,
		Username:  user.Username,
		Nickname:  user.Nickname,
		Avatar:    user.Avatar,
		Phone:     user.Phone,
		Email:     user.Email,
		Enabled:   user.Enabled,
		Remark:    user.Remark,
		Roles:     []dto.RoleVO{},
	}

	// 格式化时间
	if !user.CreatedAt.IsZero() {
		vo.CreateTime = user.CreatedAt.Format("2006-01-02 15:04:05")
	}
	if user.LastTime != nil {
		vo.LastTime = user.LastTime.Format("2006-01-02 15:04:05")
	}

	// 获取角色信息
	roleRelations, _ := s.userRepo.GetUserRoles(user.ID)
	for _, rel := range roleRelations {
		if role, err := s.roleRepo.GetByID(rel.RoleId); err == nil {
			vo.Roles = append(vo.Roles, dto.RoleVO{
				ID:          role.ID,
				RoleCode:    role.RoleCode,
				RoleName:    role.RoleName,
				Description: role.Description,
				Level:       role.Level,
				Enabled:     role.Enabled,
			})
		}
	}

	return vo
}

// 辅助函数
func boolPtr2(b bool) *bool {
	return &b
}

func int64Ptr(i int64) *int64 {
	return &i
}
