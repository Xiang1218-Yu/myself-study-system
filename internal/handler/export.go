package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tog/skill-tracker/internal/middleware"
	"github.com/tog/skill-tracker/internal/service"
)

// ExportHandler 数据导出 HTTP 适配。
type ExportHandler struct {
	svc *service.ExportService
}

func NewExportHandler(svc *service.ExportService) *ExportHandler {
	return &ExportHandler{svc: svc}
}

// ExportJSON GET /api/v1/trees/:id/export/json
func (h *ExportHandler) ExportJSON(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	data, err := h.svc.ExportTreeJSON(c.Param("id"), uid)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", data)
	// utils.OK 不适用于裸 bytes，直接写响应。
}

// ExportMarkdown GET /api/v1/trees/:id/export/markdown
func (h *ExportHandler) ExportMarkdown(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	includeEmpty := c.Query("include_empty") != "false"
	md, err := h.svc.ExportLogsMarkdown(c.Param("id"), uid, includeEmpty)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="learning-logs.md"`)
	c.Data(http.StatusOK, "text/markdown; charset=utf-8", []byte(md))
}

// ExportPDF GET /api/v1/trees/:id/export/report
// 返回 HTML 报告，前端可调用浏览器打印另存为 PDF。
func (h *ExportHandler) ExportPDF(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	html, err := h.svc.ExportReportHTML(c.Param("id"), uid)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}
