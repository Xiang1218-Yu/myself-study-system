package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIResponse 统一响应结构，前端按 code 判断成败，data 取数据，message 取提示。
type APIResponse struct {
	Code    int         `json:"code"`           // 0 表示成功，非 0 表示业务错误码
	Message string      `json:"message"`        // 提示信息
	Data    interface{} `json:"data,omitempty"` // 业务数据，成功时填充
}

// 统一成功/错误码，集中定义便于前端对齐。
const (
	CodeSuccess      = 0
	CodeBadRequest   = 400
	CodeUnauthorized = 401
	CodeForbidden    = 403
	CodeNotFound     = 404
	CodeConflict     = 409
	CodeInternal     = 500
)

// OK 成功响应，HTTP 200，code=0。
func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, APIResponse{Code: CodeSuccess, Message: "ok", Data: data})
}

// OKMsg 成功响应但只带消息，无数据。
func OKMsg(c *gin.Context, msg string) {
	c.JSON(http.StatusOK, APIResponse{Code: CodeSuccess, Message: msg})
}

// Fail 失败响应，HTTP 状态与业务码一致，便于客户端与中间件统一处理。
func Fail(c *gin.Context, httpStatus, code int, msg string) {
	c.JSON(httpStatus, APIResponse{Code: code, Message: msg})
}

// FailBadRequest 便捷方法：参数错误。
func FailBadRequest(c *gin.Context, msg string) {
	Fail(c, http.StatusBadRequest, CodeBadRequest, msg)
}

// FailUnauthorized 便捷方法：未认证。
func FailUnauthorized(c *gin.Context, msg string) {
	Fail(c, http.StatusUnauthorized, CodeUnauthorized, msg)
}

// FailNotFound 便捷方法：资源不存在。
func FailNotFound(c *gin.Context, msg string) {
	Fail(c, http.StatusNotFound, CodeNotFound, msg)
}

// FailInternal 便捷方法：服务器内部错误。
func FailInternal(c *gin.Context, msg string) {
	Fail(c, http.StatusInternalServerError, CodeInternal, msg)
}
