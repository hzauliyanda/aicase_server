-- ========================================
-- 迁移版本跟踪表
-- 用于记录已执行的迁移
-- ========================================

CREATE TABLE IF NOT EXISTS schema_migrations (
    version VARCHAR(14) PRIMARY KEY COMMENT '迁移版本号',
    applied_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '执行时间',
    description TEXT COMMENT '迁移描述'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='迁移版本跟踪表';

-- 插入初始迁移记录（如果表是新创建的）
INSERT IGNORE INTO schema_migrations (version, description) VALUES
('001', '初始化数据库，创建5张核心表'),
('002', '优化测试用例表结构，添加标注和软删除字段'),
('003', '清理case_labels表');
