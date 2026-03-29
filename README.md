# Web 全栈演示（Go + Gin）

基于 **Go 1.22+** 与 **Gin** 的示例应用，提供用户注册/登录（**JWT + HttpOnly Cookie**）、文件上传、博客文章（SQLite + GORM）、**私聊/群聊**（消息持久化 + 按房间 WebSocket）。数据库使用 **glebarez/sqlite** 纯 Go 驱动，无需 CGO。

## 功能概览

| 模块 | 说明 |
|------|------|
| 认证 | 注册/登录下发 JWT 与 `auth_token` Cookie；`POST /api/logout` 清除 Cookie |
| 上传 | 需登录，`multipart` 字段 `file`，大小受 `MAX_UPLOAD_MB` 限制 |
| 博客 | 公开列表（`sort=time` / `likes` / `reads`，`order=asc` / `desc`，`q` 搜索）；点赞/评论/阅读（每用户每文每日 1 次）；创建/更新/删除需登录；Markdown |
| 聊天 | 会话（`direct`/`group`）、历史 REST、`/ws/chat?room_id=` 实时推送；详见 [`docs/chat-api.md`](docs/chat-api.md) |
| 站点 | `GET /api/site` 提供首页文案与 `CONTACT_EMAIL` |

## 目录结构

```
cmd/server/main.go          # 程序入口
internal/
  config/                   # 环境变量配置
  database/                 # SQLite 与迁移
  models/                   # User、Post、ChatRoom、RoomMember、ChatMessage
  auth/                     # bcrypt、JWT
  middleware/               # JWT、CORS
  repository/               # 数据访问层
  handler/                  # HTTP / WebSocket 处理
  websocket/                # 聊天 Hub
  pkg/slug/                 # 文章 slug 生成
  router/                   # 路由注册
web/static/                 # 前端页面（见下表与 docs/frontend-pages.md）
```

## 环境要求

- [Go](https://go.dev/dl/) 1.22 或更高版本  
- 可选：复制 `.env.example` 为 `.env` 并按需修改（本仓库通过 `os.Getenv` 读取，也可直接设置系统环境变量）

## 快速开始

```bash
cd web_test
go mod tidy
go run ./cmd/server
```

浏览器访问：<http://127.0.0.1:8080/>（默认监听 `0.0.0.0:8080`，由 `APP_ADDR` 配置）。

## 部署流程

以下说明如何在**服务器**上运行并供**外网**访问。更细的说明（HTTPS、排错）见 **[DEPLOY.md](DEPLOY.md)**。

### 前置条件

| 方式 | 需要 |
|------|------|
| **Docker（推荐）** | 已安装 [Docker](https://docs.docker.com/get-docker/) 与 [Docker Compose 插件](https://docs.docker.com/compose/install/)（命令 `docker compose` 可用） |
| **本机二进制** | Go 1.22+、Node 20+；在服务器上执行构建 |

### 方式一：Docker 一键部署

1. 将本仓库完整拷贝到服务器某一目录（例如 `/opt/web_test`）。
2. 在项目根目录复制环境变量模板并编辑：

   ```bash
   cp .env.deploy.example .env
   ```

3. 用编辑器打开 `.env`，**至少**填写：

   - **`JWT_SECRET`**：足够长的随机字符串（生产环境勿使用仓库占位值）。
   - **`PUBLIC_BASE_URL`**：用户浏览器访问站点时使用的根地址，无末尾斜杠，例如 `http://203.0.113.10:8080` 或 `https://blog.example.com`（用于邮件验证链接等）。
   - **`DEPLOY_PORT`**（可选）：宿主机对外端口，默认 `8080`，需与防火墙、云安全组放行端口一致。

4. 在项目根目录执行其一：

   - **Linux / macOS**：`chmod +x scripts/deploy.sh && ./scripts/deploy.sh`
   - **Windows（PowerShell）**：`.\scripts\deploy.ps1`
   - **任意平台**（已配置好 `.env`）：`npm run deploy`（等价于 `docker compose up -d --build`）

5. 在云平台**安全组**或服务器**防火墙**中，对 **`DEPLOY_PORT`**（默认 8080）放行 **TCP 入站**，浏览器使用 `http://公网IP:端口` 访问。

6. **数据位置**：SQLite 与上传文件分别映射到项目目录下的 **`data/`** 与 **`uploads/`**，更新镜像不会清空这两处（已通过 `docker-compose.yml` 卷挂载）。

7. **常用运维命令**：

   ```bash
   docker compose logs -f --tail=100   # 查看日志
   docker compose down                 # 停止
   docker compose up -d --build        # 拉取新代码后重新构建并后台启动
   ```

### 方式二：无 Docker（本机编译运行）

1. 安装 Go 1.22+、Node 20+。
2. 在项目根目录安装依赖并构建前端：

   ```bash
   npm ci
   npm run build
   ```

3. 复制 `.env.example` 为 `.env`（或设置系统环境变量），配置 **`JWT_SECRET`**、**`PUBLIC_BASE_URL`** 等；默认 **`APP_ADDR=0.0.0.0:8080`** 已监听所有网卡，便于外网访问（仍需放行防火墙）。
4. 启动：`go run ./cmd/server` 或 `go build -o app ./cmd/server && ./app`（Linux/macOS）或 `app.exe`（Windows）。

### 部署相关环境变量补充

| 变量 | 说明 |
|------|------|
| `PUBLIC_BASE_URL` | 对外访问根 URL（无末尾 `/`），影响邮件内链接等 |
| `DEPLOY_PORT` | 仅用于 `docker-compose.yml` 将容器 `8080` 映射到宿主机端口 |
| `ADMIN_EMAILS` | 逗号分隔邮箱，匹配账号在服务端具有管理员角色（见 `.env.example`） |

## 前端（Vue 3 + Vite）

主站为 **单页应用**，构建产物输出到 `web/dist`，由 Gin 对非 API 的 GET 请求回退到 `web/dist/index.html`。开发时可 `cd frontend && npm install && npm run dev`（代理到 `:8080` API）。

```bash
cd frontend
npm install
npm run build
```

未构建时根目录会显示占位页；构建后包含：玻璃拟态顶栏、导览轮播、文章列表（搜索 + **时间 / 阅读量 / 点赞** 排序下拉）、文章详情（**阅读量**、**点赞**、**评论**）、个人主页与写作页等。

| 路径 | 说明 |
|------|------|
| `/` | 首页：轮播、搜索、排序、文章卡片 |
| `/archive` | 归档：同上 |
| `/login`、`/register` | 登录与注册 |
| `/profile` | 个人主页（前端路由守卫 + API） |
| `/write` | Markdown 写作（`?id=` 编辑） |
| `/p/:id` | 文章阅读、点赞、评论、记录阅读 |
| `/chat` | 仍为独立 HTML，需登录（服务端 Cookie 校验） |

旧版 `web/static/*.html` 仍保留作参考；线上以 SPA 为准。聊天说明见 [`docs/chat-api.md`](docs/chat-api.md)。

## 运行测试

```bash
go test ./...
```

集成测试会切换工作目录到模块根目录，以便正确加载 `web/static`。

## 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `APP_ADDR` | HTTP 监听地址（`0.0.0.0:8080` 表示所有网卡，便于外网访问） | `0.0.0.0:8080` |
| `JWT_SECRET` | JWT 签名密钥（**生产环境必须改为强随机串**） | 开发用占位值 |
| `PUBLIC_BASE_URL` | 浏览器访问根地址（无末尾 `/`），用于邮件验证链接等 | `http://localhost:8080` |
| `DATABASE_PATH` | SQLite 文件路径 | `./data/app.db` |
| `UPLOAD_DIR` | 上传文件目录 | `./uploads` |
| `MAX_UPLOAD_MB` | 单文件上传上限（MB） | `32` |
| `CONTACT_EMAIL` | 首页展示的联系邮箱（默认静态） | `1495401356@qq.com` |
| `SITE_INTRO` | 首页「关于本站」文案 | 见 `config.Load` 默认 |

更多变量（`ADMIN_EMAILS`、SMTP、Docker 下的 `DEPLOY_PORT`）见根目录 **`.env.example`** 与 **`.env.deploy.example`**。

## 页面访问（服务端）

未登录访问 **`/chat`** 时，若无有效 `auth_token` Cookie，将 **302** 至 `/login?next=…`。  
**`/profile`、`/write`** 由前端路由跳转登录。  
**公开页面**：`/`、`/login`、`/register`、`/p/:id`（文章只读）。

## HTTP API 摘要

**公开**

- `GET /api/site` — `site_intro`、`contact_email`、`site_name`
- `POST /api/register` — 注册（JSON：`username`, `email`, `password`），并 `Set-Cookie`
- `POST /api/login` — 登录（JSON：`email`, `password`），返回 `token` 并 `Set-Cookie`
- `GET /api/posts` — 已发布文章列表（`limit`、`offset`）
- `GET /api/posts/slug/:slug` — 按 slug 查询（仅已发布）
- `GET /api/posts/:id` — 按 ID；草稿仅所有者可查（可选 `Authorization: Bearer` 或 Cookie）

**需登录**（`Authorization: Bearer` **或** `auth_token` Cookie，建议 `fetch(..., { credentials: 'include' })`）

- `POST /api/logout` — 清除 Cookie
- `GET /api/me`
- `GET /api/users/search?q=` — 按用户名搜索（不含邮箱）
- `GET /api/rooms`、`POST /api/rooms/dm`、`POST /api/rooms/group`
- `GET /api/rooms/:id/messages`、`POST /api/rooms/:id/messages`
- `POST /api/upload` — `multipart/form-data`，字段名 `file`
- `GET /api/my/posts`
- `POST /api/posts`、`PUT /api/posts/:id`、`DELETE /api/posts/:id`

**WebSocket**

- `GET /ws/chat?room_id=<ID>&token=<JWT>`（Cookie 可替代 query）；入站 `{"content":"..."}`；须为该房间成员。完整说明见 [`docs/chat-api.md`](docs/chat-api.md)。

静态与上传文件：

- 页面与样式：`/`、`/static/...`
- 已上传文件：`/uploads/<文件名>`（与 `/static/*` 分离，避免 Gin 路由冲突）

## 安全提示

- 生产环境请使用强 `JWT_SECRET`、**HTTPS**，并将 Cookie 设为 `Secure`。  
- 将 **`CONTACT_EMAIL`** 改为你的真实邮箱；勿在仓库中提交含密钥的 `.env`。  
- Markdown 渲染使用 DOMPurify；上传内容仍勿信任未消毒的 HTML。  
- **OpenAI API 密钥**仅服务端配置；见 [`docs/openai.md`](docs/openai.md)。

## OpenAI 相关文档

本仓库未内置大模型调用；若要在业务中接入 OpenAI API（例如文章摘要、聊天辅助），请参阅：

- **[docs/openai.md](docs/openai.md)** — 与官方文档对齐的要点、与本项目集成时的推荐模式（服务端代理、密钥管理）。

官方文档入口：[OpenAI Platform — Docs](https://platform.openai.com/docs/overview)。

## 许可证

按你的项目需要自行补充（示例代码未默认附带许可证）。
