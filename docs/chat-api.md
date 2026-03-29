# 聊天模块 API 说明（私聊 / 群聊 / 持久化）

所有需登录接口均支持 **`Authorization: Bearer <JWT>`** 或与登录接口同时下发的 **`auth_token` HttpOnly Cookie**（`credentials: 'include'`）。

---

## 数据模型

| 实体 | 说明 |
|------|------|
| `ChatRoom` | `type`: `direct`（一对一）或 `group`（群）；群有 `name` |
| `RoomMember` | `room_id` + `user_id` 成员关系 |
| `ChatMessage` | `room_id`、`user_id`、`content`、`created_at` |

私聊房间在两名用户之间 **唯一**：若已存在则复用。

---

## HTTP 接口

### `GET /api/site`（公开）

站点文案与联系邮箱（首页使用）。

**响应示例**

```json
{
  "site_name": "创作空间",
  "contact_email": "1495401356@qq.com",
  "site_intro": "…"
}
```

---

### `GET /api/users/search?q=`（需登录）

按用户名 **模糊** 搜索用户（用于发起私聊）。**不返回邮箱**，仅 `id` 与 `username`。

---

### `GET /api/rooms`（需登录）

当前用户加入的会话列表，按 `updated_at` 降序。

**响应** `rooms[]` 字段含：`id`、`type`、`title`（展示用：私聊为对方用户名，群为群名）、`name`、`updated_at`；私聊额外可能含 `peer_id`。

---

### `POST /api/rooms/dm`（需登录）

创建或返回与对方的私聊房间。

**请求体**

```json
{ "peer_id": 2 }
```

**响应** `room`：房间对象。

---

### `POST /api/rooms/group`（需登录）

创建群并拉入成员（**含创建者**）。

**请求体**

```json
{
  "name": "项目组",
  "member_ids": [2, 3]
}
```

---

### `GET /api/rooms/:id/messages`（需登录）

历史消息，**时间正序**返回。

| 查询参数 | 说明 |
|----------|------|
| `limit` | 默认 50，最大 200 |
| `before` | 仅取 `id < before` 的消息（分页） |

**响应** `messages[]`：含 `id`、`room_id`、`user_id`、`content`、`created_at`、`user`（含 `username`）。

---

### `POST /api/rooms/:id/messages`（需登录）

发送消息并写入数据库；同时向该房间 **WebSocket 订阅者** 推送（若在线）。

**请求体**

```json
{ "content": "文本内容" }
```

---

### `POST /api/logout`（需登录）

清除 `auth_token` Cookie；前端应同时清空 `localStorage` 中的 token。

---

## WebSocket

- **URL**：`GET /ws/chat?room_id=<房间ID>&token=<JWT>`（`token` 可省略若浏览器已带 Cookie）
- **入站**：文本帧，JSON：`{"content":"消息内容"}`
- **出站**：JSON，含 `id`、`room_id`、`user_id`、`username`、`content`、`created_at`

必须先为**该房间成员**，否则 `403`。

---

## 页面访问控制（服务端）

未携带有效 `auth_token` Cookie 时，浏览器访问 **`/profile`、`/write`、`/chat`** 会被 **302** 至 `/login?next=…`。  
公开页：**`/`、`/login`、`/register`、`/p/:id`** 及只读公开文章 API。
