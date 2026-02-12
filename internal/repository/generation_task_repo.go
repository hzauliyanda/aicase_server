package repository

import (
	"context"

	"gorm.io/gorm"
	"testcase-generator/internal/model"
)

// GenerationTaskRepository 生成任务仓库接口
type GenerationTaskRepository interface {
	Create(ctx context.Context, task *model.GenerationTask) error
	GetByID(ctx context.Context, id string) (*model.GenerationTask, error)
	Update(ctx context.Context, task *model.GenerationTask) error
}

type generationTaskRepository struct {
	db *gorm.DB
}

// NewGenerationTaskRepository 创建生成任务仓库
func NewGenerationTaskRepository(db *gorm.DB) GenerationTaskRepository {
	return &generationTaskRepository{db: db}
}

// Create 创建生成任务
func (r *generationTaskRepository) Create(ctx context.Context, task *model.GenerationTask) error {
	return r.db.WithContext(ctx).Create(task).Error
}

// GetByID 根据ID获取生成任务
func (r *generationTaskRepository) GetByID(ctx context.Context, id string) (*model.GenerationTask, error) {
	var task model.GenerationTask
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// Update 更新生成任务
func (r *generationTaskRepository) Update(ctx context.Context, task *model.GenerationTask) error {
	return r.db.WithContext(ctx).Save(task).Error
}
