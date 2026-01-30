package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// LlmGatewayClient LlmGateway HTTP 客户端
// 通过 Python 胶水层调用各种 AI 模型
type LlmGatewayClient struct {
	baseURL    string
	httpClient *http.Client
	apiKey     string
	provider   string
	model      string
}

// NewLlmGatewayClient 创建 LlmGateway 客户端
func NewLlmGatewayClient(baseURL, apiKey, provider, model string) *LlmGatewayClient {
	return &LlmGatewayClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 300 * time.Second, // 增加到 5 分钟，防止大模型响应超时
		},
		apiKey:   apiKey,
		provider: provider,
		model:    model,
	}
}

// VisionRequest 视觉理解请求
type VisionRequest struct {
	Provider     string  `json:"provider"`
	Model        string  `json:"model"`
	APIKey       string  `json:"api_key"`
	UserPrompt   string  `json:"user_prompt"`
	SystemPrompt string  `json:"system_prompt,omitempty"`
	ImageURL     string  `json:"image_url,omitempty"`
	ImageBase64  string  `json:"image_base64,omitempty"`
	Stream       bool    `json:"stream"`
	MaxTokens    int     `json:"max_tokens,omitempty"`  // 最大输出 token 数
	Temperature  float64 `json:"temperature,omitempty"` // 采样温度
}

// VisionResponse 视觉理解响应
type VisionResponse struct {
	Content      string `json:"content"`
	FinishReason string `json:"finish_reason"`
	Model        string `json:"model"`
	Usage        struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
	Error string `json:"error,omitempty"`
}

// ChatRequest 文本对话请求
type ChatRequest struct {
	Provider     string  `json:"provider"`
	Model        string  `json:"model"`
	APIKey       string  `json:"api_key"`
	UserPrompt   string  `json:"user_prompt"`
	SystemPrompt string  `json:"system_prompt,omitempty"`
	Stream       bool    `json:"stream"`
	MaxTokens    int     `json:"max_tokens,omitempty"`  // 最大输出 token 数
	Temperature  float64 `json:"temperature,omitempty"` // 采样温度
}

// ChatResponse 文本对话响应
type ChatResponse struct {
	Content      string `json:"content"`
	FinishReason string `json:"finish_reason"`
	Model        string `json:"model"`
	Usage        struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
	Error string `json:"error,omitempty"`
}

// CallVision 调用视觉理解接口 (/v1/vision)
func (c *LlmGatewayClient) CallVision(imageBase64, userPrompt, systemPrompt string) (*VisionResponse, error) {
	req := VisionRequest{
		Provider:     c.provider,
		Model:        c.model,
		APIKey:       c.apiKey,
		UserPrompt:   userPrompt,
		SystemPrompt: systemPrompt,
		ImageBase64:  imageBase64,
		Stream:       false,
		MaxTokens:    16384, // 默认 16K tokens，防止大表格 JSON 被截断
		Temperature:  0.1,   // 低温度提高识别准确性
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	resp, err := c.httpClient.Post(
		c.baseURL+"/v1/vision",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, fmt.Errorf("调用 LlmGateway 失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("LlmGateway 返回错误 %d: %s", resp.StatusCode, string(respBody))
	}

	var result VisionResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Error != "" {
		return nil, fmt.Errorf("AI 服务错误: %s", result.Error)
	}

	return &result, nil
}

// CallChat 调用文本对话接口 (/v1/chat)
func (c *LlmGatewayClient) CallChat(userPrompt, systemPrompt string) (*ChatResponse, error) {
	req := ChatRequest{
		Provider:     c.provider,
		Model:        c.model,
		APIKey:       c.apiKey,
		UserPrompt:   userPrompt,
		SystemPrompt: systemPrompt,
		Stream:       false,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	resp, err := c.httpClient.Post(
		c.baseURL+"/v1/chat",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, fmt.Errorf("调用 LlmGateway 失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("LlmGateway 返回错误 %d: %s", resp.StatusCode, string(respBody))
	}

	var result ChatResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Error != "" {
		return nil, fmt.Errorf("AI 服务错误: %s", result.Error)
	}

	return &result, nil
}
