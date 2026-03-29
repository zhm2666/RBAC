package service

/**
 * @Description: 认证服务层
 *
 * 处理用户登录、登出、Token刷新等认证相关业务逻辑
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
	"qk-money-go/pkg/jwt"
	"qk-money-go/pkg/password"
)

// 认证错误定义
var (
	ErrUserNotFound      = errors.New("用户账号或密码错误")
	ErrOldPasswordError = errors.New("旧密码错误")
	ErrDataAlreadyExist = errors.New("数据已存在")
	ErrForbidden        = errors.New("没有相关权限")
)

// SysAuthService 认证服务接口
type SysAuthService interface {
	// Login 用户登录
	Login(loginDTO *dto.LoginDTO) (*dto.AuthTokenVO, error)
	// Logout 用户登出
	Logout(token string) error
	// GetUserInfo 获取用户信息
	GetUserInfo(username string) (*dto.UserInfoVO, error)
	// GetVueRouter 获取Vue路由
	GetVueRouter(userId uint) ([]*dto.VueRouterVO, error)
	// RefreshToken 刷新Token
	RefreshToken(username, refreshToken string) (*dto.AuthTokenVO, error)
	// ChangePassword 修改密码
	ChangePassword(username string, dto *dto.ChangePasswordDTO) error
	// CheckLevel 检查权限等级
	CheckLevel(userId uint, checkLevel int) error
	// CheckLevelForRole 检查角色等级
	CheckLevelForRole(userId uint, roleIds []uint) error
}

// sysAuthService 认证服务实现
type sysAuthService struct {
	userRepo       repository.SysUserRepository
	roleRepo       repository.SysRoleRepository
	permissionRepo repository.SysPermissionRepository
	jwtManager     *jwt.JWTManager
	passwordMgr    *password.PasswordManager
}

// NewSysAuthService 创建认证服务
func NewSysAuthService(
	userRepo repository.SysUserRepository,
	roleRepo repository.SysRoleRepository,
	permissionRepo repository.SysPermissionRepository,
) SysAuthService {
	// 初始化JWT管理器
	jwt.InitJWTManager()

	return &sysAuthService{
		userRepo:       userRepo,
		roleRepo:       roleRepo,
		permissionRepo: permissionRepo,
		jwtManager:     jwt.GetJWTManager(),
		passwordMgr:    password.NewPasswordManager(),
	}
}

// Login 用户登录
func (s *sysAuthService) Login(loginDTO *dto.LoginDTO) (*dto.AuthTokenVO, error) {
	// 1. 根据用户名查询用户
	user, err := s.userRepo.GetByUsername(loginDTO.Username)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// 2. 验证密码
	if !s.passwordMgr.Verify(loginDTO.Password, user.Password) {
		return nil, ErrUserNotFound
	}

	// 3. 检查用户状态
	if user.Enabled != nil && !*user.Enabled {
		return nil, ErrUserNotFound
	}

	// 4. 生成Token
	accessToken, err := s.jwtManager.GenerateToken(user.ID, user.Username, user.TenantId)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.jwtManager.GenerateRefreshToken(user.ID, user.Username, user.TenantId)
	if err != nil {
		return nil, err
	}

	// 5. 更新最后登录时间
	now := time.Now()
	user.LastTime = &now
	s.userRepo.Update(user)

	// 6. 返回认证令牌
	return &dto.AuthTokenVO{
		AccessToken:  accessToken,
		TokenType:    s.jwtManager.GetTokenType(),
		RefreshToken: refreshToken,
		Ttl:          s.jwtManager.GetExpireTime(),
		RefreshTtl:   s.jwtManager.GetRefreshExpireTime(),
	}, nil
}

// Logout 用户登出
func (s *sysAuthService) Logout(token string) error {
	// 使Token失效
	return s.jwtManager.InvalidateToken(token)
}

// GetUserInfo 获取用户信息
func (s *sysAuthService) GetUserInfo(username string) (*dto.UserInfoVO, error) {
	// 1. 获取用户信息
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// 2. 清空密码
	user.Password = ""

	// 3. 获取用户角色
	roleRelations, _ := s.userRepo.GetUserRoles(user.ID)
	var roleIds []uint
	for _, rel := range roleRelations {
		roleIds = append(roleIds, rel.RoleId)
	}

	// 4. 获取用户权限
	permissions, _ := s.permissionRepo.GetByRoles(roleIds)

	// 5. 获取角色详情
	var roles []*model.SysRole
	for _, roleId := range roleIds {
		if role, err := s.roleRepo.GetByID(roleId); err == nil {
			roles = append(roles, role)
		}
	}

	return &dto.UserInfoVO{
		Info:        user,
		Roles:       roles,
		Permissions: permissions,
	}, nil
}

// GetVueRouter 获取Vue路由
func (s *sysAuthService) GetVueRouter(userId uint) ([]*dto.VueRouterVO, error) {
	// 1. 获取用户角色
	roles, err := s.roleRepo.GetByUser(userId)
	if err != nil {
		return nil, err
	}

	// 2. 检查是否为超级管理员
	isSuperAdmin := false
	for _, role := range roles {
		if role.RoleCode == "SUPER_ADMIN" {
			isSuperAdmin = true
			break
		}
	}

	// 3. 获取权限列表
	var permissions []*model.SysPermission
	if isSuperAdmin {
		// 超级管理员获取所有权限
		permissions, err = s.permissionRepo.GetAll()
	} else {
		// 普通用户根据角色获取权限
		roleIds := make([]uint, len(roles))
		for i, role := range roles {
			roleIds[i] = role.ID
		}
		permissions, err = s.permissionRepo.GetByRoles(roleIds)
	}

	if err != nil {
		return nil, err
	}

	// 4. 过滤目录和菜单
	var menuPermissions []*model.SysPermission
	for _, perm := range permissions {
		if perm.PermissionType == model.PermissionTypeDir ||
			perm.PermissionType == model.PermissionTypeMenu {
			menuPermissions = append(menuPermissions, perm)
		}
	}

	// 5. 构建路由树
	return s.buildRouterTree(0, menuPermissions), nil
}

// buildRouterTree 构建路由树
func (s *sysAuthService) buildRouterTree(parentId uint, permissions []*model.SysPermission) []*dto.VueRouterVO {
	var routers []*dto.VueRouterVO

	for _, perm := range permissions {
		if perm.ParentId == parentId {
			router := &dto.VueRouterVO{
				ID:        perm.ID,
				Path:      perm.RouterPath,
				Name:      perm.ComponentName,
				Hidden:    perm.Hidden,
				Iframe:    perm.Iframe,
				Component: perm.ComponentPath,
				Meta: &dto.RouterMeta{
					Title: perm.PermissionName,
					Icon:  perm.Icon,
				},
			}

			// 目录类型使用Layout组件
			if perm.PermissionType == model.PermissionTypeDir {
				router.Component = "Layout"
			}

			// 递归构建子路由
			router.Children = s.buildRouterTree(perm.ID, permissions)
			routers = append(routers, router)
		}
	}

	return routers
}

// RefreshToken 刷新Token
func (s *sysAuthService) RefreshToken(username, refreshToken string) (*dto.AuthTokenVO, error) {
	// 1. 验证刷新令牌
	claims, err := s.jwtManager.ValidateToken(refreshToken)
	if err != nil {
		return nil, err
	}

	// 2. 验证用户名
	if claims.Username != username {
		return nil, ErrForbidden
	}

	// 3. 生成新的访问令牌
	accessToken, err := s.jwtManager.GenerateToken(claims.UserID, claims.Username, claims.TenantID)
	if err != nil {
		return nil, err
	}

	return &dto.AuthTokenVO{
		AccessToken: accessToken,
		TokenType:   s.jwtManager.GetTokenType(),
		Ttl:         s.jwtManager.GetExpireTime(),
	}, nil
}

// ChangePassword 修改密码
func (s *sysAuthService) ChangePassword(username string, dto *dto.ChangePasswordDTO) error {
	// 1. 获取用户
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return ErrUserNotFound
	}

	// 2. 验证旧密码
	if !s.passwordMgr.Verify(dto.OldPassword, user.Password) {
		return ErrOldPasswordError
	}

	// 3. 加密新密码
	hashedPassword, err := s.passwordMgr.Encrypt(dto.NewPassword)
	if err != nil {
		return err
	}

	// 4. 更新密码
	user.Password = hashedPassword
	user.InitLogin = boolPtr(false) // 修改密码后不再标记为初次登录
	return s.userRepo.Update(user)
}

// CheckLevel 检查权限等级
// 用于防止低权限用户操作高权限资源
func (s *sysAuthService) CheckLevel(userId uint, checkLevel int) error {
	highestLevel, err := s.roleRepo.GetHighestLevel(userId)
	if err != nil {
		return err
	}

	if highestLevel >= checkLevel {
		return ErrForbidden
	}

	return nil
}

// CheckLevelForRole 检查角色等级
func (s *sysAuthService) CheckLevelForRole(userId uint, roleIds []uint) error {
	if len(roleIds) == 0 {
		return nil
	}

	// 获取用户最高权限等级
	userHighestLevel, err := s.roleRepo.GetHighestLevel(userId)
	if err != nil {
		return err
	}

	// 检查目标角色中是否有比用户更高权限的角色
	for _, roleId := range roleIds {
		role, err := s.roleRepo.GetByID(roleId)
		if err != nil {
			continue
		}
		// 如果目标角色等级 <= 用户等级，拒绝操作
		if userHighestLevel >= role.Level {
			return ErrForbidden
		}
	}

	return nil
}

// 辅助函数
func boolPtr(b bool) *bool {
	return &b
}
