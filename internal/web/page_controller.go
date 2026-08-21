package web

import (
	"github.com/gin-gonic/gin"
)

// PageController 页面渲染控制器，实现 router.PageController 接口。
// 单一职责：把页面路由映射到模板渲染，注入最小数据（页面标题/路径参数）。
// 不调用 service，不访问数据库——数据由前端 JS 通过 API 获取并渲染，
// 这样页面层与业务层彻底解耦，页面可静态缓存。
type PageController struct{}

// NewPageController 构造。
func NewPageController() *PageController { return &PageController{} }

// data 构造模板渲染数据。Title 各方法单独设置。
func (p *PageController) data(title string, extra gin.H) gin.H {
	h := gin.H{"Title": title}
	for k, v := range extra {
		h[k] = v
	}
	return h
}

// Login 登录页
func (p *PageController) Login(c *gin.Context) {
	c.HTML(200, "login.html", p.data("登录", nil))
}

// Register 注册页
func (p *PageController) Register(c *gin.Context) {
	c.HTML(200, "register.html", p.data("注册", nil))
}

// Trees 技能树列表页
func (p *PageController) Trees(c *gin.Context) {
	c.HTML(200, "trees.html", p.data("我的技能树", nil))
}

// TreeDetail 技能树详情页
func (p *PageController) TreeDetail(c *gin.Context) {
	c.HTML(200, "tree_detail.html", p.data("技能树详情", gin.H{"TreeID": c.Param("id")}))
}

// NodeDetail 节点详情页
func (p *PageController) NodeDetail(c *gin.Context) {
	c.HTML(200, "node_detail.html", p.data("节点详情", gin.H{
		"TreeID": c.Param("id"), "NodeID": c.Param("nodeId"),
	}))
}

// Goals 目标管理页
func (p *PageController) Goals(c *gin.Context) {
	c.HTML(200, "goals.html", p.data("学习目标", nil))
}

// Stats 统计看板页
func (p *PageController) Stats(c *gin.Context) {
	c.HTML(200, "stats.html", p.data("统计看板", gin.H{"TreeID": c.Param("id")}))
}
