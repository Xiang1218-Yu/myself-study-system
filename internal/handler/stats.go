package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/tog/skill-tracker/internal/middleware"
	"github.com/tog/skill-tracker/internal/service"
	"github.com/tog/skill-tracker/internal/utils"
)

// StatsHandler 统计与可视化 HTTP 适配。
type StatsHandler struct {
	svc *service.StatsService
}

func NewStatsHandler(svc *service.StatsService) *StatsHandler {
	return &StatsHandler{svc: svc}
}

// Stats GET /api/v1/trees/:id/stats
func (h *StatsHandler) Stats(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	if requested := c.Query("user_id"); requested != "" {
		uid = requested
	}
	stats, err := h.svc.Stats(c.Param("id"), uid)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.OK(c, stats)
}

// Radar GET /api/v1/trees/:id/radar
func (h *StatsHandler) Radar(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	radar, err := h.svc.Radar(c.Param("id"), uid)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.OK(c, radar)
}
