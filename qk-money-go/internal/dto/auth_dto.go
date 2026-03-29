package dto

/**
 * @Description: 登录相关DTO
 *
 * 包含登录请求参数和认证响应结构
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

// LoginDTO 登录请求参数
type LoginDTO struct {
	Username string `json:"username" binding:"required"` // 用户名，必填
	Password string `json:"password" binding:"required"` // 密码，必填
}

// AuthTokenVO 认证令牌响应
type AuthTokenVO struct {
	AccessToken  string `json:"accessToken"`  // 访问令牌
	TokenType    string `json:"tokenType"`    // 令牌类型
	RefreshToken string `json:"refreshToken"` // 刷新令牌
	Ttl          int64  `json:"ttl"`         // access token过期时间(秒)
	RefreshTtl   int64  `json:"refreshTtl"`  // refresh token过期时间(秒)
}

// UserInfoVO 用户信息响应
type UserInfoVO struct {
	Info        interface{} `json:"info"`         // 用户信息
	Roles       interface{} `json:"roles"`        // 角色列表
	Permissions interface{} `json:"permissions"` // 权限列表
}

// VueRouterVO Vue路由响应
type VueRouterVO struct {
	ID         uint            `json:"id"`          // 路由ID
	Path       string          `json:"path"`        // 路由路径
	Redirect   string          `json:"redirect"`    // 重定向路径
	Name       string          `json:"name"`        // 路由名称
	Meta       *RouterMeta     `json:"meta"`        // 路由元信息
	Hidden     *bool           `json:"hidden"`       // 是否隐藏
	Iframe     *bool           `json:"iframe"`       // 是否外链
	Component  string          `json:"component"`   // 组件路径
	Children   []*VueRouterVO  `json:"children"`    // 子路由
}

// RouterMeta 路由元信息
type RouterMeta struct {
	Title string `json:"title"` // 菜单标题
	Icon  string `json:"icon"`  // 菜单图标
}
