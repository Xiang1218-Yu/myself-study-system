# 个人技能树与学习路线追踪器（Skill Tree Tracker）

基于 Go + HTML 的全栈个人学习管理工具，帮助你规划技能成长路线、追踪学习进度、可视化技能分布。

> 实现依据 `system.md` 需求文档。技术栈后端严格遵循文档（Gin/GORM/SQLite/JWT/Zap/Viper），
> 前端按用户要求采用 **Go `html/template` 服务端渲染 + 原生 JS + Tailwind(CDN) + Chart.js(CDN)**，
> 无需任何前端构建步骤，纯 Go 二进制即可运行。

## 功能一览

- **用户认证**：注册/登录（JWT，24h 过期）、个人资料编辑
- **技能树管理**：创建/编辑/删除、公开·私有切换、无限层级嵌套
- **技能节点**：增删改、四种学习状态（未开始/学习中/已掌握/已精通）、拖拽排序、自动级联删除子树
- **进度追踪**：学习日志（时长+感想）、进度自动计算、状态分布统计
- **可视化**：树形展开/折叠、雷达图、状态分布饼图、近 30 天时间线
- **学习目标**：月度/季度目标、关联节点、进度追踪、完成标记
- **数据导出**：JSON（技能树）/ Markdown（学习记录）/ HTML 报告（浏览器打印为 PDF）
- **安全**：用户数据隔离、操作日志、越权访问不泄露资源存在性

## 架构与单一职责原则（SRP）

项目分层清晰，依赖方向单向向下：`main → router → handler → service → repository → models`。
每一层只做一件事，可独立替换：

| 层 | 目录 | 职责 |
|---|---|---|
| 入口装配 | `main.go` `deps.go` | 依赖注入与服务生命周期 |
| 路由 | `internal/router` | URL → handler 映射 |
| 中间件 | `internal/middleware` | 认证/日志/CORS/Recovery |
| HTTP 适配 | `internal/handler` | 解析请求、调用 service、返回响应 |
| 业务逻辑 | `internal/service` | 业务规则编排，不碰 DB 细节 |
| 数据访问 | `internal/repository` | 对数据库的 CRUD |
| 领域模型 | `internal/models` | GORM 实体定义 |
| DTO | `internal/dto` | 接口数据传输对象，与模型解耦 |
| 工具 | `internal/utils` | 密码哈希、JWT、统一响应 |
| 配置 | `internal/config` | Viper 配置加载 |
| 日志 | `internal/logger` | Zap 全局 logger |
| 数据库 | `internal/database` | 连接与迁移 |
| 树构建 | `internal/treebuilder` | 扁平节点 → 多叉树（纯函数） |
| 页面渲染 | `internal/web` | SSR 模板加载与页面控制器 |
| 前端 | `web/templates` `web/static/js` | HTML 模板与原生 JS |

**关键设计**：
- `treebuilder` 独立成包：把扁平节点列表组装成树是纯数据转换，被 service 与导出模块复用，避免散落。
- service 层组合多个 repository 完成跨表事务（如删树时级联删节点/日志/目标关联），repository 只管单表。
- handler 通过统一错误映射器 `writeServiceError` 把 service 错误转 HTTP 状态，不重复写 switch。
- 页面层（`web`）不调用 service、不访问 DB，只渲染模板；数据由前端 JS 经 API 获取，实现页面与业务解耦。

## 快速开始

```bash
# 1. 安装依赖
go mod tidy

# 2. 运行（默认 SQLite，自动建表）
APP_ENV=development go run .

# 3. 构建二进制
go build -o skill-tracker .
./skill-tracker
```

打开浏览器访问 http://localhost:8080

### 环境变量

| 变量 | 说明 | 默认值 |
|---|---|---|
| `SERVER_PORT` | 服务端口 | 8080 |
| `DB_TYPE` | 数据库类型 sqlite/postgres | sqlite |
| `DB_DSN` | 连接串 | ./skill.db |
| `JWT_SECRET` | JWT 密钥（生产必改） | dev-secret-... |
| `JWT_EXPIREHOURS` | JWT 过期小时 | 24 |
| `APP_ENV` | 环境 | development |

可复制 `.env.example` 为 `.env` 后修改。

## API 概览

所有 API 在 `/api/v1` 下，除注册/登录外均需 `Authorization: Bearer <token>` 头。

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | /api/v1/auth/register | 注册 |
| POST | /api/v1/auth/login | 登录 |
| GET/PUT | /api/v1/auth/me | 个人资料 |
| POST/GET | /api/v1/trees | 创建/列出技能树 |
| GET/PUT/DELETE | /api/v1/trees/:id | 技能树详情/更新/删除 |
| POST | /api/v1/trees/:treeId/nodes | 创建节点 |
| GET/PUT/DELETE | /api/v1/nodes/:id | 节点详情/更新/删除 |
| PUT | /api/v1/nodes/:id/status | 切换学习状态 |
| PUT | /api/v1/nodes/:id/sort | 拖拽批量排序 |
| POST/GET | /api/v1/nodes/:id/logs | 学习日志增/查 |
| GET | /api/v1/trees/:treeId/logs | 整树学习记录 |
| POST/GET/PUT/DELETE | /api/v1/goals | 目标管理 |
| GET | /api/v1/trees/:id/stats | 进度统计 |
| GET | /api/v1/trees/:id/radar | 雷达图数据 |
| GET | /api/v1/trees/:id/export/{json,markdown,report} | 数据导出 |

## 页面路由

| 路径 | 页面 |
|---|---|
| /login /register | 登录/注册 |
| / | 技能树列表 |
| /trees/:id | 技能树详情（树形节点） |
| /trees/:id/nodes/:nodeId | 节点详情与学习日志 |
| /goals | 学习目标 |
| /trees/:id/stats | 统计看板 |
