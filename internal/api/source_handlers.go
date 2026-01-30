package api

import (
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/steelmate/lite/internal/model"
	"github.com/steelmate/lite/internal/repository"
	"github.com/steelmate/lite/internal/service"
	"github.com/steelmate/lite/internal/util"
	"gorm.io/gorm"
)

// SourceDTO 统一货源数据传输对象
type SourceDTO struct {
	Type        string    `json:"type"`      // OWN: 自有库存, EXTERNAL: 供应商货源
	SourceID    int       `json:"source_id"` // 库存批次ID 或 VendorItem ID
	ProductID   int       `json:"product_id"`
	ProductName string    `json:"product_name"`
	Spec        string    `json:"spec"`
	VendorName  string    `json:"vendor_name"`
	PriceNoTax  float64   `json:"price_no_tax"` // 不含税参考价
	PriceTaxed  float64   `json:"price_taxed"`  // 含税价
	Quantity    float64   `json:"quantity"`     // 可用数量（吨）
	UpdatedAt   time.Time `json:"updated_at"`
	Remark      string    `json:"remark,omitempty"`
}

// GetSourceListHandler 货源聚合 API
// GET /api/source/list?product_id=xxx
func GetSourceListHandler(c *gin.Context) {
	productIDStr := c.Query("product_id")
	if productIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "product_id 参数必填"})
		return
	}

	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "product_id 必须是数字"})
		return
	}

	db := c.MustGet("db").(*gorm.DB)

	var sources []SourceDTO

	// 1. 查询自有库存
	var inventories []model.InventoryBatch
	if err := db.Where("product_id = ?", productID).
		Preload("Product").
		Find(&inventories).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询库存失败"})
		return
	}

	for _, inv := range inventories {
		availableWeight := inv.AvailableWeight()
		if availableWeight <= 0 {
			continue
		}

		// 库存成本转换为不含税价（假设库存成本是含税的）
		priceNoTax := util.ToNoTax(inv.BatchCost)

		sources = append(sources, SourceDTO{
			Type:        "OWN",
			SourceID:    inv.ID,
			ProductID:   inv.ProductID,
			ProductName: inv.Product.Name,
			Spec:        inv.Product.Spec,
			VendorName:  "自有库存",
			PriceNoTax:  priceNoTax,
			PriceTaxed:  inv.BatchCost,
			Quantity:    availableWeight,
			UpdatedAt:   inv.PurchasedAt,
		})
	}

	// 2. 查询供应商货源
	vendorItemRepo := repository.NewVendorItemRepository(db)
	vendorItems, err := vendorItemRepo.GetByProductID(productID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询供应商货源失败"})
		return
	}

	for _, item := range vendorItems {
		vendorName := "未知供应商"
		if item.Sheet.Vendor.Name != "" {
			vendorName = item.Sheet.Vendor.Name
		}

		// 计算含税和不含税价格
		var priceNoTax, priceTaxed float64
		if item.IsTaxIncluded {
			priceTaxed = item.Price
			priceNoTax = item.PriceNoTax
		} else {
			priceNoTax = item.Price
			priceTaxed = util.ToTaxed(item.Price)
		}

		sources = append(sources, SourceDTO{
			Type:        "EXTERNAL",
			SourceID:    item.ID,
			ProductID:   *item.ProductID,
			ProductName: item.RawName,
			Spec:        item.RawSpec,
			VendorName:  vendorName,
			PriceNoTax:  priceNoTax,
			PriceTaxed:  priceTaxed,
			Quantity:    -1, // 外部货源无数量限制
			UpdatedAt:   item.CreatedAt,
			Remark:      item.RawFactory,
		})
	}

	// 3. 按不含税价升序排序
	sort.Slice(sources, func(i, j int) bool {
		return sources[i].PriceNoTax < sources[j].PriceNoTax
	})

	c.JSON(http.StatusOK, gin.H{
		"sources": sources,
		"count":   len(sources),
	})
}

// GetVendorSheetsHandler 获取报价单列表
// GET /api/vendor-sheets
func GetVendorSheetsHandler(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	sheetRepo := repository.NewVendorPriceSheetRepository(db)

	sheets, err := sheetRepo.GetRecent(50)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询报价单失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"sheets": sheets,
		"count":  len(sheets),
	})
}

// GetVendorItemsHandler 获取报价单明细
// GET /api/vendor-sheets/:id/items
func GetVendorItemsHandler(c *gin.Context) {
	sheetIDStr := c.Param("id")
	sheetID, err := strconv.Atoi(sheetIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的报价单ID"})
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	itemRepo := repository.NewVendorItemRepository(db)

	items, err := itemRepo.GetBySheetID(sheetID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询货源条目失败"})
		return
	}

	// 获取未匹配的条目
	unmatched, _ := itemRepo.GetUnmatched(sheetID)

	c.JSON(http.StatusOK, gin.H{
		"items":           items,
		"count":           len(items),
		"unmatched_count": len(unmatched),
	})
}

// UpdateVendorItemRequest 更新货源条目请求
type UpdateVendorItemRequest struct {
	ProductID *int  `json:"product_id"`
	IsActive  *bool `json:"is_active"`
}

// UpdateVendorItemHandler 更新货源条目（手动校对）
// PATCH /api/vendor-sheets/items/:id
func UpdateVendorItemHandler(c *gin.Context) {
	itemIDStr := c.Param("id")
	itemID, err := strconv.Atoi(itemIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的条目ID"})
		return
	}

	var req UpdateVendorItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	itemRepo := repository.NewVendorItemRepository(db)

	if req.ProductID != nil {
		if err := itemRepo.UpdateProductMatch(itemID, *req.ProductID, 1.0); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新产品匹配失败"})
			return
		}
	}

	if req.IsActive != nil && !*req.IsActive {
		if err := itemRepo.Deactivate(itemID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "停用条目失败"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// UploadVendorSheetRequest 上传报价单请求
type UploadVendorSheetRequest struct {
	VendorID    int    `json:"vendor_id"` // 可选，0表示未知
	ImageBase64 string `json:"image_base64" binding:"required"`
	TaxIncluded bool   `json:"tax_included"`
	Remark      string `json:"remark"`
}

// UploadVendorSheetHandler 上传并解析报价单
// POST /api/vendor-sheets/upload
func UploadVendorSheetHandler(c *gin.Context) {
	var req UploadVendorSheetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
		return
	}

	db := c.MustGet("db").(*gorm.DB)

	// 获取 AI 服务
	aiService := getAIService(c)
	if aiService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI 服务未初始化"})
		return
	}

	// 1. 先进行 AI 解析 (获取供应商信息和货源)
	parseResult, err := aiService.ParseVendorSheet(req.ImageBase64)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI 解析失败: " + err.Error()})
		return
	}

	if !parseResult.Success {
		c.JSON(http.StatusBadRequest, gin.H{"error": "AI 识别失败: " + parseResult.Error})
		return
	}

	// 2. 智能匹配供应商 (如果前端未指定)
	if req.VendorID == 0 && parseResult.VendorName != "" {
		var vendor model.Vendor
		// 尝试按名称查找
		if err := db.Where("name = ?", parseResult.VendorName).First(&vendor).Error; err == nil {
			req.VendorID = vendor.ID
		} else {
			// 未找到，自动创建新供应商
			newVendor := model.Vendor{
				Name:     parseResult.VendorName,
				IsActive: true,
				Remark:   "AI 自动识别创建",
			}
			if err := db.Create(&newVendor).Error; err == nil {
				req.VendorID = newVendor.ID
			}
		}
	}

	// 3. 创建报价单记录
	sheet := model.VendorPriceSheet{
		VendorID:    req.VendorID,
		ImagePath:   "",                      // TODO: 保存图片
		TaxIncluded: parseResult.TaxIncluded, // 使用 AI 识别的税务状态
		Remark:      req.Remark,
	}
	// 如果前端指定了含税状态且 AI 没识别出来，可以用前端的 (可选逻辑，这里暂以AI为主，后续SaveParsedItems会更新它)

	sheetRepo := repository.NewVendorPriceSheetRepository(db)
	if err := sheetRepo.Create(&sheet); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存报价单失败: " + err.Error()})
		return
	}

	// 4. 保存货源条目
	items, err := aiService.SaveParsedItems(&sheet, parseResult)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存货源条目失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "报价单上传成功",
		"sheet_id":    sheet.ID,
		"vendor_id":   req.VendorID, // 返回最终使用的 VendorID
		"items_count": len(items),
		"items":       items,
	})
}

// getAIService 获取 AI 服务实例
func getAIService(c *gin.Context) *service.AIService {
	// 从上下文获取或创建
	if s, exists := c.Get("aiService"); exists {
		return s.(*service.AIService)
	}
	return nil
}
