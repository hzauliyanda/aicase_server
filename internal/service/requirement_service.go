package service

import (
	"context"

	"testcase-generator/internal/model"
	"testcase-generator/internal/repository"
)

// RequirementService 需求服务
type RequirementService struct {
	repo         repository.RequirementRepository
	testCaseRepo repository.TestCaseRepository
	testPointRepo repository.TestPointRepository
}

// NewRequirementService 创建需求服务
func NewRequirementService(
	repo repository.RequirementRepository,
) *RequirementService {
	return &RequirementService{
		repo: repo,
	}
}

// SetRepositories 设置测试用例和测试点仓库（用于清理功能）
func (s *RequirementService) SetRepositories(testCaseRepo repository.TestCaseRepository, testPointRepo repository.TestPointRepository) {
	s.testCaseRepo = testCaseRepo
	s.testPointRepo = testPointRepo
}

// Create 创建需求
func (s *RequirementService) Create(ctx context.Context, req *model.Requirement) (*model.Requirement, error) {
	// 生成 content_hash
	req.ContentHash = model.GenerateHash(req.Content)

	// 检查是否已存在相同内容的需求
	existing, err := s.repo.GetByContentHash(ctx, req.ContentHash)
	if err == nil && existing != nil {
		// 如果找到相同内容的需求，返回它
		return existing, nil
	}

	// 如果是因为其他错误导致的查找失败，继续创建
	if err != nil && err.Error() != "record not found" {
		return nil, err
	}

	// 创建新需求
	if err := s.repo.Create(ctx, req); err != nil {
		return nil, err
	}
	return req, nil
}

// GetByID 根据ID获取需求
func (s *RequirementService) GetByID(ctx context.Context, id uint) (*model.Requirement, error) {
	return s.repo.GetByID(ctx, id)
}

// List 获取需求列表
func (s *RequirementService) List(ctx context.Context, page, pageSize int) ([]*model.Requirement, int64, error) {
	return s.repo.List(ctx, page, pageSize)
}

// Update 更新需求
func (s *RequirementService) Update(ctx context.Context, req *model.Requirement) (*model.Requirement, error) {
	if err := s.repo.Update(ctx, req); err != nil {
		return nil, err
	}
	return req, nil
}

// Delete 删除需求
func (s *RequirementService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

// ClearTestCases 清理需求的所有测试用例和测试点
func (s *RequirementService) ClearTestCases(ctx context.Context, reqID uint) (int64, error) {
	// 先删除测试用例（包括关联的标注，通过级联删除自动处理）
	count, err := s.testCaseRepo.DeleteByRequirementID(ctx, reqID)
	if err != nil {
		return 0, err
	}

	// 删除测试点
	if err := s.testPointRepo.DeleteByRequirementID(ctx, reqID); err != nil {
		return 0, err
	}

	return count, nil
}
