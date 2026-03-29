# OpenAI API 集成说明（与本项目配合）

本文档说明如何在 **服务端** 安全地使用 [OpenAI Platform API](https://platform.openai.com/docs/overview)，并与本仓库（Go + Gin）的常见模式衔接。权威内容以 **OpenAI 官方文档** 为准；下列链接均指向官方站点。

---

## 1. 官方文档入口

| 主题 | 链接 |
|------|------|
| 总览 | [API 文档概览](https://platform.openai.com/docs/overview) |
| 快速开始 | [Quickstart](https://platform.openai.com/docs/quickstart) |
| 模型列表与选型 | [Models](https://platform.openai.com/docs/models) |
| 文本生成指南 | [Text generation](https://platform.openai.com/docs/guides/text-generation) |
| Chat Completions（经典对话接口） | [Create chat completion](https://platform.openai.com/docs/api-reference/chat/create) |
| 认证方式 | [Authentication](https://platform.openai.com/docs/api-reference/authentication)（与 REST 示例中的 `Authorization` 头一致） |

> **模型名称、定价与能力会变更。** 选型前请在 [Models](https://platform.openai.com/docs/models) 与 [Pricing](https://platform.openai.com/docs/pricing) 核对当前信息。

根据官方 **Chat Completions** 参考说明：给定一组对话 **messages**，模型会返回一条回复（见 [Create chat completion](https://platform.openai.com/docs/api-reference/chat/create) 中的描述）。响应中的 `choices` 可包含 `finish_reason`（例如 `stop`、`length`、`tool_calls` 等），用于判断结束原因。

---

## 2. 认证与密钥

- API 请求使用 **HTTP Bearer** 方式携带密钥（详见官方 [Authentication](https://platform.openai.com/docs/api-reference/authentication)）。  
- **切勿**把 `OPENAI_API_KEY`（或项目密钥）写入前端页面、仓库或发给浏览器；应仅存在于服务器环境变量或密钥管理服务中。

本项目中若新增 OpenAI 调用，建议：

1. 在 `.env`（已加入 `.gitignore`）中配置 `OPENAI_API_KEY`，**不要**提交该文件。  
2. 仅在 **Gin 后端**（例如 `internal/handler` 或独立 `internal/openai` 包）发起对 `https://api.openai.com` 的请求。  
3. 前端（`web/static`）只调用 **你自己的** `/api/...` 接口，由后端代转 OpenAI。

---

## 3. Chat Completions 请求要点（HTTP）

官方 REST 形态为对 **Chat Completions** 端点的 **POST** 请求（路径以官方 [API Reference](https://platform.openai.com/docs/api-reference/chat/create) 为准；一般为 `v1/chat/completions`）。请求体通常包含：

- `model`：字符串，具体可选值见 [Models](https://platform.openai.com/docs/models)。  
- `messages`：对话消息数组（角色如 `system` / `user` / `assistant` 等，以官方字段说明为准）。

响应结构包含 `choices` 等字段；`finish_reason` 含义见参考文档中对 **ChatCompletion** 对象的说明（[同上](https://platform.openai.com/docs/api-reference/chat/create)）。

---

## 4. 与本项目集成的推荐架构

```
浏览器  →  POST /api/ai/...（JWT 可选，按业务定）  →  Gin Handler
                                                      ↓
                                            读取 OPENAI_API_KEY
                                                      ↓
                                            HTTPS 调用 api.openai.com
                                                      ↓
                                            将结果返回前端（JSON）
```

- **流式输出**：若使用 SSE/流式接口，需在 Gin 中正确设置 `Content-Type` 并转发流；具体参数以官方「流式」说明为准。  
- **速率与费用**：在服务端做简单限流与超时，避免接口被滥用导致账单风险。

---

## 5. 其他 API 产品线（按需查阅）

官方文档中还包含多种产品，与本仓库无直接绑定，可按需阅读：

| 产品 | 说明（摘自文档导航结构） |
|------|-------------------------|
| [Responses API](https://platform.openai.com/docs/guides/migrate-to-responses) | 面向有状态、多模态、工具调用等场景的较新统一接口（迁移与指南见官方页面）。 |
| [Realtime API](https://platform.openai.com/docs/guides/realtime) | 低延迟语音等场景。 |
| [Agents SDK](https://platform.openai.com/docs/guides/agents-sdk) | 构建多工具、可交接的智能体应用。 |

选型时请以当前业务需求与官方最新文档为准。

---

## 6. 在 Cursor / Codex 中查阅 OpenAI 文档

若在 IDE 中安装了 **OpenAI Developer Docs** MCP，可通过 MCP 检索与拉取文档片段，减少手工翻页。若尚未安装，可参考工具说明执行（例如使用官方提供的 MCP 接入方式），安装后重启客户端再检索。

安装后应 **优先使用 MCP 返回的当前文档内容**，与网页 [platform.openai.com/docs](https://platform.openai.com/docs) 交叉核对。

---

## 7. Go 客户端库（可选）

官方维护多种语言的 SDK，Go 用户可在 [Libraries](https://platform.openai.com/docs/libraries) 查看是否提供推荐的 Go 客户端或社区方案；亦可使用标准库 `net/http` 自行构造 JSON 请求，只要遵循同一认证与端点说明即可。

---

## 8. 小结

- 权威来源：[platform.openai.com/docs](https://platform.openai.com/docs) 与 [API Reference](https://platform.openai.com/api/reference)。  
- **密钥只在服务端**；通过本项目的 Gin API 代理调用 OpenAI。  
- 模型名、字段与流式行为以官方当前文档为准，集成前请再次查阅对应页面。
