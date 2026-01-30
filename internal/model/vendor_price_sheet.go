package model

import "time"

// VendorPriceSheet 供应商报价单模型
// 记录报价单图片信息、所属供应商、总体税务说明
type VendorPriceSheet struct {
	ID          int        `json:"id" gorm:"primaryKey"`
	VendorID    int        `json:"vendor_id" gorm:"not null"`        // 关联供应商
	ImagePath   string     `json:"image_path" gorm:"not null"`       // 报价单图片路径
	TaxIncluded bool       `json:"tax_included" gorm:"default:true"` // 总体税务说明（含税/不含税）
	ParsedAt    *time.Time `json:"parsed_at"`                        // AI解析时间
	Remark      string     `json:"remark"`                           // 备注
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	// 关联
	Vendor Vendor       `json:"vendor" gorm:"foreignKey:VendorID"`
	Items  []VendorItem `json:"items" gorm:"foreignKey:SheetID"`
}

func (VendorPriceSheet) TableName() string {
	return "vendor_price_sheets"
}
