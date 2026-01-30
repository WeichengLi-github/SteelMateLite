package model

import "time"

// PriceType 价格类型枚举
const (
	PriceTypeHotRolled  = "hot_rolled" // 热圆/热镀锌
	PriceTypeColdWater  = "cold_water" // 衬塑冷水
	PriceTypeHotWater   = "hot_water"  // 衬塑热水
	PriceTypeGalvanized = "galvanized" // 镀锌
	PriceTypeBare       = "bare"       // 不含税（裸价）
	PriceTypeTaxed      = "taxed"      // 含税价
)

// DailyMarketPrice 每日市场行情价格
// 以产品为主，记录不同供应商的每日报价
type DailyMarketPrice struct {
	ID        int       `json:"id" gorm:"primaryKey"`
	ProductID int       `json:"product_id" gorm:"not null;index"` // 关联产品
	VendorID  int       `json:"vendor_id" gorm:"not null;index"`  // 关联供应商
	PriceDate time.Time `json:"price_date" gorm:"not null;index"` // 价格日期（只存日期）
	PriceType string    `json:"price_type" gorm:"not null"`       // 价格类型

	Price float64 `json:"price" gorm:"not null"` // 价格（元/吨）

	// 原始图片信息（可选）
	SourceImage string `json:"source_image"` // 原始图片URL

	Remark    string    `json:"remark"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 关联
	Product Product `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	Vendor  Vendor  `json:"vendor,omitempty" gorm:"foreignKey:VendorID"`
}

func (DailyMarketPrice) TableName() string {
	return "daily_market_prices"
}

// MarketPriceInput 价格录入请求结构
type MarketPriceInput struct {
	ProductID int     `json:"product_id" binding:"required"`
	VendorID  int     `json:"vendor_id" binding:"required"`
	PriceDate string  `json:"price_date" binding:"required"` // 格式 YYYY-MM-DD
	PriceType string  `json:"price_type" binding:"required"`
	Price     float64 `json:"price" binding:"required,gt=0"`
	Remark    string  `json:"remark"`
}

// BatchMarketPriceInput 批量价格录入请求
type BatchMarketPriceInput struct {
	VendorID    int                `json:"vendor_id" binding:"required"`
	PriceDate   string             `json:"price_date" binding:"required"`
	SourceImage string             `json:"source_image"` // 原始图片
	Prices      []MarketPriceInput `json:"prices" binding:"required,dive"`
}

// PriceTrendQuery 价格趋势查询参数
type PriceTrendQuery struct {
	ProductID int    `form:"product_id" binding:"required"`
	VendorID  int    `form:"vendor_id"` // 可选，不传则显示所有供应商
	PriceType string `form:"price_type"`
	Days      int    `form:"days"` // 默认30天，最大30天
}

// PriceTrendData 价格趋势数据
type PriceTrendData struct {
	Date  string  `json:"date"`
	Price float64 `json:"price"`
}

// PriceTrendResponse 价格趋势响应
type PriceTrendResponse struct {
	ProductID   int                         `json:"product_id"`
	ProductName string                      `json:"product_name"`
	ProductSpec string                      `json:"product_spec"`
	Days        int                         `json:"days"`
	Trends      map[string][]PriceTrendData `json:"trends"` // key: vendor_name
}

// PriceCompareResponse 进货价对比响应
type PriceCompareResponse struct {
	ProductID       int     `json:"product_id"`
	ProductName     string  `json:"product_name"`
	ProductSpec     string  `json:"product_spec"`
	MarketPrice     float64 `json:"market_price"`      // 今日市场价
	InventoryCost   float64 `json:"inventory_cost"`    // 自有库存加权成本
	PriceDiff       float64 `json:"price_diff"`        // 差价
	PriceDiffRate   float64 `json:"price_diff_rate"`   // 差价率（%）
	HasProfitSpace  bool    `json:"has_profit_space"`  // 是否有利润空间
	VendorName      string  `json:"vendor_name"`       // 参考供应商
	MarketPriceDate string  `json:"market_price_date"` // 行情日期
}
