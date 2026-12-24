---
name: shh-server
description: Project skill for the shh_server Go backend. Use when modifying or extending the admin API, auth, system logic, or pkg utilities; when adding routes or handlers; or when reviewing security and practices in this codebase.
---

# SHH Server 项目技能

本技能帮助 Agent 在本仓库中正确理解结构、约定与安全实践，并高效完成开发与审查任务。

## 项目结构

- **admin/**：Echo HTTP 服务
  - `cmd/`：入口 `main.go`、配置 `setting.yaml`、DB 初始化 SQL
  - `app/`：`app.go` 创建应用与全局中间件，`route.go` 注册所有路由
  - `internal/`：按业务模块分包（如 `sys_auth`、`sys_user`、`sys_role`、`sys_common`、`sys_sse`、`sys_im` 等），每模块下为具体 handler（如 `login.go`、`list.go`）
- **system/**：与 admin 共用的业务层
  - `impl/`：各模块实现（如 `sys_user`、`sys_role`、`sys_auth`），供 admin handler 调用
  - `model/`：请求/响应与 DB 模型
- **pkg/**：公共包
  - `conf`：YAML 配置加载（`conf.New()`，全局 `conf.App/Auth/Db/Cache/File/Log`）
  - `auth`：登录尝试、Token、Session、权限/菜单、验证码；全局单例通过 `auth.Get()` 获取，使用前需 `AuthOpt.Build()` 初始化
  - `db`：xorm 引擎（Sqlite/Mysql/Pgsql），`db.GetDb()`
  - `rds`：Redis 客户端
  - `middleware`：`m.Auth(permis...)` 鉴权、`m.Oper()` 操作日志
  - `resp`：`r.Resp(c, data)`、`r.Error(c, err)` 统一响应
  - `errs`：`errs.New(msg)`、`errs.Args(err)` 等业务错误
- **前端**：独立仓库，不在本目录；远程为 `https://gitee.com/goshh/shh_frontend.git`（本地开发与后端并列目录即可，例如 `../web`）。

多模块通过 **go.work** 引用：`admin`、`pkg`、`system`。构建时在对应目录执行 `go build ./...`（如 `admin/`、`pkg/`）。

## 约定与习惯

- **路由**：在 `admin/app/route.go` 的 `registerRoute` 中注册；需鉴权用 `m.Auth()` 或 `m.Auth("sys:user:list")` 等权限码；敏感接口（登录、改密、重置密码、导入）已在 Oper 中间件中排除 Body/Query 日志。
- **Handler**：接收 `echo.Context`，用 `c.Bind(&req)`、`c.QueryParam`、`c.Param` 取参；业务层 context 用 `c.Request().Context()`（客户端断开时会自动取消）；登录用户 ID 用 `constx.GetLoginId(c)`；统一用 `r.Resp(c, data)` 成功、`r.Error(c, err)` 失败。
- **业务逻辑**：放在 `system/impl`，admin 只做参数解析与响应；例如 `sysuser.Impl().List(ctx, args)`。
- **鉴权与 Token**：使用 `pkg/auth` 包级函数（如 `auth.CheckToken`、`auth.GetToken`、`auth.HasPermis`、`auth.TryLogin`、`auth.TryClean`）；Refresh 推荐用 `auth.RefreshTokenWithRotation` 做轮转。
- **配置**：敏感项（DB/Redis 密码、Oss SecretKey、OpenObserver token）勿提交仓库；生产建议用环境变量或密钥服务覆盖。参见 [SECURITY_AND_PRACTICES.md](SECURITY_AND_PRACTICES.md)。

## 新增接口的推荐步骤

1. 在 `system/model` 中补充或新增请求/响应结构体（若需要）。
2. 在 `system/impl/对应模块` 中实现或扩展方法（参数化查询，禁止拼接 SQL）。
3. 在 `admin/internal/对应模块` 中新增 handler：解析参数 → 调 impl → `r.Resp`/`r.Error`。
4. 在 `admin/app/route.go` 中注册路由，按需加 `m.Auth(...)`、`m.Oper()`；普通接口默认 2s 超时已在 `app.go` 通过 Echo `ContextTimeout` 配置，仅长耗时接口单独加 `emw.ContextTimeout(...)`。
5. 对 ID、分页、字符串长度做校验；涉及文件上传时限制类型与大小。

## 安全与最佳实践

- 做安全相关修改或审查时，请阅读并遵循 [SECURITY_AND_PRACTICES.md](SECURITY_AND_PRACTICES.md)。
- 要点摘要：输入校验与长度限制；SQL 一律参数化；Redis key 中用户可控部分限制长度；文件路径与下载使用白名单与安全文件名；敏感配置不落库、不打印；Oper 不记录敏感 Body/Query。

## 构建与验证

- 编译：在 `admin` 或 `pkg` 目录下执行 `go build ./...`。
- 配置：启动时通过 `-c setting.yaml` 指定配置（默认当前工作目录下的 `setting.yaml`）。
