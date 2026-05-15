### 1 项目基本信息

卫昱君    华中师范大学    2024114320

### 2 开发任务索引

#### 2.1 数据库

- MySQL 数据库设计与 `init.sql` 初始化脚本
- 用户表设计（bcrypt 密码哈希 + username 唯一索引）
- 单词表设计（JSON 存储例句 + `deleted_at` 软删除 + 外键级联）
- `docs/db.md` 数据库详细设计文档

#### 2.2 后端

- Go + Gin 项目骨架搭建（config / model / repository / service / controller / routes 分层）
- 用户注册（参数校验 + 重名检查 + bcrypt 加密入库）
- 用户登录（密码验证 + JWT Token 签发，24h 有效期）
- JWT 鉴权中间件（公开路由与鉴权路由分离，`user_id` 注入 Context）
- 全部用户可见错误提示中文化

#### 2.3 AI 模块

- 统一 `Provider` 接口抽象（`QueryWord` + `Name`）
- OpenAI 兼容客户端，同时适配 DeepSeek 和通义千问（仅 baseURL / model 不同）
- AI 响应 JSON 解析 + markdown 代码块清理
- 截断容错（`max_tokens: 512` + `parseWithRepair` 自动修复缺失的 `}`、`]` 等）

#### 2.4 单词业务

- AI 查询单词（已保存 → 直接返回 DB；未保存 → 调 AI，**不写库**）
- 保存单词到单词本（绑定 `user_id` 入库）
- 单词列表分页查询（`created_at DESC`，每页 6 条）
- 单词软删除（`deleted_at` 时间戳，校验归属权）

#### 2.5 前端页面

- Vite + Vue3 + Vue Router 前端项目搭建
- 登录 / 注册页面（表单校验 + 行内错误提示，不刷新不丢输入）
- 单词查询页面（AI 供应商下拉选择 + Loading + 结果展示 + 保存按钮 + 已保存状态）
- 单词本页面（响应式 3 列网格 + 分页器 + Popconfirm 气泡确认删除）
- axios 请求/响应拦截器（自动附带 Token + 401 不在登录页刷新页面）
- Vue Router 路由守卫（未登录重定向 `/login`）
- 导航栏登录状态实时切换（`data` + `watch $route` 监听 localStorage 变化）
- Popconfirm 气泡确认框组件（退出登录确认 + 删除确认）

#### 2.6 跨域方案

- 开发环境：Vite `server.proxy`（`/api` → `127.0.0.1:8080`）
- 生产环境：Nginx `proxy_pass`（`/api/` → `backend:8080`） + SPA `try_files`

#### 2.7 容器化部署

- 后端多阶段 Dockerfile（`golang:1.25-alpine` → `alpine:3.19`）
- 前端多阶段 Dockerfile（`node:18-alpine` → `nginx:alpine`）
- 自定义 `nginx.conf`（静态资源缓存 + API 反向代理 + SPA 路由）
- `docker-compose.yml` 三服务编排（db + backend + frontend）
- MySQL `healthcheck` + `depends_on condition: service_healthy` 保证启动顺序
- `init.sql` 挂载到 `docker-entrypoint-initdb.d/` 自动建表
- 仅暴露 frontend 80 端口，backend 和 db 仅 Docker 内网可访问

#### 2.8 文档

- `README.md` 项目总体说明与运行指南
- `docs/api.md` 6 个接口详细文档（路径/参数/响应/错误码）
- `docs/db.md` 表结构/字段/索引/外键/设计要点
- `.gitignore` 与 `.dockerignore`

---

### 3 项目简介

本项目是一个**辅助英语学习的前后端分离 Web 应用**。用户注册登录后，输入英文单词并选择 AI 供应商（DeepSeek / 通义千问），后端调用对应 AI 接口生成精准的中文释义和 3 条例句。用户可将查询结果保存到个人单词本，支持分页浏览和软删除管理。

#### 3.1 技术栈

| 层级 | 技术 |
|------|------|
| 前端 | Vite + Vue3 + Vue Router + Axios |
| 后端 | Go 1.25 + Gin + GORM + JWT |
| 数据库 | MySQL 8.0（InnoDB, utf8mb4） |
| AI | DeepSeek API + 通义千问 API（OpenAI 兼容协议） |
| 部署 | Docker + Docker Compose + Nginx |

#### 3.2 系统架构

本项目采用**三层架构**（前端展示层 – 后端业务层 – 数据持久层），并通过 **Docker Compose** 进行容器化编排。用户通过浏览器访问 **Nginx 统一入口**，Nginx 伺服前端静态页面，同时将 API 请求反向代理至 Go 后端。后端负责处理**业务逻辑、JWT 认证、调用第三方 AI 接口**，并与 MySQL 数据库交互。所有服务运行在同一个自定义 Docker 网络中，彼此通过**容器名**通信。

<img src=".\assets\架构图.png" alt="架构图" style="zoom: 80%;" />

#### 3.3 跨域方案

##### 3.3.1 各环境实现

本项目完全不在后端处理 CORS（跨域资源共享），浏览器只与 80 端口通信，`/api/` 接口和静态资源完全同源，不需要任何 CORS 头。

- 后端代码零污染，无需维护 CORS 白名单
- 开发与生产行为一致（请求路径完全相同）
- 更安全：后端接口不直接暴露公网

| 环境         | 方案                | 代理目标                             | 原理                                          |
| :----------- | :------------------ | :----------------------------------- | :-------------------------------------------- |
| **开发环境** | Vite `server.proxy` | `/api` → `http://127.0.0.1:8080`     | Vite 开发服务器作为中间人，转发前端请求到后端 |
| **生产环境** | Nginx `proxy_pass`  | `/api/` → `http://backend:8080/api/` | Nginx 反向代理，统一入口转发 API 请求         |
| **后端**     | 零 CORS 代码        | 无任何 `cors.Allow()` 中间件         | 后端不处理任何跨域相关响应头                  |
##### 3.3.2 开发环境配置（vite.config.js）

`vite.config.js` 配置 `server.proxy`，将 `/api` 前缀的请求转发给后端。浏览器请求的是同源 3000 端口，不触发跨域：

```javascript
export default defineConfig({
  plugins: [vue()],
  server: {
    port: 3000,               // 前端开发服务器监听 3000 端口
    proxy: {
      '/api': {               // 拦截所有以 /api 开头的请求
        target: 'http://127.0.0.1:8080',  // 转发到后端 8080 端口
        changeOrigin: true,   // 修改请求头中的 origin 为目标地址
      },
    },
  },
})
```

**工作流程：**

1. 前端通过 Axios 发起 `http://localhost:3000/api/login` 请求
2. Vite 开发服务器检测到请求路径以 `/api` 开头
3. 服务器根据 proxy 配置，将请求**转发**到 `http://127.0.0.1:8080/api/login`
4. `changeOrigin: true` 会将请求头中的 `Origin` 字段修改为 `http://127.0.0.1:8080`
5. 后端处理请求并返回响应给 Vite 服务器
6. Vite 服务器将响应原样返回给浏览器
7. **浏览器认为请求始终是同源的**（3000 端口），不会触发 CORS 预检

##### 3.3.3 生产环境配置（nginx.conf）

Nginx 作为唯一外部入口（80 端口）。`/api/` 开头的请求通过 `proxy_pass` 转发给后端容器；其余请求由 `try_files` 回退到 SPA 入口 `index.html`：

```nginx
server {
    listen 80;
    server_name localhost;

    root /usr/share/nginx/html;   # 前端静态文件目录
    index index.html;

    # 静态资源缓存（30天强缓存）
    location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2|ttf)$ {
        expires 30d;
        add_header Cache-Control "public, immutable";
    }

    # API 反向代理
    location /api/ {
        proxy_pass http://backend:8080/api/;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    # SPA 路由支持
    location / {
        try_files $uri $uri/ /index.html;
    }
}
```

**工作流程：**

1. 用户访问 `http://localhost`（默认 80 端口）
2. 浏览器请求静态资源（HTML/CSS/JS），Nginx 从 `/usr/share/nginx/html` 目录返回
3. 用户点击登录，前端 Axios 发起 `http://localhost/api/login` 请求
4. Nginx 检测到请求路径以 `/api/` 开头，匹配到 `location /api/` 块
5. Nginx 将请求**反向代理**到内网容器 `http://backend:8080/api/login`
6. `proxy_set_header` 指令添加标准代理头，确保后端获取真实客户端信息：
   - `Host`: 原始请求的 Host 头
   - `X-Real-IP`: 客户端真实 IP
   - `X-Forwarded-For`: 代理链 IP 列表
   - `X-Forwarded-Proto`: 原始协议（http/https）
7. 后端处理请求，返回响应给 Nginx
8. Nginx 将响应返回给浏览器
9. **前后端同源**（都是 `localhost:80`），无跨域问题
10. SPA 路由支持：用户直接访问 `/query` 时，`try_files` 会回退到 `index.html`，由 Vue Router 接管路由。

---

### 4 运行指南

#### 4.1 前置依赖

本项目依赖分为两类：**运行环境依赖**（必须安装）和**项目内嵌依赖**（由 Docker 镜像或包管理器自动拉取，无需手动安装）。

##### 4.1.1 运行环境依赖（必须安装）

| 依赖 | 版本要求 | 用途 | 安装方式 |
|------|----------|------|----------|
| Docker Desktop | >= 20.10 | 容器运行时，内含 Docker Compose | [docker.com](https://www.docker.com/products/docker-desktop/) 下载 |
| Go（仅本地开发） | >= 1.23 | 本地编译运行后端 | [go.dev](https://go.dev/dl/) |
| Node.js（仅本地开发） | >= 18 | 本地运行 Vite 前端开发服务器 | [nodejs.org](https://nodejs.org/) |

> **Docker 部署模式**（`docker-compose up -d --build`）：只需安装 Docker Desktop，Go / Node.js / MySQL 均在容器内提供。
>
> **本地开发模式**（`go run .` + `npm run dev`）：需要本机安装 Go 和 Node.js，MySQL 通过 `docker-compose up -d db` 单独启动。
>
> **验证安装**：`docker --version`、`docker compose version` 输出版本号即 Docker 就绪。

##### 4.1.2 项目内嵌依赖（自动拉取，无需手动安装）

**后端 Go 依赖**（定义于 `backend/go.mod`，由 `go mod download` 自动安装）：

| 包 | 版本 | 用途 |
|----|------|------|
| `github.com/gin-gonic/gin` | v1.12.0 | HTTP Web 框架，路由与中间件 |
| `gorm.io/gorm` | v1.31.1 | ORM 框架，对象关系映射 |
| `gorm.io/driver/mysql` | v1.6.0 | GORM 的 MySQL 驱动 |
| `github.com/golang-jwt/jwt/v5` | v5.3.1 | JWT Token 签发与解析 |
| `golang.org/x/crypto` | v0.51.0 | bcrypt 密码哈希 |
| `github.com/joho/godotenv` | v1.5.1 | `.env` 环境变量文件加载 |

**前端依赖**（定义于 `frontend/package.json`，由 `npm install` 自动安装）：

| 包 | 版本 | 用途 |
|----|------|------|
| `vue` | ^3.4.0 | 前端 UI 框架 |
| `vue-router` | ^4.3.0 | SPA 路由 |
| `axios` | ^1.6.0 | HTTP 请求客户端 |
| `vite` | ^5.4.0 | 构建工具与开发服务器 |
| `@vitejs/plugin-vue` | ^5.0.0 | Vite 的 Vue3 插件 |

**Docker 基础镜像**（定义于 `Dockerfile`，构建时自动拉取）：

| 镜像 | 用途 |
|------|------|
| `golang:1.25-alpine` | 后端编译环境 |
| `alpine:3.19` | 后端运行环境 |
| `node:18-alpine` | 前端构建环境 |
| `nginx:alpine` | 前端 Web 服务器 + 反向代理 |
| `mysql:8.0` | 关系型数据库（由 `docker-compose.yml` 直接指定） |

**配置管理方式**：项目使用 `godotenv`（`github.com/joho/godotenv`）加载 `.env` 文件。Docker 部署时，环境变量由 `docker-compose.yml` 的 `environment` 字段注入，覆盖 `.env` 中的值。

#### 4.2 获取 AI API Key

本项目需要至少一个 AI 供应商的 API Key，推荐使用 DeepSeek。

**方式一：DeepSeek（推荐）**

1. 访问 [platform.deepseek.com](https://platform.deepseek.com) 注册并登录
2. 点击左侧「API Keys」→「创建 API Key」
3. 复制生成的 Key（格式 `sk-xxxxxxxx`）

**方式二：通义千问**

1. 访问 [阿里云百炼平台](https://bailian.console.aliyun.com) 登录
2. 进入「模型广场」→ 找到 `qwen-turbo` → 点击开通
3. 右上角头像 →「API Key」→ 创建并复制

#### 4.3 配置 API Key

编辑项目根目录下的 `docker-compose.yml`，`backend` 服务的 `environment` 部分：

```yaml
backend:
  environment:
    DB_HOST: db
    DB_PORT: 3306
    # ... 其他配置不变 ...
    DEEPSEEK_API_KEY: sk-你的deepseek-key   # ← 改为你的真实 Key
    QWEN_API_KEY: sk-你的千问-key           # ← 改为你的真实 Key，仅用 DeepSeek 可留空
```

> 两个 Key 至少填一个即可，前端下拉框会出现已填 Key 的供应商。

#### 4.4 启动项目（Docker 部署，生产模式）

在项目根目录（`docker-gin/`）下，打开终端执行：

```bash
docker-compose up -d --build
```

**命令说明**：
- `--build`：根据 `backend/Dockerfile` 和 `frontend/Dockerfile` 重新构建镜像
- `-d`：后台运行（detached mode），终端关闭后服务继续运行

**首次执行时会自动完成**：

| 步骤 | 具体操作 | 耗时（首次） |
|------|---------|-------------|
| 1 | 拉取基础镜像（golang、node、alpine、nginx、mysql） | 约 1-2 分钟 |
| 2 | 下载 Go 依赖 → 编译后端二进制文件 | 约 30 秒 |
| 3 | 下载 npm 依赖 → Vite 构建前端静态文件 | 约 20 秒 |
| 4 | 构建 Nginx 镜像（替换自定义 nginx.conf） | 约 5 秒 |
| 5 | 启动 MySQL 容器→ 自动执行 `docs/init.sql` 建库建表 | 约 10 秒 |
| 6 | 等待 MySQL 健康检查通过 → 启动后端 → 启动前端 | 约 20 秒 |

> 第二次执行时，Docker 构建缓存生效，镜像构建部分（步骤 2-4）通常只需几秒。

#### 4.5 验证启动结果

```bash
docker-compose ps
```

三个服务 Status 均为 `Up`（或 `healthy`）即为成功：

```
NAME              STATUS
word_db           healthy
word_backend      Up
word_frontend     Up
 ✔ backend                  Built                                                                                                     
 ✔ frontend                 Built                                                                                                     
 ✔ Container word_db        Healthy                                                                                                   
 ✔ Container word_backend   Running                                                                                                   
 ✔ Container word_frontend  Running                                                                                                  
```

#### 4.6 访问应用

浏览器打开：

```
http://localhost
```

> 端口 80 是 HTTP 默认端口，浏览器会自动省略，写 `http://localhost:80` 效果相同。

**首次使用流程**：

1. 打开 `http://localhost` → 自动跳转登录页 `/login`
2. 点击「注册」→ 输入用户名（全局唯一）和密码（至少 6 位）→ 提交
3. 注册成功后跳回登录页 → 输入账号密码 → 登录
4. 进入「单词查询」→ 输入英文单词（如 `abandon`）→ 选择 AI 供应商 → 点击「查询」
5. 等待 AI 返回释义和 3 条例句 → 点击「保存到单词本」
6. 切换到「我的单词本」→ 查看分页列表 → 可删除

**各页面路由**：

| 页面 | URL | 说明 |
|------|-----|------|
| 登录页 | `/login` | 输入用户名密码 |
| 注册页 | `/register` | 用户名全局唯一，密码 >= 6 位 |
| 单词查询 | `/query` | 核心功能：输入单词 + 选 AI → 查释义 → 保存 |
| 我的单词本 | `/words` | 3 列卡片 + 底部分页器 |

#### 4.7 停止与清理

```bash
# 停止所有服务（保留数据库数据）
docker-compose down

# 停止并删除数据库数据卷（下次启动将重新建表，数据清空）
docker-compose down -v
```

#### 4.8 本地开发模式（可选，不通过 Docker）

如果需要修改代码并调试，可以只让数据库在 Docker 里跑，前后端在本机跑：

```bash
# 第一步：仅启动 MySQL
docker-compose up -d db

# 第二步：启动后端（新终端）
cd backend
# 修改 .env 中 DB_HOST=127.0.0.1（因为后端在本机，数据库端口映射到了本机 3306）
go run .

# 第三步：启动前端（新终端）
cd frontend
npm install    # 首次执行
npm run dev    # 启动 Vite dev server，监听 localhost:3000

# 访问 http://localhost:3000
# Vite proxy 自动将 /api 请求代理到后端 8080 端口，无需额外配置
```

> 开发模式下，前端修改会自动热更新（HMR），后端修改需重启 `go run .`。

---

### 5 关键功能的实现思路

#### 5.1 JWT 用户认证

**Token 生成与解析**：

本项目采用**JWT（JSON Web Token）**实现无状态的用户认证，使用**HMAC-SHA256**签名算法，Token 有效期为 **24 小时**。

**认证流程设计**：

1. 用户登录成功后，后端生成包含用户 ID 和用户名的 Token 字符串返回给前端。
2. 前端将该 Token 存储在 localStorage 中，并在后续所有需要认证的请求中通过 `Authorization: Bearer <token>` 请求头发送给后端。
3. 后端通过鉴权中间件解析并验证 Token 的有效性，验证通过后将用户信息注入到请求上下文中，供后续业务逻辑使用。

```go
func GenerateToken(secret string, userID uint, username string) (string, error) {
    claims := Claims{
        UserID:   userID,
        Username: username,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(secret))
}
```

**JWT 鉴权中间件**：

- 从请求头提取 Token → 验证签名和有效期 → 解析出用户信息 → 存入 Gin 的 Context。
- 如果 Token 缺失、格式错误或已过期，中间件会直接返回 401 状态码并中断请求，不会进入后续的业务处理。

```go
// backend/middleware/auth.go
func Auth(cfg *config.Config) gin.HandlerFunc {
    return func(c *gin.Context) {
        auth := c.GetHeader("Authorization")
        if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
            utils.Error(c, 401, "未授权，请先登录")
            c.Abort()
            return
        }
        token := strings.TrimPrefix(auth, "Bearer ")
        claims, err := utils.ParseToken(cfg.JWTSecret, token)
        if err != nil {
            utils.Error(c, 401, "登录已过期，请重新登录")
            c.Abort()
            return
        }
        c.Set("user_id", claims.UserID)
        c.Set("username", claims.Username)
        c.Next()
    }
}
```

**路由分组**：

- 公开路由与鉴权路由分离
- 注册和登录接口属于公开路由，无需 Token 即可访问；
- 单词查询、保存、单词本管理等接口则需要通过 JWT 中间件的保护。

```go
// backend/routes/router.go
api := r.Group("/api")
{
    api.POST("/register", authCtr.Register)   // 公开
    api.POST("/login", authCtr.Login)         // 公开

    auth := api.Group("")
    auth.Use(middleware.Auth(cfg))            // 以下路由需 JWT
    {
        word := auth.Group("/word")
        {
            word.POST("/query", wordCtr.QueryWord)
            word.POST("/save", wordCtr.SaveWord)
            word.GET("/list", wordCtr.ListWords)
            word.DELETE("/:id", wordCtr.DeleteWord)
        }
    }
}
```

**前端 axios 拦截器**：

通过 Axios 请求拦截器，在每次请求发出前自动从 localStorage 读取 Token 并添加到请求头中。同时，响应拦截器会检测 401 状态码：

- 如果用户未登录或 Token 过期，且当前不在登录/注册页面，则自动清除过期的 Token 并跳转到登录页。

这里需要排除登录页和注册页本身，避免因这两个页面的请求触发 401 而形成无限重定向循环。

```js
// frontend/src/api/index.js
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (res) => res.data,
  (err) => {
    if (err.response && err.response.status === 401) {
      const path = window.location.pathname
      if (path !== '/login' && path !== '/register') {
        localStorage.removeItem('token')
        window.location.href = '/login'
      }
    }
    return Promise.reject(err)
  }
)
```

#### 5.2 AI 模块适配

采用**接口抽象 + 配置注入**的设计。DeepSeek 和通义千问都是 OpenAI 兼容 API，仅 `baseURL` / `model` / `apiKey` 不同，用同一个实现即可覆盖。

**统一接口设计**：

定义一个 `Provider` 接口，包含 `QueryWord` 方法（输入单词，返回释义和例句）和 `Name` 方法（返回供应商名称）。所有 AI 供应商都实现这个接口，上层业务逻辑只需要依赖接口，无需关心具体实现细节。

```go
// backend/ai/provider.go — 统一接口
type WordResult struct {
    Word     string   `json:"word"`
    Meaning  string   `json:"meaning"`
    Examples []string `json:"examples"`
}

type Provider interface {
    QueryWord(word string) (*WordResult, error)
    Name() string
}
```
**AI兼容协议复用：**

经过调研发现，DeepSeek 和通义千问都提供了与 OpenAI 兼容的 API 接口，仅 baseURL、model 名称和 apiKey 不同。因此，用一个 `OpenAIProvider` 结构体即可覆盖两个供应商，通过构造函数传入不同的配置参数来区分。这样避免了重复代码，也降低了后续接入其他兼容供应商的成本。

```go
// backend/ai/openai.go — OpenAI 兼容实现
type openAIProvider struct {
    name    string
    apiKey  string
    baseURL string
    model   string
    client  *http.Client
}

func NewOpenAIProvider(name, apiKey, baseURL, model string) Provider {
    return &openAIProvider{
        name:    name,
        apiKey:  apiKey,
        baseURL: strings.TrimRight(baseURL, "/"),
        model:   model,
        client:  &http.Client{Timeout: 30 * time.Second},
    }
}

func (p *openAIProvider) QueryWord(word string) (*WordResult, error) {
    // 1. 构建 System Prompt，严格约束输出格式
    // 2. POST {baseURL}/chat/completions，携带 MaxTokens: 512
    // 3. 解析响应 → cleanJSON（去 markdown 包裹） → parseWithRepair（兜底修复）
}
```
**服务注册与调度：**

在 `AIService` 中维护一个 `map[string]Provider`，根据配置文件中的 `API Key` 是否为空来**动态注册**可用的供应商。

前端下拉框只展示已配置 Key 的供应商。

- 当用户选择某个供应商时，`AIService` 从` map` 中取出对应的`Provider` 执行查询；
- 如果用户选择了未配置的供应商，系统会**自动回退**到 `DeepSeek`（或默认供应商）。

```go
// backend/service/ai_service.go — 注册 + 调度
func NewAIService(cfg *config.Config) *AIService {
    return &AIService{
        providers: map[string]ai.Provider{
            "deepseek": ai.NewOpenAIProvider("deepseek",
                cfg.DeepSeekAPIKey, cfg.DeepSeekBaseURL, cfg.DeepSeekModel),
            "qwen": ai.NewOpenAIProvider("qwen",
                cfg.QwenAPIKey, cfg.QwenBaseURL, cfg.QwenModel),
        },
    }
}

func (s *AIService) Query(providerName, word string) (*ai.WordResult, error) {
    p, ok := s.providers[providerName]
    if !ok {
        p = s.providers["deepseek"]   // 未知 provider 默认走 DeepSeek
    }
    return p.QueryWord(word)
}
```

**AI 响应容错**：

由于 AI 生成的 JSON 响应可能出现格式问题（如被 markdown 代码块包裹、被截断等），项目实现了**三层容错**：

- 通过 Prompt 严格要求只输出 JSON，不添加任何额外内容；
- 使用 `cleanJSON` 函数去除可能出现的 `json 和` 标记；
- 实现 `parseWithRepair` 函数，当标准 JSON 解析失败时，尝试多种**修补策略**（如补全缺失的大括号、中括号等）极大提高AI 响应的可用性。

Prompt 严格约束 + `cleanJSON` 去 markdown 包裹 + `parseWithRepair` 自动修补截断（最多 5 种修补策略）：

```go
func parseWithRepair(content string) (*WordResult, error) {
    var result WordResult
    if err := json.Unmarshal([]byte(content), &result); err == nil {
        return &result, nil
    }
    // 尝试补全常见截断：缺 }、缺 ]、缺 }] 等
    repairs := []string{
        content + "}",
        content + "]",
        content + "}]",
        content + `"]}`,
        content + `"}]}`,
    }
    for _, r := range repairs {
        var res WordResult
        if json.Unmarshal([]byte(r), &res) == nil {
            return &res, nil
        }
    }
    return nil, fmt.Errorf("unable to parse or repair JSON")
}
```

#### 5.3 单词查询的业务逻辑

核心流程需同时处理"已保存"和"未保存"两条路径，代码集中在 `WordService.QueryWord`：

用户输入单词并选择 AI 供应商后，后端首先查询当前用户的单词本中是否已保存过该单词。

- 如果已存在，直接从数据库返回释义和例句，不再调用 AI 接口。
- 如果未保存，则调用对应的 AI 供应商接口获取释义和例句，返回给前端，并且将 `saved` 字段设为 `false`

**查询与保存分离**：`/api/word/query` 接口只负责查询（可能来自数据库或 AI），不写入数据库。用户点击前端“保存”按钮后，才调用 `/api/word/save` 接口将数据写入 MySQL。

**前端交互逻辑**：前端根据响应中的 `saved` 字段决定“保存”按钮的状态。若 `saved` 为 `true`，按钮置灰并显示“已保存”；若为 `false`，按钮高亮可点击，点击后调用保存接口将单词永久保存到单词本。

```go
// backend/service/word_service.go
func (s *WordService) QueryWord(userID uint, word, provider string) (*ai.WordResult, bool, error) {
    // 第一步：查当前用户是否已保存过该单词
    saved, err := s.wordRepo.FindByUserAndWord(userID, word)
    if err == nil && saved != nil {
        // 已保存 → 直接从 DB 返回，不调 AI
        var examples []string
        json.Unmarshal([]byte(saved.Examples), &examples)
        return &ai.WordResult{
            Word: saved.Word, Meaning: saved.Meaning, Examples: examples,
        }, true, nil   // saved = true
    }

    // 第二步：未保存 → 调用 AI，返回结果但不写库
    result, err := s.aiSvc.Query(provider, word)
    if err != nil {
        return nil, false, err
    }
    return result, false, nil   // saved = false
}
```

```
查询阶段（/api/word/query）  vs  保存阶段（/api/word/save）
      ↓                                     ↓
  不写数据库                              写入 MySQL
   返回 saved: false                   绑定 user_id
   前端展示 + 保存按钮亮起               前端显示"已保存"
```

#### 5.4 软删除机制

**GORM 软删除实现**：项目采用 GORM 的软删除特性。表中 `deleted_at` 默认为 `NULL`，执行删除时 GORM 自动设为当前时间；查询时 GORM 默认附加 `WHERE deleted_at IS NULL`：

**防止越权删除**：软删除操作需要同时校验单词记录的 `id` 和 `user_id`。这样确保用户只能删除自己单词本中的单词，无法通过修改请求参数删除其他用户的记录

**数据库索引优化**：由于普通查询需要过滤 `deleted_at IS NOT NULL` 的记录，在 `init.sql` 建表时特别为 `deleted_at` 字段创建了**索引**。当单词表数据量较大时，该索引能显著提升查询效率。

```go
// backend/repository/word_repo.go
func (r *WordRepo) SoftDelete(id, userID uint) error {
    // 同时校验 id 和 user_id，防止越权删除
    return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Word{}).Error
}

func (r *WordRepo) FindByUserID(userID uint, page, pageSize int) ([]model.Word, int64, error) {
    var words []model.Word
    var total int64
    query := r.db.Model(&model.Word{}).Where("user_id = ?", userID)

    query.Count(&total)   // 自动过滤 deleted_at IS NOT NULL
    offset := (page - 1) * pageSize
    query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&words)

    return words, total, nil
}
```

```go
// backend/model/word.go — GORM 软删除关键字段
type Word struct {
    // ...
    DeletedAt  *time.Time `gorm:"index" json:"deleted_at"`   // NULL = 未删除
}
```

**同时校验 `id` 和 `user_id`**，防止用户 A 删除用户 B 的单词。`init.sql` 中配有 `idx_deleted_at` 索引确保过滤查询高效。

#### 5.5 Docker 启动顺序控制

Docker Compose 默认的 `depends_on` 只保证容器的启动顺序（MySQL 容器先于 backend 容器启动），但并不保证 MySQL 内部已准备好接受连接，更不保证 `init.sql` 建表脚本已执行完成。本项目使用 `healthcheck` + `condition: service_healthy` 解决：

**健康检查机制**：在 `docker-compose.yml` 中为 `db` 服务配置 `healthcheck` 来解决这个问题。健康检查使用 `mysqladmin ping` 命令，每隔 5 秒检测一次 MySQL 是否可连接，**连续成功 20 次**（即持续 100 秒健康）才将容器标记为 `healthy`。

**条件启动**：backend 服务的 `depends_on` 配置中添加 `condition: service_healthy`，表示只有当 `db` 服务达到 `healthy` 状态时才会启动 backend。这样就确保了 backend 启动时，MySQL 不仅进程已启动，`init.sql` 中的建表语句也已执行完成，后端代码可以立即正常访问数据库。

```yaml
# docker-compose.yml（关键片段）
services:
  db:
    image: mysql:8.0
    healthcheck:
      test: ["CMD", "mysqladmin", "ping", "-h", "localhost", "-uroot", "-p123456"]
      interval: 5s
      timeout: 5s
      retries: 20
    volumes:
      - ./docs/init.sql:/docker-entrypoint-initdb.d/init.sql

  backend:
    depends_on:
      db:
        condition: service_healthy    # 等 MySQL ping 通 + init.sql 执行完才启动
```

MySQL 容器启动后，Docker 每 5 秒执行一次 `mysqladmin ping`，连续 20 次成功才标记为 `healthy`，此时 `init.sql` 也已执行完毕，后端启动后直接可用。

---

### 6 遇到的问题

#### 6.1 保存到单词本出错

【问题描述】

保存到单词本时提示：

```text
Error 1054 (42S22): Unknown column 'a_iprovider' in 'field list'
```
【原因】

GORM 的默认命名策略将 `AIProvider` 拆分为 `A + I + Provider → a_i_provider`（少了分隔符），而不是预期的 `ai_provider`。这是因为 GORM 默认按照 "每个大写字母开头是一个新词" 的规则来翻译，连续大写字母 AI 被错误地解析了。

【解决方案】

添加 `column:ai_provider` 显式指定列名即可解决。

#### 6.2 前端导航栏状态同步
【问题描述】
前端页面顶栏右上角有导航按钮，状态切换不正常：

1. 未登录时，顶栏应显示：`登录 - 注册`
2. 登录成功后，顶栏应变为：`单词查询 - 我的单词本 - 退出登录`
3. 点击退出登录后，顶栏应恢复为：`登录 - 注册`

【实际现象】

- 登录成功后，顶栏没有立即变化，仍显示“登录 - 注册”，需要**手动刷新页面**后才显示正确的按钮组。
- 点击退出登录后，顶栏也没有立即变化，仍显示“单词查询 - 我的单词本 - 退出登录”，需要**手动刷新页面**后才恢复。

【原因】
`localStorage` 不是 Vue 的响应式数据源。`computed` 属性读到的是初始快照，后续 `localStorage.setItem/removeItem`不会触发 Vue 重新计算，所以顶栏不更新。

【解决方案】

把 `isLoggedIn` 改成 `data` + `watchroute`，每次路由跳转时重新检查，（登录跳 /query、退出跳 /login）时重新检查 token。
`logout()` 里立即设 `this.isLoggedIn = false` —— 在路由跳转前就切换状态，消隐延迟

```javascript
export default {
  name: 'App',
  data() {
    return {
      isLoggedIn: false,
    }
  },
  watch: {
    $route: {
      handler() {
        this.isLoggedIn = !!localStorage.getItem('token')
      },
      immediate: true,
    },
  },
  methods: {
    logout() {
      localStorage.removeItem('token')
      localStorage.removeItem('username')
      this.isLoggedIn = false
      this.$router.push('/login')
    },
  },
}
```

#### 6.3 调用模型偶发出错
【问题描述】
在某个用户还没有将abandoned加入单词本的情况下，会出现提示：

```text
AI查询失败: parse AI output: unexpected end of JSON input, content: {"word":"abandoned","meaning":"被遗弃的；放弃的；离弃的","examples":["The old house was abandoned after the family moved out.","He felt abandoned when his friends left him alone.","The dog was found abandoned in the park."]
```

多点几次查询后，又可以正常查询。

【原因】

- AI 响应被截断 — `chatRequest` 结构体没有 `MaxTokens` 字段，AI 可能用默认值导致输出被截断。需要添加 `max_tokens` 参数（建议 512）。
- 偶发性截断 — 即使加了 `max_tokens`，AI 仍有可能输出不完整的 `JSON（如 finish_reason: "length"`）。需要在 `cleanJSON` 中加容错修复：尝试自动补全缺失的 } 或 ]"。

两个问题：没有设置 `max_tokens` 导致 AI 输出可能被截断，且 `cleanJSON` 缺乏容错能力。
【解决方案】
`chatRequest` 结构体增加 `MaxTokens` 字段

```go
type chatRequest struct {
	Model     string    `json:"model"`
	Messages  []message `json:"messages"`
	MaxTokens int       `json:"max_tokens"`
}
```
请求中设置 `MaxTokens: 512`，确保有足够空间输出完整 JSON
```go
func (p *openAIProvider) QueryWord(word string) (*WordResult, error) {
	systemPrompt := `You are an English vocabulary learning assistant. The user will give you an English word. You must respond with ONLY valid JSON (no markdown code blocks, no extra text) in exactly this format:
{"word":"<the word>","meaning":"<Chinese definition>","examples":["<English sentence 1>","<English sentence 2>","<English sentence 3>"]}`

	reqBody := chatRequest{
		Model:     p.model,
		MaxTokens: 512,
		Messages: []message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: word},
		},
	}
```
新增 `parseWithRepair` 函数，解析失败时自动尝试修补常见截断（补 }、]、}] 等）。第一层防护：给足 token 配额。第二层兜底：万一仍被截断，自动尝试修复。
```go
	result, err := parseWithRepair(content)
	if err != nil {
		return nil, fmt.Errorf("parse AI output: %w, content: %s", err, content)
	}

	return result, nil
}

func parseWithRepair(content string) (*WordResult, error) {
	var result WordResult
	if err := json.Unmarshal([]byte(content), &result); err == nil {
		return &result, nil
	}

	repairs := []string{
		content + "}",
		content + "]",
		content + "}]",
		content + `"]}`,
		content + `"}]}`,
	}
	for _, r := range repairs {
		var res WordResult
		if json.Unmarshal([]byte(r), &res) == nil {
			return &res, nil
		}
	}

	return nil, fmt.Errorf("unable to parse or repair JSON")
}
```
