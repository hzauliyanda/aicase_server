package repository

import (
	"context"

	"gorm.io/gorm"
	"testcase-generator/internal/model"
)

// RequirementRepository 需求仓库接口
type RequirementRepository interface {
	Create(ctx context.Context, req *model.Requirement) error
	GetByID(ctx context.Context, id uint) (*model.Requirement, error)
	List(ctx context.Context, page, pageSize int) ([]*model.Requirement, int64, error)
	Update(ctx context.Context, req *model.Requirement) error
	Delete(ctx context.Context, id uint) error
	GetByContentHash(ctx context.Context, hash string) (*model.Requirement, error)
}

type requirementRepository struct {
	db *gorm.DB
}

// NewRequirementRepository 创建需求仓库
func NewRequirementRepository(db *gorm.DB) RequirementRepository {
	return &requirementRepository{db: db}
}

// Create 创建需求
func (r *requirementRepository) Create(ctx context.Context, req *model.Requirement) error {
	return r.db.WithContext(ctx).Create(req).Error
}

// GetByID 根据ID获取需求
func (r *requirementRepository) GetByID(ctx context.Context, id uint) (*model.Requirement, error) {
	var req model.Requirement
	err := r.db.WithContext(ctx).First(&req, id).Error
	if err != nil {
		return nil, err
	}
	return &req, nil
}

// List 查询需求列表
func (r *requirementRepository) List(ctx context.Context, page, pageSize int) ([]*model.Requirement, int64, error) {
	var reqs []*model.Requirement
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Requirement{})

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 && pageSize > 0 {
		offset := (page - 1) * pageSize
		query = query.Offset(offset).Limit(pageSize)
	}

	err := query.Order("created_at DESC").Find(&reqs).Error
	return reqs, total, err
}

// Update 更新需求
func (r *requirementRepository) Update(ctx context.Context, req *model.Requirement) error {
	return r.db.WithContext(ctx).Save(req).Error
}

// Delete 删除需求
func (r *requirementRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Requirement{}, id).Error
}

// GetByContentHash 根据内容哈希获取需求
func (r *requirementRepository) GetByContentHash(ctx context.Context, hash string) (*model.Requirement, error) {
	var req model.Requirement
	err := r.db.WithContext(ctx).Where("content_hash = ?", hash).First(&req).Error
	if err != nil {
		return nil, err
	}
	return &req, nil
}
