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

	fmt.Println("=== 数据库状态检查 ===\n")

	// 检查需求表
	var requirementCount int64
	db.Raw("SELECT COUNT(*) FROM requirements").Scan(&requirementCount)
	fmt.Printf("需求数量: %d\n", requirementCount)

	// 检查测试点表
	var testPointCount int64
	db.Raw("SELECT COUNT(*) FROM test_points").Scan(&testPointCount)
	fmt.Printf("测试点数量: %d\n", testPointCount)

	// 检查测试用例表
	var testCaseCount int64
	db.Raw("SELECT COUNT(*) FROM test_cases").Scan(&testCaseCount)
	fmt.Printf("测试用例数量: %d\n", testCaseCount)

	// 检查有 test_case_id 的测试用例
	var validTestCaseCount int64
	db.Raw("SELECT COUNT(*) FROM test_cases WHERE test_case_id IS NOT NULL AND test_case_id != ''").Scan(&validTestCaseCount)
	fmt.Printf("有效 test_case_id 数量: %d\n", validTestCaseCount)

	// 显示测试用例的新字段结构
	if testCaseCount > 0 {
		fmt.Println("\n=== 最新测试用例示例 ===")
		type SampleCase struct {
			ID             uint
			TestCaseID     string
			Title          string
			TestType       string
			Priority       string
			ModuleName     string
			SubModuleName  string
			ModulePath     string
		}
		var samples []SampleCase
		db.Table("test_cases").
			Select("id, test_case_id, title, test_type, priority, module_name, sub_module_name, module_path").
			Where("test_case_id IS NOT NULL AND test_case_id != ''").
			Limit(3).
			Scan(&samples)

		for _, s := range samples {
			fmt.Printf("- ID: %d, test_case_id: %s, title: %s\n", s.ID, s.TestCaseID, s.Title)
			fmt.Printf("  类型: %s, 优先级: %s\n", s.TestType, s.Priority)
			fmt.Printf("  模块: %s/%s, 路径: %s\n", s.ModuleName, s.SubModuleName, s.ModulePath)
		}
	}

	fmt.Println("\n=== 检查完成 ===")
}
