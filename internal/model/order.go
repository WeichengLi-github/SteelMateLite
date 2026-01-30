package model

import "time"

// Order 订单主表模型
// 对应数据库表：orders
// 参考文档：docs/database_design.md § 6
// 状态机：pending -> locked -> shipping -> shipped -> partial_paid -> completed / cancelled
type Order struct {
	ID            int       `json:"id" gorm:"primaryKey"`
	OrderNo       string    `json:"order_no" gorm:"uniqueIndex;not null"`
	CustomerID    int       `json:"customer_id" gorm:"not null"`
	PeerID        *int      `json:"peer_id"`                     // 调货供应商（自有库存时为NULL）
	SourceType    string    `json:"source_type" gorm:"not null"` // own | peer
	Status        string    `json:"status" gorm:"not null"`      // 订单状态
	TotalAmount   float64   `json:"total_amount" gorm:"not null"`
	PaidAmount    float64   `json:"paid_amount" gorm:"default:0"`
	TaxIncluded   bool      `json:"tax_included" gorm:"default:true"`
	ShippingFee   float64   `json:"shipping_fee" gorm:"default:0"`
	DriverName    string    `json:"driver_name"`
	DriverPhone   string    `json:"driver_phone"`
	DriverCollect float64   `json:"driver_collect"` // 司机代收金额
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	// 关联
	Customer Customer    `json:"customer" gorm:"foreignKey:CustomerID"`
	Items    []OrderItem `json:"items" gorm:"foreignKey:OrderID"`
	Payments []Payment   `json:"payments" gorm:"foreignKey:OrderID"`
}

// OrderItem 订单明细模型
// 对应数据库表：order_items
type OrderItem struct {
	ID             int     `json:"id" gorm:"primaryKey"`
	OrderID        int     `json:"order_id" gorm:"not null"`
	ProductID      int     `json:"product_id" gorm:"not null"`
	SourceType     string  `json:"source_type" gorm:"default:'OWN'"` // OWN: 自有库存, EXTERNAL: 供应商货源
	SourceID       *int    `json:"source_id"`                        // 库存批次ID 或 VendorItem ID
	QuantityPcs    int     `json:"quantity_pcs"`
	QuantityWeight float64 `json:"quantity_weight" gorm:"not null"`
	UnitPrice      float64 `json:"unit_price" gorm:"not null"`
	CostPrice      float64 `json:"cost_price"`   // 成本价（加权平均或调货进价）
	DealPrice      float64 `json:"deal_price"`   // 成交单价（调价后）
	DisplaySpec    string  `json:"display_spec"` // 显示规格（可覆盖原规格，用于报价单展示）
	Subtotal       float64 `json:"subtotal" gorm:"not null"`

	Product Product `json:"product" gorm:"foreignKey:ProductID"`
}

// Payment 付款记录模型
// 对应数据库表：payments
type Payment struct {
	ID            int       `json:"id" gorm:"primaryKey"`
	OrderID       int       `json:"order_id" gorm:"not null"`
	Amount        float64   `json:"amount" gorm:"not null"`
	PaymentMethod string    `json:"payment_method" gorm:"not null"` // cash | transfer | driver_collect
	Note          string    `json:"note"`
	PaidAt        time.Time `json:"paid_at"`
}

func (Order) TableName() string {
	return "orders"
}

func (OrderItem) TableName() string {
	return "order_items"
}

func (Payment) TableName() string {
	return "payments"
}
