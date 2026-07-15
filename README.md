# Go Learning — Go 语言学习项目集

华中师范大学 卫昱君 2024114320

本仓库汇集了 Go 语言学习过程中完成的四个实践项目，涵盖前端开发、命令行工具、全栈 Web 应用和容器化部署等方向。

---

## 📁 项目列表

| 项目 | 目录 | 类型 | 技术栈 |
|------|------|------|--------|
| [灵犀 AI 对话助手](#1-lingxi--仿灵犀-ai-智能对话助手) | `lingxi/` | 前端 | HTML/CSS/JS + Node.js |
| [阶梯电价计算器](#2-billing--阶梯电价计算器) | `billing/` | Go CLI | Go 标准库 + 单元测试 |
| [AI 智能单词本](#3-docker-gin--ai-智能单词本) | `docker-gin/` | 全栈 | Vue3 + Go/Gin + GORM + Docker |
| [文件共享平台](#4-file-share--文件共享平台) | `file-share/` | 全栈 | Go/Gin + 原生 JS + Docker |

---

## 1. lingxi — 仿灵犀 AI 智能对话助手

基于阿里云百炼大模型的智能对话 Web 应用，支持多轮会话、流式响应和丰富的交互体验。

### 功能特性

- **多轮智能问答**：对话记录自动保存至 localStorage，刷新不丢失
- **流式响应**：SSE 流式输出 + 打字机效果，逐字呈现 AI 回复
- **思考模式**：可视化展示模型的推理思考过程
- **混合模型策略**：纯文本使用 `qwen-plus`，含图片时自动切换 `qwen3.5-plus` 多模态模型
- **Markdown 渲染**：完整支持标题、表格、代码块语法高亮 + 一键复制
- **图片上传**：支持上传图片并预览，图文结合提问
- **主题切换**：深色/浅色双主题，偏好自动持久化
- **浏览器导航**：支持前进/后退按钮，会话状态完整恢复
- **智能滚动**：AI 生成长内容时自动跟随，用户手动翻阅时暂停
- **键盘快捷键**：`Enter` 发送，`Shift + Enter` 换行

### 运行方式

直接浏览器打开 `lingxi/index.html`，或使用 Live Server。

---

## 2. billing — 阶梯电价计算器

Go 语言命令行程序，实现居民阶梯电价的计算与时段因子调整。

### 功能特性

- **三档阶梯计费**：采用剩余度数递减法，自动分段累加
- **峰谷时段调节**：将时间转换为分钟数精确比较，高峰 ×1.1，低谷 ×0.8
- **输入验证**：循环重试模式，非法输入不崩溃并给出提示
- **初始化信息**：`init()` 函数打印计费规则版本和系统时间
- **单元测试**：覆盖正常场景、边界值、异常输入

### 运行方式

```bash
cd billing
go run billing.go
```

### 单元测试

```bash
cd billing
go test -v
```

---

## 3. docker-gin — AI 智能单词本

前后端分离的全栈 Web 应用，接入 DeepSeek / 通义千问大模型，实现英文单词的 AI 释义查询和个人单词本管理。支持 Docker Compose 一键部署。

### 功能特性

- **用户认证**：注册/登录（bcrypt 密码加密 + JWT Token 鉴权，24h 有效期）
- **AI 单词查询**：输入英文单词 → AI 生成中文释义 + 3 条例句
- **双 AI 供应商**：支持 DeepSeek / 通义千问，前端下拉切换
- **已保存优先**：已保存过的单词直接返回历史记录，不重复调用 AI
- **单词本管理**：分页浏览（每页 6 条）、软删除、防越权校验
- **查询与保存分离**：查询不写库，确认后手动保存
- **AI 响应容错**：三层容错机制（Prompt 约束 + 去 markdown 包裹 + JSON 截断修复）
- **容器化部署**：多阶段 Docker 构建 + docker-compose 三服务编排（MySQL + Backend + Nginx）
- **健康检查**：MySQL `healthcheck` + `condition: service_healthy` 保证启动顺序
- **跨域方案**：开发环境 Vite proxy，生产环境 Nginx 反向代理，后端零 CORS 代码

### 技术栈

| 层级 | 技术 |
|------|------|
| 前端 | Vue3 + Vue Router + Pinia + Axios + Vite |
| 后端 | Go 1.25 + Gin + GORM + JWT |
| 数据库 | MySQL 8.0（InnoDB, utf8mb4） |
| AI | DeepSeek API + 通义千问 API（OpenAI 兼容协议） |
| 部署 | Docker + Docker Compose + Nginx |

### 快速启动

```bash
cd docker-gin
# 编辑 docker-compose.yml，填入 AI API Key
docker-compose up -d --build
# 浏览器打开 http://localhost
```

---

## 4. file-share — 文件共享平台

基于 Docker 容器化部署的简易文件上传共享平台，前后端分离架构。

### 功能特性

- **文件上传**：支持任意类型文件，UUID 重命名防止冲突
- **文件列表**：展示所有已上传文件，含文件图标、大小格式化
- **文件删除**：支持删除已上传文件
- **容器化部署**：docker-compose 三服务编排（MySQL + Backend + Nginx）
- **数据持久化**：MySQL 和上传文件均挂载到宿主机目录
- **手动建表**：严禁 AutoMigrate，所有表结构通过 SQL 手动创建

### API 接口

| 接口 | 方法 | 说明 |
|------|------|------|
| `/api/file/upload` | POST | 文件上传（multipart/form-data） |
| `/api/file/list` | GET | 文件列表 |
| `/api/file/delete` | POST | 文件删除 |

### 技术栈

| 层级 | 技术 |
|------|------|
| 前端 | HTML + CSS + JavaScript（原生） |
| 后端 | Go 1.21 + Gin + GORM |
| 数据库 | MySQL 8.0 |
| 部署 | Docker + Docker Compose + Nginx |

### 快速启动

```bash
cd file-share
docker-compose up -d --build
# 浏览器打开 http://localhost
```

---

## 🗂 学习轨迹

| 项目 | 对应阶段 | 核心知识点 |
|------|----------|------------|
| `lingxi` | Week01 | HTML/CSS/JS 基础、DOM 操作、异步请求、流式数据处理 |
| `billing` | Week04 | Go 基础语法、函数设计、输入输出、单元测试 |
| `docker-gin` | Week05 | Go Web 框架、数据库 ORM、JWT 认证、AI 接口集成、Docker 多服务编排 |
| `file-share` | Week07 | Go Web API、文件处理、Docker 容器化、前后端分离 |

---

## 📝 License

MIT
