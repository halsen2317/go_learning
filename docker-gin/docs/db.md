# 数据库设计文档

## 数据库

- 名称: `word_learning`
- 引擎: InnoDB
- 字符集: utf8mb4 / utf8mb4_unicode_ci

---

## users 表

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | BIGINT UNSIGNED | PK, AUTO_INCREMENT | 用户ID |
| username | VARCHAR(100) | NOT NULL, UNIQUE | 用户名 |
| password_hash | VARCHAR(255) | NOT NULL | bcrypt 加密后的密码 |
| created_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |

---

## words 表

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| id | BIGINT UNSIGNED | PK, AUTO_INCREMENT | 单词ID |
| user_id | BIGINT UNSIGNED | NOT NULL, FK → users.id | 所属用户 |
| word | VARCHAR(255) | NOT NULL | 单词 |
| meaning | TEXT | NOT NULL | 中文释义 |
| examples | JSON | NOT NULL | 例句数组 |
| ai_provider | VARCHAR(50) | NOT NULL | AI来源 (deepseek/qwen) |
| created_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| deleted_at | DATETIME | NULL, INDEX | 软删除时间 |

索引:
- `idx_user_id` ON (user_id)
- `idx_deleted_at` ON (deleted_at)

外键:
- `fk_words_user` FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
