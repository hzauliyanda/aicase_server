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

	fmt.Println("=== 清理 test_cases 表的旧字段 ===\n")

	// 需要删除的字段
	dropFields := []string{
		"module_id",
		"module_path",
		"tags",
		"case_type",
		"complexity",
		"is_ai_generated",
		"ai_model",
		"confidence_score",
		"status",
		"created_by",
	}

	// 删除字段
	fmt.Println("删除不需要的字段:")
	for _, field := range dropFields {
		sql := fmt.Sprintf("ALTER TABLE test_cases DROP COLUMN %s", field)
		if err := db.Exec(sql).Error; err != nil {
			fmt.Printf("   ✗ %s: %s\n", field, err)
		} else {
			fmt.Printf("   ✓ %s\n", field)
		}
	}

	// 清空旧数据（因为字段结构已改变）
	fmt.Println("\n清空旧数据...")
	result := db.Exec("DELETE FROM test_cases")
	fmt.Printf("   ✓ 删除了 %d 条记录\n", result.RowsAffected)

	// 删除旧的索引（如果存在）
	fmt.Println("\n删除旧索引...")
	db.Exec("ALTER TABLE test_cases DROP INDEX IF EXISTS idx_test_cases_module")
	db.Exec("ALTER TABLE test_cases DROP INDEX IF EXISTS idx_test_cases_status")
	fmt.Println("   ✓ 删除旧索引")

	// 显示最终表结构
	fmt.Println("\n=== 最终 test_cases 表结构 ===")
	rows, _ := db.Raw("SHOW COLUMNS FROM test_cases").Rows()
	defer rows.Close()
	fmt.Println("字段名\t\t\t类型\t\t\t\t空值\t键\t\t默认值")
	fmt.Println("----------------------------------------------------------------------------------------")
	for rows.Next() {
		var Field, Type, Null, Key, Default, Extra string
		rows.Scan(&Field, &Type, &Null, &Key, &Default, &Extra)
		fmt.Printf("%-16s\t%-20s\t%-5s\t%-10s\t%s\n", Field, Type[:min(20, len(Type))], Null, Key, Default)
	}

	fmt.Println("\n=== 清理完成 ===")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
