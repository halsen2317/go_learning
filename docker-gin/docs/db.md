# 数据库设计文档

## 1 数据库概述

| 属性 | 值 |
|------|-----|
| 数据库名称 | `word_learning` |
| 数据库引擎 | InnoDB |
| 字符集 | `utf8mb4` |
| 排序规则 | `utf8mb4_unicode_ci` |
| 初始化方式 | `docs/init.sql` 挂载至 `docker-entrypoint-initdb.d/`，容器首次启动自动执行 |
| ORM 框架 | GORM（仅数据读写，**禁止 AutoMigrate 自动建表**） |

---

## 2 ER 关系

<img src="..\assests\表关系.png" alt="表关系" style="zoom: 50%;" />

**关系说明**：一个用户（`users`）可以拥有多条单词记录（`words`），通过 `words.user_id` 外键关联 `users.id`。删除用户时，其下所有单词记录级联删除（`ON DELETE CASCADE`）。

---

## 3 表设计

### 3.1 users 表

#### 建表语句

```sql
CREATE TABLE IF NOT EXISTS users (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(100) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

#### 字段明细

| 字段 | 数据类型 | 主键 | 外键 | 索引 | 约束 | 业务含义 |
|------|----------|------|------|------|------|----------|
| `id` | `BIGINT UNSIGNED` | 是 | — | PRIMARY | AUTO_INCREMENT | 用户唯一标识，自增主键 |
| `username` | `VARCHAR(100)` | — | — | UNIQUE | NOT NULL, UNIQUE | 登录用户名，全局唯一 |
| `password_hash` | `VARCHAR(255)` | — | — | — | NOT NULL | bcrypt 加密后的密码哈希值，不可逆 |
| `created_at` | `DATETIME` | — | — | — | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 账号注册时间 |

**设计要点**

- **密码不存明文**：使用 `golang.org/x/crypto/bcrypt` 进行 Hash，入库的 `password_hash` 为 `$2a$10$...` 格式，即使数据库泄露也无法还原原始密码。
- **username 唯一索引**：防止注册重名，同时加速登录时的用户名查找。
- **无 `updated_at`**：当前业务中用户信息暂无修改需求，保持表结构精简。

#### GORM Model 映射

```go
type User struct {
    ID           uint      `gorm:"primaryKey"`
    Username     string    `gorm:"uniqueIndex;not null;size:100"`
    PasswordHash string    `gorm:"not null;size:255"`
    CreatedAt    time.Time
}
```

---

### 3.2 words 表

#### 建表语句

```sql
CREATE TABLE IF NOT EXISTS words (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    word VARCHAR(255) NOT NULL,
    meaning TEXT NOT NULL,
    examples JSON NOT NULL,
    ai_provider VARCHAR(50) NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME NULL DEFAULT NULL,
    INDEX idx_user_id (user_id),
    INDEX idx_deleted_at (deleted_at),
    CONSTRAINT fk_words_user FOREIGN KEY (user_id)
        REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

#### 字段明细

| 字段 | 数据类型 | 主键 | 外键 | 索引 | 约束 | 业务含义 |
|------|----------|------|------|------|------|----------|
| `id` | `BIGINT UNSIGNED` | 是 | — | PRIMARY | AUTO_INCREMENT | 单词记录唯一标识 |
| `user_id` | `BIGINT UNSIGNED` | — | `users.id` | idx_user_id | NOT NULL | 所属用户 ID，关联 `users` 表 |
| `word` | `VARCHAR(255)` | — | — | — | NOT NULL | 查询的英文单词原文 |
| `meaning` | `TEXT` | — | — | — | NOT NULL | AI 生成的中文释义 |
| `examples` | `JSON` | — | — | — | NOT NULL | AI 生成的 3 条例句，以 JSON 数组格式存储 |
| `ai_provider` | `VARCHAR(50)` | — | — | — | NOT NULL | 数据来源，`deepseek` 或 `qwen` |
| `created_at` | `DATETIME` | — | — | — | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 单词保存时间 |
| `deleted_at` | `DATETIME` | — | — | idx_deleted_at | NULL, DEFAULT NULL | 软删除时间戳，非 NULL 表示已删除 |

#### 索引设计

| 索引名称 | 类型 | 字段 | 用途 |
|----------|------|------|------|
| PRIMARY | 主键 | `id` | 单条记录精确查找 |
| `idx_user_id` | 普通索引 | `user_id` | 查询某用户的所有单词（高频操作） |
| `idx_deleted_at` | 普通索引 | `deleted_at` | GORM 默认查询条件附加 `deleted_at IS NULL`，索引加速过滤 |

#### 外键设计

| 约束名称 | 子表字段 | 父表字段 | 删除规则 | 说明 |
|----------|----------|----------|----------|------|
| `fk_words_user` | `user_id` | `users.id` | ON DELETE CASCADE | 删除用户时自动删除其所有单词记录 |

**设计要点**

- **JSON 类型存储例句**：MySQL 8.0 原生支持 JSON 类型，例句数组 `["s1", "s2", "s3"]` 以 JSON 格式存储，GORM 读写时通过 `json.Marshal/Unmarshal` 转换。
- **软删除机制**：`deleted_at` 默认为 `NULL`，执行删除操作时设为当前时间。GORM 查询自动附加 `WHERE deleted_at IS NULL`，且支持 `Unscoped()` 查询包含已删除记录。
- **TEXT 类型存储释义**：中文释义长度不可控（可能较长），使用 `TEXT` 而非 `VARCHAR` 避免截断。
- **ai_provider 记录来源**：存储 `deepseek` 或 `qwen`，便于后续统计分析各 AI 使用情况。
- **无 `updated_at`**：单词保存后不支持修改，保持表结构精简。

#### GORM Model 映射

```go
type Word struct {
    ID         uint       `gorm:"primaryKey"`
    UserID     uint       `gorm:"index;not null"`
    Word       string     `gorm:"not null;size:255"`
    Meaning    string     `gorm:"not null;type:text"`
    Examples   string     `gorm:"not null;type:json"`
    AIProvider string     `gorm:"column:ai_provider;not null;size:50"`
    CreatedAt  time.Time
    DeletedAt  *time.Time `gorm:"index"`
}
```

注意 `AIProvider` 字段显式指定 `column:ai_provider`，因为 GORM 默认命名策略会将 `AIProvider` 误拆为 `a_i_provider`（大写字母 `AI` 被当作两个单词），必须用 `column` tag 纠正。

---

## 4 数据库初始化流程

### 4.1 Docker 部署

```yaml
# docker-compose.yml
db:
  image: mysql:8.0
  environment:
    MYSQL_ROOT_PASSWORD: 123456
    MYSQL_DATABASE: word_learning
  volumes:
    - ./docs/init.sql:/docker-entrypoint-initdb.d/init.sql
```

MySQL 容器首次启动时自动按字母序执行 `/docker-entrypoint-initdb.d/` 下的 SQL 脚本。`init.sql` 包含：

1. `CREATE DATABASE IF NOT EXISTS word_learning` — 建库（已由 `MYSQL_DATABASE` 环境变量创建，此处兜底）
2. `USE word_learning` — 切换库
3. `CREATE TABLE IF NOT EXISTS users` — 建用户表
4. `CREATE TABLE IF NOT EXISTS words` — 建单词表

全部使用 `IF NOT EXISTS`，保证重复执行幂等。
