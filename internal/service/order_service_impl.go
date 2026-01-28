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
