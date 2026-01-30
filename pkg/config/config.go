package config

import "os"

// Config 系统配置结构
// 开发规范：所有配置项必须在此定义，禁止硬编码
type Config struct {
	ServerAddr   string
	DatabasePath string
	UploadDir    string
	LogLevel     string

	// 业务配置
	DefaultTaxRate     float64
	ImageRetentionDays int
	LinkExpiryDays     int
	SalesSeeCost       bool

	// AI 配置
	AIProvider string
	AIKey      string
	AIModel    string

	// LlmGateway 配置（Python 胶水层）
	LlmGatewayURL string
}

// Load 加载配置
// TODO: 实现从环境变量或配置文件加载
func Load() *Config {
	// 从环境变量加载（Windows下可用 set KEY=VALUE 设置）
	return &Config{
		ServerAddr:         getEnvOrDefault("SERVER_ADDR", ":8080"),
		DatabasePath:       getEnvOrDefault("DATABASE_PATH", "./steelmate.db"),
		UploadDir:          getEnvOrDefault("UPLOAD_DIR", "./uploads"),
		LogLevel:           getEnvOrDefault("LOG_LEVEL", "info"),
		DefaultTaxRate:     0.13,
		ImageRetentionDays: 180,
		LinkExpiryDays:     7,
		SalesSeeCost:       false,

		// AI 配置
		AIProvider: getEnvOrDefault("AI_PROVIDER", "gemini"),
		AIKey:      getEnvOrDefault("AI_API_KEY", "AIzaSyDBK4vix65Gql6WdCEd8peWUStx_E6b8u0"),
		AIModel:    getEnvOrDefault("AI_MODEL", "gemini-3-flash-preview"),

		// LlmGateway 配置
		LlmGatewayURL: getEnvOrDefault("LLM_GATEWAY_URL", "http://localhost:8000"),
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultValue
}
