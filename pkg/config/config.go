package config

// Config 系统配置结构
// 开发规范：所有配置项必须在此定义，禁止硬编码
type Config struct {
	ServerAddr   string
	DatabasePath string
	UploadDir    string
	LogLevel     string
	
	// 业务配置
	DefaultTaxRate      float64
	ImageRetentionDays  int
	LinkExpiryDays      int
	SalesSeeCost        bool
}

// Load 加载配置
// TODO: 实现从环境变量或配置文件加载
func Load() *Config {
	return &Config{
		ServerAddr:         ":8080",
		DatabasePath:       "./steelmate.db",
		UploadDir:          "./uploads",
		LogLevel:           "info",
		DefaultTaxRate:     0.13,
		ImageRetentionDays: 180,
		LinkExpiryDays:     7,
		SalesSeeCost:       false,
	}
}
