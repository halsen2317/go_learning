# API 接口文档

## 1 基础信息

| 环境 | 地址 | 跨域方案 |
|------|------|----------|
| 本地开发 | `http://localhost:3000/api` | Vite proxy → `127.0.0.1:8080` |
| Docker 部署 | `http://localhost/api` | Nginx proxy_pass → `backend:8080` |

**鉴权方式**: JWT Bearer Token。登录成功后前端将 Token 存入 `localStorage`，后续请求在 Header 中携带：

```
Authorization: Bearer <token>
```

Token 有效期 24 小时，过期后需重新登录。

---

## 2 统一响应格式

所有接口返回以下 JSON 结构：

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

| code | 含义 | 触发场景 |
|------|------|----------|
| 0 | 成功 | 正常返回 |
| 400 | 请求参数错误 | 缺少必填字段、字段格式错误 |
| 401 | 未授权 | Token 缺失、无效或已过期 |
| 500 | 服务器内部错误 | AI 调用失败、数据库异常 |

---

## 3 接口清单

共有 6 个接口：2 个公开（认证）、4 个需 JWT（单词业务）。

```text
POST   /api/register      公开  用户注册
POST   /api/login         公开  用户登录
POST   /api/word/query    鉴权  AI 查询单词
POST   /api/word/save     鉴权  保存单词到单词本
GET    /api/word/list      鉴权  获取单词本（分页）
DELETE /api/word/:id       鉴权  软删除单条单词记录
```

---

### 3.1 用户注册

#### 基本信息

| 项目 | 内容 |
|------|------|
| 路径 | `/api/register` |
| 方法 | `POST` |
| 鉴权 | 无（公开接口） |
| Content-Type | `application/json` |

#### 请求参数 (Body)

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| username | string | 是 | 用户名，全局唯一 |
| password | string | 是 | 密码，至少 6 位 |

#### 成功响应 `200`

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 1,
    "username": "alice"
  }
}
```

#### 失败响应

| code | message | 原因 |
|------|---------|------|
| 400 | `用户名和密码不能为空` | username 或 password 缺失 |
| 400 | `密码至少需要6位` | 密码长度不足 6 |
| 400 | `用户名已存在` | username 重复 |

---

### 3.2 用户登录

#### 基本信息

| 项目 | 内容 |
|------|------|
| 路径 | `/api/login` |
| 方法 | `POST` |
| 鉴权 | 无（公开接口） |
| Content-Type | `application/json` |

#### 请求参数 (Body)

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| username | string | 是 | 用户名 |
| password | string | 是 | 密码 |

#### 成功响应 `200`

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "id": 1,
    "username": "alice"
  }
}
```

#### 失败响应

| code | message | 原因 |
|------|---------|------|
| 400 | `用户名和密码不能为空` | username 或 password 缺失 |
| 401 | `用户名或密码错误` | 用户名不存在或密码不匹配 |

---

### 3.3 AI 查询单词

#### 基本信息

| 项目 | 内容 |
|------|------|
| 路径 | `/api/word/query` |
| 方法 | `POST` |
| 鉴权 | 需要 JWT（`Authorization: Bearer <token>`） |
| Content-Type | `application/json` |

#### 请求参数 (Body)

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| word | string | 是 | 要查询的英文单词 |
| ai_provider | string | 是 | AI 供应商，取值 `deepseek` 或 `qwen` |

#### 业务逻辑

1. 鉴权通过后，先查数据库：**当前用户是否已保存过这个单词**
2. 若已保存 → 直接从数据库读取，返回 `"saved": true`
3. 若未保存 → 调用对应 AI 接口获取释义和例句，返回 `"saved": false`，**不写数据库**

#### 成功响应 `200`

**首次查询（未保存过）：**

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "word": "abandon",
    "meaning": "放弃；抛弃；遗弃",
    "examples": [
      "He abandoned his plan to travel abroad.",
      "The dog was found abandoned on the street.",
      "She felt abandoned by her closest friends."
    ],
    "saved": false
  }
}
```

**再次查询（已保存过）：**

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "word": "abandon",
    "meaning": "放弃；抛弃；遗弃",
    "examples": [
      "He abandoned his plan to travel abroad.",
      "The dog was found abandoned on the street.",
      "She felt abandoned by her closest friends."
    ],
    "saved": true
  }
}
```

#### 失败响应

| code | message | 原因 |
|------|---------|------|
| 400 | `单词和AI来源不能为空` | word 或 ai_provider 缺失 |
| 401 | `未授权，请先登录` | Token 缺失 |
| 401 | `令牌无效或已过期，请重新登录` | Token 无效或过期 |
| 500 | `AI查询失败: ...` | AI 接口调用异常或返回数据无法解析 |

---

### 3.4 保存单词到单词本

#### 基本信息

| 项目 | 内容 |
|------|------|
| 路径 | `/api/word/save` |
| 方法 | `POST` |
| 鉴权 | 需要 JWT |
| Content-Type | `application/json` |

#### 请求参数 (Body)

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| word | string | 是 | 单词原文 |
| meaning | string | 是 | 中文释义 |
| examples | string[] | 是 | 例句数组，至少 1 条 |
| ai_provider | string | 是 | AI 来源，`deepseek` 或 `qwen` |

#### 成功响应 `200`

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 42,
    "word": "abandon",
    "meaning": "放弃；抛弃；遗弃",
    "examples": [
      "He abandoned his plan to travel abroad.",
      "The dog was found abandoned on the street.",
      "She felt abandoned by her closest friends."
    ],
    "ai_provider": "deepseek",
    "created_at": "2026-05-12T15:30:00+08:00"
  }
}
```

#### 失败响应

| code | message | 原因 |
|------|---------|------|
| 400 | `请求参数不完整` | 任一必填字段缺失 |
| 401 | `未授权，请先登录` | Token 缺失 |
| 401 | `令牌无效或已过期，请重新登录` | Token 无效或过期 |
| 500 | `单词和释义不能为空` | word 或 meaning 为空字符串 |

---

### 3.5 获取单词本列表（分页）

#### 基本信息

| 项目 | 内容 |
|------|------|
| 路径 | `/api/word/list` |
| 方法 | `GET` |
| 鉴权 | 需要 JWT |

#### 请求参数 (Query)

| 字段 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| page | int | 否 | 1 | 页码，从 1 开始 |
| page_size | int | 否 | 10 | 每页条数，范围 1–100 |

#### 成功响应 `200`

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "list": [
      {
        "id": 42,
        "user_id": 1,
        "word": "abandon",
        "meaning": "放弃；抛弃；遗弃",
        "examples": "[\"He abandoned his plan...\"]",
        "ai_provider": "deepseek",
        "created_at": "2026-05-12T15:30:00+08:00",
        "deleted_at": null
      },
      {
        "id": 41,
        "user_id": 1,
        "word": "meticulous",
        "meaning": "一丝不苟的",
        "examples": "[\"She is meticulous in her work.\"]",
        "ai_provider": "qwen",
        "created_at": "2026-05-12T14:20:00+08:00",
        "deleted_at": null
      }
    ],
    "total": 25,
    "page": 1,
    "page_size": 10
  }
}
```

#### 响应字段说明

| 字段 | 说明 |
|------|------|
| list | 单词数组，按 `created_at` 降序排列（最新在前） |
| total | 当前用户单词总数（不含已软删除的记录） |
| page | 当前页码 |
| page_size | 每页条数 |

#### 失败响应

| code | message | 原因 |
|------|---------|------|
| 401 | `未授权，请先登录` | Token 缺失 |
| 401 | `令牌无效或已过期，请重新登录` | Token 无效或过期 |
| 500 | 数据库错误信息 | 数据库查询异常 |

---

### 3.6 删除单词（软删除）

#### 基本信息

| 项目 | 内容 |
|------|------|
| 路径 | `/api/word/:id` |
| 方法 | `DELETE` |
| 鉴权 | 需要 JWT |
| 说明 | 软删除，设置 `deleted_at` 时间戳，不物理删除数据 |

#### 请求参数 (Path)

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | uint | 是 | 单词记录 ID，位于 URL 路径中 |

#### 成功响应 `200`

```json
{
  "code": 0,
  "message": "ok"
}
```

#### 失败响应

| code | message | 原因 |
|------|---------|------|
| 400 | `无效的ID` | 路径中的 id 不是合法数字 |
| 401 | `未授权，请先登录` | Token 缺失 |
| 401 | `令牌无效或已过期，请重新登录` | Token 无效或过期 |
| 500 | 数据库错误信息 | 数据库操作异常 |

## 4 前端 JWT 处理说明

### 4.1 存储

登录成功后，前端将 `token` 和 `username` 存入 `localStorage`：

```js
localStorage.setItem('token', res.data.token)
localStorage.setItem('username', res.data.username)
```

### 4.2 请求拦截器

所有 API 请求通过 axios 拦截器自动附带 Token：

```js
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})
```

### 4.2 401 处理

后台返回 401 时，拦截器自动清除 Token 并跳转登录页（仅在非登录/注册页面生效，避免登录失败时页面刷新）：

```js
if (err.response.status === 401) {
  const path = window.location.pathname
  if (path !== '/login' && path !== '/register') {
    localStorage.removeItem('token')
    window.location.href = '/login'
  }
}
```
