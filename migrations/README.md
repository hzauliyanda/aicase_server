# 数据库迁移脚本

## 概述

本目录包含数据库迁移脚本，用于初始化和更新 `testcase_generator` 数据库的表结构。

## 迁移历史

### 003_cleanup_case_labels.sql
**版本**: 1.1.0
**执行时间**: 2026-02-06
**说明**: 清理 case_labels 表，标注功能已整合到 test_cases 表

**变更**:
- 删除 `case_labels` 表（如果存在）
- 确认标注字段已在 test_cases 表中

---

### 002_optimize_testcase_structure.sql
**版本**: 1.0.1
**执行时间**: 2026-02-06
**说明**: 优化测试用例表结构，简化标注设计

**变更**:
- 为 `test_cases` 表添加标注相关字段：
  - `label_type` VARCHAR(50) - 标注类型
  - `label_reason` TEXT - 标注原因
- 添加 `generation_type` 字段 - 区分AI生成和手动创建
- 添加 `deleted_at` 字段 - 支持软删除
- 更新现有数据：将所有现有用例标记为 AI 生成

**新增索引**:
- `idx_test_cases_generation_type` - 生成类型索引
- `idx_test_cases_deleted_at` - 软删除索引
- `idx_test_cases_label_type` - 标注类型索引

---

### 001_init.sql
**版本**: 1.0.0
**执行时间**: 2026-02-04
**说明**: 初始化数据库，创建所有核心表

**创建的表**:
1. `requirements` - 需求表
2. `test_points` - 测试点表
3. `test_cases` - 测试用例表
4. `generation_tasks` - 生成任务表
5. `export_tasks` - 导出任务表

## 数据库表结构

### 核心表

#### 1. requirements (需求表)
```sql
- id: 需求ID (主键)
- title: 需求标题
- content: 需求内容
- content_hash: 内容哈希（去重）
- system_function_intro: 系统功能介绍
- status: 状态 (pending/processing/completed/failed)
- user_id: 用户ID
- metadata: 元数据 (JSON)
- created_at, updated_at: 时间戳
```

#### 2. test_points (测试点表)
```sql
- id: 测试点ID (主键)
- requirement_id: 需求ID (外键)
- title: 测试点标题
- description: 测试点描述
- priority: 优先级 (high/medium/low)
- category: 测试分类
- module_path: 模块路径
- module_level: 模块层级深度
- sort_order: 排序
- metadata: 元数据 (JSON)
- created_at, updated_at: 时间戳
```

#### 3. test_cases (测试用例表)
```sql
- id: 用例ID (主键)
- test_point_id: 测试点ID (外键，可空)
- requirement_id: 需求ID (外键)
- test_case_id: 测试用例标识 (唯一)
- title: 测试用例名称
- module_name: 所属模块
- sub_module_name: 所属子模块
- test_type: 测试类型 (功能/性能/安全等)
- priority: 优先级 (高/中/低)
- preconditions: 前置条件
- test_steps: 测试步骤
- test_data: 测试数据
- expected_result: 预期结果
- requirement_ref: 关联需求
- label_type: 标注类型 ✨v1.0.1新增
- label_reason: 标注原因 ✨v1.0.1新增
- generation_type: 生成类型 (ai/manual) ✨v1.0.1新增
- deleted_at: 删除时间（软删除） ✨v1.0.1新增
- created_at, updated_at: 时间戳
```

**标注类型说明**:
- `accurate` - 准确
- `hallucination` - 幻觉
- `too_coarse` - 颗粒粗
- `incomplete` - 不完整

#### 4. generation_tasks (生成任务表)
```sql
- id: 任务ID (主键，字符串)
- requirement_id: 需求ID (外键)
- task_type: 任务类型
- status: 状态 (pending/running/completed/failed)
- ai_model: AI模型
- ai_prompt: AI提示词
- ai_response: AI响应
- tokens_used: 使用的Token数
- total_count: 总数
- processed_count: 已处理数
- error_message: 错误消息
- retry_count: 重试次数
- started_at: 开始时间
- completed_at: 完成时间
- created_at: 创建时间
```

#### 5. export_tasks (导出任务表)
```sql
- id: 任务ID (主键，字符串)
- requirement_id: 需求ID (外键)
- status: 状态 (pending/running/completed/failed)
- export_format: 导出格式
- file_path: 文件路径
- file_size: 文件大小
- file_url: 文件URL
- expires_at: 过期时间
- completed_at: 完成时间
- created_at: 创建时间
```

## 使用方法

### 新数据库初始化

按顺序执行所有迁移脚本：

```bash
# 方式1: 使用命令行
mysql -u root -p platform-demo < migrations/001_init.sql
mysql -u root -p platform-demo < migrations/002_optimize_testcase_structure.sql
mysql -u root -p platform-demo < migrations/003_cleanup_case_labels.sql

# 方式2: 登录MySQL后执行
mysql -u root -p platform-demo
source migrations/001_init.sql
source migrations/002_optimize_testcase_structure.sql
source migrations/003_cleanup_case_labels.sql
```

### 从旧版本升级

如果您已有旧的数据库结构（包含 case_labels 表），按以下步骤升级：

```bash
# 1. 备份数据库（重要！）
mysqldump -u root -p platform-demo > backup_$(date +%Y%m%d_%H%M%S).sql

# 2. 执行迁移脚本
mysql -u root -p platform-demo < migrations/002_optimize_testcase_structure.sql
mysql -u root -p platform-demo < migrations/003_cleanup_case_labels.sql

# 3. 验证迁移成功
mysql -u root -p platform-demo -e "SHOW TABLES"
# 应该看到 5 张核心表，没有 case_labels
```

### 使用 GORM 自动迁移（开发环境）

启动后端服务时，GORM 会自动根据代码中的模型定义更新表结构：

```go
// cmd/server/main.go
if err := database.AutoMigrate(db); err != nil {
    log.Fatalf("数据库迁移失败: %v", err)
}
```

**注意**: GORM AutoMigrate 只能添加新字段和索引，不能删除字段或表。

## 验证迁移结果

### 检查表结构

```sql
-- 查看所有表
SHOW TABLES;

-- 查看test_cases表结构
DESC test_cases;

-- 查看test_cases表的索引
SHOW INDEX FROM test_cases;

-- 验证标注字段存在
SELECT
    COLUMN_NAME,
    COLUMN_TYPE,
    IS_NULLABLE,
    COLUMN_DEFAULT,
    COLUMN_COMMENT
FROM INFORMATION_SCHEMA.COLUMNS
WHERE TABLE_SCHEMA = 'platform-demo'
  AND TABLE_NAME = 'test_cases'
  AND COLUMN_NAME IN ('label_type', 'label_reason', 'generation_type', 'deleted_at');
```

### 验证数据

```sql
-- 检查现有用例的生成类型
SELECT generation_type, COUNT(*) as count
FROM test_cases
GROUP BY generation_type;

-- 验证case_labels表不存在
SELECT COUNT(*)
FROM information_schema.tables
WHERE table_schema = 'platform-demo'
  AND table_name = 'case_labels';
-- 期望结果: 0
```

## 数据库配置

### 字符集设置
- **字符集**: `utf8mb4`
- **排序规则**: `utf8mb4_unicode_ci`
- **用途**: 支持中文、Emoji 等特殊字符

### 索引优化

主要索引：
- 所有外键字段都有索引
- 常用查询字段（status, priority, test_type, label_type）有索引
- test_case_id 有唯一索引
- generation_type, deleted_at 有索引（v1.0.1新增）

## 版本兼容性

| 版本 | 数据库要求 | 说明 |
|------|-----------|------|
| 1.0.0 | MySQL 5.7+ | 初始版本 |
| 1.0.1 | MySQL 5.7+ | 优化标注结构 |

## 常见问题

### Q: 为什么删除 case_labels 表？
A: 标注功能已简化，标注信息直接存储在 test_cases 表的 label_type 和 label_reason 字段中。这样设计更简单，查询更高效。

### Q: 软删除是如何实现的？
A: 使用 deleted_at 字段（DATETIME类型），当记录被删除时设置该字段为当前时间，而不是真正删除记录。GORM 会自动识别这个字段并实现软删除。

### Q: 如何区分AI生成和手动创建的用例？
A: 通过 generation_type 字段：
- `ai` - AI自动生成的用例
- `manual` - 用户手动创建的用例

### Q: 迁移脚本执行顺序错误怎么办？
A: 迁移脚本必须按版本号顺序执行（001 → 002 → 003）。如果顺序错误，可以手动恢复备份后重新执行。

### Q: 如何回滚迁移？
A: 目前不支持自动回滚。如需回滚：
1. 恢复之前的数据库备份
2. 或者手动执行逆向SQL语句

## 注意事项

1. **备份优先**: 执行迁移前务必备份数据库
2. **测试环境**: 先在测试环境验证迁移脚本
3. **停机维护**: 建议在低峰期执行迁移，避免影响用户
4. **数据验证**: 迁移后务必验证数据完整性
5. **代码同步**: 确保代码版本与数据库结构匹配

## 更新日志

| 日期 | 版本 | 说明 |
|------|------|------|
| 2026-02-04 | 1.0.0 | 初始版本，创建5张核心表 |
| 2026-02-06 | 1.0.1 | 优化标注结构，删除case_labels表 |
