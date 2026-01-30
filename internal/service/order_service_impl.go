package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/steelmate/lite/internal/model"
	"gorm.io/gorm"
)

// OrderServiceImpl 订单服务实现
type OrderServiceImpl struct {
	db               *gorm.DB
	inventoryService InventoryService
}

// NewOrderService 创建订单服务实例
func NewOrderService(db *gorm.DB, inventoryService InventoryService) OrderService {
	return &OrderServiceImpl{
		db:               db,
		inventoryService: inventoryService,
	}
}

// CreateOrder 创建订单并锁货
// 事务操作：创建订单 + 锁定库存
func (s *OrderServiceImpl) CreateOrder(order *model.Order) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 生成订单号
		if order.OrderNo == "" {
			order.OrderNo = generateOrderNo(order.CustomerID)
		}

		// 设置初始状态
		order.Status = "pending"
		order.CreatedAt = time.Now()
		order.UpdatedAt = time.Now()

		// 锁定库存 (仅自有库存) - 直接在同一事务中执行
		if order.SourceType == "own" {
			for _, item := range order.Items {
				// 内联库存锁定逻辑以避免嵌套事务
				var batches []model.InventoryBatch

				// 按进货时间升序查询可用批次
				err := tx.Where("product_id = ? AND quantity_weight > locked_weight", item.ProductID).
					Order("purchased_at ASC").
					Find(&batches).Error
				if err != nil {
					return fmt.Errorf("failed to query inventory for product %d: %w", item.ProductID, err)
				}

				// 检查总可用库存是否足够
				var totalAvailable float64
				for _, batch := range batches {
					totalAvailable += batch.AvailableWeight()
				}
				if totalAvailable < item.QuantityWeight {
					return fmt.Errorf("库存不足，无法锁定，请补货或选择调货")
				}

				// 按FIFO原则锁定库存
				remaining := item.QuantityWeight
				for i := range batches {
					if remaining <= 0 {
						break
					}

					available := batches[i].AvailableWeight()
					if available <= 0 {
						continue
					}

					lockAmount := remaining
					if lockAmount > available {
						lockAmount = available
					}

					batches[i].LockedWeight += lockAmount
					remaining -= lockAmount

					// 更新数据库
					if err := tx.Save(&batches[i]).Error; err != nil {
						return fmt.Errorf("failed to lock inventory for product %d: %w", item.ProductID, err)
					}
				}
			}
			order.Status = "locked" // 锁货成功后状态更为 locked
		} else {
			// 同行调货，默认状态为 locked
			order.Status = "locked"
		}

		// 创建订单
		if err := tx.Create(order).Error; err != nil {
			return err
		}

		return nil
	})
}

// CancelOrder 取消订单并释放库存
func (s *OrderServiceImpl) CancelOrder(orderID int) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var order model.Order

		// 查询订单
		if err := tx.Preload("Items").First(&order, orderID).Error; err != nil {
			return err
		}

		// 检查订单状态
		if order.Status == "completed" || order.Status == "cancelled" {
			return errors.New("cannot cancel completed or already cancelled order")
		}

		// 更新订单状态
		order.Status = "cancelled"
		order.UpdatedAt = time.Now()
		if err := tx.Save(&order).Error; err != nil {
			return err
		}

		// 释放库存
		for _, item := range order.Items {
			if err := s.inventoryService.ReleaseInventory(item.ProductID, item.QuantityWeight); err != nil {
				return fmt.Errorf("failed to release inventory for product %d: %w", item.ProductID, err)
			}
		}

		return nil
	})
}

// UpdateOrderStatus 更新订单状态
// 状态机验证：docs/PRD.md § 4.2
func (s *OrderServiceImpl) UpdateOrderStatus(orderID int, newStatus string) error {
	var order model.Order

	if err := s.db.First(&order, orderID).Error; err != nil {
		return err
	}

	// 验证状态转换是否合法
	if !isValidStatusTransition(order.Status, newStatus) {
		return fmt.Errorf("invalid status transition from %s to %s", order.Status, newStatus)
	}

	order.Status = newStatus
	order.UpdatedAt = time.Now()

	return s.db.Save(&order).Error
}

// generateOrderNo 生成订单号
// 格式：YYYYMMDD-客户ID-序号
func generateOrderNo(customerID int) string {
	now := time.Now()
	return fmt.Sprintf("%s-%d-%03d",
		now.Format("20060102"),
		customerID,
		now.Unix()%1000, // 简化的序号
	)
}

// isValidStatusTransition 验证状态转换是否合法
func isValidStatusTransition(from, to string) bool {
	validTransitions := map[string][]string{
		"pending":      {"locked", "cancelled"},
		"locked":       {"shipping", "cancelled"},
		"shipping":     {"shipped"},
		"shipped":      {"partial_paid", "completed"},
		"partial_paid": {"completed"},
	}

	allowedStates, ok := validTransitions[from]
	if !ok {
		return false
	}

	for _, state := range allowedStates {
		if state == to {
			return true
		}
	}

	return false
}

// ApplySpecPricing 按规格批量调价
// 仅对当前订单生效（一单一议）
func (s *OrderServiceImpl) ApplySpecPricing(orderID int, criteria SpecCriteria, rule MarkupRule) (*SpecPricingResult, error) {
	result := &SpecPricingResult{}

	return result, s.db.Transaction(func(tx *gorm.DB) error {
		// 1. 获取订单及明细
		var order model.Order
		if err := tx.Preload("Items.Product").First(&order, orderID).Error; err != nil {
			return err
		}

		// 2. 筛选符合条件的 Items
		var matchedItems []*model.OrderItem
		for i := range order.Items {
			item := &order.Items[i]
			if matchesCriteria(item, criteria) {
				matchedItems = append(matchedItems, item)
			}
		}

		if len(matchedItems) == 0 {
			return errors.New("no items match the specified criteria")
		}

		// 3. 计算并应用调价
		var totalOriginal, totalNew float64
		for _, item := range matchedItems {
			originalSubtotal := item.Subtotal
			totalOriginal += originalSubtotal

			// 计算新价格
			var newDealPrice float64
			basePrice := item.UnitPrice
			if item.DealPrice > 0 {
				basePrice = item.DealPrice // 如果已有调价，基于调价后的价格
			}

			switch rule.Type {
			case "percent":
				newDealPrice = basePrice * (1 + rule.Value/100)
			case "fixed":
				newDealPrice = basePrice + rule.Value
			default:
				return fmt.Errorf("invalid markup type: %s", rule.Type)
			}

			item.DealPrice = newDealPrice
			item.Subtotal = newDealPrice * item.QuantityWeight

			// 应用显示规格覆盖
			if rule.DisplaySpec != "" {
				item.DisplaySpec = rule.DisplaySpec
			}

			totalNew += item.Subtotal

			// 更新数据库
			if err := tx.Save(item).Error; err != nil {
				return fmt.Errorf("failed to update order item %d: %w", item.ID, err)
			}
		}

		// 4. 更新订单总金额
		order.TotalAmount = 0
		for _, item := range order.Items {
			order.TotalAmount += item.Subtotal
		}
		order.UpdatedAt = time.Now()

		if err := tx.Save(&order).Error; err != nil {
			return fmt.Errorf("failed to update order total: %w", err)
		}

		// 5. 填充结果
		result.AffectedItems = len(matchedItems)
		for _, item := range matchedItems {
			result.TotalWeight += item.QuantityWeight
		}
		result.OriginalAmount = totalOriginal
		result.NewAmount = totalNew
		result.ExtraProfit = totalNew - totalOriginal

		return nil
	})
}

// GetOrderItemsBySpec 获取订单明细并按规格分组
func (s *OrderServiceImpl) GetOrderItemsBySpec(orderID int) ([]SpecGroup, error) {
	var order model.Order
	if err := s.db.Preload("Items.Product").First(&order, orderID).Error; err != nil {
		return nil, err
	}

	// 按 [品名 + 规格 + 厚度] 分组
	groupMap := make(map[string]*SpecGroup)

	for _, item := range order.Items {
		// 构建分组键
		key := fmt.Sprintf("%s|%s|%.2f",
			item.Product.Name,
			item.Product.Spec, // TODO: 使用 StandardSize
			0.0,               // TODO: 使用 Thickness
		)

		group, exists := groupMap[key]
		if !exists {
			group = &SpecGroup{
				ProductName:  item.Product.Name,
				StandardSize: item.Product.Spec, // TODO: 使用结构化字段
				Thickness:    0,                 // TODO: 使用结构化字段
				ItemIDs:      make([]int, 0),
			}
			groupMap[key] = group
		}

		group.ItemCount++
		group.TotalWeight += item.QuantityWeight
		group.AvgUnitPrice = (group.AvgUnitPrice*float64(group.ItemCount-1) + item.UnitPrice) / float64(group.ItemCount)
		group.AvgCostPrice = (group.AvgCostPrice*float64(group.ItemCount-1) + item.CostPrice) / float64(group.ItemCount)
		group.ItemIDs = append(group.ItemIDs, item.ID)
	}

	// 转换为切片
	result := make([]SpecGroup, 0, len(groupMap))
	for _, group := range groupMap {
		result = append(result, *group)
	}

	return result, nil
}

// matchesCriteria 检查订单项是否符合规格条件
func matchesCriteria(item *model.OrderItem, criteria SpecCriteria) bool {
	// 品名匹配（必须）
	if criteria.ProductName != "" {
		if item.Product.Name != criteria.ProductName {
			return false
		}
	}

	// 规格匹配（如果指定）
	if criteria.StandardSize != "" {
		// TODO: 使用结构化的 StandardSize 字段
		if item.Product.Spec != criteria.StandardSize {
			return false
		}
	}

	// 厚度匹配（如果指定，允许 ±0.05 误差）
	// TODO: 使用结构化的 Thickness 字段
	// if criteria.Thickness > 0 {
	//     diff := item.Product.Thickness - criteria.Thickness
	//     if diff < 0 { diff = -diff }
	//     if diff > 0.05 { return false }
	// }

	return true
}
