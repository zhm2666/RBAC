package password

/**
 * @Description: 密码加密工具包
 *
 * 提供密码的加密和验证功能
 * 使用bcrypt算法进行单向哈希加密
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

import (
	"golang.org/x/crypto/bcrypt"
)

const (
	// DefaultCost bcrypt加密成本值
	// 数值越大加密越慢，但安全性更高
	// 生产环境建议使用12或更高
	DefaultCost = 10
)

// PasswordManager 密码管理器
// 提供密码加密和验证功能
type PasswordManager struct {
	cost int // bcrypt加密成本值
}

// NewPasswordManager 创建密码管理器
func NewPasswordManager() *PasswordManager {
	return &PasswordManager{
		cost: DefaultCost,
	}
}

// NewPasswordManagerWithCost 创建指定成本的密码管理器
func NewPasswordManagerWithCost(cost int) *PasswordManager {
	if cost < bcrypt.MinCost {
		cost = bcrypt.MinCost
	}
	if cost > bcrypt.MaxCost {
		cost = bcrypt.MaxCost
	}
	return &PasswordManager{
		cost: cost,
	}
}

// Encrypt 加密密码
// 将明文密码加密为哈希值
func (pm *PasswordManager) Encrypt(plainPassword string) (string, error) {
	// 生成盐值并加密
	hashBytes, err := bcrypt.GenerateFromPassword([]byte(plainPassword), pm.cost)
	if err != nil {
		return "", err
	}
	return string(hashBytes), nil
}

// Verify 验证密码
// 比较明文密码和加密后的密码是否匹配
func (pm *PasswordManager) Verify(plainPassword, hashedPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	return err == nil
}

// HashPassword 便捷函数，生成密码哈希
func HashPassword(plainPassword string) (string, error) {
	pm := NewPasswordManager()
	return pm.Encrypt(plainPassword)
}

// CheckPassword 便捷函数，验证密码
func CheckPassword(plainPassword, hashedPassword string) bool {
	pm := NewPasswordManager()
	return pm.Verify(plainPassword, hashedPassword)
}

// GetDefaultPassword 获取默认密码
// 新用户默认密码
func GetDefaultPassword() string {
	return "123456"
}

// IsDefaultPassword 检查是否为默认密码
func IsDefaultPassword(password string) bool {
	return password == GetDefaultPassword()
}
