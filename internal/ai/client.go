package ai

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
)

// Client AI客户端接口
type Client interface {
	Generate(ctx context.Context, prompt string) (string, error)
}

// OpenAIClient OpenAI客户端实现
type OpenAIClient struct {
	client     *openai.LLM
	model      string
	timeout    time.Duration
	maxRetries int
	temperature float64 // 温度参数，0表示更确定性的输出
}

// NewOpenAIClient 创建OpenAI客户端
func NewOpenAIClient(baseURL, token, model string, timeout time.Duration, maxRetries int) (*OpenAIClient, error) {
	client, err := openai.New(
		openai.WithToken(token),
		openai.WithBaseURL(baseURL),
		openai.WithOrganization(""),
	)
	if err != nil {
		return nil, fmt.Errorf("创建 OpenAI 客户端失败: %w", err)
	}

	return &OpenAIClient{
		client:     client,
		model:      model,
		timeout:    timeout,
		maxRetries: maxRetries,
	}, nil
}

// SetTemperature 设置温度参数
func (c *OpenAIClient) SetTemperature(temp float64) {
	c.temperature = temp
}

// Generate 生成文本
func (c *OpenAIClient) Generate(ctx context.Context, prompt string) (string, error) {
	// 设置超时
	if c.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}

	// 构建调用选项
	opts := []llms.CallOption{
		llms.WithModel(c.model),
		llms.WithStreamThinking(false),
		llms.WithTemperature(c.temperature), // 设置温度参数
	}

	// 发起调用
	response, err := c.client.Call(ctx, prompt, opts...)
	if err != nil {
		return "", fmt.Errorf("调用模型失败: %w", err)
	}

	return response, nil
}

// ChatRequest 对话请求
type ChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
	Format   string    `json:"format,omitempty"`
}

// Message 消息
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatResponse 对话响应
type ChatResponse struct {
	Model              string  `json:"model"`
	CreatedAt          string  `json:"created_at"`
	Message            Message `json:"message"`
	Done               bool    `json:"done"`
	TotalDuration      int64   `json:"total_duration,omitempty"`
	LoadDuration       int64   `json:"load_duration,omitempty"`
	PromptEvalCount    int     `json:"prompt_eval_count,omitempty"`
	PromptEvalDuration int64   `json:"prompt_eval_duration,omitempty"`
	EvalCount          int     `json:"eval_count,omitempty"`
	EvalDuration       int64   `json:"eval_duration,omitempty"`
}

// Chat 发送对话请求
func (c *OpenAIClient) Chat(req *ChatRequest) (*ChatResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
	defer cancel()

	// 合并所有消息内容为一个 prompt
	var promptContent string
	for _, msg := range req.Messages {
		promptContent += msg.Content + "\n\n"
	}

	content, err := c.Generate(ctx, promptContent)
	if err != nil {
		return nil, err
	}

	return &ChatResponse{
		Model: c.model,
		Message: Message{
			Role:    "assistant",
			Content: content,
		},
		Done: true,
	}, nil
}

// 便捷函数：直接调用OpenAI客户端
func CallOpenAI(ctx context.Context, baseURL, token, model, prompt string) (string, error) {
	client, err := openai.New(
		openai.WithToken(token),
		openai.WithBaseURL(baseURL),
		openai.WithOrganization(""),
	)
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
	}

	opts := []llms.CallOption{
		llms.WithModel(model),
		llms.WithStreamThinking(false),
	}

	response, err := client.Call(ctx, prompt, opts...)
	if err != nil {
		log.Fatalf("调用模型失败: %v", err)
	}

	return response, nil
}
