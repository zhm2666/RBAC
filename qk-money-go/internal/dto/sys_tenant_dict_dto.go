package dto

/**
 * @Description: 租户和字典相关DTO
 *
 * 包含租户管理和字典管理的增删改查参数结构
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

// SysTenantDTO 租户数据传输对象
type SysTenantDTO struct {
	ID         uint   `json:"id"`         // 租户ID，更新时必填
	TenantCode string `json:"tenantCode"` // 租户编码，创建时必填
	TenantName string `json:"tenantName"` // 租户名称，创建时必填
	TenantDesc string `json:"tenantDesc"` // 租户描述
	Domain     string `json:"domain"`     // 域名
	Logo       string `json:"logo"`       // Logo
	Ico        string `json:"ico"`        // 图标
}

// SysTenantQueryDTO 租户查询参数
type SysTenantQueryDTO struct {
	TenantCode string `form:"tenantCode"` // 租户编码
	TenantName string `form:"tenantName"` // 租户名称
	Page       int    `form:"page"`       // 页码
	Size       int    `form:"size"`       // 每页大小
	Sort       string `form:"sort"`       // 排序字段
	Order      string `form:"order"`      // 排序方向
}

// SysTenantVO 租户视图对象
type SysTenantVO struct {
	ID         uint   `json:"id"`         // 租户ID
	TenantCode string `json:"tenantCode"` // 租户编码
	TenantName string `json:"tenantName"` // 租户名称
	TenantDesc string `json:"tenantDesc"` // 租户描述
	Domain     string `json:"domain"`     // 域名
	Logo       string `json:"logo"`       // Logo
	Ico        string `json:"ico"`        // 图标
	CreateTime string `json:"createTime"` // 创建时间
}

// SysDictDTO 字典数据传输对象
type SysDictDTO struct {
	ID          uint   `json:"id"`          // 字典ID，更新时必填
	Name        string `json:"name"`        // 字典名称，创建时必填
	Description string `json:"description"` // 字典描述
	Sort        int    `json:"sort"`        // 排序
}

// SysDictQueryDTO 字典查询参数
type SysDictQueryDTO struct {
	Name  string `form:"name"`  // 字典名称
	Page  int    `form:"page"`  // 页码
	Size  int    `form:"size"`  // 每页大小
	Sort  string `form:"sort"`  // 排序字段
	Order string `form:"order"` // 排序方向
}

// SysDictDetailDTO 字典详情数据传输对象
type SysDictDetailDTO struct {
	ID    uint   `json:"id"`    // 详情ID，更新时必填
	DictId uint  `json:"dictId"` // 字典ID，创建时必填
	Label string `json:"label"` // 标签，创建时必填
	Value string `json:"value"` // 值，创建时必填
	Sort  int    `json:"sort"`  // 排序
}
