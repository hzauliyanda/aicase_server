package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"testcase-generator/internal/repository"
)

// TestPointHandler 测试点处理器
type TestPointHandler struct {
	testPointRepo repository.TestPointRepository
}

// NewTestPointHandler 创建测试点处理器
func NewTestPointHandler(testPointRepo repository.TestPointRepository) *TestPointHandler {
	return &TestPointHandler{
		testPointRepo: testPointRepo,
	}
}

// GetByRequirementID 获取需求的所有测试点
func (h *TestPointHandler) GetByRequirementID(c *gin.Context) {
	id := c.Param("id")
	var requirementID uint
	if _, err := fmt.Sscanf(id, "%d", &requirementID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的需求ID"})
		return
	}

	testPoints, err := h.testPointRepo.GetByRequirementID(c.Request.Context(), requirementID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取测试点失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": testPoints,
	})
}
