package dto

/**
 * @Description: 用户相关DTO
 *
 * 包含用户管理的增删改查参数结构
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

// SysUserDTO 用户数据传输对象
type SysUserDTO struct {
	ID       uint    `json:"id"`       // 用户ID，更新时必填
	Username string  `json:"username"` // 用户名，创建时必填
	Nickname string  `json:"nickname"` // 昵称
	Avatar   string  `json:"avatar"`   // 头像
	Phone    string  `json:"phone"`    // 手机号
	Email    string  `json:"email"`    // 邮箱
	Enabled  *bool   `json:"enabled"`  // 可用状态
	Remark   string  `json:"remark"`   // 备注
	Roles    []uint  `json:"roles"`    // 角色ID列表
}

// SysUserQueryDTO 用户查询参数
type SysUserQueryDTO struct {
	Name    string `form:"name"`    // 查询条件(用户名或昵称)
	Phone   string `form:"phone"`   // 手机号
	Enabled *bool  `form:"enabled"` // 可用状态
	Page    int    `form:"page"`    // 页码
	Size    int    `form:"size"`    // 每页大小
	Sort    string `form:"sort"`    // 排序字段
	Order   string `form:"order"`   // 排序方向
}

// SysUserVO 用户视图对象（返回给前端）
type SysUserVO struct {
	ID        uint       `json:"id"`        // 用户ID
	Username  string     `json:"username"`  // 用户名
	Nickname  string     `json:"nickname"`  // 昵称
	Avatar    string     `json:"avatar"`    // 头像
	Phone     string     `json:"phone"`     // 手机号
	Email     string     `json:"email"`     // 邮箱
	Enabled   *bool      `json:"enabled"`   // 可用状态
	Remark    string     `json:"remark"`    // 备注
	LastTime  string     `json:"lastTime"`  // 最后登录时间
	CreateTime string    `json:"createTime"` // 创建时间
	Roles     []RoleVO   `json:"roles"`     // 角色列表
}

// RoleVO 角色视图对象
type RoleVO struct {
	ID          uint   `json:"id"`          // 角色ID
	RoleCode    string `json:"roleCode"`    // 角色编码
	RoleName    string `json:"roleName"`    // 角色名称
	Description string `json:"description"` // 角色描述
	Level       int    `json:"level"`       // 角色级别
	Enabled     *bool  `json:"enabled"`     // 可用状态
}

// ChangePasswordDTO 修改密码参数
type ChangePasswordDTO struct {
	OldPassword string `json:"oldPassword" binding:"required"` // 旧密码，必填
	NewPassword string `json:"newPassword" binding:"required"` // 新密码，必填
}

// UpdateProfileDTO 更新个人资料参数
type UpdateProfileDTO struct {
	Nickname string `json:"nickname"` // 昵称
	Phone    string `json:"phone"`    // 手机号
	Email    string `json:"email"`    // 邮箱
	Avatar   string `json:"avatar"`   // 头像
}
