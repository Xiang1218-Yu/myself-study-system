package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tog/skill-tracker/internal/service"
	"github.com/tog/skill-tracker/internal/utils"
)

// writeServiceError 将 service 层错误统一映射为 HTTP 响应。
// 集中于此，所有 handler 复用，避免到处写 switch。
func writeServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrTreeNotFound):
		utils.FailNotFound(c, "技能树不存在")
	case errors.Is(err, service.ErrNodeNotFound):
		utils.FailNotFound(c, "节点不存在")
	case errors.Is(err, service.ErrGoalNotFound):
		utils.FailNotFound(c, "学习目标不存在")
	case errors.Is(err, service.ErrInvalidStatus):
		utils.FailBadRequest(c, "非法的学习状态")
	case errors.Is(err, service.ErrInvalidGoalStatus):
		utils.FailBadRequest(c, "非法的目标状态")
	case errors.Is(err, service.ErrInvalidParent):
		utils.FailBadRequest(c, "父节点不存在或不属于同一棵树")
	case errors.Is(err, service.ErrCycleDetected):
		utils.FailBadRequest(c, "不能将节点移动到其子节点下")
	case errors.Is(err, service.ErrInvalidDate):
		utils.FailBadRequest(c, "日期格式非法，应为 YYYY-MM-DD")
	case errors.Is(err, service.ErrEmailExists):
		utils.Fail(c, http.StatusConflict, utils.CodeConflict, err.Error())
	case errors.Is(err, service.ErrInvalidCredential):
		utils.FailUnauthorized(c, err.Error())
	default:
		utils.FailInternal(c, "服务异常")
	}
}
