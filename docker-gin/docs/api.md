# API 接口文档

## 基础信息

- 开发环境: `http://localhost:3000/api`
- 生产环境: `http://localhost/api`
- 鉴权方式: JWT Bearer Token (Header: `Authorization: Bearer <token>`)

## 响应格式

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

| code | 说明 |
|------|------|
| 0    | 成功 |
| 400  | 请求参数错误 |
| 401  | 未授权 / Token 无效 |
| 500  | 服务器内部错误 |

---

## 1. 用户注册

**POST** `/api/register`

请求体:
```json
{
  "username": "testuser",
  "password": "123456"
}
```

响应:
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 1,
    "username": "testuser"
  }
}
```

---

## 2. 用户登录

**POST** `/api/login`

请求体:
```json
{
  "username": "testuser",
  "password": "123456"
}
```

响应:
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "token": "eyJhbGciOiJI...",
    "id": 1,
    "username": "testuser"
  }
}
```

---

## 3. 查询单词（需 JWT）

**POST** `/api/word/query`

请求体:
```json
{
  "word": "example",
  "ai_provider": "deepseek"
}
```

说明:
- `word`: 英文单词（必填）
- `ai_provider`: `deepseek` 或 `qwen`（必填）
- 如果用户已保存该单词，直接从数据库返回（`saved: true`）
- 如果未保存，调用 AI 接口获取并返回（`saved: false`），不写入数据库

响应:
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "word": "example",
    "meaning": "例子；实例",
    "examples": [
      "This is a good example.",
      "Can you give me an example?",
      "She set a good example for others."
    ],
    "saved": false
  }
}
```

---

## 4. 保存单词（需 JWT）

**POST** `/api/word/save`

请求体:
```json
{
  "word": "example",
  "meaning": "例子；实例",
  "examples": [
    "This is a good example.",
    "Can you give me an example?",
    "She set a good example for others."
  ],
  "ai_provider": "deepseek"
}
```

响应:
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 1,
    "word": "example",
    "meaning": "例子；实例",
    "examples": ["..."],
    "ai_provider": "deepseek",
    "created_at": "2026-05-11T21:00:00Z"
  }
}
```

---

## 5. 获取单词列表（需 JWT，分页）

**GET** `/api/word/list?page=1&page_size=10`

响应:
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "list": [...],
    "total": 25,
    "page": 1,
    "page_size": 10
  }
}
```

---

## 6. 删除单词（需 JWT，软删除）

**DELETE** `/api/word/:id`

响应:
```json
{
  "code": 0,
  "message": "ok"
}
```
