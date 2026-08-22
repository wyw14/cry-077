# cry-077 古文字研究标注与证据审核模块

`cry-077` 是一个完全离线运行的古文字研究协作项目。它把字形资料、局部图像锚点、候选释读、引用证据、专家评议、争议裁决、历史快照、检索收藏、项目任务和受控导出放在同一条可审计业务链中。

通过审核的释读不会删除或覆盖其他观点。裁决只标记被接受的候选，同时保存全部并列候选与正反证据。源图发生替换时，关联锚点会绑定新图像版本并进入待确认状态，旧确认人和确认时间会被清空。

## 模块职责

- `cmd/server`：进程装配、结构化日志、信号处理和优雅停机。
- `internal/config`：环境变量解析与配置校验。
- `internal/domain`：字形、标注、证据、评议、裁决、快照、收藏、任务、导出和审计规则。
- `internal/application`：用例命令与面向调用方的端口接口。
- `internal/repository/memory`：带深拷贝、事务回滚和乐观版本控制的内存仓储。
- `internal/repository/postgres`：pgx/PostgreSQL JSONB 聚合持久化和串行化事务。
- `internal/service`：跨聚合业务编排、事务边界、通知、索引和审计写入。
- `internal/transport/http`：Gin `/api/v1` API、校验、稳定错误模型和分页筛选。
- `internal/middleware`：身份、幂等、request ID、超时、访问日志、恢复、CORS 和安全响应头。
- `internal/platform`：本地文件、通知、检索索引、时钟和 CSV/JSON 导出适配器。
- `migrations`：可重复执行的数据库结构和不覆盖已有数据的演示种子。
- `api/openapi`：OpenAPI 3.0 合同。
- `web`：Vue 3、TypeScript、Vite、Pinia 中文研究工作台。
- `scripts`：Windows 本地验证和 PostgreSQL 迁移入口。

## 技术要求

- Go 1.24 或更高版本
- Node.js 22 或更高版本
- PostgreSQL 16 或更高版本（仅 `postgres` 模式需要）
- `make` 可选；Windows 可直接运行 PowerShell 脚本

项目不使用第三方 API、CDN、云存储、在线模型或真实消息服务。通知、文件、检索索引、导出和时钟均为可验证的本地适配器。前端演示图像保存在仓库内，来源与许可见 `THIRD_PARTY_NOTICES.md`。

## 本地启动

内存模式不需要数据库：

```powershell
Copy-Item .env.example .env
$env:STORAGE_MODE = 'memory'
go run ./cmd/server
```

服务默认监听 `http://localhost:8080`：

- `GET /healthz`：进程存活检查
- `GET /readyz`：仓储就绪检查
- `/api/v1/*`：业务 API

另开终端启动前端：

```powershell
Set-Location web
npm ci
npm run dev
```

访问 `http://localhost:5173`。Vite 只在本机把 `/api` 代理到 Go 服务，生产构建不包含外部请求。

## 配置

| 环境变量 | 默认值 | 说明 |
|---|---|---|
| `HTTP_ADDRESS` | `:8080` | HTTP 监听地址 |
| `STORAGE_MODE` | `memory` | `memory` 或 `postgres` |
| `DATABASE_URL` | 空 | PostgreSQL DSN；postgres 模式必填 |
| `ATTACHMENT_ROOT` | `./var/attachments` | 受控本地文件根目录 |
| `REQUEST_TIMEOUT` | `8s` | 请求与 I/O 超时 |
| `SHUTDOWN_TIMEOUT` | `12s` | 优雅停机期限 |
| `MAX_UPLOAD_BYTES` | `16777216` | 上传大小上限配置 |
| `ALLOWED_ORIGINS` | `http://localhost:5173` | 逗号分隔 CORS 白名单 |
| `LOG_LEVEL` | `info` | zap 日志等级 |

不要把 `.env`、数据库口令、运行期附件或日志提交到版本库。

## PostgreSQL 迁移与演示数据

服务在 PostgreSQL 模式启动时会幂等执行 `migrations/0001_init.sql`。手工建库并加载演示数据：

```powershell
.\scripts\migrate.ps1 -DatabaseUrl 'postgres://postgres:postgres@localhost:5432/cry077?sslmode=disable' -Seed
```

`0002_seed_demo.sql` 的所有写入都使用 `ON CONFLICT DO NOTHING`，不会覆盖已有项目、字形或收藏夹。种子只提供离线演示数据，不在应用启动时自动注入。

## 身份与权限

所有 `/api/v1` 请求通过请求头传递本地研究身份：

- `X-Actor-ID`：研究者 ID
- `X-Actor-Role`：`researcher`、`expert`、`arbiter`、`curator` 或 `admin`
- `X-Project-IDs`：身份可访问的项目 ID，逗号分隔
- `Idempotency-Key`：所有写操作必填，最长 128 字符

研究者可以编辑自己的草稿；专家可审核、退回和发起争议；仲裁者可作最终裁决；策展人可归档和申请包含受限资料的导出；管理员具有全局访问能力。服务仍会在聚合与事务层重复校验权限和乐观版本，不依赖前端按钮隐藏。

## 状态规则

标注状态：

```text
draft -> submitted -> approved -> archived
                    -> returned -> draft
                    -> disputed -> approved | returned
```

- 草稿只有作者可修改和提交，提交前至少包含一个候选与一项证据。
- 退回必须说明理由；通过必须指明至少一个接受候选。
- 通过和裁决不会删除未接受候选、引用证据或反证材料。
- 争议裁决至少需要两份专家评议，只有仲裁者或管理员可决定。
- 归档只允许从 `approved` 进入，且需要策展人或管理员权限。

任务状态：

```text
open -> in_progress -> submitted -> done
  |          |             |
  +----------+-------------+-> cancelled
```

所有状态转换携带当前 `version`。过期版本返回 `409 VERSION_CONFLICT`，不会覆盖其他研究者的更新。

## API 示例

创建字形条目：

```powershell
$headers = @{
  'Content-Type' = 'application/json'
  'X-Actor-ID' = 'usr_demo_researcher'
  'X-Actor-Role' = 'researcher'
  'X-Project-IDs' = 'prj_demo_oracle'
  'Idempotency-Key' = 'glyph-20260822-001'
}
$body = @{
  project_id = 'prj_demo_oracle'
  canonical = '貞'
  script = '甲骨文'
  era = '武丁时期'
  sources = @(@{
    title = '甲骨文合集'
    shelfmark = '6057 正'
    reliability = 'high'
    copyright = '研究引用需注明出处'
  })
} | ConvertTo-Json -Depth 5
Invoke-RestMethod -Method Post -Uri 'http://localhost:8080/api/v1/glyphs' -Headers $headers -Body $body
```

按字系、年代、来源可靠性和标注状态检索：

```text
GET /api/v1/glyphs/search?page=1&page_size=20&sort_by=updated_at&direction=desc&scripts=甲骨文&reliabilities=high&annotation_states=approved,disputed
```

完整请求体、参数、枚举与稳定错误结构见 `api/openapi/openapi.yaml`。错误响应统一包含：

```json
{
  "error": {
    "code": "VERSION_CONFLICT",
    "message": "glyph version conflict: expected 2, actual 3",
    "fields": [],
    "request_id": "e49f4a6fe6105db450688fa1"
  }
}
```

## 文件与导出控制

- 文件名会移除目录片段和不安全字符，最终路径必须保持在配置的附件根目录内。
- 允许类型限于 PNG、JPEG、WebP、JSON、CSV、纯文本和 PDF。
- 写入使用临时文件、大小上限、SHA-256 校验和以及原子重命名。
- 导出字段必须来自固定白名单，范围必须属于同一项目，受限数据需要策展人或管理员权限。
- 导出任务写入审计记录，生成文件默认保留七天。

## 测试与验证

后端：

```powershell
go build ./...
go test ./...
go test -race ./...
go vet ./...
```

前端：

```powershell
Set-Location web
npm ci
npm test
npm run build
```

Windows 一键验证：

```powershell
.\scripts\verify.ps1
```

测试覆盖源图替换与锚点重确认、并列释读保留、标注状态机、争议裁决、快照比较、事务回滚和取消、乐观并发、检索排序、文件边界、导出字段控制、HTTP 校验/权限/幂等，以及前端资料筛选与收藏交互。

2026-08-22 的本地基线验证结果：`go build ./...`、`go test ./...`、前端 3 项测试与 Vite 生产构建均通过，`npm audit` 为 0 个已知漏洞。正式发布前还应在目标机器运行 `go test -race ./...`、`go vet ./...` 和 PostgreSQL 容器验证。

