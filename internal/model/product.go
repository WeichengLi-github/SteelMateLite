package model

import "time"

// Product 产品规格模型
// 对应数据库表：products
// 参考文档：docs/database_design.md § 1
type Product struct {
	ID             int       `json:"id" gorm:"primaryKey"`
	Name           string    `json:"name" gorm:"not null"`       // 品类名称（如：镀锌管、焊管）
	Spec           string    `json:"spec"`                       // 原始规格（兼容旧数据）
	Category       string    `json:"category" gorm:"index"`      // 标准化品类代码（galvanized_pipe, welded_pipe）
	StandardSize   string    `json:"standard_size" gorm:"index"` // 标准化尺寸（DN40, DN50）
	Thickness      float64   `json:"thickness"`                  // 壁厚（mm）
	Attributes     string    `json:"attributes"`                 // 属性标签（JSON数组，如["冷水","热镀"]）
	WeightPerUnit  float64   `json:"weight_per_unit"`            // 理论单位重量
	Unit           string    `json:"unit" gorm:"default:'吨'"`    // 基本单位
	DefaultTaxRate float64   `json:"default_tax_rate" gorm:"default:0.13"`
	CreatedAt      time.Time `json:"created_at"`
}

// PriceHistory 价格历史模型
// 对应数据库表：price_history
// 参考文档：docs/database_design.md § 2
type PriceHistory struct {
	ID         int       `json:"id" gorm:"primaryKey"`
	ProductID  int       `json:"product_id" gorm:"not null"`
	VendorName string    `json:"vendor_name" gorm:"not null"`
	Price      float64   `json:"price" gorm:"not null"`
	PriceType  string    `json:"price_type" gorm:"not null"` // taxed | bare
	Remark     string    `json:"remark"`
	CreatedAt  time.Time `json:"created_at"`

	// 关联
	Product Product `gorm:"foreignKey:ProductID"`
}

// TableName 指定表名（可选，GORM默认使用复数形式）
func (Product) TableName() string {
	return "products"
}

func (PriceHistory) TableName() string {
	return "price_history"
}
