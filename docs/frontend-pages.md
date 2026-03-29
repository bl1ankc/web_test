# 前端页面结构与交互说明

本文档描述基于现有 **REST API** 的多页面前端（纯 HTML/CSS/JS，无构建步骤），满足导航、个人主页、登录注册、Markdown 写作、附件上传与聊天等流程，**不修改后端业务逻辑**，仅新增静态资源与 Gin 页面路由。

---

## 1. 信息架构与路由

| 路由 | 文件 | 功能模块 |
|------|------|----------|
| `/` | `web/static/index.html` | 全局导航、英雄区、公开文章卡片网格（调用 `GET /api/posts`） |
| `/login` | `login.html` | 登录表单 → `POST /api/login`，成功写入 `localStorage.token` 并跳转 `?next` 或 `/profile` |
| `/register` | `register.html` | 注册 → `POST /api/register`，成功后进入个人主页 |
| `/profile` | `profile.html` | 需登录：`GET /api/me`、`GET /api/my/posts`；Tab：全部 / 已发布 / 草稿；删除 `DELETE /api/posts/:id` |
| `/write` | `write.html` | 需登录：双栏 Markdown 编辑与预览；`?id=` 时 `GET /api/posts/:id` 载入并 `PUT` 更新 |
| `/p/:id` | `post.html` | `GET /api/posts/:id`（草稿需本人 Bearer）；正文经 Markdown 渲染；所有者显示编辑链接 |
| `/chat` | `chat.html` | **需登录（服务端校验 Cookie）**；私聊/群聊列表 + `GET /api/rooms/:id/messages` + `GET /ws/chat?room_id=` |

静态资源：`/static/css/theme.css`、`/static/js/api.js`、`/static/js/nav.js`；用户上传文件由后端提供 `/uploads/...`。

**导航与登录态（`nav.js`）**

- 根据 `localStorage` 中的 JWT 显示「登录/注册」或「个人主页/退出」。  
- 带 `data-auth-dest="/路径"` 的链接在未登录时会变为 `/login?next=…`，避免未登录用户误进需登录页（与 `requireAuth` 互补）。  
- 窄屏下通过「☰」展开/收起主导航；点击页面空白处收起菜单。

**未知路径**

- 浏览器访问不存在的路径时，服务端返回 `404.html`（`GET`）；`/api/*` 仍返回 JSON `404`。

**登录前可访问的页面（服务端）**

- `/`、`/login`、`/register`、`/p/:id`（公开文章）。  
- **`/profile`、`/write`、`/chat`** 必须携带有效 **`auth_token` HttpOnly Cookie**（与登录接口同时下发），否则 **302 → `/login?next=…`**。  
- API 在 `Authorization` 与 Cookie 二选一（见 `internal/middleware/auth.go`）。

**首页关于本站**

- `GET /api/site` 返回 `site_intro` 与 `contact_email`（来自环境变量 `SITE_INTRO`、`CONTACT_EMAIL`），由 `index.html` 填充「关于本站」区块。

---

## 2. 视觉与布局原则

- **GitHub 取向**：深色背景（`#0d1117`）、清晰边框与层级、系统字体栈、强调链接与按钮的可聚焦样式（`:focus-visible`）。
- **Pixiv 取向**：卡片悬停轻微上浮与描边高亮、品牌渐变角标（柔和蓝粉），**不**引入重型插画资源，保持首屏轻量。
- **可访问性**：跳过导航链接、标题层级、`aria` 标签页（个人主页）、聊天区 `aria-live`、表单 `label` 与 `autocomplete` 属性。

---

## 3. 用户操作流程

### 3.1 新用户

1. 首页 →「注册」→ 填写用户名、邮箱、密码 → 成功后持有 JWT，进入 **个人主页**。  
2. 个人主页 →「写文章」→ 输入标题、正文（Markdown）、勾选是否发布 →「保存」→ `POST /api/posts` → 跳转 **文章页** `/p/{id}`。

### 3.2 登录用户

1. **首页**：若 `localStorage` 已有 token，显示「个人主页」，隐藏登录/注册。  
2. **个人主页**：按 Tab 筛选草稿与已发布；「编辑」→ `/write?id=`；「删除」需确认后调用 API。  
3. **写作页**：「上传附件」→ `POST /api/upload` → 成功后将返回的 `url` 插入编辑器（图片插入 `![](url)`，其他文件插入 Markdown 链接）。  
4. **聊天室**：连接 WebSocket 后广播 JSON 消息。

### 3.3 Markdown 与安全

- 写作侧使用 **marked** 解析、**DOMPurify** 消毒后写入预览与文章页，减轻 XSS 风险。  
- 后端仍存储原始 Markdown 字符串；**不要**在服务端未消毒的情况下信任第三方 HTML。

---

## 4. 前端模块说明

| 文件 | 职责 |
|------|------|
| `css/theme.css` | 设计令牌、布局、组件（导航、卡片、表单、编辑器分栏、Tab、聊天） |
| `js/api.js` | `AppAPI`：`getToken` / `setToken`、`api()` 自动带 Bearer、`uploadFile()`、`requireAuth()` |

---

## 5. 与后端约定（未变更部分）

- 认证、上传、博客 CRUD、WebSocket 协议与原有实现一致。  
- 文章「附件」以正文内 Markdown 链接/图片形式体现，**无需**新增数据库字段。

---

## 6. 离线 / 内网部署注意

- Markdown 与消毒库通过 **jsDelivr CDN** 加载；完全内网环境需改为自建静态路径或打包到 `web/static/vendor/`。
