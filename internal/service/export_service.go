package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
	"testcase-generator/internal/model"
	"testcase-generator/internal/repository"
)

// ExportService 导出服务
type ExportService struct {
	testCaseRepo repository.TestCaseRepository
	reqRepo      repository.RequirementRepository
}

// NewExportService 创建导出服务
func NewExportService(
	testCaseRepo repository.TestCaseRepository,
	reqRepo repository.RequirementRepository,
) *ExportService {
	return &ExportService{
		testCaseRepo: testCaseRepo,
		reqRepo:      reqRepo,
	}
}

// ExportOptions 导出选项
type ExportOptions struct {
	Format        string   `form:"format"`         // excel, csv
	IncludeLabels bool     `form:"include_labels"` // 是否包含标注
	FilterStatus  string   `form:"filter_status"`  // 筛选状态
	LabelTypes    []string `form:"label_types"`    // 标注类型筛选
}

// ExportTestCases 导出测试用例
func (s *ExportService) ExportTestCases(ctx context.Context, reqID uint, opts ExportOptions) ([]byte, string, error) {
	// 获取需求信息
	requirement, err := s.reqRepo.GetByID(ctx, reqID)
	if err != nil {
		return nil, "", fmt.Errorf("获取需求失败: %w", err)
	}

	// 获取测试用例
	labelType := ""
	status := opts.FilterStatus

	// 如果有标注类型筛选，只取第一个
	if len(opts.LabelTypes) > 0 {
		labelType = opts.LabelTypes[0]
	}

	testCases, err := s.testCaseRepo.GetByRequirementID(ctx, reqID, labelType, status)
	if err != nil {
		return nil, "", fmt.Errorf("获取测试用例失败: %w", err)
	}

	// 生成 Excel 文件
	f := excelize.NewFile()
	sheetName := "Sheet1"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return nil, "", err
	}

	// 设置表头（14列）
	headers := []string{
		"模块一", "模块二", "模块三", "模块四", "模块五", "模块六",
		"用例名称", "优先级", "负责人", "前置条件", "用例步骤", "预期结果", "关联自动化用例", "备注",
	}

	for i, header := range headers {
		cell := string(rune('A'+i)) + "1"
		f.SetCellValue(sheetName, cell, header)
		// 设置表头样式
		style, _ := f.NewStyle(&excelize.Style{
			Font: &excelize.Font{Bold: true},
			Fill: excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
		})
		f.SetCellStyle(sheetName, cell, cell, style)
	}

	// 填充数据
	for i, tc := range testCases {
		row := i + 2

		// 解析模块路径（按"/"拆分）
		modulePath := parseModulePath(tc.ModuleName, tc.SubModuleName)

		// 填充6个模块列
		for m := 0; m < 6; m++ {
			col := columnName(m)
			cell := col + strconv.Itoa(row)
			if m < len(modulePath) {
				f.SetCellValue(sheetName, cell, modulePath[m])
			}
		}

		// 用例名称（G列）
		f.SetCellValue(sheetName, "G"+strconv.Itoa(row), tc.Title)

		// 优先级（H列）- 转换为数字
		priorityNum := priorityToNumber(tc.Priority)
		f.SetCellValue(sheetName, "H"+strconv.Itoa(row), priorityNum)

		// 负责人（I列）- 暂时留空
		f.SetCellValue(sheetName, "I"+strconv.Itoa(row), "")

		// 前置条件（J列）
		f.SetCellValue(sheetName, "J"+strconv.Itoa(row), tc.Preconditions)

		// 用例步骤（K列）
		f.SetCellValue(sheetName, "K"+strconv.Itoa(row), tc.TestSteps)

		// 预期结果（L列）
		f.SetCellValue(sheetName, "L"+strconv.Itoa(row), tc.ExpectedResult)

		// 关联自动化用例（M列）- 暂时留空
		f.SetCellValue(sheetName, "M"+strconv.Itoa(row), "")

		// 备注（N列）- 可以放测试数据或其他信息
		note := tc.TestData
		if opts.IncludeLabels && tc.LabelType != "" {
			if note != "" {
				note += "\n"
			}
			note += fmt.Sprintf("标注: %s", tc.LabelType)
			if tc.LabelReason != "" {
				note += "\n原因: " + tc.LabelReason
			}
		}
		f.SetCellValue(sheetName, "N"+strconv.Itoa(row), note)
	}

	// 处理合并单元格 - 模块列相同值合并
	mergeModuleCells(f, sheetName, testCases)

	// 设置列宽（参考模板）
	f.SetColWidth(sheetName, "A", "F", 9.14)   // 模块列
	f.SetColWidth(sheetName, "G", "G", 10.55)   // 用例名称
	f.SetColWidth(sheetName, "H", "H", 9.14)    // 优先级
	f.SetColWidth(sheetName, "I", "I", 13.54)   // 负责人
	f.SetColWidth(sheetName, "J", "J", 24.70)   // 前置条件
	f.SetColWidth(sheetName, "K", "K", 27.97)   // 用例步骤
	f.SetColWidth(sheetName, "L", "L", 58.33)   // 预期结果
	f.SetColWidth(sheetName, "M", "M", 23.95)   // 关联自动化用例
	f.SetColWidth(sheetName, "N", "N", 13.09)   // 备注

	// 删除默认 Sheet1
	f.DeleteSheet("Sheet1")

	// 设置活动 Sheet
	f.SetActiveSheet(index)

	// 生成文件
	buffer, err := f.WriteToBuffer()
	if err != nil {
		return nil, "", err
	}

	// 生成文件名
	filename := fmt.Sprintf("%s_%s.xlsx", strings.TrimSpace(requirement.Title), time.Now().Format("20060102_150405"))

	return buffer.Bytes(), filename, nil
}

// columnName 列名转换 A, B, C, ...
func columnName(n int) string {
	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	if n < 26 {
		return string(letters[n])
	}
	return string(letters[n/26-1]) + string(letters[n%26])
}

// parseModulePath 解析模块路径，返回模块数组
func parseModulePath(moduleName, subModuleName string) []string {
	var modules []string

	// 添加主模块
	if moduleName != "" {
		modules = append(modules, moduleName)
	}

	// 添加子模块（如果存在）
	if subModuleName != "" {
		// 如果子模块包含"/"，则拆分
		if strings.Contains(subModuleName, "/") {
			parts := strings.Split(subModuleName, "/")
			modules = append(modules, parts...)
		} else {
			modules = append(modules, subModuleName)
		}
	}

	return modules
}

// priorityToNumber 将优先级转换为数字（P0=1, P1=2, P2=3, P3=4）
func priorityToNumber(priority string) int {
	switch priority {
	case "高":
		return 1  // P0
	case "中":
		return 2  // P1
	case "低":
		return 3  // P2
	default:
		return 4  // P3
	}
}

// mergeModuleCells 合并模块列中相同的单元格
func mergeModuleCells(f *excelize.File, sheetName string, testCases []*model.TestCase) {
	if len(testCases) == 0 {
		return
	}

	// 对6个模块列分别处理
	for col := 0; col < 6; col++ {
		startRow := 2
		currentValue := ""

		for i, tc := range testCases {
			row := i + 2
			modulePath := parseModulePath(tc.ModuleName, tc.SubModuleName)

			// 获取当前行的模块值
			var cellValue string
			if col < len(modulePath) {
				cellValue = modulePath[col]
			}

			// 如果值改变或是最后一行，合并前面的单元格
			if cellValue != currentValue {
				if row-startRow > 1 && currentValue != "" {
					// 合并从startRow到row-1的单元格
					startCell := columnName(col) + strconv.Itoa(startRow)
					endCell := columnName(col) + strconv.Itoa(row-1)
					f.MergeCell(sheetName, startCell, endCell)
				}
				startRow = row
				currentValue = cellValue
			}

			// 处理最后一行
			if i == len(testCases)-1 && row-startRow >= 1 && currentValue != "" {
				startCell := columnName(col) + strconv.Itoa(startRow)
				endCell := columnName(col) + strconv.Itoa(row)
				if row-startRow > 0 {
					f.MergeCell(sheetName, startCell, endCell)
				}
			}
		}
	}
}
