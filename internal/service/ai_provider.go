package service

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// AIProvider AI服务提供商接口
// 支持多个国产大模型切换：DeepSeek、通义千问、ChatGLM等
type AIProvider interface {
	// ParsePriceImage 解析价格表图片，返回结构化数据
	ParsePriceImage(imageBase64 string) (*PriceImageParseResult, error)
	// GetProviderName 获取提供商名称
	GetProviderName() string
}

// PriceImageParseResult 价格图片解析结果
type PriceImageParseResult struct {
	VendorName string            `json:"vendor_name"` // 供应商名称
	PriceDate  string            `json:"price_date"`  // 价格日期 YYYY-MM-DD
	Prices     []ParsedPriceItem `json:"prices"`      // 解析出的价格列表
	RawText    string            `json:"raw_text"`    // 原始识别文本（调试用）
	Success    bool              `json:"success"`
	Error      string            `json:"error,omitempty"`
}

// ParsedPriceItem 单条解析的价格
type ParsedPriceItem struct {
	Spec       string  `json:"spec"`                 // 规格（如 273×4.0）
	PriceType  string  `json:"price_type"`           // 价格类型
	Price      float64 `json:"price"`                // 价格
	Confidence float64 `json:"confidence,omitempty"` // 置信度 0-1
}

// AIServiceConfig AI服务配置
type AIServiceConfig struct {
	Provider  string `json:"provider"` // deepseek / qianwen / chatglm
	APIKey    string `json:"api_key"`
	BaseURL   string `json:"base_url"`
	Model     string `json:"model"`
	MaxTokens int    `json:"max_tokens"`
}

// NewAIProvider 根据配置创建AI提供商实例
func NewAIProvider(config AIServiceConfig) (AIProvider, error) {
	switch strings.ToLower(config.Provider) {
	case "deepseek":
		return NewDeepSeekProvider(config), nil
	case "qianwen", "tongyi":
		return NewQianwenProvider(config), nil
	case "chatglm", "glm":
		return NewChatGLMProvider(config), nil
	case "gemini", "google":
		return NewGeminiProvider(config), nil
	default:
		return NewDeepSeekProvider(config), nil // 默认使用DeepSeek
	}
}

// ================== DeepSeek Provider ==================

// DeepSeekProvider DeepSeek视觉模型提供商
type DeepSeekProvider struct {
	config AIServiceConfig
}

// NewDeepSeekProvider 创建DeepSeek提供商
func NewDeepSeekProvider(config AIServiceConfig) *DeepSeekProvider {
	if config.BaseURL == "" {
		config.BaseURL = "https://api.deepseek.com"
	}
	if config.Model == "" {
		config.Model = "deepseek-vl"
	}
	if config.MaxTokens == 0 {
		config.MaxTokens = 4096
	}
	return &DeepSeekProvider{config: config}
}

func (p *DeepSeekProvider) GetProviderName() string {
	return "DeepSeek"
}

func (p *DeepSeekProvider) ParsePriceImage(imageBase64 string) (*PriceImageParseResult, error) {
	prompt := `请解析这张钢材价格表图片，提取所有产品规格及其对应的价格信息。

返回JSON格式，严格按以下结构：
{
  "vendor_name": "供应商名称",
  "price_date": "YYYY-MM-DD格式的日期",
  "prices": [
    {
      "spec": "规格（如273×4.0、φ20-21×1.5等）",
      "price_type": "价格类型（hot_rolled=热圆/热镀锌, cold_water=衬塑冷水, hot_water=衬塑热水, galvanized=镀锌）",
      "price": 价格数字
    }
  ]
}

注意：
1. 如果图片中有多种价格类型（如热圆、衬塑冷水、衬塑热水），请分别提取
2. 规格保持原样，如"273×4.0"
3. 价格为数字，单位默认元/吨
4. 只返回JSON，不要其他文字`

	return p.callAPI(imageBase64, prompt)
}

func (p *DeepSeekProvider) callAPI(imageBase64, prompt string) (*PriceImageParseResult, error) {
	// 构建请求
	requestBody := map[string]interface{}{
		"model": p.config.Model,
		"messages": []map[string]interface{}{
			{
				"role": "user",
				"content": []map[string]interface{}{
					{
						"type": "image_url",
						"image_url": map[string]string{
							"url": "data:image/jpeg;base64," + imageBase64,
						},
					},
					{
						"type": "text",
						"text": prompt,
					},
				},
			},
		},
		"max_tokens": p.config.MaxTokens,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	req, err := http.NewRequest("POST", p.config.BaseURL+"/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.config.APIKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return &PriceImageParseResult{
			Success: false,
			Error:   fmt.Sprintf("API返回错误: %d - %s", resp.StatusCode, string(body)),
		}, nil
	}

	// 解析响应
	var apiResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("解析API响应失败: %w", err)
	}

	if len(apiResp.Choices) == 0 {
		return &PriceImageParseResult{
			Success: false,
			Error:   "API未返回有效结果",
		}, nil
	}

	content := apiResp.Choices[0].Message.Content

	// 尝试解析JSON结果
	result := &PriceImageParseResult{
		RawText: content,
		Success: true,
	}

	// 从内容中提取JSON
	jsonStart := strings.Index(content, "{")
	jsonEnd := strings.LastIndex(content, "}")
	if jsonStart >= 0 && jsonEnd > jsonStart {
		jsonStr := content[jsonStart : jsonEnd+1]
		if err := json.Unmarshal([]byte(jsonStr), result); err != nil {
			result.Error = "解析返回的JSON失败: " + err.Error()
			result.Success = false
		} else {
			result.Success = true
		}
	}

	return result, nil
}

// ================== 通义千问 Provider ==================

// QianwenProvider 通义千问提供商
type QianwenProvider struct {
	config AIServiceConfig
}

func NewQianwenProvider(config AIServiceConfig) *QianwenProvider {
	if config.BaseURL == "" {
		config.BaseURL = "https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation"
	}
	if config.Model == "" {
		config.Model = "qwen-vl-max"
	}
	return &QianwenProvider{config: config}
}

func (p *QianwenProvider) GetProviderName() string {
	return "通义千问"
}

func (p *QianwenProvider) ParsePriceImage(imageBase64 string) (*PriceImageParseResult, error) {
	prompt := `请解析这张钢材价格表图片，提取所有产品规格及其对应的价格信息。

返回JSON格式，严格按以下结构：
{
  "vendor_name": "供应商名称",
  "price_date": "YYYY-MM-DD格式的日期",
  "prices": [
    {
      "spec": "规格（如273×4.0、φ20-21×1.5等）",
      "price_type": "价格类型（hot_rolled=热圆/热镀锌, cold_water=衬塑冷水, hot_water=衬塑热水, galvanized=镀锌）",
      "price": 价格数字
    }
  ]
}

注意：
1. 如果图片中有多种价格类型（如热圆、衬塑冷水、衬塑热水），请分别提取
2. 规格保持原样，如"273×4.0"
3. 价格为数字，单位默认元/吨
4. 只返回JSON，不要其他文字`

	return p.callAPI(imageBase64, prompt)
}

func (p *QianwenProvider) callAPI(imageBase64, prompt string) (*PriceImageParseResult, error) {
	// 修正BaseURL for qianwen compatible mode
	baseURL := p.config.BaseURL
	if baseURL == "https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation" {
		baseURL = "https://dashscope.aliyuncs.com/compatible-mode/v1"
	}

	// 构建请求
	requestBody := map[string]interface{}{
		"model": p.config.Model,
		"messages": []map[string]interface{}{
			{
				"role": "user",
				"content": []map[string]interface{}{
					{
						"type": "image_url",
						"image_url": map[string]string{
							"url": "data:image/jpeg;base64," + imageBase64,
						},
					},
					{
						"type": "text",
						"text": prompt,
					},
				},
			},
		},
		"max_tokens": 4096,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	req, err := http.NewRequest("POST", baseURL+"/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.config.APIKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return &PriceImageParseResult{
			Success: false,
			Error:   fmt.Sprintf("API返回错误: %d - %s", resp.StatusCode, string(body)),
		}, nil
	}

	// 解析响应
	var apiResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("解析API响应失败: %w", err)
	}

	if len(apiResp.Choices) == 0 {
		return &PriceImageParseResult{
			Success: false,
			Error:   "API未返回有效结果",
		}, nil
	}

	content := apiResp.Choices[0].Message.Content

	// 简单解析JSON
	result := &PriceImageParseResult{RawText: content, Success: true}
	jsonStart := strings.Index(content, "{")
	jsonEnd := strings.LastIndex(content, "}")
	if jsonStart >= 0 && jsonEnd > jsonStart {
		if err := json.Unmarshal([]byte(content[jsonStart:jsonEnd+1]), result); err != nil {
			result.Error = "JSON解析失败: " + err.Error()
			result.Success = false
		} else {
			result.Success = true
		}
	}
	return result, nil
}

// ================== ChatGLM Provider ==================

// ChatGLMProvider 智谱ChatGLM提供商
type ChatGLMProvider struct {
	config AIServiceConfig
}

func NewChatGLMProvider(config AIServiceConfig) *ChatGLMProvider {
	if config.BaseURL == "" {
		config.BaseURL = "https://open.bigmodel.cn/api/paas/v4/chat/completions"
	}
	if config.Model == "" {
		config.Model = "glm-4v"
	}
	return &ChatGLMProvider{config: config}
}

func (p *ChatGLMProvider) GetProviderName() string {
	return "ChatGLM"
}

func (p *ChatGLMProvider) ParsePriceImage(imageBase64 string) (*PriceImageParseResult, error) {
	// TODO: 实现ChatGLM API调用
	return &PriceImageParseResult{
		Success: false,
		Error:   "ChatGLM提供商暂未实现，请使用DeepSeek",
	}, nil
}

// ================== Google Gemini Provider ==================

// GeminiProvider Google Gemini提供商
type GeminiProvider struct {
	config AIServiceConfig
}

func NewGeminiProvider(config AIServiceConfig) *GeminiProvider {
	if config.BaseURL == "" {
		config.BaseURL = "https://generativelanguage.googleapis.com/v1beta/models"
	}
	if config.Model == "" {
		config.Model = "gemini-1.5-flash"
	}
	return &GeminiProvider{config: config}
}

func (p *GeminiProvider) GetProviderName() string {
	return "Google Gemini"
}

func (p *GeminiProvider) ParsePriceImage(imageBase64 string) (*PriceImageParseResult, error) {
	// 官方格式: https://generativelanguage.googleapis.com/v1beta/models/{model}:generateContent
	apiURL := fmt.Sprintf("%s/%s:generateContent", p.config.BaseURL, p.config.Model)

	prompt := `请解析这张钢材价格表图片，提取所有产品及价格信息。

返回JSON格式，严格按以下结构：
{
  "vendor_name": "供应商/厂商名称（从图片中提取）",
  "price_date": "YYYY-MM-DD格式的日期（如图片中有日期则提取，否则留空）",
  "prices": [
    {
      "product_name": "产品名称（如：焊管、无缝管、镀锌管等）",
      "spec": "规格型号（如：DN100、273×4.0、φ20-21×1.5等）",
      "taxed_price": 含税价格数字（如果有）,
      "bare_price": 不含税价格数字（如果有）
    }
  ]
}

注意：
1. vendor_name: 从图片标题、水印、落款中提取供应商/厂商名称
2. product_name: 提取产品类别名称，如"焊管"、"无缝管"、"镀锌管"、"热镀锌"等
3. spec: 保持原样的规格型号，如"273×4.0"、"DN100"
4. taxed_price: 含税价格（有则填写，无则填null）
5. bare_price: 不含税价格（有则填写，无则填null）
6. 如果表格中只有一种价格，根据表头判断是含税还是不含税
7. 只返回JSON，不要其他文字`

	// 构建Gemini请求体（按官方示例：inline_data在前，text在后）
	requestBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": []map[string]interface{}{
					{
						"inline_data": map[string]interface{}{
							"mime_type": "image/jpeg",
							"data":      imageBase64,
						},
					},
					{
						"text": prompt,
					},
				},
			},
		},
		"generationConfig": map[string]interface{}{
			"max_output_tokens": 16384, // 增加到 16K 防止大表格被截断
			"temperature":       0.1,   // 低温度提高识别准确性
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 官方要求使用 x-goog-api-key header
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", p.config.APIKey)

	client := &http.Client{
		Timeout: 120 * time.Second,
	}

	var resp *http.Response
	var errResp error

	// 重试机制：最多重试3次
	maxRetries := 3
	for i := 0; i <= maxRetries; i++ {
		if i > 0 {
			// 指数退避: 1s, 2s, 4s
			sleepTime := time.Duration(1<<uint(i-1)) * time.Second
			time.Sleep(sleepTime)
		}

		// 每次重试都需要重新创建Body，因为Body是io.Reader，读完就没了
		// 重新创建Request
		req, err = http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonData))
		if err != nil {
			return nil, fmt.Errorf("创建请求失败: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("x-goog-api-key", p.config.APIKey)

		resp, err = client.Do(req)
		if err != nil {
			errResp = err
			continue // 网络错误，重试
		}

		// 如果是429(Too Many Requests)或5xx(Server Error)，则重试
		if resp.StatusCode == 429 || resp.StatusCode >= 500 {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			errResp = fmt.Errorf("API返回错误: %d - %s", resp.StatusCode, string(body))
			continue
		}

		// 其他情况（200 OK 或 400/401/403等客户端错误），跳出循环
		errResp = nil
		break
	}

	if errResp != nil {
		return nil, fmt.Errorf("API请求失败(重试%d次后): %w", maxRetries, errResp)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return &PriceImageParseResult{
			Success: false,
			Error:   fmt.Sprintf("API返回错误: %d - %s", resp.StatusCode, string(body)),
		}, nil
	}

	// 解析响应
	var apiResp struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}

	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("解析API响应失败: %w", err)
	}

	if len(apiResp.Candidates) == 0 || len(apiResp.Candidates[0].Content.Parts) == 0 {
		return &PriceImageParseResult{
			Success: false,
			Error:   "API未返回有效结果",
		}, nil
	}

	content := apiResp.Candidates[0].Content.Parts[0].Text

	// 解析JSON结果（增强鲁棒性，处理Markdown和被截断的情况）
	result := &PriceImageParseResult{RawText: content, Success: true}

	// 处理可能的Markdown包裹
	jsonStr := content
	jsonStart := strings.Index(jsonStr, "{")
	jsonEnd := strings.LastIndex(jsonStr, "}")
	if jsonStart >= 0 {
		if jsonEnd > jsonStart {
			jsonStr = jsonStr[jsonStart : jsonEnd+1]
		} else {
			// 如果没找到结尾的 }，说明被截断了，尝试补齐
			jsonStr = jsonStr[jsonStart:] + "\n  ]\n}"
		}
	}

	if err := json.Unmarshal([]byte(jsonStr), result); err != nil {
		// 尝试修复截断的JSON
		fixedJSON := repairTruncatedJSON(jsonStr)
		if err := json.Unmarshal([]byte(fixedJSON), result); err == nil {
			result.Success = true
			return result, nil
		}

		result.Error = "JSON解析失败: " + err.Error()
		// 尝试把修复后的JSON也记录下来，方便调试
		if fixedJSON != jsonStr {
			result.Error += fmt.Sprintf(" (尝试修复后: %s)", fixedJSON)
		}
		result.Success = false
	}

	return result, nil
}

// ================== 工具函数 ==================

// LoadImageAsBase64 从文件加载图片并转为Base64
func LoadImageAsBase64(filePath string) (string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("读取文件失败: %w", err)
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

// GetDefaultAIConfig 获取默认AI配置（从环境变量）
func GetDefaultAIConfig() AIServiceConfig {
	return AIServiceConfig{
		Provider:  getEnvOrDefault("AI_PROVIDER", "deepseek"),
		APIKey:    os.Getenv("DEEPSEEK_API_KEY"),
		BaseURL:   getEnvOrDefault("AI_BASE_URL", "https://api.deepseek.com"),
		Model:     getEnvOrDefault("AI_MODEL", "deepseek-vl"),
		MaxTokens: 4096,
	}
}

func getEnvOrDefault(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

// LoadImageAsBase64FromBytes 从字节数组转为Base64
func LoadImageAsBase64FromBytes(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}

// repairTruncatedJSON 尝试修复被截断的JSON字符串
// 主要针对 {"prices": [...]} 这种结构，如果prices数组被截断，会丢弃最后一个不完整的项并闭合数组
func repairTruncatedJSON(jsonStr string) string {
	jsonStr = strings.TrimSpace(jsonStr)

	// 如果已经是完整的JSON，直接返回
	if strings.HasSuffix(jsonStr, "}") {
		return jsonStr
	}

	// 1. 找到 prices 数组的开始位置
	pricesIndex := strings.Index(jsonStr, "\"prices\"")
	if pricesIndex == -1 {
		return jsonStr // 没找到prices，无法修复
	}

	arrayStart := strings.Index(jsonStr[pricesIndex:], "[")
	if arrayStart == -1 {
		return jsonStr
	}
	arrayStart += pricesIndex

	// 2. 找到最后一个完整的对象闭合符号 "},"
	// 我们假设格式化后的JSON有换行，或者紧凑的JSON
	// 如果是紧凑的，查找 "},"
	// 如果是格式化的，查找 "}" 后跟空白字符直到文件结束

	// 简单策略：从后往前找 "}"，如果它是在 prices 数组内（即在 [ 之后），
	// 那么保留这个 } 之前的所有内容，并补上 ]}

	lastObjectEnd := strings.LastIndex(jsonStr, "}")

	// 如果 最后一个 } 在 [ 之前，说明 prices 数组连第一个对象都没输完
	if lastObjectEnd < arrayStart {
		// 返回空数组
		// 找到 [ 之后，截断，补 ]}
		return jsonStr[:arrayStart+1] + "]}"
	}

	// 3. 截取得有效部分
	// 保留直到 lastObjectEnd + 1 (包含那个 })
	validPart := jsonStr[:lastObjectEnd+1]

	// 4. 补齐结尾
	return validPart + "]}"
}
