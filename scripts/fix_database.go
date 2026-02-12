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

	fmt.Println("连接数据库成功")

	// 检查 test_case_id 列是否已存在
	var columnExists int
	db.Raw("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = 'platform-demo' AND table_name = 'test_cases' AND column_name = 'test_case_id'").Scan(&columnExists)

	if columnExists == 0 {
		// 删除所有测试用例数据
		result := db.Exec("DELETE FROM test_cases")
		fmt.Printf("删除了 %d 条 test_cases 记录\n", result.RowsAffected)

		// 添加新列
		db.Exec("ALTER TABLE test_cases ADD COLUMN test_case_id VARCHAR(100) UNIQUE COMMENT '测试用例ID'")
		db.Exec("ALTER TABLE test_cases ADD COLUMN test_type VARCHAR(50) DEFAULT '功能' COMMENT '测试类型'")
		db.Exec("ALTER TABLE test_cases ADD COLUMN module_name VARCHAR(200) COMMENT '所属模块'")
		db.Exec("ALTER TABLE test_cases ADD COLUMN sub_module_name VARCHAR(200) COMMENT '所属子模块'")
		db.Exec("ALTER TABLE test_cases ADD COLUMN module_path VARCHAR(500) COMMENT '完整模块路径'")
		db.Exec("ALTER TABLE test_cases ADD COLUMN test_data TEXT COMMENT '测试数据'")
		db.Exec("ALTER TABLE test_cases ADD COLUMN requirement_ref VARCHAR(500) COMMENT '关联需求引用'")
		fmt.Println("已添加 test_cases 表的新列")
	} else {
		fmt.Println("test_case_id 列已存在，跳过")
	}

	// 检查 test_points 表的 module_path 列
	var modulePathExists int
	db.Raw("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = 'platform-demo' AND table_name = 'test_points' AND column_name = 'module_path'").Scan(&modulePathExists)

	if modulePathExists == 0 {
		db.Exec("ALTER TABLE test_points ADD COLUMN module_path VARCHAR(500) COMMENT '模块路径'")
		db.Exec("ALTER TABLE test_points ADD COLUMN module_level INT DEFAULT 0 COMMENT '模块层级深度'")
		fmt.Println("已添加 test_points 表的新列")
	} else {
		fmt.Println("module_path 列已存在，跳过")
	}

	fmt.Println("数据库修复完成!")
}
