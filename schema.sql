-- ========================================
-- 测试用例生成系统 - 数据库建表脚本
-- 生成时间: 2026-02-04
-- 数据库: MySQL 8.0+
-- ========================================

-- 1. 需求表 (requirements)
CREATE TABLE IF NOT EXISTS `requirements` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '需求ID',
    `title` VARCHAR(500) NOT NULL COMMENT '需求标题',
    `content` TEXT NOT NULL COMMENT '需求内容',
    `content_hash` VARCHAR(64) UNIQUE COMMENT '内容哈希，用于去重',
    `system_function_intro` TEXT COMMENT '系统功能介绍',
    `status` VARCHAR(50) DEFAULT 'pending' COMMENT '状态: pending/processing/completed/failed',
    `user_id` BIGINT UNSIGNED COMMENT '用户ID',
    `metadata` JSON COMMENT '元数据（JSON格式）',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX `idx_requirements_status` (`status`),
    INDEX `idx_requirements_user` (`user_id`),
    INDEX `idx_requirements_created` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='需求表';

-- 2. 测试点表 (test_points)
CREATE TABLE IF NOT EXISTS `test_points` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '测试点ID',
    `requirement_id` BIGINT UNSIGNED NOT NULL COMMENT '需求ID',
    `title` VARCHAR(500) NOT NULL COMMENT '测试点标题',
    `description` TEXT COMMENT '测试点描述',
    `priority` VARCHAR(20) DEFAULT 'medium' COMMENT '优先级: high/medium/low',
    `category` VARCHAR(100) COMMENT '测试分类',
    `module_path` VARCHAR(500) COMMENT '模块路径，如"策略中心/数据分析"',
    `module_level` INT DEFAULT 0 COMMENT '模块层级深度',
    `sort_order` INT DEFAULT 0 COMMENT '排序',
    `metadata` JSON COMMENT '元数据（JSON格式）',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX `idx_test_points_requirement` (`requirement_id`),
    INDEX `idx_test_points_priority` (`priority`),
    INDEX `idx_test_points_sort` (`sort_order`),
    FOREIGN KEY (`requirement_id`) REFERENCES `requirements`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='测试点表';

-- 3. 测试用例表 (test_cases)
CREATE TABLE IF NOT EXISTS `test_cases` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '用例ID',
    `test_point_id` BIGINT UNSIGNED COMMENT '测试点ID',
    `requirement_id` BIGINT UNSIGNED NOT NULL COMMENT '需求ID',
    `test_case_id` VARCHAR(100) NOT NULL COMMENT '测试用例标识，格式：模块_功能_001',
    `title` VARCHAR(500) NOT NULL COMMENT '测试用例名称',
    `module_name` VARCHAR(200) COMMENT '所属模块',
    `sub_module_name` VARCHAR(200) COMMENT '所属子模块',
    `test_type` VARCHAR(50) DEFAULT '功能' COMMENT '测试类型：功能/边界/异常/性能/集成',
    `priority` VARCHAR(20) DEFAULT '中' COMMENT '优先级：高/中/低',
    `preconditions` TEXT COMMENT '前置条件',
    `test_steps` TEXT NOT NULL COMMENT '测试步骤',
    `test_data` TEXT COMMENT '测试数据',
    `expected_result` TEXT NOT NULL COMMENT '预期结果',
    `requirement_ref` VARCHAR(500) COMMENT '关联需求',
    `label_type` VARCHAR(50) COMMENT '标注类型: accurate/hallucination/too_coarse/incomplete',
    `label_reason` TEXT COMMENT '标注原因',
    `generation_type` VARCHAR(20) DEFAULT 'ai' COMMENT '用例生成类型: ai/manual',
    `deleted_at` DATETIME COMMENT '删除时间（软删除）',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE INDEX `idx_test_case_id` (`test_case_id`),
    INDEX `idx_test_cases_requirement` (`requirement_id`),
    INDEX `idx_test_cases_test_point` (`test_point_id`),
    INDEX `idx_test_cases_type` (`test_type`),
    INDEX `idx_test_cases_priority` (`priority`),
    INDEX `idx_test_cases_module` (`module_name`),
    INDEX `idx_test_cases_generation_type` (`generation_type`),
    INDEX `idx_test_cases_deleted_at` (`deleted_at`),
    INDEX `idx_test_cases_label_type` (`label_type`),
    FOREIGN KEY (`test_point_id`) REFERENCES `test_points`(`id`) ON DELETE SET NULL,
    FOREIGN KEY (`requirement_id`) REFERENCES `requirements`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='测试用例表';

-- 4. 生成任务表 (generation_tasks)
CREATE TABLE IF NOT EXISTS `generation_tasks` (
    `id` VARCHAR(64) PRIMARY KEY COMMENT '任务ID',
    `requirement_id` BIGINT UNSIGNED NOT NULL COMMENT '需求ID',
    `task_type` VARCHAR(50) NOT NULL COMMENT '任务类型',
    `status` VARCHAR(50) DEFAULT 'pending' COMMENT '状态: pending/running/completed/failed',
    `ai_model` VARCHAR(100) COMMENT 'AI模型',
    `ai_prompt` TEXT COMMENT 'AI提示词',
    `ai_response` TEXT COMMENT 'AI响应',
    `tokens_used` INT COMMENT '使用的token数',
    `total_count` INT DEFAULT 0 COMMENT '总数量',
    `processed_count` INT DEFAULT 0 COMMENT '已处理数量',
    `error_message` TEXT COMMENT '错误信息',
    `retry_count` INT DEFAULT 0 COMMENT '重试次数',
    `started_at` DATETIME COMMENT '开始时间',
    `completed_at` DATETIME COMMENT '完成时间',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    INDEX `idx_generation_tasks_requirement` (`requirement_id`),
    INDEX `idx_generation_tasks_status` (`status`),
    INDEX `idx_generation_tasks_created` (`created_at`),
    FOREIGN KEY (`requirement_id`) REFERENCES `requirements`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='生成任务表';

-- 6. 导出任务表 (export_tasks)
CREATE TABLE IF NOT EXISTS `export_tasks` (
    `id` VARCHAR(64) PRIMARY KEY COMMENT '任务ID',
    `requirement_id` BIGINT UNSIGNED NOT NULL COMMENT '需求ID',
    `status` VARCHAR(50) DEFAULT 'pending' COMMENT '状态: pending/processing/completed/failed',
    `export_format` VARCHAR(20) DEFAULT 'excel' COMMENT '导出格式: excel/csv',
    `include_labels` BOOLEAN DEFAULT FALSE COMMENT '是否包含标注',
    `filter_status` VARCHAR(50) COMMENT '筛选状态',
    `export_options` JSON COMMENT '导出选项（JSON格式）',
    `file_path` VARCHAR(500) COMMENT '文件路径',
    `file_size` BIGINT COMMENT '文件大小',
    `file_url` VARCHAR(500) COMMENT '文件URL',
    `expires_at` DATETIME COMMENT '过期时间',
    `completed_at` DATETIME COMMENT '完成时间',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    INDEX `idx_export_tasks_requirement` (`requirement_id`),
    INDEX `idx_export_tasks_status` (`status`),
    INDEX `idx_export_tasks_expires` (`expires_at`),
    FOREIGN KEY (`requirement_id`) REFERENCES `requirements`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='导出任务表';

-- ========================================
-- 索引优化建议
-- ========================================

-- 如果数据量大，可以考虑添加以下复合索引：
-- ALTER TABLE test_cases ADD INDEX idx_req_type_prio (requirement_id, test_type, priority);
-- ALTER TABLE test_cases ADD INDEX idx_module_sub (module_name, sub_module_name);
-- ALTER TABLE case_labels ADD INDEX idx_type_created (label_type, created_at);

-- ========================================
-- 初始化数据（可选）
-- ========================================

-- 插入测试需求（示例）
-- INSERT INTO requirements (title, content, status) VALUES
-- ('用户登录功能', '用户可以通过用户名和密码登录系统...', 'pending'),
-- ('商品搜索功能', '用户可以搜索商品...', 'pending');

-- ========================================
-- 权限设置（根据实际情况调整）
-- ========================================

-- 创建数据库用户（如果需要）
-- CREATE USER IF NOT EXISTS 'testcase_user'@'%' IDENTIFIED BY 'your_password';
-- GRANT ALL PRIVILEGES ON testcase_generator.* TO 'testcase_user'@'%';
-- FLUSH PRIVILEGES;

-- ========================================
-- 数据库创建语句（如果还没有数据库）
-- ========================================

-- CREATE DATABASE IF NOT EXISTS testcase_generator
-- DEFAULT CHARACTER SET utf8mb4
-- DEFAULT COLLATE utf8mb4_unicode_ci
-- COMMENT '测试用例生成系统数据库';

-- USE testcase_generator;
