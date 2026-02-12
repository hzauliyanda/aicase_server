package ai

const (
	// RequirementAnalysisPrompt 需求分析Prompt - 用于从需求文本中提取测试点
	RequirementAnalysisPrompt = `你是一位资深的测试分析师。请仔细分析以下需求文档片段，提取关键测试点。

【系统背景信息】
系统功能介绍：
{{.SystemFunctionIntro}}

【需求文档片段】
{{.Content}}

请按以下JSON格式输出测试点（注意：只输出JSON，不要有其他文字）：
{
  "test_points": [
    {
      "title": "测试点标题",
      "description": "详细描述",
      "priority": "high|medium|low",
      "category": "功能分类",
      "module": "所属模块（可选）",
      "page": "相关页面（可选）"
    }
  ]
}

要求：
1. 基于系统功能介绍，理解系统的整体架构、页面布局、模块划分和业务流程
2. 识别需求中提到的功能点，判断其在系统中的合理性和所属模块
3. 测试点应覆盖功能的正常流程、异常流程、边界条件
4. 优先级根据功能重要性和风险程度确定
5. 每个测试点应该是独立可测试的
6. 如果这是需求文档的中间部分，只提取本部分相关的测试点
7. 测试点要具体、可执行，并且要符合系统现有的模块结构
8. 如果需求中提到的功能与系统功能介绍冲突，请在description中标注
`

	// TestPointConsolidationPrompt 测试点整合Prompt - 用于整合多个分段生成的测试点
	TestPointConsolidationPrompt = `你是一位资深的测试分析师。请整合以下多个来源的测试点，去除重复，生成完整的测试点列表。

原始测试点列表：
{{.TestPoints}}

请按以下JSON格式输出整合后的测试点（注意：只输出JSON，不要有其他文字）：
{
  "test_points": [
    {
      "title": "测试点标题",
      "description": "详细描述",
      "priority": "high|medium|low",
      "category": "功能分类"
    }
  ]
}

要求：
1. 去除重复或高度相似的测试点
2. 合并相关的测试点
3. 保持测试点的独立性和可测试性
4. 按逻辑顺序排列测试点
5. 确保覆盖面完整
`

	// TestCaseGenerationPrompt 测试用例生成Prompt
	TestCaseGenerationPrompt = `你是一位资深的测试用例设计师。请根据以下测试点生成详细的测试用例。

测试点：
{{.TestPointTitle}}
{{.TestPointDescription}}

需求上下文：
{{.RequirementContent}}

请按以下JSON格式输出测试用例（注意：只输出JSON，不要有其他文字）：
{
  "test_cases": [
    {
      "title": "用例标题",
      "preconditions": "前置条件",
      "test_steps": [
        {"step": 1, "action": "操作描述", "expected": "预期结果"},
        {"step": 2, "action": "操作描述", "expected": "预期结果"}
      ],
      "expected_result": "整体预期结果",
      "priority": "high|medium|low",
      "case_type": "functional|ui|performance|security",
      "complexity": "simple|medium|complex"
    }
  ]
}

要求：
1. 每个测试步骤应清晰具体，可执行
2. 预期结果应明确可验证
3. 覆盖正常场景、异常场景、边界值
4. 建议为该测试点生成{{.ExpectedCases}}个测试用例
5. 每个测试用例应该独立完整，不依赖其他用例
`
)
