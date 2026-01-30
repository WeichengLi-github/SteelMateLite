package main

import (
	"fmt"
	"log"

	"github.com/steelmate/lite/internal/api"
	"github.com/steelmate/lite/internal/repository"
	"github.com/steelmate/lite/internal/service"
	"github.com/steelmate/lite/pkg/config"
)

func main() {
	fmt.Println("=================================")
	fmt.Println("  SteelMate Lite 启动中...")
	fmt.Println("=================================")

	// 加载配置
	cfg := config.Load()
	fmt.Printf("📁 数据库路径: %s\n", cfg.DatabasePath)
	fmt.Printf("📂 上传目录: %s\n", cfg.UploadDir)

	// 初始化数据库
	fmt.Println("\n🔄 初始化数据库...")
	db, err := repository.InitDB(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("❌ 数据库初始化失败: %v", err)
	}
	fmt.Println("✅ 数据库初始化成功")

	// 初始化服务
	fmt.Println("\n🔄 初始化业务服务...")
	inventoryService := service.NewInventoryService(db)

	// 初始化 AI 服务
	llmClient := service.NewLlmGatewayClient(cfg.LlmGatewayURL, cfg.AIKey, cfg.AIProvider, cfg.AIModel)
	vendorItemRepo := repository.NewVendorItemRepository(db)
	sheetRepo := repository.NewVendorPriceSheetRepository(db)
	productRepo := repository.NewProductRepository(db)
	aiService := service.NewAIService(llmClient, vendorItemRepo, sheetRepo, productRepo)

	// 构建 AI 配置 (兼容旧服务)
	aiConfig := service.AIServiceConfig{
		Provider:  cfg.AIProvider,
		APIKey:    cfg.AIKey,
		Model:     cfg.AIModel,
		MaxTokens: 16384,
	}

	api.InitMarketPriceService(db, inventoryService, aiConfig)
	fmt.Println("✅ 业务服务初始化成功")

	// 初始化HTTP路由
	fmt.Println("\n🔄 配置API路由...")
	router := api.SetupRouter(db, aiService)
	fmt.Println("✅ 路由配置完成")

	// 启动服务器
	fmt.Printf("\n🚀 服务器启动于 %s\n", cfg.ServerAddr)
	fmt.Println("=================================")
	fmt.Println("\n📋 可用的API端点：")
	fmt.Println("  POST /api/market/prices      - 录入今日行情")
	fmt.Println("  GET  /api/inventory/list     - 查询库存")
	fmt.Println("  POST /api/inventory/upload   - 拍照入库")
	fmt.Println("  POST /api/quote/generate     - 生成报价")
	fmt.Println("  POST /api/quote/confirm      - 确认成交")
	fmt.Println("  GET  /api/orders             - 订单列表")
	fmt.Println("  GET  /api/products           - 产品列表")
	fmt.Println("  GET  /api/customers          - 客户列表")
	fmt.Println("\n📚 完整API文档: docs/API_spec.md")
	fmt.Println("=================================\n")

	if err := router.Run(cfg.ServerAddr); err != nil {
		log.Fatalf("❌ 服务器启动失败: %v", err)
	}
}
