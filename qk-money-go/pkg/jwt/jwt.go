package jwt

/**
 * @Description: JWT认证工具包
 *
 * 提供JWT令牌的生成、验证、解析等功能
 * 支持访问令牌和刷新令牌
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"qk-money-go/internal/config"
)

// 自定义错误定义
var (
	ErrTokenExpired = errors.New("token已过期")
	ErrTokenInvalid = errors.New("token无效")
	ErrTokenMissing = errors.New("token缺失")
)

// JWTClaims JWT自定义声明
// 包含用户信息和标准声明
type JWTClaims struct {
	UserID   uint   `json:"userId"`   // 用户ID
	Username string `json:"username"` // 用户名
	TenantID *uint  `json:"tenantId"` // 租户ID
	jwt.RegisteredClaims          // 嵌入标准声明
}

// JWTManager JWT管理器
// 提供JWT操作的完整功能
type JWTManager struct {
	secret       []byte // 签名密钥
	expireTime   int64  // 访问令牌过期时间(秒)
	refreshTime  int64  // 刷新令牌过期时间(秒)
	issuer       string // 发行者
}

// NewJWTManager 创建JWT管理器
// 从配置中读取JWT参数
func NewJWTManager() *JWTManager {
	cfg := config.AppConfig.JWT
	return &JWTManager{
		secret:      []byte(cfg.Secret),
		expireTime:  int64(cfg.ExpireTime),
		refreshTime: int64(cfg.RefreshExpire),
		issuer:      cfg.Issuer,
	}
}

// GenerateToken 生成访问令牌
func (m *JWTManager) GenerateToken(userId uint, username string, tenantId *uint) (string, error) {
	// 创建声明
	claims := &JWTClaims{
		UserID:   userId,
		Username: username,
		TenantID: tenantId,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,                          // 发行者
			IssuedAt:  jwt.NewNumericDate(time.Now()),    // 发行时间
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(m.expireTime) * time.Second)), // 过期时间
		},
	}

	// 创建令牌
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 签名
	return token.SignedString(m.secret)
}

// GenerateRefreshToken 生成刷新令牌
// 刷新令牌有效期更长，用于获取新的访问令牌
func (m *JWTManager) GenerateRefreshToken(userId uint, username string, tenantId *uint) (string, error) {
	claims := &JWTClaims{
		UserID:   userId,
		Username: username,
		TenantID: tenantId,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(m.refreshTime) * time.Second)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

// ValidateToken 验证令牌
// 检查令牌是否有效，返回声明
func (m *JWTManager) ValidateToken(tokenString string) (*JWTClaims, error) {
	// 解析令牌
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		// 验证签名方法
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.secret, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrTokenInvalid
	}

	// 提取声明
	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, ErrTokenInvalid
	}

	return claims, nil
}

// GetUsernameFromToken 从令牌中获取用户名
func (m *JWTManager) GetUsernameFromToken(tokenString string) (string, error) {
	claims, err := m.ValidateToken(tokenString)
	if err != nil {
		return "", err
	}
	return claims.Username, nil
}

// GetUserIDFromToken 从令牌中获取用户ID
func (m *JWTManager) GetUserIDFromToken(tokenString string) (uint, error) {
	claims, err := m.ValidateToken(tokenString)
	if err != nil {
		return 0, err
	}
	return claims.UserID, nil
}

// InvalidateToken 使令牌失效
// 在实际应用中，可以将令牌加入黑名单
// 此处仅返回成功，实际的失效机制需要结合Redis等缓存实现
func (m *JWTManager) InvalidateToken(tokenString string) error {
	// 验证令牌格式，但不检查过期时间
	_, _, err := jwt.NewParser().ParseUnverified(tokenString, &JWTClaims{})
	if err != nil {
		return ErrTokenInvalid
	}
	return nil
}

// GetExpireTime 获取访问令牌过期时间(秒)
func (m *JWTManager) GetExpireTime() int64 {
	return m.expireTime
}

// GetRefreshExpireTime 获取刷新令牌过期时间(秒)
func (m *JWTManager) GetRefreshExpireTime() int64 {
	return m.refreshTime
}

// GetTokenType 获取令牌类型
func (m *JWTManager) GetTokenType() string {
	return "Bearer"
}

// 全局JWT管理器实例
var jwtManager *JWTManager

// InitJWTManager 初始化全局JWT管理器
func InitJWTManager() {
	jwtManager = NewJWTManager()
}

// GetJWTManager 获取全局JWT管理器
func GetJWTManager() *JWTManager {
	return jwtManager
}
