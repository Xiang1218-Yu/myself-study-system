// Package web 负责服务端页面渲染（SSR）。单一职责：加载模板，不含业务逻辑。
// 与 handler 层解耦：handler 处理 JSON API，web 处理 HTML 页面。
package web

import (
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// LoadTemplates 让 Gin 加载指定目录下的所有 HTML 模板。
// 模板约定：
//   - _head.html / _nav.html / _scripts.html 定义可复用片段（define 唯一名）
//   - 其余文件以「文件名」为模板名 define 整页，引用片段
// 单一职责：仅负责模板加载。
func LoadTemplates(r *gin.Engine, dir string) {
	r.LoadHTMLGlob(filepath.Join(dir, "*.html"))
}
