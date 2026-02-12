-- 测试用例系统优化迁移
-- 为 test_cases 表添加新字段以支持简化的标注和手动创建功能

-- 添加新字段
ALTER TABLE test_cases
ADD COLUMN label_type VARCHAR(50) COMMENT '标注类型: accurate/hallucination/too_coarse/incomplete',
ADD COLUMN label_reason TEXT COMMENT '标注原因',
ADD COLUMN generation_type VARCHAR(20) DEFAULT 'ai' COMMENT '用例生成类型: ai/manual',
ADD COLUMN deleted_at DATETIME COMMENT '删除时间（软删除）';

-- 更新现有数据：所有现有用例都是AI生成的
UPDATE test_cases SET generation_type = 'ai' WHERE generation_type IS NULL OR generation_type = '';

-- 添加索引以提高查询性能
CREATE INDEX idx_test_cases_generation_type ON test_cases(generation_type);
CREATE INDEX idx_test_cases_deleted_at ON test_cases(deleted_at);
CREATE INDEX idx_test_cases_label_type ON test_cases(label_type);

-- 注意：case_labels 表已被删除，标注数据现在直接存储在 test_cases 表中

