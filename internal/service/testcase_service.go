package service

import (
	"context"

	"testcase-generator/internal/model"
	"testcase-generator/internal/repository"
)

// TestCaseService 测试用例服务
type TestCaseService struct {
	testCaseRepo  repository.TestCaseRepository
	testPointRepo repository.TestPointRepository
}

// NewTestCaseService 创建测试用例服务
func NewTestCaseService(
	testCaseRepo repository.TestCaseRepository,
	testPointRepo repository.TestPointRepository,
) *TestCaseService {
	return &TestCaseService{
		testCaseRepo:  testCaseRepo,
		testPointRepo: testPointRepo,
	}
}

// GetByID 根据ID获取测试用例
func (s *TestCaseService) GetByID(ctx context.Context, id uint) (*model.TestCase, error) {
	return s.testCaseRepo.GetByID(ctx, id)
}

// Create 手动创建测试用例
func (s *TestCaseService) Create(ctx context.Context, testCase *model.TestCase) error {
	// 标记为手动创建
	testCase.GenerationType = "manual"
	return s.testCaseRepo.Create(ctx, testCase)
}

// GetByRequirementID 获取需求的所有测试用例
func (s *TestCaseService) GetByRequirementID(ctx context.Context, reqID uint, page, pageSize int, testType, priority, labelType string) ([]*model.TestCase, int64, error) {
	testCases, err := s.testCaseRepo.GetByRequirementID(ctx, reqID, "", "")
	if err != nil {
		return nil, 0, err
	}

	// 应用过滤
	filtered := make([]*model.TestCase, 0)
	for _, tc := range testCases {
		// 按 test_type 过滤
		if testType != "" && tc.TestType != testType {
			continue
		}
		// 按 priority 过滤
		if priority != "" && tc.Priority != priority {
			continue
		}
		// 按 label_type 过滤 - 标注现在直接在 test_cases 表中
		if labelType != "" {
			if labelType == "unlabeled" {
				// 筛选未标注的用例
				if tc.LabelType != "" {
					continue
				}
			} else {
				// 筛选特定标注类型的用例
				if tc.LabelType != labelType {
					continue
				}
			}
		}
		filtered = append(filtered, tc)
	}

	// 分页
	total := int64(len(filtered))
	start := (page - 1) * pageSize
	end := start + pageSize

	if start > len(filtered) {
		return []*model.TestCase{}, total, nil
	}
	if end > len(filtered) {
		end = len(filtered)
	}

	return filtered[start:end], total, nil
}

// Update 更新测试用例
func (s *TestCaseService) Update(ctx context.Context, id uint, updates map[string]interface{}) (*model.TestCase, error) {
	testCase, err := s.testCaseRepo.Update(ctx, id, updates)
	if err != nil {
		return nil, err
	}
	return testCase, nil
}

// Delete 删除测试用例
func (s *TestCaseService) Delete(ctx context.Context, id uint) error {
	return s.testCaseRepo.Delete(ctx, id)
}
