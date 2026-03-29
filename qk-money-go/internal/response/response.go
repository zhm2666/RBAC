package response

/**
 * @Description: 统一响应结构
 *
 * 所有API响应的统一格式，包含：
 * - Code: 状态码
 * - Message: 响应消息
 * - Data: 响应数据
 *
 * @author: RBAC-Go Team
 * @date: 2026-03-29
 */

import (
	"net/http"
)

// 响应状态码定义
const (
	// 成功相关
	CodeSuccess = 200 // 操作成功

	// 客户端错误相关
	CodeBadRequest         = 400 // 参数检验失败
	CodeUnauthorized        = 401 // 暂未登录或token已经过期
	CodeForbidden           = 403 // 没有相关权限
	CodeNotFound            = 404 // 找不到页面

	// 服务端错误相关
	CodeInternalError = 500 // 操作失败

	// 业务错误相关 (1000+)
	CodeUserNotFound      = 1000 // 用户账号或密码错误
	CodeOldPasswordError  = 1001 // 旧密码错误
	CodeDataAlreadyExist  = 1002 // 数据已存在
)

// Response 统一响应结构
// 泛型响应，可以携带任意类型的数据
type Response struct {
	Code    int         `json:"code"`    // 状态码
	Message string      `json:"message"` // 响应消息
	Data    interface{} `json:"data"`    // 响应数据
}

// Success 成功响应（无数据）
func Success() Response {
	return Response{
		Code:    CodeSuccess,
		Message: "操作成功",
	}
}

// SuccessWithData 成功响应（带数据）
func SuccessWithData(data interface{}) Response {
	return Response{
		Code:    CodeSuccess,
		Message: "操作成功",
		Data:    data,
	}
}

// SuccessWithMessage 成功响应（带消息）
func SuccessWithMessage(message string) Response {
	return Response{
		Code:    CodeSuccess,
		Message: message,
	}
}

// SuccessWithBoth 成功响应（带消息和数据）
func SuccessWithBoth(message string, data interface{}) Response {
	return Response{
		Code:    CodeSuccess,
		Message: message,
		Data:    data,
	}
}

// Fail 失败响应
func Fail(message string) Response {
	return Response{
		Code:    CodeInternalError,
		Message: message,
	}
}

// FailWithCode 自定义状态码失败响应
func FailWithCode(code int, message string) Response {
	return Response{
		Code:    code,
		Message: message,
	}
}

// BadRequest 请求参数错误
func BadRequest(message string) Response {
	return Response{
		Code:    CodeBadRequest,
		Message: message,
	}
}

// Unauthorized 未登录响应
func Unauthorized() Response {
	return Response{
		Code:    CodeUnauthorized,
		Message: "暂未登录或token已经过期",
	}
}

// UnauthorizedWithMessage 自定义消息的未登录响应
func UnauthorizedWithMessage(message string) Response {
	return Response{
		Code:    CodeUnauthorized,
		Message: message,
	}
}

// Forbidden 无权限响应
func Forbidden() Response {
	return Response{
		Code:    CodeForbidden,
		Message: "没有相关权限",
	}
}

// ForbiddenWithMessage 自定义消息的无权限响应
func ForbiddenWithMessage(message string) Response {
	return Response{
		Code:    CodeForbidden,
		Message: message,
	}
}

// NotFound 资源不存在响应
func NotFound(message string) Response {
	return Response{
		Code:    CodeNotFound,
		Message: message,
	}
}

// PageData 分页数据包装
// 用于分页查询的响应数据
type PageData struct {
	Current  int64       `json:"current"`  // 当前页
	Size     int64       `json:"size"`     // 每页大小
	Pages    int64       `json:"pages"`    // 总页数
	Total    int64       `json:"total"`    // 总记录数
	Records  interface{} `json:"records"`  // 数据列表
}

// NewPageData 创建分页数据
func NewPageData(current, size, total int64, records interface{}) PageData {
	// 计算总页数
	pages := total / size
	if total%size != 0 {
		pages++
	}

	return PageData{
		Current: current,
		Size:    size,
		Pages:   pages,
		Total:   total,
		Records: records,
	}
}

// HTTPStatusToCode 将HTTP状态码转换为业务状态码
func HTTPStatusToCode(status int) int {
	switch status {
	case http.StatusOK:
		return CodeSuccess
	case http.StatusBadRequest:
		return CodeBadRequest
	case http.StatusUnauthorized:
		return CodeUnauthorized
	case http.StatusForbidden:
		return CodeForbidden
	case http.StatusNotFound:
		return CodeNotFound
	default:
		return CodeInternalError
	}
}
