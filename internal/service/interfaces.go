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

	// ApplySpecPricing 按规格批量调价
	// 仅对当前订单生效（一单一议）
	ApplySpecPricing(orderID int, criteria SpecCriteria, rule MarkupRule) (*SpecPricingResult, error)

	// GetOrderItemsBySpec 获取订单明细并按规格分组
	GetOrderItemsBySpec(orderID int) ([]SpecGroup, error)
}

// SpecCriteria 规格匹配条件
type SpecCriteria struct {
	ProductName  string  `json:"product_name"`  // 品名（如：镀锌管）
	StandardSize string  `json:"standard_size"` // 标准化尺寸（如：DN40）
	Thickness    float64 `json:"thickness"`     // 厚度（mm）
}

// MarkupRule 加价规则
type MarkupRule struct {
	Type        string  `json:"type"`         // percent | fixed
	Value       float64 `json:"value"`        // 百分比（如 5 表示 5%）或固定金额（元/吨）
	DisplaySpec string  `json:"display_spec"` // 可选：覆盖显示规格
}

// SpecPricingResult 规格调价结果
type SpecPricingResult struct {
	AffectedItems  int     `json:"affected_items"`  // 受影响行数
	TotalWeight    float64 `json:"total_weight"`    // 总重量
	OriginalAmount float64 `json:"original_amount"` // 原金额
	NewAmount      float64 `json:"new_amount"`      // 新金额
	ExtraProfit    float64 `json:"extra_profit"`    // 额外利润
}

// SpecGroup 规格分组
type SpecGroup struct {
	ProductName  string  `json:"product_name"`   // 品名
	StandardSize string  `json:"standard_size"`  // 标准尺寸
	Thickness    float64 `json:"thickness"`      // 厚度
	ItemCount    int     `json:"item_count"`     // 行数
	TotalWeight  float64 `json:"total_weight"`   // 总重量
	AvgUnitPrice float64 `json:"avg_unit_price"` // 平均单价
	AvgCostPrice float64 `json:"avg_cost_price"` // 平均成本价
	ItemIDs      []int   `json:"item_ids"`       // 包含的 OrderItem IDs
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
