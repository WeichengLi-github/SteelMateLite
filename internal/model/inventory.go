package model

import "time"

// InventoryBatch 库存批次模型
// 对应数据库表：inventory_batches
// 参考文档：docs/database_design.md § 3
// 核心业务规则：采用加权平均成本法 (docs/PRD.md § 2.2)
type InventoryBatch struct {
	ID             int       `json:"id" gorm:"primaryKey"`
	ProductID      int       `json:"product_id" gorm:"not null"`
	BatchCost      float64   `json:"batch_cost" gorm:"not null"`       // 本批次进货成本
	QuantityPcs    int       `json:"quantity_pcs" gorm:"default:0"`    // 支数/件数
	QuantityWeight float64   `json:"quantity_weight" gorm:"not null"`  // 实际吨数
	LockedPcs      int       `json:"locked_pcs" gorm:"default:0"`      // 锁定支数
	LockedWeight   float64   `json:"locked_weight" gorm:"default:0"`   // 锁定吨数
	AlertThreshold float64   `json:"alert_threshold"`                  // 预警阈值
	PurchasedAt    time.Time `json:"purchased_at"`
	
	// 关联
	Product Product          `gorm:"foreignKey:ProductID"`
	Images  []InventoryImage `gorm:"foreignKey:BatchID"`
}

// InventoryImage 库存图片模型
// 对应数据库表：inventory_images
// 参考文档：docs/database_design.md § 4
type InventoryImage struct {
	ID           int       `json:"id" gorm:"primaryKey"`
	BatchID      int       `json:"batch_id" gorm:"not null"`
	ImagePath    string    `json:"image_path" gorm:"not null"`
	LocationNote string    `json:"location_note"`
	IsLatest     bool      `json:"is_latest" gorm:"default:true"`
	ActionType   string    `json:"action_type"` // 入库/出库/盘点
	SnapshotAt   time.Time `json:"snapshot_at"`
}

// AvailableWeight 计算可售库存
func (b *InventoryBatch) AvailableWeight() float64 {
	return b.QuantityWeight - b.LockedWeight
}

func (InventoryBatch) TableName() string {
	return "inventory_batches"
}

func (InventoryImage) TableName() string {
	return "inventory_images"
}
