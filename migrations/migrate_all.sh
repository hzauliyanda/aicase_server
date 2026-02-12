#!/bin/bash

# ========================================
# 测试用例生成系统 - 数据库迁移脚本
# 用途: 一键执行所有数据库迁移
# 日期: 2026-02-06
# ========================================

set -e  # 遇到错误立即退出

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 数据库配置
DB_HOST="localhost"
DB_PORT="3306"
DB_USER="root"
DB_PASS="123456789"
DB_NAME="platform-demo"

echo -e "${GREEN}======================================${NC}"
echo -e "${GREEN}测试用例生成系统 - 数据库迁移工具${NC}"
echo -e "${GREEN}======================================${NC}"
echo ""

# 检查MySQL连接
echo -e "${YELLOW}检查数据库连接...${NC}"
if ! mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASS" -e "SELECT 1" &>/dev/null; then
    echo -e "${RED}✗ 数据库连接失败，请检查配置${NC}"
    exit 1
fi
echo -e "${GREEN}✓ 数据库连接成功${NC}"
echo ""

# 获取当前时间作为备份文件名
BACKUP_FILE="backup_$(date +%Y%m%d_%H%M%S).sql"

# 询问是否备份
echo -e "${YELLOW}是否在执行迁移前备份数据库？${NC}"
echo -e "建议备份，以防迁移失败需要恢复"
read -p "输入 y 备份，其他键跳过: " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo -e "${YELLOW}正在备份数据库到 $BACKUP_FILE...${NC}"
    if mysqldump -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASS" "$DB_NAME" > "$BACKUP_FILE" 2>/dev/null; then
        echo -e "${GREEN}✓ 备份成功: $BACKUP_FILE${NC}"
    else
        echo -e "${RED}✗ 备份失败${NC}"
        exit 1
    fi
    echo ""
fi

# 显示迁移计划
echo -e "${GREEN}迁移计划：${NC}"
echo "  1. 001_init.sql - 初始化数据库（5张核心表）"
echo "  2. 002_optimize_testcase_structure.sql - 优化测试用例结构"
echo "  3. 003_cleanup_case_labels.sql - 清理case_labels表"
echo ""

# 询问是否继续
read -p "是否继续执行迁移？(y/n): " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo -e "${YELLOW}迁移已取消${NC}"
    exit 0
fi

echo ""
echo -e "${GREEN}开始执行迁移...${NC}"
echo ""

# 执行迁移001
echo -e "${YELLOW}[1/3] 执行 001_init.sql...${NC}"
if mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASS" "$DB_NAME" < migrations/001_init.sql 2>/dev/null; then
    echo -e "${GREEN}✓ 001_init.sql 执行成功${NC}"
else
    echo -e "${YELLOW}⚠ 001_init.sql 跳过（表可能已存在）${NC}"
fi
echo ""

# 执行迁移002
echo -e "${YELLOW}[2/3] 执行 002_optimize_testcase_structure.sql...${NC}"
if mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASS" "$DB_NAME" < migrations/002_optimize_testcase_structure.sql 2>/dev/null; then
    echo -e "${GREEN}✓ 002_optimize_testcase_structure.sql 执行成功${NC}"
else
    echo -e "${YELLOW}⚠ 002_optimize_testcase_structure.sql 跳过（字段可能已存在）${NC}"
fi
echo ""

# 执行迁移003
echo -e "${YELLOW}[3/3] 执行 003_cleanup_case_labels.sql...${NC}"
if mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASS" "$DB_NAME" < migrations/003_cleanup_case_labels.sql 2>/dev/null; then
    echo -e "${GREEN}✓ 003_cleanup_case_labels.sql 执行成功${NC}"
else
    echo -e "${YELLOW}⚠ 003_cleanup_case_labels.sql 跳过（表可能已删除）${NC}"
fi
echo ""

# 验证迁移结果
echo -e "${GREEN}======================================${NC}"
echo -e "${GREEN}验证迁移结果${NC}"
echo -e "${GREEN}======================================${NC}"
echo ""

# 检查表数量
TABLE_COUNT=$(mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASS" -N -e "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='$DB_NAME' AND table_name IN ('requirements', 'test_points', 'test_cases', 'generation_tasks', 'export_tasks')" 2>/dev/null)
echo -e "核心表数量: ${GREEN}$TABLE_COUNT / 5${NC}"

# 检查test_cases新字段
NEW_FIELDS=$(mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASS" -N -e "SELECT COUNT(*) FROM information_schema.columns WHERE table_schema='$DB_NAME' AND table_name='test_cases' AND column_name IN ('label_type', 'label_reason', 'generation_type', 'deleted_at')" 2>/dev/null)
echo -e "test_cases新字段: ${GREEN}$NEW_FIELDS / 4${NC}"

# 检查case_labels表是否存在
CASE_LABELS_EXISTS=$(mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASS" -N -e "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='$DB_NAME' AND table_name='case_labels'" 2>/dev/null)
if [ "$CASE_LABELS_EXISTS" -eq "0" ]; then
    echo -e "case_labels表: ${GREEN}✓ 已删除${NC}"
else
    echo -e "case_labels表: ${RED}✗ 仍然存在${NC}"
fi

echo ""
echo -e "${GREEN}======================================${NC}"
echo -e "${GREEN}迁移完成！${NC}"
echo -e "${GREEN}======================================${NC}"
echo ""

# 显示数据库状态
echo -e "${YELLOW}数据库表列表：${NC}"
mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASS" -D "$DB_NAME" -e "SHOW TABLES" 2>/dev/null | grep -E "requirements|test_points|test_cases|generation_tasks|export_tasks" || true
echo ""
