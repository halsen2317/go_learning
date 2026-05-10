# 文件共享平台

一个基于 Docker 容器化部署的简易文件上传共享平台，采用前后端分离架构。

## 项目结构

```
file-share/
├── backend/           # Go + Gin + GORM 后端项目
│   ├── handlers/      # 处理函数
│   ├── models/        # 数据模型
│   ├── main.go        # 入口文件
│   ├── Dockerfile     # 后端 Dockerfile
│   └── go.mod         # Go 模块定义
├── frontend/          # 前端项目
│   ├── index.html     # 单页面应用
│   └── Dockerfile     # 前端 Dockerfile
├── mysql-data/        # MySQL 数据持久化目录
├── upload-files/      # 文件上传本地挂载目录
├── docker-compose.yml # Docker 编排文件
├── .gitignore
├── .dockerignore
└── README.md
```

## 技术栈

- **后端**: Go 1.21 + Gin + GORM + MySQL
- **前端**: HTML + CSS + JavaScript (原生)
- **容器化**: Docker + Docker Compose

## 数据库设计

### 数据库名称
`file_share_db`

### 建库 SQL

```sql
CREATE DATABASE IF NOT EXISTS file_share_db 
CHARACTER SET utf8mb4 
COLLATE utf8mb4_unicode_ci;
```

### 建表 SQL

```sql
USE file_share_db;

CREATE TABLE IF NOT EXISTS files (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '主键ID',
    file_name VARCHAR(255) NOT NULL COMMENT '原始文件名',
    stored_name VARCHAR(255) NOT NULL UNIQUE COMMENT '存储文件名(UUID)',
    file_path VARCHAR(500) NOT NULL COMMENT '文件存储路径',
    file_size BIGINT NOT NULL COMMENT '文件大小(字节)',
    file_type VARCHAR(100) COMMENT '文件MIME类型',
    upload_time DATETIME NOT NULL COMMENT '上传时间',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_upload_time (upload_time),
    INDEX idx_file_name (file_name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='文件信息表';
```

### 字段说明

| 字段名 | 类型 | 说明 |
|--------|------|------|
| id | BIGINT UNSIGNED | 主键ID，自增 |
| file_name | VARCHAR(255) | 原始文件名（用户上传时的文件名） |
| stored_name | VARCHAR(255) | 存储文件名（UUID+扩展名，唯一） |
| file_path | VARCHAR(500) | 文件在服务器上的完整存储路径 |
| file_size | BIGINT | 文件大小（字节） |
| file_type | VARCHAR(100) | 文件MIME类型 |
| upload_time | DATETIME | 文件上传时间 |
| created_at | DATETIME | 记录创建时间 |
| updated_at | DATETIME | 记录更新时间 |

## API 接口

### 1. 文件上传
- **URL**: `POST /api/file/upload`
- **Content-Type**: `multipart/form-data`
- **参数**: `file` (文件)
- **响应**:
```json
{
    "code": 200,
    "message": "文件上传成功",
    "data": {
        "id": 1,
        "file_name": "example.pdf",
        "stored_name": "550e8400-e29b-41d4-a716-446655440000.pdf",
        "file_size": 102400,
        "file_type": "application/pdf",
        "upload_time": "2024-01-01 12:00:00"
    }
}
```

### 2. 文件列表
- **URL**: `GET /api/file/list`
- **响应**:
```json
{
    "code": 200,
    "message": "获取文件列表成功",
    "data": [
        {
            "id": 1,
            "file_name": "example.pdf",
            "stored_name": "550e8400-e29b-41d4-a716-446655440000.pdf",
            "file_path": "/app/uploads/550e8400-e29b-41d4-a716-446655440000.pdf",
            "file_size": 102400,
            "file_size_str": "100.00 KB",
            "file_type": "application/pdf",
            "file_icon": "📄",
            "upload_time": "2024-01-01 12:00:00"
        }
    ]
}
```

### 3. 文件删除
- **URL**: `POST /api/file/delete`
- **Content-Type**: `application/json`
- **参数**:
```json
{
    "id": 1
}
```
- **响应**:
```json
{
    "code": 200,
    "message": "文件删除成功"
}
```

## 快速启动

### 前置条件
- Docker 已安装
- Docker Compose 已安装

### 启动步骤

1. **克隆项目（或进入项目目录）**
```bash
cd file-share
```

2. **启动所有服务**
```bash
docker-compose up -d --build
```

3. **查看服务状态**
```bash
docker-compose ps
```

4. **访问应用**
- 前端页面: http://localhost
- 后端 API: http://localhost:8080

### 停止服务

```bash
docker-compose down
```

### 查看日志

```bash
# 查看所有服务日志
docker-compose logs -f

# 查看特定服务日志
docker-compose logs -f backend
docker-compose logs -f mysql
```

## 手动执行建表 SQL

如果需要手动在 MySQL 中执行建表语句，可以通过以下方式：

### 方式一：进入 MySQL 容器

```bash
# 进入 MySQL 容器
docker exec -it file-share-mysql mysql -uroot -proot123

# 执行建库建表 SQL
CREATE DATABASE IF NOT EXISTS file_share_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE file_share_db;
CREATE TABLE IF NOT EXISTS files (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '主键ID',
    file_name VARCHAR(255) NOT NULL COMMENT '原始文件名',
    stored_name VARCHAR(255) NOT NULL UNIQUE COMMENT '存储文件名(UUID)',
    file_path VARCHAR(500) NOT NULL COMMENT '文件存储路径',
    file_size BIGINT NOT NULL COMMENT '文件大小(字节)',
    file_type VARCHAR(100) COMMENT '文件MIME类型',
    upload_time DATETIME NOT NULL COMMENT '上传时间',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_upload_time (upload_time),
    INDEX idx_file_name (file_name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='文件信息表';
```

### 方式二：使用 MySQL 客户端工具

使用 Navicat、MySQL Workbench 等工具连接到 MySQL：
- 主机: localhost
- 端口: 3306
- 用户名: root
- 密码: root123

然后执行上述 SQL 语句。

## 注意事项

1. **禁止使用 AutoMigrate**: 本项目严格遵守不使用 GORM 的 AutoMigrate 功能，所有表结构通过手动执行 SQL 创建。

2. **数据持久化**: 
   - MySQL 数据存储在 `./mysql-data` 目录
   - 上传的文件存储在 `./upload-files` 目录

3. **网络配置**: 所有容器在同一自定义网络 `file-share-network` 中，可以通过容器名互相访问。

4. **文件存储路径**: 
   - 容器内路径: `/app/uploads`
   - 宿主机路径: `./upload-files`

## 开发说明

### 本地开发后端

```bash
cd backend
go mod tidy
go run main.go
```

### 本地开发前端

直接用浏览器打开 `frontend/index.html` 文件，或使用任意静态文件服务器。

## 许可证

MIT License
