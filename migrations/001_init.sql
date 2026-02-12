-- ========================================
-- Migration 001: 初始化数据库表结构
-- 版本: 1.0.0
-- 创建时间: 2026-02-04
-- 说明: 创建测试用例生成系统的所有核心表
-- ========================================

-- 创建数据库（如果不存在）
CREATE DATABASE IF NOT EXISTS testcase_generator
DEFAULT CHARACTER SET utf8mb4
DEFAULT COLLATE utf8mb4_unicode_ci
COMMENT '测试用例生成系统数据库';

USE testcase_generator;

-- ========================================
-- 表 1: 需求表 (requirements)
-- ========================================
CREATE TABLE IF NOT EXISTS requirements (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '需求ID',
    title VARCHAR(500) NOT NULL COMMENT '需求标题',
    content TEXT NOT NULL COMMENT '需求内容',
    content_hash VARCHAR(64) UNIQUE COMMENT '内容哈希，用于去重',
    system_function_intro TEXT COMMENT '系统功能介绍',
    status VARCHAR(50) DEFAULT 'pending' COMMENT '状态: pending/processing/completed/failed',
    user_id BIGINT UNSIGNED COMMENT '用户ID',
    metadata JSON COMMENT '元数据（JSON格式）',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',

    INDEX idx_requirements_status (status),
    INDEX idx_requirements_user (user_id),
    INDEX idx_requirements_created (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='需求表';

-- ========================================
-- 表 2: 测试点表 (test_points)
-- ========================================
CREATE TABLE IF NOT EXISTS test_points (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '测试点ID',
    requirement_id BIGINT UNSIGNED NOT NULL COMMENT '需求ID',
    title VARCHAR(500) NOT NULL COMMENT '测试点标题',
    description TEXT COMMENT '测试点描述',
    priority VARCHAR(20) DEFAULT 'medium' COMMENT '优先级: high/medium/low',
    category VARCHAR(100) COMMENT '测试分类',
    module_path VARCHAR(500) COMMENT '模块路径，如"策略中心/数据分析"',
    module_level INT DEFAULT 0 COMMENT '模块层级深度',
    sort_order INT DEFAULT 0 COMMENT '排序',
    metadata JSON COMMENT '元数据（JSON格式）',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',

    INDEX idx_test_points_requirement (requirement_id),
    INDEX idx_test_points_priority (priority),
    INDEX idx_test_points_sort (sort_order),
    FOREIGN KEY (requirement_id) REFERENCES requirements(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='测试点表';

-- ========================================
-- 表 3: 测试用例表 (test_cases)
-- ========================================
CREATE TABLE IF NOT EXISTS test_cases (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '用例ID',
    test_point_id BIGINT UNSIGNED COMMENT '测试点ID',
    requirement_id BIGINT UNSIGNED NOT NULL COMMENT '需求ID',

    -- 测试用例标识
    test_case_id VARCHAR(100) NOT NULL COMMENT '测试用例标识，格式：模块_功能_001',

    -- 基本信息
    title VARCHAR(500) NOT NULL COMMENT '测试用例名称',
    module_name VARCHAR(200) COMMENT '所属模块',
    sub_module_name VARCHAR(200) COMMENT '所属子模块',
    test_type VARCHAR(50) DEFAULT '功能' COMMENT '测试类型：功能/边界/异常/性能/集成',
    priority VARCHAR(20) DEFAULT '中' COMMENT '优先级：高/中/低',

    -- 测试内容
    preconditions TEXT COMMENT '前置条件',
    test_steps TEXT NOT NULL COMMENT '测试步骤（多行文本，用换行符分隔）',
    test_data TEXT COMMENT '测试数据',
    expected_result TEXT NOT NULL COMMENT '预期结果',
    requirement_ref VARCHAR(500) COMMENT '关联需求',

    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',

    UNIQUE INDEX idx_test_case_id (test_case_id),
    INDEX idx_test_cases_requirement (requirement_id),
    INDEX idx_test_cases_test_point (test_point_id),
    INDEX idx_test_cases_type (test_type),
    INDEX idx_test_cases_priority (priority),
    INDEX idx_test_cases_module (module_name),
    FOREIGN KEY (test_point_id) REFERENCES test_points(id) ON DELETE SET NULL,
    FOREIGN KEY (requirement_id) REFERENCES requirements(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='测试用例表';

-- ========================================
-- 表 4: 生成任务表 (generation_tasks)
-- ========================================
CREATE TABLE IF NOT EXISTS generation_tasks (
    id VARCHAR(64) PRIMARY KEY COMMENT '任务ID',
    requirement_id BIGINT UNSIGNED NOT NULL COMMENT '需求ID',
    task_type VARCHAR(50) NOT NULL COMMENT '任务类型',
    status VARCHAR(50) DEFAULT 'pending' COMMENT '状态: pending/running/completed/failed',
    ai_model VARCHAR(100) COMMENT 'AI模型',
    ai_prompt TEXT COMMENT 'AI提示词',
    ai_response TEXT COMMENT 'AI响应',
    tokens_used INT COMMENT '使用的token数',
    total_count INT DEFAULT 0 COMMENT '总数量',
    processed_count INT DEFAULT 0 COMMENT '已处理数量',
    error_message TEXT COMMENT '错误信息',
    retry_count INT DEFAULT 0 COMMENT '重试次数',
    started_at DATETIME COMMENT '开始时间',
    completed_at DATETIME COMMENT '完成时间',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',

    INDEX idx_generation_tasks_requirement (requirement_id),
    INDEX idx_generation_tasks_status (status),
    INDEX idx_generation_tasks_created (created_at),
    FOREIGN KEY (requirement_id) REFERENCES requirements(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='生成任务表';

-- ========================================
-- 表 5: 导出任务表 (export_tasks)
-- ========================================
CREATE TABLE IF NOT EXISTS export_tasks (
    id VARCHAR(64) PRIMARY KEY COMMENT '任务ID',
    requirement_id BIGINT UNSIGNED NOT NULL COMMENT '需求ID',
    status VARCHAR(50) DEFAULT 'pending' COMMENT '状态: pending/processing/completed/failed',
    export_format VARCHAR(20) DEFAULT 'excel' COMMENT '导出格式: excel/csv',
    include_labels BOOLEAN DEFAULT FALSE COMMENT '是否包含标注',
    filter_status VARCHAR(50) COMMENT '筛选状态',
    export_options JSON COMMENT '导出选项（JSON格式）',
    file_path VARCHAR(500) COMMENT '文件路径',
    file_size BIGINT COMMENT '文件大小',
    file_url VARCHAR(500) COMMENT '文件URL',
    expires_at DATETIME COMMENT '过期时间',
    completed_at DATETIME COMMENT '完成时间',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',

    INDEX idx_export_tasks_requirement (requirement_id),
    INDEX idx_export_tasks_status (status),
    INDEX idx_export_tasks_expires (expires_at),
    FOREIGN KEY (requirement_id) REFERENCES requirements(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='导出任务表';

-- ========================================
-- 初始化完成
-- ========================================
SELECT 'Migration 001: 数据库表结构初始化完成' AS status;
SELECT COUNT(*) AS table_count FROM information_schema.tables WHERE table_schema = 'testcase_generator';
