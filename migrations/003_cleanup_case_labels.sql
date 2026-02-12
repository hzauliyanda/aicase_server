-- ========================================
-- 迁移版本: 003
-- 说明: 清理 case_labels 表和相关代码
-- 执行时间: 2026-02-06
-- ========================================

-- 此迁移确认 case_labels 表已被删除
-- 标注功能已整合到 test_cases 表中

-- 删除 case_labels 表（如果存在）
DROP TABLE IF EXISTS case_labels;

-- 验证 test_cases 表包含标注字段
-- 如果这些字段不存在，会报错并需要先运行 002_optimize_testcase_structure.sql
SELECT
    label_type,
    label_reason,
    generation_type,
    deleted_at
FROM test_cases
LIMIT 1;

-- 更新迁移记录（可选，如果使用迁移版本表）
-- INSERT INTO schema_migrations (version, applied_at) VALUES ('003', NOW());
