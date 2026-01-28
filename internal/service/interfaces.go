package service

import (
	"github.com/steelmate/lite/internal/model"
)

// InventoryService 库存服务接口
// 参考文档：docs/PRD.md § 2
type InventoryService interface {
	// CalculateWeightedAverageCost 计算加权平均成本
	// 核心业务规则：docs/PRD.md § 2.2 BR-INV-002
	CalculateWeightedAverageCost(productID int) (float64, error)

	// LockInventory 锁定库存（订单确认时调用）
	// 算法：先进先出（FIFO），优先从最早批次扣减
	LockInventory(productID int, quantity float64) error

	// ReleaseInventory 释放库存（订单取消时调用）
	ReleaseInventory(productID int, quantity float64) error

	// GetInventoryByProduct 获取某产品的所有批次
	GetInventoryByProduct(productID int) ([]model.InventoryBatch, error)

	// GetAllInventory 获取所有库存批次
	GetAllInventory() ([]model.InventoryBatch, error)
}

// QuoteService 报价服务接口
// 参考文档：docs/PRD.md § 3
type QuoteService interface {
	// GenerateQuote 生成报价
	// 参数：product_id, quantity, source_type(own/peer), peer_cost, tax_included, shipping_fee
	// 返回：suggested_price, cost_breakdown, profit
	GenerateQuote(params QuoteParams) (*QuoteResult, error)
}

// QuoteParams 报价参数
type QuoteParams struct {
	ProductID   int     `json:"product_id"`
	Quantity    float64 `json:"quantity"`
	SourceType  string  `json:"source_type"` // own | peer
	PeerCost    float64 `json:"peer_cost"`   // 调货进价（仅调货时需要）
	TaxIncluded bool    `json:"tax_included"`
	ShippingFee float64 `json:"shipping_fee"`
}

// QuoteResult 报价结果
type QuoteResult struct {
	SuggestedPrice float64       `json:"suggested_price"`
	CostBreakdown  CostBreakdown `json:"cost_breakdown"`
	Profit         float64       `json:"profit"`
	ProfitRate     float64       `json:"profit_rate"`
}

// CostBreakdown 成本明细
type CostBreakdown struct {
	AvgCost      float64 `json:"avg_cost"` // 加权平均成本
	SubtotalCost float64 `json:"subtotal_cost"`
	ShippingFee  float64 `json:"shipping_fee"`
	TotalCost    float64 `json:"total_cost"`
}

// OrderService 订单服务接口
// 参考文档：docs/PRD.md § 4
type OrderService interface {
	// CreateOrder 创建订单并锁货
	// 事务操作：创建订单 + 锁定库存
	CreateOrder(order *model.Order) error

	// CancelOrder 取消订单并释放库存
	CancelOrder(orderID int) error

	// UpdateOrderStatus 更新订单状态
	// 状态机验证：docs/PRD.md § 4.2
	UpdateOrderStatus(orderID int, newStatus string) error
}

// ContractService 合同服务接口
// 参考文档：docs/PRD.md § 5
type ContractService interface {
	// GenerateContract 生成合同PDF
	// 参数：order_id, delivery_date, terms
	// 返回：PDF文件路径
	GenerateContract(orderID int, deliveryDate string, terms string) (string, error)
}

// ReconciliationService 对账服务接口
// 参考文档：docs/PRD.md § 7
type ReconciliationService interface {
	// GenerateReconciliationLink 生成对账链接
	// 返回：带Token的只读链接，7天有效
	GenerateReconciliationLink(peerID int, startDate, endDate string) (*model.ReconciliationLink, error)

	// GetReconciliationDetails 查询对账明细
	GetReconciliationDetails(token string) ([]model.Order, error)
}

// LogisticsService 物流服务接口
type LogisticsService interface {
	// GenerateOutboundOrder 生成出库单
	GenerateOutboundOrder(orderID int, deliveryDate string, remark string) (string, error)

	// GenerateDispatchNote 生成派车单（隐藏价格）
	GenerateDispatchNote(orderID int, deliveryDate string, remark string) (string, error)
}
