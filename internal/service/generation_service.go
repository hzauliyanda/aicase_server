package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"testcase-generator/internal/ai"
	"testcase-generator/internal/model"
	"testcase-generator/internal/repository"
)

// GenerationService 生成服务
type GenerationService struct {
	aiClient           ai.Client
	reqRepo            repository.RequirementRepository
	testPointRepo      repository.TestPointRepository
	testCaseRepo       repository.TestCaseRepository
	generationTaskRepo repository.GenerationTaskRepository
}

// NewGenerationService 创建生成服务
func NewGenerationService(
	aiClient ai.Client,
	reqRepo repository.RequirementRepository,
	testPointRepo repository.TestPointRepository,
	testCaseRepo repository.TestCaseRepository,
	generationTaskRepo repository.GenerationTaskRepository,
) *GenerationService {
	return &GenerationService{
		aiClient:           aiClient,
		reqRepo:            reqRepo,
		testPointRepo:      testPointRepo,
		testCaseRepo:       testCaseRepo,
		generationTaskRepo: generationTaskRepo,
	}
}

// GenerationOptions 生成选项
type GenerationOptions struct {
	AIModel          string
	GeneratePoints   bool
	GenerateCases    bool
	MaxCasesPerPoint int
	ChunkSize        int // 每段文本的最大字符数
}

// GenerateTestCases 生成测试用例主流程
func (s *GenerationService) GenerateTestCases(ctx context.Context, reqID uint, opts GenerationOptions) (string, error) {
	// 1. 获取需求
	requirement, err := s.reqRepo.GetByID(ctx, reqID)
	if err != nil {
		return "", fmt.Errorf("获取需求失败: %w", err)
	}

	// 2. 创建生成任务
	task := &model.GenerationTask{
		RequirementID: reqID,
		TaskType:      "generate_cases",
		Status:        "pending",
		AIModel:       opts.AIModel,
	}
	if err := s.generationTaskRepo.Create(ctx, task); err != nil {
		return "", fmt.Errorf("创建任务失败: %w", err)
	}

	// 3. 异步执行生成任务
	go s.executeGeneration(context.Background(), requirement, task, opts)

	return task.ID, nil
}

// executeGeneration 执行生成任务
func (s *GenerationService) executeGeneration(ctx context.Context, requirement *model.Requirement, task *model.GenerationTask, opts GenerationOptions) {
	// 更新任务状态为running
	task.Status = "running"
	now := time.Now()
	task.StartedAt = &now
	s.generationTaskRepo.Update(ctx, task)

	// 同时更新需求状态为处理中
	requirement.Status = "processing"
	if err := s.reqRepo.Update(ctx, requirement); err != nil {
		// 记录错误但不继续处理
		fmt.Printf("更新需求状态失败: %v\n", err)
	}

	// 使用 defer 确保无论成功失败都更新需求状态
	var finalStatus string = "completed"
	defer func() {
		// 重新获取需求对象（确保状态是最新的）
		currentReq, err := s.reqRepo.GetByID(ctx, requirement.ID)
		if err != nil {
			fmt.Printf("获取需求失败: %v\n", err)
			return
		}

		if r := recover(); r != nil {
			// panic 恢复
			task.Status = "failed"
			task.ErrorMessage = fmt.Sprintf("panic: %v", r)
			completedAt := time.Now()
			task.CompletedAt = &completedAt
			s.generationTaskRepo.Update(ctx, task)

			// 更新需求状态为失败
			currentReq.Status = "failed"
			s.reqRepo.Update(ctx, currentReq)
		} else if task.Status == "failed" {
			// 任务失败，更新需求状态
			currentReq.Status = "failed"
			s.reqRepo.Update(ctx, currentReq)
		} else if finalStatus == "completed" {
			// 任务完成，更新需求状态
			currentReq.Status = "completed"
			s.reqRepo.Update(ctx, currentReq)
		}
	}()

	// Step 1: 生成测试点（分段处理）
	if opts.GeneratePoints {
		s.progressUpdate(task, "正在分析需求，生成测试点...", 10)
		testPoints, err := s.generateTestPointsByChunks(ctx, requirement, opts)
		if err != nil {
			task.Status = "failed"
			task.ErrorMessage = fmt.Sprintf("生成测试点失败: %v", err)
			s.generationTaskRepo.Update(ctx, task)
			return
		}

		// 删除旧的测试点
		s.testPointRepo.DeleteByRequirementID(ctx, requirement.ID)

		// 保存测试点
		if len(testPoints) > 0 {
			if err := s.testPointRepo.BatchCreate(ctx, testPoints); err != nil {
				task.Status = "failed"
				task.ErrorMessage = fmt.Sprintf("保存测试点失败: %v", err)
				s.generationTaskRepo.Update(ctx, task)
				return
			}
		}
	}

	// Step 2: 为每个测试点生成测试用例
	if opts.GenerateCases {
		testPoints, _ := s.testPointRepo.GetByRequirementID(ctx, requirement.ID)
		totalPoints := len(testPoints)
		task.TotalCount = totalPoints * opts.MaxCasesPerPoint

		for i, point := range testPoints {
			progress := 30 + int(float64(i)/float64(totalPoints)*60)
			s.progressUpdate(task, fmt.Sprintf("正在生成测试点 '%s' 的测试用例 (%d/%d)", point.Title, i+1, totalPoints), progress)

			cases, err := s.generateCasesForPoint(ctx, requirement, point, opts)
			if err != nil {
				// 记录错误但继续处理其他测试点
				task.ErrorMessage += fmt.Sprintf("\n测试点 %s 生成失败: %v", point.Title, err)
				continue
			}

			// 保存测试用例
			if len(cases) > 0 {
				if err := s.testCaseRepo.BatchCreate(ctx, cases); err != nil {
					task.ErrorMessage += fmt.Sprintf("\n保存测试点 %s 的用例失败: %v", point.Title, err)
				} else {
					task.ProcessedCount += len(cases)
				}
			}
		}
	}

	// 标记任务完成
	task.Status = "completed"
	completedAt := time.Now()
	task.CompletedAt = &completedAt
	s.generationTaskRepo.Update(ctx, task)
	// 注意：需求状态会在 defer 中更新为 "completed"
}

// generateTestPointsByChunks 分段生成测试点
func (s *GenerationService) generateTestPointsByChunks(ctx context.Context, requirement *model.Requirement, opts GenerationOptions) ([]*model.TestPoint, error) {
	content := requirement.Content
	chunkSize := opts.ChunkSize
	if chunkSize <= 0 {
		chunkSize = 3000 // 默认每段3000字符
	}

	// 分段处理需求文本
	chunks := s.splitContentIntoChunks(content, chunkSize)

	fmt.Printf("需求文档分为 %d 段进行处理\n", len(chunks))

	// 为每段生成测试点
	var allTestPoints []map[string]interface{}
	for i, chunk := range chunks {
		fmt.Printf("处理第 %d/%d 段...\n", i+1, len(chunks))

		testPoints, err := s.generateTestPointsFromChunk(ctx, requirement, chunk)
		if err != nil {
			fmt.Printf("第 %d 段生成失败: %v\n", i+1, err)
			continue
		}

		allTestPoints = append(allTestPoints, testPoints...)
		time.Sleep(1 * time.Second) // 避免请求过快
	}

	// 整合所有测试点
	fmt.Printf("开始整合 %d 个测试点...\n", len(allTestPoints))
	consolidatedTestPoints, err := s.consolidateTestPoints(ctx, allTestPoints)
	if err != nil {
		return nil, fmt.Errorf("整合测试点失败: %w", err)
	}

	// 转换为模型
	var testPoints []*model.TestPoint
	for i, tp := range consolidatedTestPoints {
		// 提取模块路径和层级
		var modulePath string
		var moduleLevel int

		if mp, ok := tp["module_path"].(string); ok {
			modulePath = mp
		}
		if ml, ok := tp["module_level"].(float64); ok {
			moduleLevel = int(ml)
		} else if ml, ok := tp["module_level"].(int); ok {
			moduleLevel = ml
		}

		testPoints = append(testPoints, &model.TestPoint{
			RequirementID: requirement.ID,
			Title:         tp["title"].(string),
			Description:   tp["description"].(string),
			Priority:      tp["priority"].(string),
			Category:      tp["category"].(string),
			ModulePath:    modulePath,
			ModuleLevel:   moduleLevel,
			SortOrder:     i,
		})
	}

	fmt.Printf("最终生成 %d 个测试点\n", len(testPoints))
	return testPoints, nil
}

// splitContentIntoChunks 将内容分段
func (s *GenerationService) splitContentIntoChunks(content string, chunkSize int) []string {
	// 按段落分割
	paragraphs := strings.Split(content, "\n\n")

	var chunks []string
	currentChunk := ""

	for _, paragraph := range paragraphs {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph == "" {
			continue
		}

		if len(currentChunk)+len(paragraph) > chunkSize && currentChunk != "" {
			chunks = append(chunks, currentChunk)
			currentChunk = paragraph
		} else {
			if currentChunk != "" {
				currentChunk += "\n\n" + paragraph
			} else {
				currentChunk = paragraph
			}
		}
	}

	if currentChunk != "" {
		chunks = append(chunks, currentChunk)
	}

	return chunks
}

// generateTestPointsFromChunk 从单段生成测试点（使用 Chain）
func (s *GenerationService) generateTestPointsFromChunk(ctx context.Context, requirement *model.Requirement, chunk string) ([]map[string]interface{}, error) {
	// 构建 prompt
	promptText := fmt.Sprintf(`你是资深测试分析师，需要从需求内容中提取测试点。

## 核心规则
1.
2. 【系统功能介绍】是功能的基本介绍不参与测试点的生成，只是为了补充信息，【需求明细】后面的内容才是需要生成测试点的内容
3. 测试点必须覆盖所有功能点、边界条件、异常场景
4. 禁止生成与需求无关的测试点，禁止编造未提及的功能
5. 测试点应该是具体、可测试的

【系统功能介绍 - 仅作参考】
%s

【需求内容 - 核心依据】
%s

请按以下JSON格式输出测试点（注意：只输出JSON，不要有其他文字）：
[
    {
      "title": "测试点标题",
      "description": "详细描述",
      "priority": "high|medium|low",
      "category": "功能分类",
      "module_path": "模块路径，如：策略中心/数据分析",
      "module_level": 模块层级深度数字
    }
]

要求：
1. 识别需求中的功能模块层级（如：策略中心 > 数据分析 > 报表导出）
2. module_path记录完整的模块路径，用/分隔
3. module_level记录模块层级深度（0表示无模块，1表示一级模块）
4. 测试点应覆盖功能的正常流程、异常流程、边界条件
5. 优先级根据功能重要性和风险程度确定
6. 每个测试点应该是独立可测试的
7. 只从需求文档片段中提取测试点，不要编造`,
		requirement.SystemFunctionIntro,
		chunk)

	// 使用 Chain 调用
	jsonStr, err := s.callChain(ctx, promptText)
	if err != nil {
		return nil, err
	}

	// 解析AI响应
	var resp []map[string]interface{}

	if err := json.Unmarshal([]byte(jsonStr), &resp); err != nil {
		return nil, fmt.Errorf("解析AI响应失败: %w, JSON内容: %s", err, jsonStr)
	}

	return resp, nil
}

// consolidateTestPoints 整合测试点（使用 Chain）
func (s *GenerationService) consolidateTestPoints(ctx context.Context, testPoints []map[string]interface{}) ([]map[string]interface{}, error) {
	// 将测试点转换为JSON字符串
	testPointsJSON, err := json.Marshal(testPoints)
	if err != nil {
		return nil, err
	}

	promptText := fmt.Sprintf(`你是资深测试分析师。请整合以下多个来源的测试点，去除重复，生成完整的测试点列表。

原始测试点列表：
%s

请按以下JSON格式输出整合后的测试点（注意：只输出JSON，不要有其他文字）：
[
    {
      "title": "测试点标题",
      "description": "详细描述",
      "priority": "high|medium|low",
      "category": "功能分类",
      "module_path": "模块路径，如：策略中心/数据分析",
      "module_level": 模块层级深度数字
    }
]

要求：
1. 去除重复或高度相似的测试点
2. 合并相关的测试点
3. 保持测试点的独立性和可测试性
4. 按逻辑顺序排列测试点
5. 确保覆盖面完整
6. 保留并规范模块路径信息
7. 只整合原始列表中的测试点，不要添加新的`, string(testPointsJSON))

	// 使用 Chain 调用
	jsonStr, err := s.callChain(ctx, promptText)
	if err != nil {
		return nil, err
	}

	// 解析AI响应
	var resp []map[string]interface{}

	if err := json.Unmarshal([]byte(jsonStr), &resp); err != nil {
		return nil, fmt.Errorf("解析AI响应失败: %w, JSON内容: %s", err, jsonStr)
	}

	return resp, nil
}

// generateCasesForPoint 为单个测试点生成测试用例（使用 Chain）
func (s *GenerationService) generateCasesForPoint(ctx context.Context, requirement *model.Requirement, point *model.TestPoint, opts GenerationOptions) ([]*model.TestCase, error) {

	promptText := fmt.Sprintf(`你是资深测试工程师，需要根据测试点生成准确、可执行的测试用例。

## 核心规则
1. 【系统功能介绍】是功能的基本介绍不参与用例的生成，需求内容全文作为主要的生成依据
3. 测试用例必须覆盖所有功能点、边界条件、异常场景
4. 禁止生成与需求无关的用例，禁止编造未提及的功能
5. 测试步骤需具体到操作动作，预期结果需可量化验证

## 测试用例格式（IEEE 829标准）
- 测试用例ID：功能模块_序号（如：支付_001）
- 测试用例名称：简洁描述测试场景
- 所属模块：功能模块名称
- 所属子模块：子模块名称（如有，如果还有子模块，就用子模块/子子模块这样）
- 测试类型：功能/边界/异常/性能/集成
- 优先级：高/中/低
- 前置条件：执行用例前需满足的条件
- 测试步骤：分步描述操作（需具体到操作动作），用例中的每个步骤后面加一个换行符\n。
- 测试数据：使用的测试数据（需具体）
- 预期结果：明确、可验证的结果（需量化）
- 关联需求：关联的功能点或需求编号

## 覆盖维度要求
1. **正常场景**：验证功能正常工作的基本场景
2. **边界值**：最大/最小输入、空值、特殊字符等
3. **异常场景**：验证功能异常处理，如输入错误、权限不足、数据格式错误等
4. **业务规则**：金额校验、状态流转、权限控制等

## 生成要求
1. 覆盖正常、边界、异常场景
2. 测试步骤具体可执行
3. 预期结果明确可验证
4. 避免生成正则表达式，不要出现"a".repeat(240)之类的代码，用长度为240的字符串替代，不要生成完整的字符串
5. 测试步骤必须是字符串数组格式
6. 用例中的每个步骤后面加一个换行符\n。

【当前测试点】
标题：%s
描述：%s

【系统功能介绍 - 仅作参考】
%s

【需求内容 - 核心依据】
%s

请按以下JSON格式输出测试用例（注意：只输出JSON数组，不要有其他文字）：
[
    {
        "测试用例ID": "模块_功能_001",
        "测试用例名称": "功能描述-正常场景",
        "所属模块": "模块名称",
        "所属子模块": "子模块名称",
        "测试类型": "功能",
        "优先级": "高",
        "前置条件": "执行用例前需满足的条件",
        "测试步骤": "步骤1：在隐藏参数列表中点击展开/折叠图标；\n步骤2：观察列表展开/折叠效果。",
        "测试数据": "具体的测试数据",
        "预期结果": "明确可验证的结果",
        "关联需求": "关联的功能点"
    }
]

重要：必须输出完整的JSON数组，从开始到结束都必须完整。输出格式必须严格符合上述示例，不要有任何遗漏或截断。
`,
		point.Title,
		point.Description,
		requirement.SystemFunctionIntro,
		requirement.Content)

	// 使用 Chain 调用
	jsonStr, err := s.callChain(ctx, promptText)
	if err != nil {
		return nil, err
	}

	// 解析AI响应 - 支持中文键名的JSON
	var resp []struct {
		TestCaseID     string `json:"测试用例ID"`
		Title          string `json:"测试用例名称"`
		ModuleName     string `json:"所属模块"`
		SubModuleName  string `json:"所属子模块"`
		TestType       string `json:"测试类型"`
		Priority       string `json:"优先级"`
		Preconditions  string `json:"前置条件"`
		TestSteps      string `json:"测试步骤"`
		TestData       string `json:"测试数据"`
		ExpectedResult string `json:"预期结果"`
		RequirementRef string `json:"关联需求"`
	}

	// 尝试解析
	if err := json.Unmarshal([]byte(jsonStr), &resp); err != nil {
		// 如果解析失败，尝试检查是否是数组格式问题
		if strings.HasPrefix(strings.TrimSpace(jsonStr), "{") {
			return nil, fmt.Errorf("AI返回了JSON对象而不是数组，请确保输出格式正确。错误: %w, JSON内容: %s", err, jsonStr)
		}
		if !strings.HasPrefix(strings.TrimSpace(jsonStr), "[") {
			return nil, fmt.Errorf("AI响应格式错误，不是有效的JSON数组。错误: %w, JSON内容: %s", err, jsonStr)
		}
		// 检查JSON是否被截断
		if !strings.HasSuffix(strings.TrimSpace(jsonStr), "]") {
			return nil, fmt.Errorf("JSON数组被截断，输出不完整。错误: %w, JSON内容前200字符: %s", err, truncateString(jsonStr, 200))
		}
		return nil, fmt.Errorf("解析AI响应失败: %w, JSON内容: %s", err, jsonStr)
	}

	// 转换为数据库模型
	var testCases []*model.TestCase
	for _, tc := range resp {

		// 解析模块路径
		var moduleName, subModuleName string
		moduleName = tc.ModuleName
		subModuleName = tc.SubModuleName

		// 处理优先级映射
		priority := tc.Priority
		if priority == "" {
			priority = "中"
		}

		testCases = append(testCases, &model.TestCase{
			TestPointID:    &point.ID,
			RequirementID:  requirement.ID,
			TestCaseID:     tc.TestCaseID,
			Title:          tc.Title,
			TestType:       tc.TestType,
			Priority:       priority,
			ModuleName:     moduleName,
			SubModuleName:  subModuleName,
			Preconditions:  tc.Preconditions,
			TestSteps:      tc.TestSteps,
			TestData:       tc.TestData,
			ExpectedResult: tc.ExpectedResult,
			RequirementRef: tc.RequirementRef,
			GenerationType: "ai", // 标记为AI生成的用例
		})
	}

	return testCases, nil
}

// callChain 使用 AI 客户端调用 LLM
func (s *GenerationService) callChain(ctx context.Context, promptText string) (string, error) {
	// 使用 AI 客户端生成
	result, err := s.aiClient.Generate(ctx, promptText)
	if err != nil {
		return "", fmt.Errorf("LLM 调用失败: %w", err)
	}

	// 提取 JSON 内容
	jsonStr := extractJSON(result)
	if jsonStr == "" {
		return "", fmt.Errorf("无法从响应中提取 JSON 内容，原始响应: %s", result)
	}

	return jsonStr, nil
}

// extractJSON 从文本中提取 JSON 内容
func extractJSON(content string) string {
	// 首先尝试提取 JSON 数组
	arrayStart := strings.Index(content, "[")
	arrayStart2 := strings.Index(content, "{")
	if arrayStart < arrayStart2 {
		arrayEnd := strings.LastIndex(content, "]")
		return content[arrayStart : arrayEnd+1]
	} else {
		arrayEnd := strings.LastIndex(content, "}")
		return content[arrayStart2 : arrayEnd+1]
	}
}

// progressUpdate 更新进度
func (s *GenerationService) progressUpdate(task *model.GenerationTask, message string, percentage int) {
	fmt.Printf("[进度] %s (%d%%)\n", message, percentage)
	task.ProcessedCount = percentage
	s.generationTaskRepo.Update(context.Background(), task)
}

// truncateString 截断字符串到指定长度
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
