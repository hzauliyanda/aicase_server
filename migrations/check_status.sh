#!/bin/bash

# ========================================
# 迁移状态检查脚本
# 用于查看数据库迁移状态
# ========================================

DB_HOST="localhost"
DB_PORT="3306"
DB_USER="root"
DB_PASS="123456789"
DB_NAME="platform-demo"

echo -e "\n======================================"
echo "数据库迁移状态检查"
echo -e "======================================\n"

# 检查schema_migrations表是否存在
MIGRATION_TABLE_EXISTS=$(mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASS" -N -e "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='$DB_NAME' AND table_name='schema_migrations'" 2>/dev/null)

if [ "$MIGRATION_TABLE_EXISTS" -eq "0" ]; then
    echo "⚠️  迁移跟踪表不存在，请先执行: mysql -u root -p $DB_NAME < migrations/000_create_migration_table.sql"
    echo ""

    echo "当前数据库表状态:"
    mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASS" -D "$DB_NAME" -e "SHOW TABLES" 2>/dev/null | tail -n +2
    exit 0
fi

echo "✅ 迁移跟踪表存在"
echo ""

# 显示已执行的迁移
echo "已执行的迁移:"
mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASS" -D "$DB_NAME" -e "SELECT version, DATE_FORMAT(applied_at, '%Y-%m-%d %H:%i:%s') as applied_at, description FROM schema_migrations ORDER BY version" 2>/dev/null
echo ""

# 检查每个迁移文件是否已执行
echo "迁移文件状态:"
for file in 001_init.sql 002_optimize_testcase_structure.sql 003_cleanup_case_labels.sql; do
    version=$(echo $file | cut -d'_' -f1)

    # 提取描述
    case $version in
        001) desc="初始化数据库" ;;
        002) desc="优化测试用例结构" ;;
        003) desc="清理case_labels表" ;;
    esac

    # 检查是否已执行
    EXECUTED=$(mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASS" -N -e "SELECT COUNT(*) FROM schema_migrations WHERE version='$version'" 2>/dev/null)

    if [ "$EXECUTED" -gt "0" ]; then
        echo -e "  ✅ $version - $desc"
    else
        echo -e "  ⭕  $version - $desc (未执行)"
    fi
done
echo ""

# 检查核心表结构
echo "数据库表结构:"
echo "----------------"

# 检查test_cases表的新字段
NEW_FIELDS_COUNT=$(mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASS" -N -e "SELECT COUNT(*) FROM information_schema.columns WHERE table_schema='$DB_NAME' AND table_name='test_cases' AND column_name IN ('label_type', 'label_reason', 'generation_type', 'deleted_at')" 2>/dev/null)
echo -e "test_cases 新字段: ${GREEN}$NEW_FIELDS_COUNT${NC}/4"

# 检查case_labels表
CASE_LABELS_EXISTS=$(mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASS" -N -e "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='$DB_NAME' AND table_name='case_labels'" 2>/dev/null)
if [ "$CASE_LABELS_EXISTS" -eq "0" ]; then
    echo -e "case_labels 表: ${GREEN}✓ 已删除${NC}"
else
    echo -e "case_labels 表: ${YELLOW}⚠  仍然存在${NC}"
fi

# 核心表数量
CORE_TABLES_COUNT=$(mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASS" -N -e "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='$DB_NAME' AND table_name IN ('requirements', 'test_points', 'test_cases', 'generation_tasks', 'export_tasks')" 2>/dev/null)
echo -e "核心表数量: ${GREEN}$CORE_TABLES_COUNT${NC}/5"
echo ""

echo -e "======================================"
echo "检查完成"
echo -e "======================================\n"
