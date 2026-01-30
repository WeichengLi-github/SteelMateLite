package api

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/steelmate/lite/internal/model"
	"github.com/steelmate/lite/internal/service"
	"gorm.io/gorm"
)

// 全局市场价格服务实例（在 main 中初始化）
var marketPriceService service.MarketPriceService

// InitMarketPriceService 初始化市场价格服务
func InitMarketPriceService(db *gorm.DB, invService service.InventoryService, aiConfig service.AIServiceConfig) {
	marketPriceService = service.NewMarketPriceService(db, invService, aiConfig)
}

// ================== 供应商管理 ==================

// GetVendorsHandler 获取供应商列表
// GET /api/vendors
func GetVendorsHandler(c *gin.Context) {
	vendors, err := marketPriceService.GetVendors()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取供应商列表失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"vendors": vendors,
		"count":   len(vendors),
	})
}

// CreateVendorHandler 创建供应商
// POST /api/vendors
func CreateVendorHandler(c *gin.Context) {
	var vendor model.Vendor
	if err := c.ShouldBindJSON(&vendor); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	if vendor.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "供应商名称不能为空",
		})
		return
	}

	if err := marketPriceService.CreateVendor(&vendor); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "创建供应商失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "供应商创建成功",
		"vendor":  vendor,
	})
}

// ================== 价格录入 ==================

// CreateMarketPriceHandler 录入单条市场价格
// POST /api/market/prices
func CreateMarketPriceHandler(c *gin.Context) {
	var input model.MarketPriceInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	if err := marketPriceService.CreatePrice(&input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "录入价格失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "价格录入成功",
	})
}

// BatchCreateMarketPriceHandler 批量录入市场价格
// POST /api/market/prices/batch
func BatchCreateMarketPriceHandler(c *gin.Context) {
	var input model.BatchMarketPriceInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	if err := marketPriceService.BatchCreatePrices(&input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "批量录入价格失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "批量录入成功",
		"count":   len(input.Prices),
	})
}

// ================== 价格查询 ==================

// GetMarketPricesHandler 查询市场价格
// GET /api/market/prices?product_id=1&date=2026-01-28
// product_id 可选，不传则返回所有产品的价格
func GetMarketPricesHandler(c *gin.Context) {
	productIDStr := c.Query("product_id")
	dateStr := c.Query("date")

	db := c.MustGet("db").(*gorm.DB)

	var prices []model.DailyMarketPrice
	query := db.Model(&model.DailyMarketPrice{}).
		Preload("Product").
		Preload("Vendor")

	// 可选的产品筛选
	if productIDStr != "" {
		productID, err := strconv.Atoi(productIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "product_id 必须为数字",
			})
			return
		}
		query = query.Where("product_id = ?", productID)
	}

	// 按产品名称筛选（大类）
	productName := c.Query("product_name")
	if productName != "" {
		query = query.Joins("JOIN products ON products.id = daily_market_prices.product_id").
			Where("products.name = ?", productName).
			Order("daily_market_prices.created_at DESC")
	}

	// 日期筛选（默认今天）
	if dateStr != "" {
		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "日期格式错误，应为 YYYY-MM-DD",
			})
			return
		}
		// 查询该日期当天的数据
		startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.Local)
		endOfDay := startOfDay.Add(24 * time.Hour)
		query = query.Where("price_date >= ? AND price_date < ?", startOfDay, endOfDay)
	} else {
		// 默认查询今天的数据
		now := time.Now()
		startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
		endOfDay := startOfDay.Add(24 * time.Hour)
		query = query.Where("price_date >= ? AND price_date < ?", startOfDay, endOfDay)
	}

	if err := query.Order("daily_market_prices.created_at DESC").Limit(200).Find(&prices).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "查询价格失败: " + err.Error(),
		})
		return
	}

	// 去重：同产品+同厂商+同价格类型只保留最新记录
	seen := make(map[string]bool)
	var uniquePrices []model.DailyMarketPrice
	for _, p := range prices {
		key := fmt.Sprintf("%d-%d-%s", p.ProductID, p.VendorID, p.PriceType)
		if !seen[key] {
			seen[key] = true
			uniquePrices = append(uniquePrices, p)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"prices": uniquePrices,
		"count":  len(uniquePrices),
	})
}

// GetPriceTrendHandler 获取价格趋势
// GET /api/market/prices/trend?product_id=1&vendor_id=1&days=30
func GetPriceTrendHandler(c *gin.Context) {
	var query model.PriceTrendQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	trend, err := marketPriceService.GetPriceTrend(&query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取趋势数据失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, trend)
}

// GetPriceCompareHandler 获取进货价对比
// GET /api/market/prices/compare?product_id=1
func GetPriceCompareHandler(c *gin.Context) {
	productIDStr := c.Query("product_id")
	if productIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "product_id 参数必填",
		})
		return
	}

	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "product_id 必须为数字",
		})
		return
	}

	compare, err := marketPriceService.ComparePriceWithInventory(productID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "对比失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, compare)
}

// ================== AI解析 ==================

// ParsePriceImageHandler 解析价格图片
// POST /api/market/prices/parse-image
func ParsePriceImageHandler(c *gin.Context) {
	var req struct {
		ImageBase64 string `json:"image_base64" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	result, err := marketPriceService.ParsePriceImage(req.ImageBase64)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "解析失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// ParsePriceImageUploadHandler 上传图片解析价格
// POST /api/market/prices/parse-upload
func ParsePriceImageUploadHandler(c *gin.Context) {
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请上传图片文件",
		})
		return
	}

	// 打开文件
	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "无法读取文件",
		})
		return
	}
	defer src.Close()

	// 读取内容并编码
	content := make([]byte, file.Size)
	_, err = src.Read(content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "读取文件内容失败",
		})
		return
	}

	// Base64编码
	imageBase64 := service.LoadImageAsBase64FromBytes(content)

	result, err := marketPriceService.ParsePriceImage(imageBase64)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "解析失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}
