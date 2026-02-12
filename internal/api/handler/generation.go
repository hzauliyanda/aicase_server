package handler

import (
	"context"
	"net/http"
	"strconv"
	"sync"
	"testcase-generator/internal/config"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"testcase-generator/internal/model"
	"testcase-generator/internal/repository"
	"testcase-generator/internal/service"
)

// GenerationHandler 生成处理器
type GenerationHandler struct {
	service            *service.GenerationService
	generationTaskRepo repository.GenerationTaskRepository
	wsUpgrader         websocket.Upgrader
	// WebSocket连接管理
	wsConnections      map[string]*websocket.Conn
	wsConnectionsMutex sync.RWMutex
}

// NewGenerationHandler 创建生成处理器
func NewGenerationHandler(
	service *service.GenerationService,
	generationTaskRepo repository.GenerationTaskRepository,
) *GenerationHandler {
	return &GenerationHandler{
		service:            service,
		generationTaskRepo: generationTaskRepo,
		wsUpgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // 允许所有来源，生产环境应该限制
			},
		},
		wsConnections: make(map[string]*websocket.Conn),
	}
}

// GenerateRequest 生成请求
type GenerateRequest struct {
	AIModel string  `json:"ai_model"`
	Options Options `json:"options"`
}
type Options struct {
	GeneratePoints   bool `json:"generate_points"`
	GenerateCases    bool `json:"generate_cases"`
	MaxCasesPerPoint int  `json:"max_cases_per_point"`
	ChunkSize        int  `json:"chunk_size"`
}

// Generate 生成测试用例
func (h *GenerationHandler) Generate(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1, "message": "无效的ID"})
		return
	}

	var req GenerateRequest
	if err := c.Bind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1, "message": "参数错误: " + err.Error()})
		return
	}

	// 设置默认值
	if req.AIModel == "gpt-4" {
		req.AIModel = config.Cfg.AI.Model
	}
	if req.Options.MaxCasesPerPoint <= 0 {
		req.Options.MaxCasesPerPoint = 5
	}
	if req.Options.ChunkSize <= 0 {
		req.Options.ChunkSize = 3000
	}

	taskID, err := h.service.GenerateTestCases(c.Request.Context(), uint(id), service.GenerationOptions{
		AIModel:          req.AIModel,
		GeneratePoints:   req.Options.GeneratePoints,
		GenerateCases:    req.Options.GenerateCases,
		MaxCasesPerPoint: req.Options.MaxCasesPerPoint,
		ChunkSize:        req.Options.ChunkSize,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 1, "message": "生成失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"task_id":        taskID,
			"status":         "pending",
			"estimated_time": 300, // 估计5分钟
		},
	})
}

// GetTaskStatus 获取任务状态
func (h *GenerationHandler) GetTaskStatus(c *gin.Context) {
	taskID := c.Param("taskId")

	task, err := h.generationTaskRepo.GetByID(c.Request.Context(), taskID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 1, "message": "任务不存在"})
		return
	}

	progress := 0
	if task.TotalCount > 0 {
		progress = int(float64(task.ProcessedCount) / float64(task.TotalCount) * 100)
	}

	data := gin.H{
		"id":             task.ID,
		"requirement_id": task.RequirementID,
		"status":         task.Status,
		"progress": gin.H{
			"total":      task.TotalCount,
			"processed":  task.ProcessedCount,
			"percentage": progress,
		},
		"error_message": task.ErrorMessage,
		"created_at":    task.CreatedAt,
	}

	if task.StartedAt != nil {
		data["started_at"] = task.StartedAt
	}
	if task.CompletedAt != nil {
		data["completed_at"] = task.CompletedAt
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": data,
	})
}

// HandleWebSocket WebSocket连接处理
func (h *GenerationHandler) HandleWebSocket(c *gin.Context) {
	taskID := c.Param("taskId")

	// 升级HTTP连接到WebSocket
	conn, err := h.wsUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		http.Error(c.Writer, "Failed to upgrade to WebSocket: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer conn.Close()

	// 存储连接
	h.wsConnectionsMutex.Lock()
	h.wsConnections[taskID] = conn
	h.wsConnectionsMutex.Unlock()

	// 清理连接
	defer func() {
		h.wsConnectionsMutex.Lock()
		delete(h.wsConnections, taskID)
		h.wsConnectionsMutex.Unlock()
	}()

	// 启动定时发送更新
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// 检查任务状态并发送更新
			task, err := h.generationTaskRepo.GetByID(c.Request.Context(), taskID)
			if err != nil {
				h.sendError(conn, "Failed to get task status")
				return
			}

			// 发送更新
			update := h.buildTaskUpdate(task)
			if err := conn.WriteJSON(update); err != nil {
				return // 客户端断开连接
			}

			// 如果任务完成或失败，关闭连接
			if task.Status == "completed" || task.Status == "failed" {
				return
			}

		// 处理客户端消息（主要用于keep-alive）
		default:
			var msg map[string]interface{}
			if err := conn.ReadJSON(&msg); err != nil {
				return // 客户端断开连接
			}
		}
	}
}

// buildTaskUpdate 构建任务更新消息
func (h *GenerationHandler) buildTaskUpdate(task *model.GenerationTask) map[string]interface{} {
	progress := 0
	if task.TotalCount > 0 {
		progress = int(float64(task.ProcessedCount) / float64(task.TotalCount) * 100)
	}

	update := map[string]interface{}{
		"type": "update",
		"data": map[string]interface{}{
			"id":             task.ID,
			"requirement_id": task.RequirementID,
			"status":         task.Status,
			"progress": map[string]interface{}{
				"total":      task.TotalCount,
				"processed":  task.ProcessedCount,
				"percentage": progress,
			},
		},
	}

	if task.ErrorMessage != "" {
		update["data"].(map[string]interface{})["error_message"] = task.ErrorMessage
	}

	if task.Status == "completed" {
		update["type"] = "completed"
	} else if task.Status == "failed" {
		update["type"] = "error"
	}

	return update
}

// BroadcastTaskUpdate 广播任务更新到所有WebSocket客户端
func (h *GenerationHandler) BroadcastTaskUpdate(taskID string) {
	h.wsConnectionsMutex.RLock()
	conn, exists := h.wsConnections[taskID]
	h.wsConnectionsMutex.RUnlock()

	if !exists {
		return
	}

	// 获取任务状态
	task, err := h.generationTaskRepo.GetByID(context.Background(), taskID)
	if err != nil {
		return
	}

	update := h.buildTaskUpdate(task)
	conn.WriteJSON(update)
}

// sendError 发送错误消息
func (h *GenerationHandler) sendError(conn *websocket.Conn, message string) {
	errorMsg := map[string]interface{}{
		"type":  "error",
		"error": message,
	}
	conn.WriteJSON(errorMsg)
}
