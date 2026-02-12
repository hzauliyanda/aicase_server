package repository

import (
	"context"

	"gorm.io/gorm"
	"testcase-generator/internal/model"
)

// TestCaseRepository 测试用例仓库接口
type TestCaseRepository interface {
	Create(ctx context.Context, testCase *model.TestCase) error
	BatchCreate(ctx context.Context, testCases []*model.TestCase) error
	GetByID(ctx context.Context, id uint) (*model.TestCase, error)
	GetByRequirementID(ctx context.Context, reqID uint, labelType, status string) ([]*model.TestCase, error)
	Update(ctx context.Context, id uint, updates map[string]interface{}) (*model.TestCase, error)
	Delete(ctx context.Context, id uint) error
	DeleteByRequirementID(ctx context.Context, reqID uint) (int64, error)
}

type testCaseRepository struct {
	db *gorm.DB
}

// NewTestCaseRepository 创建测试用例仓库
func NewTestCaseRepository(db *gorm.DB) TestCaseRepository {
	return &testCaseRepository{db: db}
}

// Create 创建测试用例
func (r *testCaseRepository) Create(ctx context.Context, testCase *model.TestCase) error {
	return r.db.WithContext(ctx).Create(testCase).Error
}

// BatchCreate 批量创建测试用例
func (r *testCaseRepository) BatchCreate(ctx context.Context, testCases []*model.TestCase) error {
	if len(testCases) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(testCases, 100).Error
}

// GetByID 根据ID获取测试用例
func (r *testCaseRepository) GetByID(ctx context.Context, id uint) (*model.TestCase, error) {
	var testCase model.TestCase
	err := r.db.WithContext(ctx).
		First(&testCase, id).Error
	if err != nil {
		return nil, err
	}
	return &testCase, nil
}

// GetByRequirementID 获取需求的所有测试用例
func (r *testCaseRepository) GetByRequirementID(ctx context.Context, reqID uint, labelType, status string) ([]*model.TestCase, error) {
	var testCases []*model.TestCase

	// 查询测试用例，标注数据已直接在 test_cases 表中
	err := r.db.WithContext(ctx).
		Where("requirement_id = ?", reqID).
		Order("id ASC").
		Find(&testCases).Error

	return testCases, err
}

// Update 更新测试用例
func (r *testCaseRepository) Update(ctx context.Context, id uint, updates map[string]interface{}) (*model.TestCase, error) {
	var testCase model.TestCase
	if err := r.db.WithContext(ctx).First(&testCase, id).Error; err != nil {
		return nil, err
	}

	if err := r.db.WithContext(ctx).Model(&testCase).Updates(updates).Error; err != nil {
		return nil, err
	}

	return &testCase, nil
}

// Delete 删除测试用例
func (r *testCaseRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.TestCase{}, id).Error
}

// DeleteByRequirementID 删除需求的所有测试用例
func (r *testCaseRepository) DeleteByRequirementID(ctx context.Context, reqID uint) (int64, error) {
	result := r.db.WithContext(ctx).
		Where("requirement_id = ?", reqID).
		Delete(&model.TestCase{})

	if result.Error != nil {
		return 0, result.Error
	}

	return result.RowsAffected, nil
}
