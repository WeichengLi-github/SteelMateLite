package api

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRouter 配置所有HTTP路由
// API规范参考：docs/API_spec.md
// SetupRouter 配置所有HTTP路由
// API规范参考：docs/API_spec.md
func SetupRouter(db *gorm.DB, aiService interface{}) *gin.Engine {
	router := gin.Default()

	// 添加数据库和AI服务中间件
	router.Use(func(c *gin.Context) {
		c.Set("db", db)
		if aiService != nil {
			c.Set("aiService", aiService)
		}
		c.Next()
	})

	// TODO: 配置其他中间件（CORS、Session等）
	// router.Use(middleware.CORS())
	// router.Use(middleware.Session())

	// 静态文件服务 - 用于访问上传的文件（图片、合同、物流单据等）
	router.Static("/api/uploads", "./uploads")

	api := router.Group("/api")
	{
		// 认证模块 (docs/API_spec.md § 1)
		auth := api.Group("/auth")
		{
			auth.POST("/login", LoginHandler)
			auth.POST("/logout", LogoutHandler)
		}

		// 供应商管理
		vendors := api.Group("/vendors")
		{
			vendors.GET("", GetVendorsHandler)
			vendors.POST("", CreateVendorHandler)
		}

		// 价格市场模块 (docs/API_spec.md § 2)
		market := api.Group("/market")
		{
			market.POST("/prices", CreateMarketPriceHandler)
			market.POST("/prices/batch", BatchCreateMarketPriceHandler)
			market.GET("/prices", GetMarketPricesHandler)
			market.GET("/prices/trend", GetPriceTrendHandler)
			market.GET("/prices/compare", GetPriceCompareHandler)
			market.POST("/prices/parse-image", ParsePriceImageHandler)
			market.POST("/prices/parse-upload", ParsePriceImageUploadHandler)
		}

		// 库存管理模块 (docs/API_spec.md § 3)
		inventory := api.Group("/inventory")
		{
			inventory.POST("/upload", UploadInventoryHandler)
			inventory.GET("/list", GetInventoryListHandler)
			inventory.GET("/images/history", GetInventoryHistoryHandler)
			inventory.POST("/images/update", UpdateInventoryImageHandler)
			inventory.GET("/alerts", GetInventoryAlertsHandler)
		}

		// 报价系统 (docs/API_spec.md § 4)
		quote := api.Group("/quote")
		{
			quote.POST("/generate", GenerateQuoteHandler)
			quote.POST("/confirm", ConfirmQuoteHandler)
		}

		// 订单系统 (docs/API_spec.md § 5)
		orders := api.Group("/orders")
		{
			orders.GET("", GetOrdersHandler)
			orders.GET("/:id", GetOrderDetailHandler)
			orders.GET("/:id/spec-groups", GetOrderSpecGroupsHandler)
			orders.PATCH("/:id/price", UpdateOrderPriceHandler)
			orders.POST("/:id/cancel", CancelOrderHandler)
			orders.PATCH("/:id/status", UpdateOrderStatusHandler)
			orders.POST("/:id/payments", CreatePaymentHandler)
		}

		// TODO: 实现其他模块路由
		// - 合同生成 (docs/API_spec.md § 6)
		// - 财务结算 (docs/API_spec.md § 7)
		// - 同行对账 (docs/API_spec.md § 8)

		// 产品管理
		products := api.Group("/products")
		{
			products.GET("", GetProductsHandler)
			products.DELETE("", ClearProductsHandler) // 新增：清空产品
			products.GET("/:id", GetProductDetailHandler)
			products.POST("", CreateProductHandler)
			products.PATCH("/:id", UpdateProductHandler)
			products.DELETE("/:id", DeleteProductHandler)
		}

		// 客户管理 (docs/API_spec.md § 9)
		customers := api.Group("/customers")
		{
			customers.GET("", GetCustomersHandler)
			customers.POST("", CreateCustomerHandler)
			customers.GET("/:id", GetCustomerDetailHandler)
		}

		// 同行对账 (docs/API_spec.md § 8)
		reconciliation := api.Group("/reconciliation")
		{
			reconciliation.POST("/generate", GenerateReconciliationLinkHandler)
			reconciliation.GET("/view", ViewReconciliationHandler)
		}

		// 合同生成 (docs/API_spec.md § 6)
		contracts := api.Group("/contracts")
		{
			contracts.POST("/generate", GenerateContractHandler)
			contracts.GET("/download", DownloadContractHandler)
		}

		// 物流交付模块
		logistics := api.Group("/logistics")
		{
			logistics.POST("/outbound-order", GenerateOutboundOrderHandler)
			logistics.POST("/dispatch-note", GenerateDispatchNoteHandler)
		}

		// 财务管理模块
		finance := api.Group("/finance")
		{
			finance.GET("/unpaid-orders", GetUnpaidOrdersHandler)
			finance.GET("/payment-history", GetPaymentHistoryHandler)
		}

		// 货源聚合模块（新增）
		source := api.Group("/source")
		{
			source.GET("/list", GetSourceListHandler)
		}

		// 供应商报价单模块（新增）
		sheets := api.Group("/vendor-sheets")
		{
			sheets.GET("", GetVendorSheetsHandler)
			sheets.POST("/upload", UploadVendorSheetHandler)
			sheets.GET("/:id/items", GetVendorItemsHandler)
			sheets.PATCH("/items/:id", UpdateVendorItemHandler)
		}

		// - 系统配置 (docs/API_spec.md § 10)
	}

	return router
}
