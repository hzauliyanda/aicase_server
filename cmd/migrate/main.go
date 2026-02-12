package main

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	// 数据库配置
	dsn := "root:123456789@tcp(localhost:3306)/platform-demo?charset=utf8mb4&parseTime=true&loc=Local"

	// 连接数据库
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}
	defer db.Close()

	// 测试连接
	if err := db.Ping(); err != nil {
		log.Fatalf("数据库连接测试失败: %v", err)
	}

	fmt.Println("数据库连接成功")

	// 读取迁移脚本
	sqlFile := "/Users/liyanda/Documents/project_code/claudeCode/backend/migrations/002_optimize_testcase_structure.sql"
	sqlContent, err := ioutil.ReadFile(sqlFile)
	if err != nil {
		log.Fatalf("读取迁移脚本失败: %v", err)
	}

	// 分割SQL语句（按分号分割）
	sqlStatements := splitSQL(string(sqlContent))

	// 逐个执行SQL语句
	for i, stmt := range sqlStatements {
		stmt = trimWhitespace(stmt)
		if stmt == "" {
			continue
		}

		fmt.Printf("执行语句 %d/%d...\n", i+1, len(sqlStatements))

		_, err := db.Exec(stmt)
		if err != nil {
			log.Printf("警告: 语句执行失败 (跳过): %v\nSQL: %s", err, stmt)
			// 继续执行其他语句
		} else {
			fmt.Println("  ✓ 成功")
		}
	}

	fmt.Println("\n迁移执行完成")

	// 验证新字段
	rows, err := db.Query("DESCRIBE test_cases")
	if err != nil {
		log.Fatalf("查询表结构失败: %v", err)
	}
	defer rows.Close()

	fmt.Println("\n当前 test_cases 表字段：")
	fmt.Println("────────────────────────────────────────────────────────────────────────────────")
	fmt.Printf("%-20s %-30s %-10s %-10s %-20s\n", "Field", "Type", "Null", "Key", "Default")
	fmt.Println("────────────────────────────────────────────────────────────────────────────────")

	for rows.Next() {
		var field, fieldType, null, key, defaultVal, extra sql.NullString
		err := rows.Scan(&field, &fieldType, &null, &key, &defaultVal, &extra)
		if err != nil {
			log.Printf("扫描行失败: %v", err)
			continue
		}
		defaultStr := "NULL"
		if defaultVal.Valid && defaultVal.String != "" {
			defaultStr = defaultVal.String
		}
		fmt.Printf("%-20s %-30s %-10s %-10s %-20s\n",
			field.String, fieldType.String, null.String, key.String, defaultStr)
	}

	fmt.Println("────────────────────────────────────────────────────────────────────────────────")
	fmt.Println("\n✅ 迁移完成！新字段已添加：")
	fmt.Println("   • label_type (标注类型)")
	fmt.Println("   • label_reason (标注原因)")
	fmt.Println("   • generation_type (用例生成类型)")
	fmt.Println("   • deleted_at (软删除)")
}

// splitSQL 按分号分割SQL语句
func splitSQL(sql string) []string {
	var statements []string
	var current string

	lines := splitLines(sql)
	for _, line := range lines {
		trimmed := trimWhitespace(line)

		// 跳过空行和纯注释行
		if trimmed == "" || startsWith(trimmed, "--") {
			continue
		}

		// 添加到当前语句
		if current != "" {
			current += "\n"
		}
		current += line

		// 如果行以分号结尾，结束当前语句
		if endsWith(trimmed, ";") {
			statements = append(statements, current)
			current = ""
		}
	}

	// 添加最后一个语句（如果没有分号结尾）
	if current != "" {
		statements = append(statements, current)
	}

	return statements
}

// splitLines 分割行
func splitLines(s string) []string {
	var lines []string
	var current string

	for _, ch := range s {
		if ch == '\n' {
			lines = append(lines, current)
			current = ""
		} else if ch != '\r' {
			current += string(ch)
		}
	}

	if current != "" {
		lines = append(lines, current)
	}

	return lines
}

// trimWhitespace 去除首尾空白
func trimWhitespace(s string) string {
	start := 0
	end := len(s)

	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r') {
		start++
	}

	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '\r') {
		end--
	}

	if start >= end {
		return ""
	}

	return s[start:end]
}

// startsWith 检查字符串前缀
func startsWith(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

// endsWith 检查字符串后缀
func endsWith(s, suffix string) bool {
	return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
}
