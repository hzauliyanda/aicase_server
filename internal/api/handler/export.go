package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"testcase-generator/internal/service"
)

// ExportHandler 导出处理器
type ExportHandler struct {
	service *service.ExportService
}

// NewExportHandler 创建导出处理器
func NewExportHandler(service *service.ExportService) *ExportHandler {
	return &ExportHandler{service: service}
}

// ExportTestCases 导出测试用例
func (h *ExportHandler) ExportTestCases(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1, "message": "无效的ID"})
		return
	}

	// 获取导出选项
	var opts service.ExportOptions
	if err := c.ShouldBindQuery(&opts); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1, "message": "参数错误: " + err.Error()})
		return
	}

	// 处理 label_types 数组参数
	if labelTypes := c.QueryArray("label_types"); len(labelTypes) > 0 {
		opts.LabelTypes = labelTypes
	}

	// 导出
	data, filename, err := h.service.ExportTestCases(c.Request.Context(), uint(id), opts)
	if err != nil {
		// 业务逻辑错误（如未标注）返回400，其他错误返回500
		statusCode := http.StatusInternalServerError
		if isBusinessLogicError(err) {
			statusCode = http.StatusBadRequest
		}
		c.JSON(statusCode, gin.H{"code": 1, "message": err.Error()})
		return
	}

	// 设置响应头
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// isBusinessLogicError 判断是否是业务逻辑错误（应该返回400而不是500）
func isBusinessLogicError(err error) bool {
	if err == nil {
		return false
	}
	errMsg := err.Error()
	// 检查常见的业务逻辑错误关键词
	businessKeywords := []string{
		"未标注",
		"无法导出",
		"不存在",
		"未找到",
	}
	for _, keyword := range businessKeywords {
		if contains(errMsg, keyword) {
			return true
		}
	}
	return false
}

// contains 检查字符串是否包含子串（不区分大小写）
func contains(str, substr string) bool {
	return len(str) >= len(substr) && (str == substr ||
		len(str) > len(substr) && containsHelper(str, substr))
}

func containsHelper(str, substr string) bool {
	for i := 0; i <= len(str)-len(substr); i++ {
		if str[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
