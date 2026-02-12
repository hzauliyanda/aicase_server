package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"testcase-generator/internal/model"
	"testcase-generator/internal/service"
)

// TestCaseHandler 测试用例处理器
type TestCaseHandler struct {
	service *service.TestCaseService
}

// NewTestCaseHandler 创建测试用例处理器
func NewTestCaseHandler(service *service.TestCaseService) *TestCaseHandler {
	return &TestCaseHandler{service: service}
}

// GetByRequirementID 获取需求的所有测试用例
func (h *TestCaseHandler) GetByRequirementID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1, "message": "无效的ID"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	testType := c.Query("test_type")
	priority := c.Query("priority")
	labelType := c.Query("label_type")

	testCases, total, err := h.service.GetByRequirementID(c.Request.Context(), uint(id), page, pageSize, testType, priority, labelType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 1, "message": "获取失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"total": total,
			"items": testCases,
		},
	})
}

// GetByID 获取测试用例详情
func (h *TestCaseHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1, "message": "无效的ID"})
		return
	}

	testCase, err := h.service.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 1, "message": "测试用例不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": testCase,
	})
}

// Update 更新测试用例
func (h *TestCaseHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1, "message": "无效的ID"})
		return
	}

	var req struct {
		Title          string `json:"title"`
		TestType       string `json:"test_type"`
		Priority       string `json:"priority"`
		Preconditions  string `json:"preconditions"`
		TestSteps      string `json:"test_steps"`
		TestData       string `json:"test_data"`
		ExpectedResult string `json:"expected_result"`
		LabelType      string `json:"label_type"`      // 标注类型
		LabelReason    string `json:"label_reason"`    // 标注原因
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1, "message": "参数错误: " + err.Error()})
		return
	}

	// 只更新非空字段，避免覆盖已有数据
	updates := map[string]interface{}{}

	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.TestType != "" {
		updates["test_type"] = req.TestType
	}
	if req.Priority != "" {
		updates["priority"] = req.Priority
	}
	if req.Preconditions != "" {
		updates["preconditions"] = req.Preconditions
	}
	if req.TestSteps != "" {
		updates["test_steps"] = req.TestSteps
	}
	if req.TestData != "" {
		updates["test_data"] = req.TestData
	}
	if req.ExpectedResult != "" {
		updates["expected_result"] = req.ExpectedResult
	}

	// 处理标注信息（标注可以设置为空字符串来清空）
	if req.LabelType != "" || req.LabelReason != "" {
		updates["label_type"] = req.LabelType
		updates["label_reason"] = req.LabelReason
	}

	testCase, err := h.service.Update(c.Request.Context(), uint(id), updates)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 1, "message": "更新失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": testCase,
	})
}

// Create 手动创建测试用例
func (h *TestCaseHandler) Create(c *gin.Context) {
	var req struct {
		RequirementID  uint   `json:"requirement_id" binding:"required"`
		Title          string `json:"title" binding:"required"`
		ModuleName     string `json:"module_name"`
		SubModuleName  string `json:"sub_module_name"`
		TestType       string `json:"test_type"`
		Priority       string `json:"priority"`
		Preconditions  string `json:"preconditions"`
		TestSteps      string `json:"test_steps" binding:"required"`
		TestData       string `json:"test_data"`
		ExpectedResult string `json:"expected_result" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1, "message": "参数错误: " + err.Error()})
		return
	}

	// 生成唯一的 test_case_id
	testCaseID := generateManualTestCaseID(req.RequirementID, req.Title)

	testCase := &model.TestCase{
		TestCaseID:     testCaseID, // 添加 test_case_id
		RequirementID:  req.RequirementID,
		Title:          req.Title,
		ModuleName:     req.ModuleName,
		SubModuleName:  req.SubModuleName,
		TestType:       req.TestType,
		Priority:       req.Priority,
		Preconditions:  req.Preconditions,
		TestSteps:      req.TestSteps,
		TestData:       req.TestData,
		ExpectedResult: req.ExpectedResult,
	}

	if err := h.service.Create(c.Request.Context(), testCase); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 1, "message": "创建失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"code": 0,
		"data": testCase,
	})
}

// Delete 删除测试用例
func (h *TestCaseHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1, "message": "无效的ID"})
		return
	}

	if err := h.service.Delete(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 1, "message": "删除失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "删除成功",
	})
}


// generateManualTestCaseID 生成手动创建用例的唯一ID
func generateManualTestCaseID(requirementID uint, title string) string {
	// 使用纳秒时间戳生成唯一ID，只包含数字，确保唯一性和兼容性
	timestamp := time.Now().UnixNano()
	return fmt.Sprintf("MANUAL_R%d_%d", requirementID, timestamp)
}

