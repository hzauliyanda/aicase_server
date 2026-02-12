package repository

import (
	"context"

	"gorm.io/gorm"
	"testcase-generator/internal/model"
)

// TestPointRepository 测试点仓库接口
type TestPointRepository interface {
	Create(ctx context.Context, testPoint *model.TestPoint) error
	BatchCreate(ctx context.Context, testPoints []*model.TestPoint) error
	GetByRequirementID(ctx context.Context, reqID uint) ([]*model.TestPoint, error)
	DeleteByRequirementID(ctx context.Context, reqID uint) error
}

type testPointRepository struct {
	db *gorm.DB
}

// NewTestPointRepository 创建测试点仓库
func NewTestPointRepository(db *gorm.DB) TestPointRepository {
	return &testPointRepository{db: db}
}

// Create 创建测试点
func (r *testPointRepository) Create(ctx context.Context, testPoint *model.TestPoint) error {
	return r.db.WithContext(ctx).Create(testPoint).Error
}

// BatchCreate 批量创建测试点
func (r *testPointRepository) BatchCreate(ctx context.Context, testPoints []*model.TestPoint) error {
	if len(testPoints) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(testPoints, 100).Error
}

// GetByRequirementID 获取需求的所有测试点
func (r *testPointRepository) GetByRequirementID(ctx context.Context, reqID uint) ([]*model.TestPoint, error) {
	var testPoints []*model.TestPoint
	err := r.db.WithContext(ctx).
		Where("requirement_id = ?", reqID).
		Order("sort_order ASC, id ASC").
		Find(&testPoints).Error
	return testPoints, err
}

// DeleteByRequirementID 删除需求的所有测试点
func (r *testPointRepository) DeleteByRequirementID(ctx context.Context, reqID uint) error {
	return r.db.WithContext(ctx).
		Where("requirement_id = ?", reqID).
		Delete(&model.TestPoint{}).Error
}
