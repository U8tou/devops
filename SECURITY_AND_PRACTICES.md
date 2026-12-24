# 安全与最佳实践审查报告

本文档汇总项目中的**已修复项**、**潜在风险**与**改进建议**，便于后续持续加固。

---

## 一、已实施的修复

| 项 | 位置 | 说明 |
|----|------|------|
| **get_file 目录白名单** | `admin/internal/sys_common/get_file.go` | 仅允许 `avatar`、`export`、`oper` 子目录，防止未授权枚举任意路径。 |
| **Content-Disposition 安全** | 同上 | `sanitizeContentDispositionFilename` 去除 `"`、`\r`、`\n`、`\` 及不可打印字符，限制 255 字符，防止响应头注入。 |
| **头像扩展名白名单** | `admin/internal/sys_auth/upload_avatar.go` | 扩展名仅允许 `.jpg/.jpeg/.png/.gif/.webp`，与 Content-Type 双重校验。 |
| **Excel 导入大小限制** | `admin/internal/sys_user/import.go` | 限制 10MB，防止大文件 DoS。 |
| **登录账号长度限制** | `pkg/auth/try_login.go` | account 长度 1~256，防止 Redis key 滥用与 DoS。 |

---

## 二、配置与密钥

### 2.1 敏感配置不要提交仓库

- **现状**：`admin/cmd/setting.yaml` 含数据库密码、Redis 密码、OpenObserver token 等，且 **未** 在 `.gitignore` 中排除。
- **建议**：
  - 将 `setting.yaml` 加入 `.gitignore`（或仅提交 `setting.example.yaml` 模板，敏感项留空）。
  - 生产环境用环境变量或密钥管理服务覆盖敏感字段（如 DB 密码、Redis 密码、Oss SecretKey、OpenObserver token）。
  - 在 `pkg/conf/conf.go` 中对敏感字段支持 `os.Getenv("DB_PWD")` 等覆盖。

### 2.2 配置路径

- **现状**：`conf.New()` 通过 `flag -c` 指定 YAML，默认当前工作目录下的 `setting.yaml`。
- **建议**：若用户传入 `-c /etc/passwd` 等路径，当前会因 YAML 解析失败而报错，可考虑在读取前校验扩展名或路径合法性，避免误读敏感文件。

---

## 三、HTTP 与输入校验

### 3.1 操作日志中间件（Oper）

- **现状**：`pkg/middleware/oper.go` 对非敏感路由打印 Query/Body；敏感路由（login、change_password、reset_pwd、import）已排除。
- **建议**：
  - 将 `fmt.Printf` 改为结构化日志（如 `pkg/alog`），便于级别控制与脱敏。
  - 若未来新增带 token 的 Query 接口，需加入敏感路由列表或对 Query/Body 做关键词脱敏。

### 3.2 请求体与参数校验

- **现状**：各 handler 使用 `BodyParser`、`QueryParser`、`Query("id")` 等，部分模块有长度/格式校验（如用户导入）。
- **建议**：
  - 对所有对外接口的 ID、分页参数做类型与范围校验（如 id 必须为正整数，current/size 有上限）。
  - 对字符串字段统一做最大长度限制，防止超大 payload 或 Redis/DB 滥用。

### 3.3 get_file 接口

- **现状**：已加目录白名单与路径穿越防护，且对 `Content-Disposition` 做了安全处理。
- **建议**：若 `File.Local` 下存在真正敏感文件，可考虑对该路由增加鉴权（如 `m.Auth()`）或按目录区分“公开/需登录”。

---

## 四、数据库与 Redis

### 4.1 SQL 注入

- **现状**：`system/impl` 下使用 xorm 的 `Where("... = ?", arg)`、`ID(id)` 等，`sys_user/list.go` 中 `EXISTS (SELECT ... IN (placeholders))` 的占位符由 `len(deptIds)` 生成，参数单独传入，未拼接用户输入到 SQL 文本。
- **建议**：新增或修改查询时，禁止使用 `fmt.Sprintf` 将用户输入拼进 SQL；一律使用占位符与参数。

### 4.2 Redis Key

- **现状**：auth 中 key 由 `keyPrefix` + 业务键（如 loginId、account、token）组成；`loginId` 来自鉴权后的数字 ID，`account` 已限制长度。
- **建议**：若未来 key 中引入其它用户可控字符串，需做长度与字符集限制，防止 key 注入或超大 key。

---

## 五、文件与命令

### 5.1 头像上传

- **现状**：已限制 Content-Type、扩展名白名单、5MB、服务端生成文件名（无用户可控路径）。
- **建议**：若有更高安全要求，可对文件头做魔数校验（如 JPEG/PNG 前几个字节），避免仅靠扩展名/Content-Type 绕过。

### 5.2 用户导入 Excel

- **现状**：已限制 10MB；依赖 `pkg/tools/excel` 解析，未执行宏。
- **建议**：确认 excel 库对畸形/超大行列有合理限制，避免解析阶段内存或 CPU 耗尽。

### 5.3 命令执行（mygit）

- **现状**：`pkg/tools/mygit/local.go` 使用 `exec.Command("cmd"/"bash", args...)`，参数来自调用方。
- **建议**：确保调用链中 `arg` 仅来自可信配置或内部逻辑，**不要**将 HTTP 请求参数或未校验输入传入，防止命令注入。

---

## 六、依赖与运行环境

- **建议**：
  - 定期执行 `go list -m -u all` 与 `govulncheck`（或 Dependabot）检查依赖漏洞。
  - 生产关闭 `db.showSQL`，避免 SQL 写入日志。
  - 生产将 `log.level` 设为 `info` 或 `warn`，避免敏感信息通过 debug 输出。

---

## 七、快速检查清单

| 类别 | 检查项 |
|------|--------|
| 配置 | 敏感配置不提交；生产用环境变量/密钥服务覆盖 |
| 输入 | 所有 ID/分页/字符串有类型、范围、长度校验 |
| SQL | 无字符串拼接 SQL，全部参数化 |
| Redis | key 中用户可控部分有长度与字符限制 |
| 文件 | 路径无用户可控；下载接口有目录白名单；文件名做安全化 |
| 日志 | 敏感路由不记录 body/query；生产使用结构化日志与合适级别 |
| 依赖 | 定期漏洞扫描与升级 |

---

*文档随代码与运维变更更新，建议每次发版前过一遍清单。*
