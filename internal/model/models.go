package model

import (
	"crypto/sha256"
	"database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Requirement 需求表
type Requirement struct {
	ID                  uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Title               string    `gorm:"type:varchar(500);not null" json:"title"`
	Content             string    `gorm:"type:text;not null" json:"content"`
	ContentHash         string    `gorm:"type:varchar(64);uniqueIndex" json:"content_hash,omitempty"`
	SystemFunctionIntro string    `gorm:"type:text" json:"system_function_intro"` // 系统功能介绍
	Status              string    `gorm:"type:varchar(50);default:pending;index" json:"status"`
	UserID              *uint     `gorm:"index" json:"user_id,omitempty"`
	Metadata            JSON      `gorm:"type:json" json:"metadata,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// BeforeCreate GORM钩子
func (r *Requirement) BeforeCreate(tx *gorm.DB) error {
	if r.ContentHash == "" {
		r.ContentHash = GenerateHash(r.Content)
	}
	return nil
}

// TestPoint 测试点表
type TestPoint struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	RequirementID uint      `gorm:"not null;index:idx_test_points_requirement" json:"requirement_id"`
	Title         string    `gorm:"type:varchar(500);not null" json:"title"`
	Description   string    `gorm:"type:text" json:"description,omitempty"`
	Priority      string    `gorm:"type:varchar(20);default:medium;index" json:"priority"`
	Category      string    `gorm:"type:varchar(100)" json:"category,omitempty"`
	ModulePath    string    `gorm:"type:varchar(500)" json:"module_path,omitempty"` // 模块路径，如"策略中心/数据分析"
	ModuleLevel   int       `gorm:"default:0" json:"module_level"`                  // 模块层级深度
	SortOrder     int       `gorm:"default:0" json:"sort_order"`
	Metadata      JSON      `gorm:"type:json" json:"metadata,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// StringSlice 字符串切片类型，支持JSON序列化
type StringSlice []string

// Scan 实现sql.Scanner接口
func (s *StringSlice) Scan(value interface{}) error {
	if value == nil {
		*s = []string{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to unmarshal StringSlice value: %v", value)
	}
	return json.Unmarshal(bytes, s)
}

// Value 实现driver.Valuer接口
func (s StringSlice) Value() (driver.Value, error) {
	if len(s) == 0 {
		return "[]", nil
	}
	return json.Marshal(s)
}

// TestCase 测试用例表
type TestCase struct {
	ID            uint  `gorm:"primaryKey;autoIncrement" json:"id"`
	TestPointID   *uint `gorm:"index:idx_test_cases_test_point" json:"test_point_id,omitempty"`  // 关联测试点ID
	RequirementID uint  `gorm:"not null;index:idx_test_cases_requirement" json:"requirement_id"` // 关联需求ID

	// 测试用例标识
	TestCaseID string `gorm:"type:varchar(100);not null;uniqueIndex:idx_test_case_id;index" json:"test_case_id"` // 测试用例ID，格式：模块_功能_001

	// 基本信息
	Title         string `gorm:"type:varchar(500);not null" json:"title"`            // 测试用例名称
	ModuleName    string `gorm:"type:varchar(200)" json:"module_name,omitempty"`     // 所属模块
	SubModuleName string `gorm:"type:varchar(200)" json:"sub_module_name,omitempty"` // 所属子模块
	TestType      string `gorm:"type:varchar(50);default:功能;index" json:"test_type"` // 测试类型：功能/边界/异常/性能/集成
	Priority      string `gorm:"type:varchar(20);default:中;index" json:"priority"`   // 优先级：高/中/低

	// 测试内容
	Preconditions  string `gorm:"type:text" json:"preconditions,omitempty"`           // 前置条件
	TestSteps      string `gorm:"type:text;not null" json:"test_steps"`               // 测试步骤："步骤1：...步骤2：..."]
	TestData       string `gorm:"type:text" json:"test_data,omitempty"`               // 测试数据
	ExpectedResult string `gorm:"type:text;not null" json:"expected_result"`          // 预期结果
	RequirementRef string `gorm:"type:varchar(500)" json:"requirement_ref,omitempty"` // 关联需求

	// 标注相关字段
	LabelType      string `gorm:"type:varchar(50)" json:"label_type"`           // 标注类型: accurate/hallucination/too_coarse/incomplete
	LabelReason    string `gorm:"type:text" json:"label_reason,omitempty"`      // 标注原因
	GenerationType string `gorm:"type:varchar(20);default:ai;index" json:"generation_type"` // 用例生成类型: ai/manual

	// 软删除支持
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// GenerationTask 生成任务表
type GenerationTask struct {
	ID             string     `gorm:"primaryKey;size:64" json:"id"`
	RequirementID  uint       `gorm:"not null;index:idx_generation_tasks_requirement" json:"requirement_id"`
	TaskType       string     `gorm:"type:varchar(50);not null" json:"task_type"`
	Status         string     `gorm:"type:varchar(50);default:pending;index" json:"status"`
	AIModel        string     `gorm:"type:varchar(100)" json:"ai_model,omitempty"`
	AIPrompt       string     `gorm:"type:text" json:"ai_prompt,omitempty"`
	AIResponse     string     `gorm:"type:text" json:"ai_response,omitempty"`
	TokensUsed     *int       `json:"tokens_used,omitempty"`
	TotalCount     int        `gorm:"default:0" json:"total_count"`
	ProcessedCount int        `gorm:"default:0" json:"processed_count"`
	ErrorMessage   string     `gorm:"type:text" json:"error_message,omitempty"`
	RetryCount     int        `gorm:"default:0" json:"retry_count"`
	StartedAt      *time.Time `json:"started_at,omitempty"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
	CreatedAt      time.Time  `gorm:"index" json:"created_at"`
}

// BeforeCreate GORM钩子
func (gt *GenerationTask) BeforeCreate(tx *gorm.DB) error {
	if gt.ID == "" {
		gt.ID = GenerateTaskID()
	}
	return nil
}

// ExportTask 导出任务表
type ExportTask struct {
	ID            string     `gorm:"primaryKey;size:64" json:"id"`
	RequirementID uint       `gorm:"not null;index:idx_export_tasks_requirement" json:"requirement_id"`
	Status        string     `gorm:"type:varchar(50);default:pending;index" json:"status"`
	ExportFormat  string     `gorm:"type:varchar(20);default:excel" json:"export_format"`
	IncludeLabels bool       `gorm:"default:FALSE" json:"include_labels"`
	FilterStatus  string     `gorm:"type:varchar(50)" json:"filter_status,omitempty"`
	ExportOptions JSON       `gorm:"type:json" json:"export_options,omitempty"`
	FilePath      string     `gorm:"type:varchar(500)" json:"file_path,omitempty"`
	FileSize      *int64     `json:"file_size,omitempty"`
	FileURL       string     `gorm:"type:varchar(500)" json:"file_url,omitempty"`
	ExpiresAt     *time.Time `gorm:"index" json:"expires_at,omitempty"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// BeforeCreate GORM钩子
func (et *ExportTask) BeforeCreate(tx *gorm.DB) error {
	if et.ID == "" {
		et.ID = GenerateTaskID()
	}
	return nil
}

// JSON 自定义JSON类型
type JSON map[string]interface{}

// Scan 实现sql.Scanner接口
func (j *JSON) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, &j)
}

// Value 实现driver.Valuer接口
func (j JSON) Value() (driver.Value, error) {
	if len(j) == 0 {
		return nil, nil
	}
	return json.Marshal(j)
}

// GenerateHash 生成内容哈希
func GenerateHash(content string) string {
	h := sha256.New()
	h.Write([]byte(content))
	return hex.EncodeToString(h.Sum(nil))
}

// GenerateTaskID 生成任务ID
func GenerateTaskID() string {
	return fmt.Sprintf("task_%d", time.Now().UnixNano())
}
