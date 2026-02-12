package main

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// 连接数据库
	dsn := "root:123456789@tcp(localhost:3306)/platform-demo?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("连接数据库失败:", err)
	}

	fmt.Println("=== 开始执行数据库迁移 004 ===\n")

	// 1. 删除不需要的字段
	fmt.Println("1. 删除不需要的字段...")
	db.Exec("ALTER TABLE test_cases DROP COLUMN IF EXISTS module_path")
	db.Exec("ALTER TABLE test_cases DROP COLUMN IF EXISTS tags")
	fmt.Println("   ✓ 删除 module_path, tags")

	// 2. 修改字段注释
	fmt.Println("\n2. 更新字段注释...")
	sqlStatements := []string{
		"ALTER TABLE test_cases MODIFY COLUMN test_case_id VARCHAR(100) NOT NULL COMMENT '测试用例ID，格式：模块_功能_001'",
		"ALTER TABLE test_cases MODIFY COLUMN title VARCHAR(500) NOT NULL COMMENT '测试用例名称'",
		"ALTER TABLE test_cases MODIFY COLUMN module_name VARCHAR(200) COMMENT '所属模块'",
		"ALTER TABLE test_cases MODIFY COLUMN sub_module_name VARCHAR(200) COMMENT '所属子模块'",
		"ALTER TABLE test_cases MODIFY COLUMN test_type VARCHAR(50) DEFAULT '功能' COMMENT '测试类型：功能/边界/异常/性能/集成'",
		"ALTER TABLE test_cases MODIFY COLUMN priority VARCHAR(20) DEFAULT '中' COMMENT '优先级：高/中/低'",
		"ALTER TABLE test_cases MODIFY COLUMN preconditions TEXT COMMENT '前置条件'",
		"ALTER TABLE test_cases MODIFY COLUMN test_steps JSON NOT NULL COMMENT '测试步骤：[\"步骤1：...\", \"步骤2：...\"]'",
		"ALTER TABLE test_cases MODIFY COLUMN test_data TEXT COMMENT '测试数据'",
		"ALTER TABLE test_cases MODIFY COLUMN expected_result TEXT NOT NULL COMMENT '预期结果'",
		"ALTER TABLE test_cases MODIFY COLUMN requirement_ref VARCHAR(500) COMMENT '关联需求'",
	}

	for _, sql := range sqlStatements {
		if err := db.Exec(sql).Error; err != nil {
			fmt.Printf("   ✗ 执行失败: %s\n", err)
		} else {
			fmt.Printf("   ✓ %s\n", sql[:60]+"...")
		}
	}

	fmt.Println("\n=== 迁移 004 完成成功 ===")

	// 显示当前表结构
	fmt.Println("\n=== 当前 test_cases 表结构 ===")
	rows, _ := db.Raw("SHOW COLUMNS FROM test_cases").Rows()
	defer rows.Close()
	fmt.Println("字段名\t\t类型\t\t\t\t空值\t键\t\t默认值\t\t\t额外")
	fmt.Println("------------------------------------------------------------------------------------------------------------------------")
	for rows.Next() {
		var Field, Type, Null, Key, Default, Extra string
		rows.Scan(&Field, &Type, &Null, &Key, &Default, &Extra)
		fmt.Printf("%-15s\t%-20s\t%-5s\t%-10s\t%-15s\t%s\n", Field, Type, Null, Key, Default, Extra)
	}
}
