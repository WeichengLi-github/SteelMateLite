package service

import (
	"fmt"
	"time"

	"github.com/steelmate/lite/internal/model"
	"gorm.io/gorm"
)

// MarketPriceService 市场行情服务接口
type MarketPriceService interface {
	// 供应商管理
	CreateVendor(vendor *model.Vendor) error
	GetVendors() ([]model.Vendor, error)
	GetVendorByID(id int) (*model.Vendor, error)

	// 价格录入
	CreatePrice(input *model.MarketPriceInput) error
	BatchCreatePrices(input *model.BatchMarketPriceInput) error

	// 价格查询
	GetLatestPrices(productID int) ([]model.DailyMarketPrice, error)
	GetPricesByDate(productID int, date time.Time) ([]model.DailyMarketPrice, error)
	GetPriceTrend(query *model.PriceTrendQuery) (*model.PriceTrendResponse, error)

	// 进货价对比
	ComparePriceWithInventory(productID int) (*model.PriceCompareResponse, error)

	// AI解析
	ParsePriceImage(imageBase64 string) (*PriceImageParseResult, error)
}

// marketPriceServiceImpl 市场行情服务实现
type marketPriceServiceImpl struct {
	db         *gorm.DB
	aiProvider AIProvider
	invService InventoryService // 用于获取库存成本
}

// NewMarketPriceService 创建市场行情服务
func NewMarketPriceService(db *gorm.DB, invService InventoryService, aiConfig AIServiceConfig) MarketPriceService {
	// 初始化AI提供商
	aiProvider, _ := NewAIProvider(aiConfig)

	return &marketPriceServiceImpl{
		db:         db,
		aiProvider: aiProvider,
		invService: invService,
	}
}

// ================== 供应商管理 ==================

func (s *marketPriceServiceImpl) CreateVendor(vendor *model.Vendor) error {
	return s.db.Create(vendor).Error
}

func (s *marketPriceServiceImpl) GetVendors() ([]model.Vendor, error) {
	var vendors []model.Vendor
	err := s.db.Where("is_active = ?", true).Order("id").Find(&vendors).Error
	return vendors, err
}

func (s *marketPriceServiceImpl) GetVendorByID(id int) (*model.Vendor, error) {
	var vendor model.Vendor
	err := s.db.First(&vendor, id).Error
	if err != nil {
		return nil, err
	}
	return &vendor, nil
}

// ================== 价格录入 ==================

func (s *marketPriceServiceImpl) CreatePrice(input *model.MarketPriceInput) error {
	priceDate, err := time.ParseInLocation("2006-01-02", input.PriceDate, time.Local)
	if err != nil {
		return fmt.Errorf("日期格式错误: %w", err)
	}

	price := &model.DailyMarketPrice{
		ProductID: input.ProductID,
		VendorID:  input.VendorID,
		PriceDate: priceDate,
		PriceType: input.PriceType,
		Price:     input.Price,
		Remark:    input.Remark,
	}

	// 检查是否已存在同日期、同产品、同供应商、同类型的价格，如果存在则更新
	var existing model.DailyMarketPrice
	err = s.db.Where("product_id = ? AND vendor_id = ? AND price_date = ? AND price_type = ?",
		input.ProductID, input.VendorID, priceDate, input.PriceType).First(&existing).Error

	if err == nil {
		// 已存在，更新
		existing.Price = input.Price
		existing.Remark = input.Remark
		return s.db.Save(&existing).Error
	}

	// 不存在，创建
	return s.db.Create(price).Error
}

func (s *marketPriceServiceImpl) BatchCreatePrices(input *model.BatchMarketPriceInput) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		for _, p := range input.Prices {
			p.VendorID = input.VendorID
			p.PriceDate = input.PriceDate

			priceDate, err := time.ParseInLocation("2006-01-02", p.PriceDate, time.Local)
			if err != nil {
				return fmt.Errorf("日期格式错误: %w", err)
			}

			price := &model.DailyMarketPrice{
				ProductID:   p.ProductID,
				VendorID:    p.VendorID,
				PriceDate:   priceDate,
				PriceType:   p.PriceType,
				Price:       p.Price,
				SourceImage: input.SourceImage,
				Remark:      p.Remark,
			}

			// Upsert逻辑
			var existing model.DailyMarketPrice
			err = tx.Where("product_id = ? AND vendor_id = ? AND price_date = ? AND price_type = ?",
				p.ProductID, p.VendorID, priceDate, p.PriceType).First(&existing).Error

			if err == nil {
				existing.Price = p.Price
				existing.SourceImage = input.SourceImage
				if err := tx.Save(&existing).Error; err != nil {
					return err
				}
			} else {
				if err := tx.Create(price).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// ================== 价格查询 ==================

func (s *marketPriceServiceImpl) GetLatestPrices(productID int) ([]model.DailyMarketPrice, error) {
	var prices []model.DailyMarketPrice

	// 获取最新日期的价格
	err := s.db.Where("product_id = ?", productID).
		Order("price_date DESC").
		Preload("Vendor").
		Preload("Product").
		Limit(50).
		Find(&prices).Error

	return prices, err
}

func (s *marketPriceServiceImpl) GetPricesByDate(productID int, date time.Time) ([]model.DailyMarketPrice, error) {
	var prices []model.DailyMarketPrice

	err := s.db.Where("product_id = ? AND price_date = ?", productID, date).
		Preload("Vendor").
		Preload("Product").
		Find(&prices).Error

	return prices, err
}

func (s *marketPriceServiceImpl) GetPriceTrend(query *model.PriceTrendQuery) (*model.PriceTrendResponse, error) {
	// 默认30天，最大30天
	days := query.Days
	if days <= 0 || days > 30 {
		days = 30
	}

	startDate := time.Now().AddDate(0, 0, -days)

	// 获取产品信息
	var product model.Product
	if err := s.db.First(&product, query.ProductID).Error; err != nil {
		return nil, fmt.Errorf("产品不存在: %w", err)
	}

	// 构建查询
	db := s.db.Where("product_id = ? AND price_date >= ?", query.ProductID, startDate)
	if query.VendorID > 0 {
		db = db.Where("vendor_id = ?", query.VendorID)
	}
	if query.PriceType != "" {
		db = db.Where("price_type = ?", query.PriceType)
	}

	var prices []model.DailyMarketPrice
	err := db.Order("price_date ASC").Preload("Vendor").Find(&prices).Error
	if err != nil {
		return nil, err
	}

	// 按供应商分组
	trends := make(map[string][]model.PriceTrendData)
	for _, p := range prices {
		vendorName := p.Vendor.Name
		if vendorName == "" {
			vendorName = fmt.Sprintf("供应商%d", p.VendorID)
		}

		key := vendorName
		if query.PriceType == "" {
			key = vendorName + "_" + p.PriceType
		}

		trends[key] = append(trends[key], model.PriceTrendData{
			Date:  p.PriceDate.Format("2006-01-02"),
			Price: p.Price,
		})
	}

	return &model.PriceTrendResponse{
		ProductID:   product.ID,
		ProductName: product.Name,
		ProductSpec: product.Spec,
		Days:        days,
		Trends:      trends,
	}, nil
}

// ================== 进货价对比 ==================

func (s *marketPriceServiceImpl) ComparePriceWithInventory(productID int) (*model.PriceCompareResponse, error) {
	// 获取产品信息
	var product model.Product
	if err := s.db.First(&product, productID).Error; err != nil {
		return nil, fmt.Errorf("产品不存在: %w", err)
	}

	// 获取最新市场价（取今天或最近一天的）
	var latestPrice model.DailyMarketPrice
	err := s.db.Where("product_id = ?", productID).
		Order("price_date DESC").
		Preload("Vendor").
		First(&latestPrice).Error

	if err != nil {
		return &model.PriceCompareResponse{
			ProductID:   product.ID,
			ProductName: product.Name,
			ProductSpec: product.Spec,
			MarketPrice: 0,
		}, nil // 没有市场价数据
	}

	// 获取库存加权平均成本
	inventoryCost, err := s.invService.CalculateWeightedAverageCost(productID)
	if err != nil || inventoryCost == 0 {
		return &model.PriceCompareResponse{
			ProductID:       product.ID,
			ProductName:     product.Name,
			ProductSpec:     product.Spec,
			MarketPrice:     latestPrice.Price,
			InventoryCost:   0,
			VendorName:      latestPrice.Vendor.Name,
			MarketPriceDate: latestPrice.PriceDate.Format("2006-01-02"),
		}, nil // 没有库存
	}

	// 计算差价
	priceDiff := latestPrice.Price - inventoryCost
	priceDiffRate := 0.0
	if inventoryCost > 0 {
		priceDiffRate = (priceDiff / inventoryCost) * 100
	}

	return &model.PriceCompareResponse{
		ProductID:       product.ID,
		ProductName:     product.Name,
		ProductSpec:     product.Spec,
		MarketPrice:     latestPrice.Price,
		InventoryCost:   inventoryCost,
		PriceDiff:       priceDiff,
		PriceDiffRate:   priceDiffRate,
		HasProfitSpace:  priceDiff > 0,
		VendorName:      latestPrice.Vendor.Name,
		MarketPriceDate: latestPrice.PriceDate.Format("2006-01-02"),
	}, nil
}

// ================== AI解析 ==================

func (s *marketPriceServiceImpl) ParsePriceImage(imageBase64 string) (*PriceImageParseResult, error) {
	if s.aiProvider == nil {
		return &PriceImageParseResult{
			Success: false,
			Error:   "AI服务未配置",
		}, nil
	}
	return s.aiProvider.ParsePriceImage(imageBase64)
}
