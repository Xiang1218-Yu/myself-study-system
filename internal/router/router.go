// Package router 路由注册层，单一职责：把 URL 路径映射到 handler 方法，不含业务。
package router

import (
	"github.com/gin-gonic/gin"
	"github.com/tog/skill-tracker/internal/handler"
	"github.com/tog/skill-tracker/internal/middleware"
	"github.com/tog/skill-tracker/internal/utils"
)

// Deps 路由依赖，由 main 通过 DI 传入。聚合各 handler，避免 router 直接 new。
type Deps struct {
	Auth   *handler.AuthHandler
	Tree   *handler.TreeHandler
	Log    *handler.LogHandler
	Goal   *handler.GoalHandler
	Stats  *handler.StatsHandler
	Export *handler.ExportHandler
	JWT    *utils.JWTManager
	// Page 由 web 模块提供的页面控制器，可选。
	Page PageController
}

// PageController 页面渲染接口，由 web 包实现，router 只依赖接口不依赖实现。
type PageController interface {
	Login(c *gin.Context)
	Register(c *gin.Context)
	Trees(c *gin.Context)
	TreeDetail(c *gin.Context)
	NodeDetail(c *gin.Context)
	Goals(c *gin.Context)
	Stats(c *gin.Context)
}

// New 构造路由树。
func New(d Deps) *gin.Engine {
	r := gin.New()
	r.Use(middleware.Recovery(), middleware.Logger(), middleware.CORS())

	// 静态资源：CSS/JS
	r.Static("/static", "web/static")

	// API v1
	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", d.Auth.Register)
			auth.POST("/login", d.Auth.Login)
			// 需要认证的资料接口
			authMe := auth.Group("/me", middleware.JWTAuth(d.JWT))
			{
				authMe.GET("", d.Auth.Profile)
				authMe.PUT("", d.Auth.UpdateProfile)
			}
		}

		// 以下接口均需认证
		secured := api.Group("")
		secured.Use(middleware.JWTAuth(d.JWT))
		{
			// 技能树
			trees := secured.Group("/trees")
			{
				trees.POST("", d.Tree.CreateTree)
				trees.GET("", d.Tree.ListTrees)
				trees.GET("/:id", d.Tree.GetTree)
				trees.PUT("/:id", d.Tree.UpdateTree)
				trees.DELETE("/:id", d.Tree.DeleteTree)
				trees.GET("/:id/stats", d.Stats.Stats)
				trees.GET("/:id/radar", d.Stats.Radar)
				trees.GET("/:id/logs", d.Log.ListTreeLogs)
				trees.GET("/:id/export/json", d.Export.ExportJSON)
				trees.GET("/:id/export/markdown", d.Export.ExportMarkdown)
				trees.GET("/:id/export/report", d.Export.ExportPDF)
				// 节点（挂在树下）
				trees.POST("/:treeId/nodes", d.Tree.CreateNode)
			}
			// 节点操作（独立路径）
			nodes := secured.Group("/nodes")
			{
				nodes.GET("/:id", d.Tree.GetNode)
				nodes.PUT("/:id", d.Tree.UpdateNode)
				nodes.DELETE("/:id", d.Tree.DeleteNode)
				nodes.PUT("/:id/status", d.Tree.UpdateNodeStatus)
				nodes.PUT("/:id/sort", d.Tree.UpdateNodeSort)
				// 学习日志
				nodes.POST("/:id/logs", d.Log.AddLog)
				nodes.GET("/:id/logs", d.Log.ListNodeLogs)
			}
			// 目标
			goals := secured.Group("/goals")
			{
				goals.POST("", d.Goal.CreateGoal)
				goals.GET("", d.Goal.ListGoals)
				goals.PUT("/:id", d.Goal.UpdateGoal)
				goals.DELETE("/:id", d.Goal.DeleteGoal)
			}
		}
	}

	// 页面路由（SSR）。前端用 token 拦截，未登录跳登录页。
	registerPageRoutes(r, d.Page)

	return r
}

// registerPageRoutes 注册页面路由。Page 可能为 nil（纯 API 模式），nil 时不注册。
func registerPageRoutes(r *gin.Engine, p PageController) {
	if p == nil {
		return
	}
	r.GET("/login", p.Login)
	r.GET("/register", p.Register)
	r.GET("/", p.Trees)
	r.GET("/trees/:id", p.TreeDetail)
	r.GET("/trees/:id/nodes/:nodeId", p.NodeDetail)
	r.GET("/trees/:id/nodes/:nodeId/log/new", p.NodeDetail) // 复用详情页内弹窗
	r.GET("/goals", p.Goals)
	r.GET("/trees/:id/stats", p.Stats)
}
