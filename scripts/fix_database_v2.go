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

	// 检查有多少空 test_case_id 的记录
	var count int64
	db.Raw("SELECT COUNT(*) FROM test_cases WHERE test_case_id IS NULL OR test_case_id = ''").Scan(&count)
	fmt.Printf("发现 %d 条空 test_case_id 的记录\n", count)

	if count > 0 {
		// 删除空 test_case_id 的记录
		result := db.Exec("DELETE FROM test_cases WHERE test_case_id IS NULL OR test_case_id = ''")
		fmt.Printf("删除了 %d 条空记录\n", result.RowsAffected)
	}

	// 检查索引是否存在
	var indexExists int
	db.Raw("SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = 'platform-demo' AND table_name = 'test_cases' AND index_name = 'idx_test_case_id'").Scan(&indexExists)

	if indexExists == 0 {
		// 创建唯一索引
		db.Exec("CREATE UNIQUE INDEX idx_test_case_id ON test_cases(test_case_id)")
		fmt.Println("已创建唯一索引 idx_test_case_id")
	} else {
		// 删除旧索引并重新创建
		fmt.Println("索引已存在，删除并重新创建")
		db.Exec("DROP INDEX idx_test_case_id ON test_cases")
		db.Exec("CREATE UNIQUE INDEX idx_test_case_id ON test_cases(test_case_id)")
		fmt.Println("已重新创建唯一索引")
	}

	fmt.Println("数据库修复完成!")
}
