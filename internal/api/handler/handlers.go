package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"testcase-generator/internal/ai"
	"testcase-generator/internal/repository"
	"testcase-generator/internal/service"
)

// Handlers 处理器集合
type Handlers struct {
	requirementHandler *RequirementHandler
	testCaseHandler    *TestCaseHandler
	testPointHandler   *TestPointHandler
	generationHandler  *GenerationHandler
	exportHandler      *ExportHandler
}

// NewHandlers 创建处理器集合
func NewHandlers(
	reqRepo repository.RequirementRepository,
	testCaseRepo repository.TestCaseRepository,
	testPointRepo repository.TestPointRepository,
	generationTaskRepo repository.GenerationTaskRepository,
	aiClient ai.Client,
) *Handlers {
	generationService := service.NewGenerationService(aiClient, reqRepo, testPointRepo, testCaseRepo, generationTaskRepo)
	requirementService := service.NewRequirementService(reqRepo)
	testCaseService := service.NewTestCaseService(testCaseRepo, testPointRepo)
	exportService := service.NewExportService(testCaseRepo, reqRepo)

	return &Handlers{
		requirementHandler: NewRequirementHandler(requirementService),
		testCaseHandler:    NewTestCaseHandler(testCaseService),
		testPointHandler:   NewTestPointHandler(testPointRepo),
		generationHandler:  NewGenerationHandler(generationService, generationTaskRepo),
		exportHandler:      NewExportHandler(exportService),
	}
}

// RegisterRoutes 注册路由
func (h *Handlers) RegisterRoutes(r *gin.Engine) {
	// API v1
	v1 := r.Group("/api/v1")
	{
		// 需求管理
		requirements := v1.Group("/requirements")
		{
			requirements.POST("", h.requirementHandler.Create)
			requirements.GET("", h.requirementHandler.List)
			requirements.GET("/:id", h.requirementHandler.GetByID)
			requirements.PUT("/:id", h.requirementHandler.Update)
			requirements.DELETE("/:id", h.requirementHandler.Delete)
			requirements.POST("/:id/generate", h.generationHandler.Generate)
			requirements.GET("/:id/cases", h.testCaseHandler.GetByRequirementID)
			requirements.GET("/:id/test-points", h.testPointHandler.GetByRequirementID)
			requirements.GET("/:id/export", h.exportHandler.ExportTestCases)
			requirements.DELETE("/:id/cases", h.requirementHandler.ClearTestCases)
		}

		// 测试用例管理
		testCases := v1.Group("/test-cases")
		{
			testCases.POST("", h.testCaseHandler.Create)
			testCases.GET("/:id", h.testCaseHandler.GetByID)
			testCases.PUT("/:id", h.testCaseHandler.Update)
			testCases.DELETE("/:id", h.testCaseHandler.Delete)
		}

		// 生成任务
		v1.GET("/tasks/:taskId", h.generationHandler.GetTaskStatus)

		// WebSocket
		v1.GET("/ws/tasks/:taskId", h.generationHandler.HandleWebSocket)
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}

// SetRequirementServiceRepositories 设置 RequirementService 的 repositories
func (h *Handlers) SetRequirementServiceRepositories(
	testCaseRepo repository.TestCaseRepository,
	testPointRepo repository.TestPointRepository,
) {
	h.requirementHandler.SetRepositories(testCaseRepo, testPointRepo)
}
