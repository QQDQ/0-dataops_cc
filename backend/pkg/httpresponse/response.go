package httpresponse

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// SuccessResponse 成功响应结构（成功时没有 error 字段）
type SuccessResponse struct {
	Data interface{} `json:"data"`
}

// PaginatedResponse 分页响应结构
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Pagination interface{} `json:"pagination,omitempty"`
}

// ErrorResponse 错误响应结构
type ErrorResponse struct {
	Error   int    `json:"error"`   // 错误码
	Message string `json:"message"` // 错误消息
}

// Succeed 成功响应（返回 { data: {...} }，没有 error 字段）
func Succeed(ctx *gin.Context, data interface{}) {
	ctx.JSON(http.StatusOK, SuccessResponse{
		Data: data,
	})
}

// SucceedWithMessage 成功响应（带消息，但消息放在 data 中）
func SucceedWithMessage(ctx *gin.Context, message string, data interface{}) {
	ctx.JSON(http.StatusOK, SuccessResponse{
		Data: data,
	})
}

// SucceedWithPagination 带分页的成功响应
func SucceedWithPagination(ctx *gin.Context, data interface{}, page, pageSize, total int) {
	ctx.JSON(http.StatusOK, PaginatedResponse{
		Data: data,
		Pagination: map[string]int{
			"page":     page,
			"pageSize": pageSize,
			"total":    total,
		},
	})
}

// Fail 失败响应（返回 { error: 错误码, message: "..." }）
// 根据错误码自动映射到正确的 HTTP 状态码
func Fail(ctx *gin.Context, code int, message string) {
	httpStatus := mapCodeToHTTPStatus(code)
	ctx.JSON(httpStatus, ErrorResponse{
		Error:   code,
		Message: message,
	})
}

// mapCodeToHTTPStatus 将内部错误码映射到 HTTP 状态码
func mapCodeToHTTPStatus(code int) int {
	switch code {
	case CodeInvalidParams:
		return http.StatusBadRequest
	case CodeResourceNotFound, CodeNotFound:
		return http.StatusNotFound
	case CodeResourceExists:
		return http.StatusConflict
	case CodeUnauthorized:
		return http.StatusUnauthorized
	case CodeInternalError:
		return http.StatusInternalServerError
	default:
		// 对于未知错误码，返回 400 Bad Request
		if code >= 1000 && code < 2000 {
			return http.StatusBadRequest
		}
		return http.StatusInternalServerError
	}
}

// BadRequest 400 错误
func BadRequest(ctx *gin.Context, message string) {
	ctx.JSON(http.StatusBadRequest, ErrorResponse{
		Error:   http.StatusBadRequest,
		Message: message,
	})
}

// Unauthorized 401 错误
func Unauthorized(ctx *gin.Context, message string) {
	ctx.JSON(http.StatusUnauthorized, ErrorResponse{
		Error:   http.StatusUnauthorized,
		Message: message,
	})
}

// Forbidden 403 错误
func Forbidden(ctx *gin.Context, message string) {
	ctx.JSON(http.StatusForbidden, ErrorResponse{
		Error:   http.StatusForbidden,
		Message: message,
	})
}

// NotFound 404 错误
func NotFound(ctx *gin.Context, message string) {
	ctx.JSON(http.StatusNotFound, ErrorResponse{
		Error:   http.StatusNotFound,
		Message: message,
	})
}

// InternalServerError 500 错误
func InternalServerError(ctx *gin.Context, message string) {
	ctx.JSON(http.StatusInternalServerError, ErrorResponse{
		Error:   http.StatusInternalServerError,
		Message: message,
	})
}

