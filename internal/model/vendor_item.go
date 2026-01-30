package model

import "time"

// VendorItem 供应商货源条目模型
// 存储 AI 识别的外部报价数据，用于全渠道选货
type VendorItem struct {
	ID              int       `json:"id" gorm:"primaryKey"`
	SheetID         int       `json:"sheet_id" gorm:"not null"`            // 关联报价单
	RawName         string    `json:"raw_name" gorm:"not null"`            // AI识别原始品名
	RawSpec         string    `json:"raw_spec"`                            // AI识别原始规格
	RawFactory      string    `json:"raw_factory"`                         // AI识别原始厂家
	Price           float64   `json:"price" gorm:"not null"`               // 原始价格
	IsTaxIncluded   bool      `json:"is_tax_included" gorm:"default:true"` // 是否含税
	PriceNoTax      float64   `json:"price_no_tax"`                        // 不含税单价（计算存储，用于比价）
	ProductID       *int      `json:"product_id"`                          // 关联标准品（可为空，表示未匹配）
	MatchConfidence float64   `json:"match_confidence"`                    // 匹配置信度 (0-1)
	IsActive        bool      `json:"is_active" gorm:"default:true"`       // 是否有效
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	// 关联
	Sheet   VendorPriceSheet `json:"sheet" gorm:"foreignKey:SheetID"`
	Product *Product         `json:"product" gorm:"foreignKey:ProductID"`
}

func (VendorItem) TableName() string {
	return "vendor_items"
}

// CalculatePriceNoTax 计算不含税价格
// 税率默认 13%
func (v *VendorItem) CalculatePriceNoTax() {
	const taxRate = 0.13
	if v.IsTaxIncluded {
		v.PriceNoTax = v.Price / (1 + taxRate)
	} else {
		v.PriceNoTax = v.Price
	}
}
