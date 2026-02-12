# 数据库迁移快速指南

## 快速开始

### 方式1: 使用一键迁移脚本（推荐）

```bash
cd /path/to/backend
./migrations/migrate_all.sh
```

### 方式2: 手动执行迁移

```bash
# 1. 备份数据库（可选但推荐）
mysqldump -u root -p platform-demo > backup.sql

# 2. 按顺序执行迁移脚本
mysql -u root -p platform-demo < migrations/001_init.sql
mysql -u root -p platform-demo < migrations/002_optimize_testcase_structure.sql
mysql -u root -p platform-demo < migrations/003_cleanup_case_labels.sql
```

## 迁移文件说明

| 文件 | 版本 | 说明 |
|------|------|------|
| 001_init.sql | 1.0.0 | 初始化数据库，创建5张核心表 |
| 002_optimize_testcase_structure.sql | 1.0.1 | 优化测试用例结构，添加标注和软删除字段 |
| 003_cleanup_case_labels.sql | 1.1.0 | 清理case_labels表 |

## 核心变更

### v1.0.1 (2026-02-06)
- ✅ 删除 `case_labels` 表
- ✅ 标注字段整合到 `test_cases` 表
  - `label_type` - 标注类型
  - `label_reason` - 标注原因
  - `generation_type` - AI/手动生成标识
  - `deleted_at` - 软删除支持

## 验证迁移

```sql
-- 检查核心表存在
SHOW TABLES LIKE '%test_%';
SHOW TABLES LIKE '%requirement%';

-- 检查新字段
DESC test_cases;

-- 验证case_labels已删除
SELECT COUNT(*) FROM information_schema.tables
WHERE table_name = 'case_labels';
-- 应该返回 0
```

## 故障排查

### 迁移失败
1. 检查数据库连接配置
2. 确认MySQL服务正在运行
3. 查看具体错误信息

### 字段冲突
如果提示字段已存在，说明迁移已执行过，可以忽略。

### 需要回滚
使用备份文件恢复：
```bash
mysql -u root -p platform-demo < backup_YYYYMMDD_HHMMSS.sql
```

## 相关文档

详细文档请查看: [README.md](migrations/README.md)
